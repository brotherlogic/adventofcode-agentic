package server

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/brotherlogic/adventofcode-agentic/controller/solverclient"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/internal/version"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func newTestClock(initial time.Time) *testClock {
	return &testClock{now: initial}
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func assertStatusCode(t *testing.T, err error, want codes.Code, msgSubstr string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with code %v, got nil", want)
	}
	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected gRPC status error with code %v, got %T: %v", want, err, err)
	}
	if st.Code() != want {
		t.Fatalf("status code = %v, want %v (msg=%q)", st.Code(), want, st.Message())
	}
	if msgSubstr != "" && !strings.Contains(st.Message(), msgSubstr) {
		t.Fatalf("status message = %q, want substring %q", st.Message(), msgSubstr)
	}
}

func TestServer_ColdStartUnregistered(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	fake := solverclient.NewFakeClient()
	srv := New(tracker, fake, DefaultSolveTimeout)

	statusResp, err := srv.GetStatus(context.Background(), &pb.GetStatusRequest{})
	if err != nil {
		t.Fatalf("GetStatus() error = %v", err)
	}
	if statusResp.GetControllerBuildVersion() != version.Get() {
		t.Fatalf("ControllerBuildVersion = %q, want %q", statusResp.GetControllerBuildVersion(), version.Get())
	}
	ss := statusResp.GetSolver()
	if ss == nil {
		t.Fatalf("GetStatus().Solver is nil")
	}
	if ss.GetRegistered() {
		t.Fatalf("Solver.Registered = true, want false")
	}
	if ss.GetHealthy() {
		t.Fatalf("Solver.Healthy = true, want false")
	}
	if ss.GetBuildVersion() != "" {
		t.Fatalf("Solver.BuildVersion = %q, want empty", ss.GetBuildVersion())
	}
	if len(ss.GetCapabilities()) != 0 {
		t.Fatalf("len(Solver.Capabilities) = %d, want 0", len(ss.GetCapabilities()))
	}
	if ss.GetLastHeartbeatUnix() != 0 {
		t.Fatalf("Solver.LastHeartbeatUnix = %d, want 0", ss.GetLastHeartbeatUnix())
	}
	if ss.GetHeartbeatAgeSeconds() != 0 {
		t.Fatalf("Solver.HeartbeatAgeSeconds = %v, want 0", ss.GetHeartbeatAgeSeconds())
	}

	_, err = srv.SolvePuzzle(context.Background(), &pb.SolvePuzzleRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
	})
	assertStatusCode(t, err, codes.Unavailable, "super solver is not registered")
	if calls := fake.SolveCalls(); len(calls) != 0 {
		t.Fatalf("expected 0 SolveCalls when unregistered, got %d", len(calls))
	}
}

func TestServer_RegisterSolverValidationAndNormalization(t *testing.T) {
	t0 := time.Unix(1700000000, 0).UTC()
	clk := newTestClock(t0)
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	srv := New(tracker, solverclient.NewFakeClient(), DefaultSolveTimeout)

	if _, err := srv.RegisterSolver(context.Background(), nil); err == nil {
		t.Fatalf("RegisterSolver(nil) succeeded, want InvalidArgument")
	} else {
		assertStatusCode(t, err, codes.InvalidArgument, "")
	}

	for _, blank := range []string{"", "   \t\n"} {
		_, err := srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
			BuildVersion: blank,
			Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
		})
		assertStatusCode(t, err, codes.InvalidArgument, "")
	}

	invalidCaps := [][]*pb.PuzzleKey{
		{nil},
		{{Year: 2025, Day: 1, Part: 0}},
		{{Year: 2025, Day: 1, Part: 3}},
		{{Year: -1, Day: 1, Part: 1}},
		{{Year: 2025, Day: 0, Part: 1}},
		{{Year: 2025, Day: 26, Part: 1}},
		{{Year: 0, Day: 0, Part: 2}},
	}
	for _, caps := range invalidCaps {
		_, err := srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
			BuildVersion: "v0.1.0",
			Capabilities: caps,
		})
		assertStatusCode(t, err, codes.InvalidArgument, "")
	}

	if snap := tracker.Status(); snap.Registered {
		t.Fatalf("tracker became registered after invalid RegisterSolver requests")
	}

	regResp, err := srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
		BuildVersion: "  v0.1.0 \n",
		Capabilities: []*pb.PuzzleKey{
			{Year: 2025, Day: 2, Part: 1},
			{Year: 0, Day: 0, Part: 1},
			{Year: 2025, Day: 1, Part: 2},
			{Year: 0, Day: 0, Part: 1},
		},
	})
	if err != nil {
		t.Fatalf("RegisterSolver() valid error = %v", err)
	}
	if regResp.GetAcceptedAtUnix() != t0.Unix() {
		t.Fatalf("AcceptedAtUnix = %d, want %d", regResp.GetAcceptedAtUnix(), t0.Unix())
	}

	st, err := srv.GetStatus(context.Background(), &pb.GetStatusRequest{})
	if err != nil {
		t.Fatalf("GetStatus() error = %v", err)
	}
	if st.GetSolver().GetBuildVersion() != "v0.1.0" {
		t.Fatalf("BuildVersion = %q, want %q", st.GetSolver().GetBuildVersion(), "v0.1.0")
	}
	wantCaps := []*pb.PuzzleKey{
		{Year: 0, Day: 0, Part: 1},
		{Year: 2025, Day: 1, Part: 2},
		{Year: 2025, Day: 2, Part: 1},
	}
	gotCaps := st.GetSolver().GetCapabilities()
	if len(gotCaps) != len(wantCaps) {
		t.Fatalf("len(Capabilities) = %d, want %d (%v)", len(gotCaps), len(wantCaps), gotCaps)
	}
	for i := range wantCaps {
		if gotCaps[i].GetYear() != wantCaps[i].GetYear() ||
			gotCaps[i].GetDay() != wantCaps[i].GetDay() ||
			gotCaps[i].GetPart() != wantCaps[i].GetPart() {
			t.Fatalf("Capabilities[%d] = %v, want %v", i, gotCaps[i], wantCaps[i])
		}
	}

	// Re-registering with empty capabilities and a new version atomically replaces both.
	clk.Advance(5 * time.Second)
	regResp2, err := srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
		BuildVersion: "v0.2.0",
		Capabilities: nil,
	})
	if err != nil {
		t.Fatalf("RegisterSolver() replace error = %v", err)
	}
	if regResp2.GetAcceptedAtUnix() != t0.Add(5*time.Second).Unix() {
		t.Fatalf("AcceptedAtUnix = %d, want %d", regResp2.GetAcceptedAtUnix(), t0.Add(5*time.Second).Unix())
	}
	st2, err := srv.GetStatus(context.Background(), &pb.GetStatusRequest{})
	if err != nil {
		t.Fatalf("GetStatus() after replace error = %v", err)
	}
	if st2.GetSolver().GetBuildVersion() != "v0.2.0" {
		t.Fatalf("BuildVersion = %q, want %q", st2.GetSolver().GetBuildVersion(), "v0.2.0")
	}
	if len(st2.GetSolver().GetCapabilities()) != 0 {
		t.Fatalf("len(Capabilities) after replace = %d, want 0", len(st2.GetSolver().GetCapabilities()))
	}
}

func TestServer_StaleSolverUnavailable(t *testing.T) {
	t0 := time.Unix(1700000000, 0).UTC()
	clk := newTestClock(t0)
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	fake := solverclient.NewFakeClient()
	fake.SetSolveResponse(0, 0, 1, &pb.SolveResponse{
		Answer:       "123",
		DurationMs:   2,
		BuildVersion: "v0.1.0",
	})
	srv := New(tracker, fake, DefaultSolveTimeout)

	if _, err := srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
		BuildVersion: "v0.1.0",
		Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
	}); err != nil {
		t.Fatalf("RegisterSolver() error = %v", err)
	}

	// At exactly 90s (threshold), still healthy.
	clk.Advance(90 * time.Second)
	stBoundary, err := srv.GetStatus(context.Background(), &pb.GetStatusRequest{})
	if err != nil {
		t.Fatalf("GetStatus() boundary error = %v", err)
	}
	if !stBoundary.GetSolver().GetHealthy() {
		t.Fatalf("expected healthy at exact 90s threshold")
	}
	if _, err := srv.SolvePuzzle(context.Background(), &pb.SolvePuzzleRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
	}); err != nil {
		t.Fatalf("SolvePuzzle() at 90s error = %v", err)
	}
	if len(fake.SolveCalls()) != 1 {
		t.Fatalf("SolveCalls = %d, want 1", len(fake.SolveCalls()))
	}

	// Advance 1s past threshold (91s): stale.
	clk.Advance(1 * time.Second)
	stStale, err := srv.GetStatus(context.Background(), &pb.GetStatusRequest{})
	if err != nil {
		t.Fatalf("GetStatus() stale error = %v", err)
	}
	if !stStale.GetSolver().GetRegistered() {
		t.Fatalf("Registered = false, want true")
	}
	if stStale.GetSolver().GetHealthy() {
		t.Fatalf("Healthy = true, want false at 91s")
	}
	if stStale.GetSolver().GetHeartbeatAgeSeconds() != 91 {
		t.Fatalf("HeartbeatAgeSeconds = %v, want 91", stStale.GetSolver().GetHeartbeatAgeSeconds())
	}

	_, err = srv.SolvePuzzle(context.Background(), &pb.SolvePuzzleRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
	})
	assertStatusCode(t, err, codes.Unavailable, "super solver heartbeat is stale")
	if len(fake.SolveCalls()) != 1 {
		t.Fatalf("SolveCalls = %d, want still 1 (stale check must short-circuit)", len(fake.SolveCalls()))
	}
}

func TestServer_SolvePuzzleValidation(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	srv := New(tracker, solverclient.NewFakeClient(), DefaultSolveTimeout)

	// Validation happens before solver registration check.
	cases := []*pb.SolvePuzzleRequest{
		nil,
		{},
		{Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 2}},
		{Puzzle: &pb.PuzzleKey{Year: -1, Day: 1, Part: 1}},
		{Puzzle: &pb.PuzzleKey{Year: 2025, Day: 0, Part: 1}},
		{Puzzle: &pb.PuzzleKey{Year: 2025, Day: 26, Part: 1}},
		{Puzzle: &pb.PuzzleKey{Year: 2025, Day: 1, Part: 3}},
	}
	for i, req := range cases {
		_, err := srv.SolvePuzzle(context.Background(), req)
		assertStatusCode(t, err, codes.InvalidArgument, "")
		_ = i
	}
}

func TestServer_SolvePuzzleHappyPath(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	fake := solverclient.NewFakeClient()
	fake.SetSolveResponse(0, 0, 1, &pb.SolveResponse{
		Answer:       "123",
		DurationMs:   7,
		BuildVersion: "v0.1.0",
	})
	srv := New(tracker, fake, DefaultSolveTimeout)

	if _, err := srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
		BuildVersion: "v0.1.0",
		Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
	}); err != nil {
		t.Fatalf("RegisterSolver() error = %v", err)
	}

	resp, err := srv.SolvePuzzle(context.Background(), &pb.SolvePuzzleRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		Input:  []byte("sample input"),
	})
	if err != nil {
		t.Fatalf("SolvePuzzle() error = %v", err)
	}
	if resp.GetAnswer() != "123" {
		t.Fatalf("Answer = %q, want %q", resp.GetAnswer(), "123")
	}
	if resp.GetDurationMs() != 7 {
		t.Fatalf("DurationMs = %d, want 7", resp.GetDurationMs())
	}
	if resp.GetSolverBuildVersion() != "v0.1.0" {
		t.Fatalf("SolverBuildVersion = %q, want %q", resp.GetSolverBuildVersion(), "v0.1.0")
	}

	calls := fake.SolveCalls()
	if len(calls) != 1 {
		t.Fatalf("SolveCalls len = %d, want 1", len(calls))
	}
	if calls[0].GetPuzzle().GetYear() != 0 || calls[0].GetPuzzle().GetDay() != 0 || calls[0].GetPuzzle().GetPart() != 1 {
		t.Fatalf("forwarded puzzle = %v, want (0, 0, 1)", calls[0].GetPuzzle())
	}
	if string(calls[0].GetData()) != "sample input" {
		t.Fatalf("forwarded data = %q, want %q", string(calls[0].GetData()), "sample input")
	}
}

func TestServer_SolvePuzzleErrorPropagation(t *testing.T) {
	codesToTest := []codes.Code{
		codes.Unimplemented,
		codes.InvalidArgument,
		codes.DeadlineExceeded,
		codes.ResourceExhausted,
		codes.Unavailable,
		codes.Internal,
	}

	for _, code := range codesToTest {
		t.Run(code.String(), func(t *testing.T) {
			clk := newTestClock(time.Unix(1700000000, 0).UTC())
			tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
			fake := solverclient.NewFakeClient()
			fake.SetSolveError(status.Error(code, "downstream error"))
			srv := New(tracker, fake, DefaultSolveTimeout)

			_, _ = srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
				BuildVersion: "v0.1.0",
				Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
			})

			_, err := srv.SolvePuzzle(context.Background(), &pb.SolvePuzzleRequest{
				Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
			})
			assertStatusCode(t, err, code, "downstream error")
		})
	}

	t.Run("non-grpc error maps to Internal", func(t *testing.T) {
		clk := newTestClock(time.Unix(1700000000, 0).UTC())
		tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
		fake := solverclient.NewFakeClient()
		fake.SetSolveError(errors.New("boom"))
		srv := New(tracker, fake, DefaultSolveTimeout)

		_, _ = srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
			BuildVersion: "v0.1.0",
			Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
		})

		_, err := srv.SolvePuzzle(context.Background(), &pb.SolvePuzzleRequest{
			Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		})
		assertStatusCode(t, err, codes.Internal, "boom")
	})
}

func TestServer_SolvePuzzleTimeouts(t *testing.T) {
	t.Run("enforces server solveTimeout", func(t *testing.T) {
		clk := newTestClock(time.Unix(1700000000, 0).UTC())
		tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
		fake := solverclient.NewFakeClient()
		fake.SetBlockUntilCancel(true)
		srv := New(tracker, fake, 50*time.Millisecond)

		_, _ = srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
			BuildVersion: "v0.1.0",
			Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
		})

		start := time.Now()
		_, err := srv.SolvePuzzle(context.Background(), &pb.SolvePuzzleRequest{
			Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		})
		elapsed := time.Since(start)
		assertStatusCode(t, err, codes.DeadlineExceeded, "")
		if elapsed > time.Second {
			t.Fatalf("SolvePuzzle took %v, expected <= 1s", elapsed)
		}
	})

	t.Run("honors shorter caller deadline", func(t *testing.T) {
		clk := newTestClock(time.Unix(1700000000, 0).UTC())
		tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
		fake := solverclient.NewFakeClient()
		fake.SetBlockUntilCancel(true)
		srv := New(tracker, fake, 5*time.Second)

		_, _ = srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
			BuildVersion: "v0.1.0",
			Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
		})

		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
		defer cancel()

		start := time.Now()
		_, err := srv.SolvePuzzle(ctx, &pb.SolvePuzzleRequest{
			Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		})
		elapsed := time.Since(start)
		assertStatusCode(t, err, codes.DeadlineExceeded, "")
		if elapsed > time.Second {
			t.Fatalf("SolvePuzzle took %v, expected <= 1s for 40ms caller deadline", elapsed)
		}
	})
}

func TestHTTPHandler_HealthzAndMetrics(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	srv := New(tracker, solverclient.NewFakeClient(), DefaultSolveTimeout)
	handler := NewHTTPHandler(tracker, "v1.0.0")

	healthRec := httptest.NewRecorder()
	handler.ServeHTTP(healthRec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if healthRec.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200", healthRec.Code)
	}

	metricsRec := httptest.NewRecorder()
	handler.ServeHTTP(metricsRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if metricsRec.Code != http.StatusOK {
		t.Fatalf("GET /metrics status = %d, want 200", metricsRec.Code)
	}
	body := metricsRec.Body.String()
	for _, want := range []string{
		`aoc_agentic_controller_info{build_version="v1.0.0"} 1`,
		`aoc_agentic_solver_registered 0`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/metrics missing %q in:\n%s", want, body)
		}
	}

	if _, err := srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
		BuildVersion: "v0.1.0",
		Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
	}); err != nil {
		t.Fatalf("RegisterSolver() error = %v", err)
	}

	metricsRec2 := httptest.NewRecorder()
	handler.ServeHTTP(metricsRec2, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if metricsRec2.Code != http.StatusOK {
		t.Fatalf("GET /metrics (registered) status = %d, want 200", metricsRec2.Code)
	}
	body2 := metricsRec2.Body.String()
	for _, want := range []string{
		`aoc_agentic_solver_registered 1`,
		`aoc_agentic_solver_healthy 1`,
		`aoc_agentic_solver_info{build_version="v0.1.0"} 1`,
	} {
		if !strings.Contains(body2, want) {
			t.Fatalf("/metrics missing %q in:\n%s", want, body2)
		}
	}
}

func TestServer_ConcurrentStress(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	fake := solverclient.NewFakeClient()
	fake.SetSolveResponse(0, 0, 1, &pb.SolveResponse{
		Answer:       "123",
		DurationMs:   1,
		BuildVersion: "v0.1.0",
	})
	srv := New(tracker, fake, DefaultSolveTimeout)
	handler := NewHTTPHandler(tracker, "v1.0.0")
	httpSrv := httptest.NewServer(handler)
	defer httpSrv.Close()

	if _, err := srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
		BuildVersion: "v0.1.0",
		Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
	}); err != nil {
		t.Fatalf("initial RegisterSolver() error = %v", err)
	}

	const goroutines = 12
	const iterations = 40

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg.Done()
			client := httpSrv.Client()
			for i := 0; i < iterations; i++ {
				switch (id + i) % 4 {
				case 0:
					ver := "v0.1.0"
					if i%2 == 1 {
						ver = "v0.2.0"
					}
					if _, err := srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
						BuildVersion: ver,
						Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
					}); err != nil {
						t.Errorf("concurrent RegisterSolver() error = %v", err)
					}
				case 1:
					if _, err := srv.GetStatus(context.Background(), &pb.GetStatusRequest{}); err != nil {
						t.Errorf("concurrent GetStatus() error = %v", err)
					}
				case 2:
					resp, err := srv.SolvePuzzle(context.Background(), &pb.SolvePuzzleRequest{
						Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
					})
					if err != nil {
						t.Errorf("concurrent SolvePuzzle() error = %v", err)
					} else if resp.GetAnswer() != "123" {
						t.Errorf("concurrent SolvePuzzle() Answer = %q, want 123", resp.GetAnswer())
					}
				case 3:
					res, err := client.Get(httpSrv.URL + "/metrics")
					if err != nil {
						t.Errorf("concurrent GET /metrics error = %v", err)
						continue
					}
					raw, readErr := io.ReadAll(res.Body)
					_ = res.Body.Close()
					if readErr != nil {
						t.Errorf("concurrent read /metrics error = %v", readErr)
						continue
					}
					if res.StatusCode != http.StatusOK {
						t.Errorf("concurrent GET /metrics status = %d, want 200", res.StatusCode)
					}
					var infoLines int
					for _, line := range strings.Split(string(raw), "\n") {
						if strings.HasPrefix(line, "aoc_agentic_solver_info{") {
							infoLines++
						}
					}
					if infoLines > 1 {
						t.Errorf("expected at most 1 aoc_agentic_solver_info series, got %d:\n%s", infoLines, string(raw))
					}

					hRes, hErr := client.Get(httpSrv.URL + "/healthz")
					if hErr != nil {
						t.Errorf("concurrent GET /healthz error = %v", hErr)
						continue
					}
					_ = hRes.Body.Close()
					if hRes.StatusCode != http.StatusOK {
						t.Errorf("concurrent GET /healthz status = %d, want 200", hRes.StatusCode)
					}
				}
			}
		}(g)
	}
	wg.Wait()
}
