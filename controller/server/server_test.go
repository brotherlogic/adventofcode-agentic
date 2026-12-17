package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	"github.com/brotherlogic/adventofcode-agentic/controller/github"
	"github.com/brotherlogic/adventofcode-agentic/controller/metrics"
	"github.com/brotherlogic/adventofcode-agentic/controller/reconciler"
	"github.com/brotherlogic/adventofcode-agentic/controller/solverclient"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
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
		DurationUs:   7345,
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
	if resp.GetDurationUs() != 7345 {
		t.Fatalf("DurationUs = %d, want 7345", resp.GetDurationUs())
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

func TestServer_SolvePuzzleForwardsSubMillisecondDurationUs(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	fake := solverclient.NewFakeClient()
	fake.SetSolveResponse(0, 0, 1, &pb.SolveResponse{
		Answer:       "42",
		DurationMs:   0,
		DurationUs:   142,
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
		Input:  []byte("sub-ms input"),
	})
	if err != nil {
		t.Fatalf("SolvePuzzle() error = %v", err)
	}
	if resp.GetDurationMs() != 0 {
		t.Fatalf("DurationMs = %d, want 0", resp.GetDurationMs())
	}
	if resp.GetDurationUs() != 142 {
		t.Fatalf("DurationUs = %d, want 142", resp.GetDurationUs())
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

type failingStore struct {
	*store.MemoryStore
	mu       sync.Mutex
	readErr  error
	writeErr error
}

func newFailingStore() *failingStore {
	return &failingStore{MemoryStore: store.NewMemoryStore()}
}

func (f *failingStore) setReadErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.readErr = err
}

func (f *failingStore) Read(ctx context.Context, key string) ([]byte, error) {
	f.mu.Lock()
	err := f.readErr
	f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return f.MemoryStore.Read(ctx, key)
}

func (f *failingStore) Write(ctx context.Context, key string, val []byte) error {
	f.mu.Lock()
	err := f.writeErr
	f.mu.Unlock()
	if err != nil {
		return err
	}
	return f.MemoryStore.Write(ctx, key, val)
}

type failingCloseGH struct {
	*github.FakeClient
	closeErr error
}

func (f *failingCloseGH) CloseIssue(ctx context.Context, issueNumber int64) error {
	if f.closeErr != nil {
		return f.closeErr
	}
	return f.FakeClient.CloseIssue(ctx, issueNumber)
}

func newTestVaultServer(t *testing.T, now time.Time) (*Server, *vault.Manager, *failingStore, *aoc.FakeClient, *github.FakeClient) {
	t.Helper()
	st := newFailingStore()
	fakeAoC := aoc.NewFakeClient()
	fakeGH := github.NewFakeClient()
	mgr := vault.NewManager(st, fakeAoC, fakeGH, func() time.Time { return now })
	tracker := state.NewTracker(state.DefaultStalenessThreshold, func() time.Time { return now })
	srv := New(tracker, solverclient.NewFakeClient(), DefaultSolveTimeout, WithVault(mgr))
	return srv, mgr, st, fakeAoC, fakeGH
}

func TestServer_GetPuzzleSpec_ValidationAndErrors(t *testing.T) {
	// 2025-12-01 12:00:00 EST: 2025 Day 1 is within the 24h release buffer; 2015 Day 1 is eligible.
	est := time.FixedZone("EST", -5*3600)
	now := time.Date(2025, 12, 1, 12, 0, 0, 0, est)

	t.Run("vault_not_configured", func(t *testing.T) {
		srv := New(nil, nil, DefaultSolveTimeout)
		_, err := srv.GetPuzzleSpec(context.Background(), &pb.GetPuzzleSpecRequest{
			Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		})
		assertStatusCode(t, err, codes.FailedPrecondition, "vault")
	})

	srv, _, st, fakeAoC, _ := newTestVaultServer(t, now)

	t.Run("invalid_requests", func(t *testing.T) {
		for _, req := range []*pb.GetPuzzleSpecRequest{
			nil,
			{},
			{Puzzle: &pb.PuzzleKey{Year: 2014, Day: 1, Part: 1}},
			{Puzzle: &pb.PuzzleKey{Year: 2025, Day: 13, Part: 1}},
			{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 3}},
			{Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1}},
		} {
			_, err := srv.GetPuzzleSpec(context.Background(), req)
			assertStatusCode(t, err, codes.InvalidArgument, "")
		}
	})

	t.Run("unconfigured_session_on_cache_miss", func(t *testing.T) {
		_, err := srv.GetPuzzleSpec(context.Background(), &pb.GetPuzzleSpecRequest{
			Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		})
		assertStatusCode(t, err, codes.FailedPrecondition, "")
	})

	// Configure valid session.
	fakeAoC.SetValidSession("test-valid-cookie")
	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 0}})
	if _, err := srv.SetCookie(context.Background(), &pb.SetCookieRequest{Session: "test-valid-cookie"}); err != nil {
		t.Fatalf("SetCookie() error = %v", err)
	}

	t.Run("24h_release_buffer", func(t *testing.T) {
		_, err := srv.GetPuzzleSpec(context.Background(), &pb.GetPuzzleSpecRequest{
			Puzzle: &pb.PuzzleKey{Year: 2025, Day: 1, Part: 1},
		})
		assertStatusCode(t, err, codes.FailedPrecondition, "")
	})

	t.Run("not_found", func(t *testing.T) {
		_, err := srv.GetPuzzleSpec(context.Background(), &pb.GetPuzzleSpecRequest{
			Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1},
		})
		assertStatusCode(t, err, codes.NotFound, "")
	})

	t.Run("part2_locked", func(t *testing.T) {
		fakeAoC.SetError(aoc.ErrPart2Locked)
		defer fakeAoC.SetError(nil)
		_, err := srv.GetPuzzleSpec(context.Background(), &pb.GetPuzzleSpecRequest{
			Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
		})
		assertStatusCode(t, err, codes.FailedPrecondition, "")
	})

	t.Run("transient_rate_limited_and_storage", func(t *testing.T) {
		fakeAoC.SetError(aoc.ErrRateLimited)
		_, err := srv.GetPuzzleSpec(context.Background(), &pb.GetPuzzleSpecRequest{
			Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		})
		fakeAoC.SetError(nil)
		assertStatusCode(t, err, codes.Unavailable, "")

		st.setReadErr(errors.New("pstore unavailable"))
		_, err = srv.GetPuzzleSpec(context.Background(), &pb.GetPuzzleSpecRequest{
			Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		})
		st.setReadErr(nil)
		assertStatusCode(t, err, codes.Unavailable, "")
	})

	t.Run("expired_breaker", func(t *testing.T) {
		fakeAoC.SetError(aoc.ErrAuthExpired)
		_, err := srv.GetPuzzleSpec(context.Background(), &pb.GetPuzzleSpecRequest{
			Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		})
		fakeAoC.SetError(nil)
		assertStatusCode(t, err, codes.FailedPrecondition, "")
	})
}

func TestServer_GetPuzzleSpec_CacheMissAndHit(t *testing.T) {
	now := time.Date(2025, 12, 1, 12, 0, 0, 0, time.UTC)
	srv, _, _, fakeAoC, _ := newTestVaultServer(t, now)

	fakeAoC.SetValidSession("test-valid-cookie")
	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 0}})
	fakeAoC.SetSpec(2015, 1, 1, &aoc.Spec{
		Year:  2015,
		Day:   1,
		Part:  1,
		Prose: "## Day 1: Not Quite Lisp\n\nCount parentheses.\n",
	})
	fakeAoC.SetInput(2015, 1, []byte("SECRET_REAL_PUZZLE_INPUT_((()))"))

	if _, err := srv.SetCookie(context.Background(), &pb.SetCookieRequest{Session: "test-valid-cookie"}); err != nil {
		t.Fatalf("SetCookie() error = %v", err)
	}

	resp1, err := srv.GetPuzzleSpec(context.Background(), &pb.GetPuzzleSpecRequest{
		Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
	})
	if err != nil {
		t.Fatalf("GetPuzzleSpec() miss error = %v", err)
	}
	if resp1.GetFromCache() {
		t.Fatalf("FromCache = true on first fetch, want false")
	}
	if !strings.Contains(resp1.GetProse(), "Not Quite Lisp") {
		t.Fatalf("Prose = %q, missing puzzle prose", resp1.GetProse())
	}
	if strings.Contains(resp1.GetProse(), "SECRET_REAL_PUZZLE_INPUT") {
		t.Fatalf("GetPuzzleSpec leaked puzzle input!")
	}
	if fakeAoC.SpecCalls() != 1 || fakeAoC.InputCalls() != 0 {
		t.Fatalf("SpecCalls=%d InputCalls=%d, want 1 and 0", fakeAoC.SpecCalls(), fakeAoC.InputCalls())
	}

	resp2, err := srv.GetPuzzleSpec(context.Background(), &pb.GetPuzzleSpecRequest{
		Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
	})
	if err != nil {
		t.Fatalf("GetPuzzleSpec() hit error = %v", err)
	}
	if !resp2.GetFromCache() {
		t.Fatalf("FromCache = false on repeat fetch, want true")
	}
	if resp2.GetProse() != resp1.GetProse() {
		t.Fatalf("cached prose = %q, want %q", resp2.GetProse(), resp1.GetProse())
	}
	if fakeAoC.SpecCalls() != 1 {
		t.Fatalf("SpecCalls = %d after cache hit, want 1", fakeAoC.SpecCalls())
	}
}

func TestServer_SetCookie_And_ExpandedGetStatus(t *testing.T) {
	now := time.Date(2025, 12, 1, 12, 0, 0, 0, time.UTC)

	t.Run("vault_not_configured", func(t *testing.T) {
		srv := New(nil, nil, DefaultSolveTimeout)
		_, err := srv.SetCookie(context.Background(), &pb.SetCookieRequest{Session: "tok"})
		assertStatusCode(t, err, codes.FailedPrecondition, "vault")

		stResp, err := srv.GetStatus(context.Background(), &pb.GetStatusRequest{})
		if err != nil {
			t.Fatalf("GetStatus() without vault error = %v", err)
		}
		if stResp.GetSession() != nil || stResp.GetStars() != nil || stResp.GetNextPuzzle() != nil {
			t.Fatalf("expected nil vault status fields when vault not configured")
		}
	})

	srv, _, _, fakeAoC, _ := newTestVaultServer(t, now)

	// Invalid requests.
	for _, req := range []*pb.SetCookieRequest{nil, {}, {Session: "   \n"}} {
		_, err := srv.SetCookie(context.Background(), req)
		assertStatusCode(t, err, codes.InvalidArgument, "")
	}

	// Transient error embedding raw cookie must NOT leak the cookie in gRPC error.
	secretTok := "test-secret-cookie-value-xyz"
	fakeAoC.SetError(errors.New("upstream failed for token " + secretTok))
	_, err := srv.SetCookie(context.Background(), &pb.SetCookieRequest{Session: secretTok})
	fakeAoC.SetError(nil)
	assertStatusCode(t, err, codes.Unavailable, "")
	if strings.Contains(err.Error(), secretTok) {
		t.Fatalf("SetCookie error leaked raw session token: %v", err)
	}

	// Invalid cookie trips circuit breaker -> codes.Unauthenticated without leaking token.
	fakeAoC.SetValidSession("real-valid-cookie")
	_, err = srv.SetCookie(context.Background(), &pb.SetCookieRequest{Session: secretTok})
	assertStatusCode(t, err, codes.Unauthenticated, "")
	if strings.Contains(err.Error(), secretTok) {
		t.Fatalf("SetCookie Unauthenticated error leaked raw session token: %v", err)
	}

	// Valid cookie recovers and closes the opened alert issue.
	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 1}})
	fakeAoC.SetStars(2015, &aoc.StarCalendar{Year: 2015, Stars: map[int32]int32{1: 1}})
	setResp, err := srv.SetCookie(context.Background(), &pb.SetCookieRequest{Session: "real-valid-cookie"})
	if err != nil {
		t.Fatalf("SetCookie(valid) error = %v", err)
	}
	if setResp.GetSession().GetState() != pb.SessionState_SESSION_STATE_VALID {
		t.Fatalf("Session.State = %v, want VALID", setResp.GetSession().GetState())
	}
	if setResp.GetClosedAlertIssueId() == 0 {
		t.Fatalf("ClosedAlertIssueId = 0, want non-zero closed alert issue")
	}
	if setResp.GetStars().GetTotalStars() != 1 {
		t.Fatalf("Stars.TotalStars = %d, want 1", setResp.GetStars().GetTotalStars())
	}

	// Expanded GetStatus preserves M1 fields and adds Session, Stars, NextPuzzle.
	if _, err := srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
		BuildVersion: "v0.1.0",
		Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
	}); err != nil {
		t.Fatalf("RegisterSolver() error = %v", err)
	}

	eventsCallsBefore := fakeAoC.EventsCalls()
	stNoSync, err := srv.GetStatus(context.Background(), &pb.GetStatusRequest{ForceSync: false})
	if err != nil {
		t.Fatalf("GetStatus(ForceSync=false) error = %v", err)
	}
	if fakeAoC.EventsCalls() != eventsCallsBefore {
		t.Fatalf("ForceSync=false triggered FetchEvents (%d -> %d)", eventsCallsBefore, fakeAoC.EventsCalls())
	}
	if stNoSync.GetControllerBuildVersion() != version.Get() || !stNoSync.GetSolver().GetRegistered() {
		t.Fatalf("GetStatus did not preserve M1 fields: %+v", stNoSync)
	}
	if stNoSync.GetSession().GetState() != pb.SessionState_SESSION_STATE_VALID {
		t.Fatalf("GetStatus Session.State = %v, want VALID", stNoSync.GetSession().GetState())
	}
	if !stNoSync.GetNextPuzzle().GetHasNext() ||
		stNoSync.GetNextPuzzle().GetPuzzle().GetYear() != 2015 ||
		stNoSync.GetNextPuzzle().GetPuzzle().GetDay() != 1 ||
		stNoSync.GetNextPuzzle().GetPuzzle().GetPart() != 2 {
		t.Fatalf("NextPuzzle = %+v, want 2015-1-2", stNoSync.GetNextPuzzle())
	}

	// ForceSync=true triggers fresh FetchEvents and updates stars.
	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 2}})
	fakeAoC.SetStars(2015, &aoc.StarCalendar{Year: 2015, Stars: map[int32]int32{1: 2}})
	stSync, err := srv.GetStatus(context.Background(), &pb.GetStatusRequest{ForceSync: true})
	if err != nil {
		t.Fatalf("GetStatus(ForceSync=true) error = %v", err)
	}
	if fakeAoC.EventsCalls() != eventsCallsBefore+1 {
		t.Fatalf("ForceSync=true EventsCalls = %d, want %d", fakeAoC.EventsCalls(), eventsCallsBefore+1)
	}
	if stSync.GetStars().GetTotalStars() != 2 {
		t.Fatalf("TotalStars after ForceSync = %d, want 2", stSync.GetStars().GetTotalStars())
	}

	// ForceSync=true maps transient error -> Unavailable and ErrAuthExpired -> FailedPrecondition.
	fakeAoC.SetError(aoc.ErrRateLimited)
	_, err = srv.GetStatus(context.Background(), &pb.GetStatusRequest{ForceSync: true})
	fakeAoC.SetError(nil)
	assertStatusCode(t, err, codes.Unavailable, "")

	fakeAoC.SetError(aoc.ErrAuthExpired)
	_, err = srv.GetStatus(context.Background(), &pb.GetStatusRequest{ForceSync: true})
	fakeAoC.SetError(nil)
	assertStatusCode(t, err, codes.FailedPrecondition, "")

	// Warning propagation on transient githubridge failure during SetCookie alert close.
	st2 := store.NewMemoryStore()
	fakeAoC2 := aoc.NewFakeClient()
	fakeGH2 := &failingCloseGH{FakeClient: github.NewFakeClient()}
	fakeAoC2.SetValidSession("tok-ok")
	fakeAoC2.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 0}})
	mgr2 := vault.NewManager(st2, fakeAoC2, fakeGH2, func() time.Time { return now })
	srv2 := New(nil, nil, DefaultSolveTimeout, WithVault(mgr2))
	_, _ = srv2.SetCookie(context.Background(), &pb.SetCookieRequest{Session: "bad-tok"})
	fakeGH2.closeErr = errors.New("gh temporary outage")
	res2, err := srv2.SetCookie(context.Background(), &pb.SetCookieRequest{Session: "tok-ok"})
	if err != nil {
		t.Fatalf("SetCookie with gh close error failed: %v", err)
	}
	if !strings.Contains(res2.GetWarning(), "gh temporary outage") {
		t.Fatalf("Warning = %q, want gh temporary outage", res2.GetWarning())
	}
}

func TestHTTPHandler_VaultMetrics(t *testing.T) {
	now := time.Date(2025, 12, 1, 12, 0, 0, 0, time.UTC)
	st := store.NewMemoryStore()
	fakeAoC := aoc.NewFakeClient()
	fakeGH := github.NewFakeClient()
	mgr := vault.NewManager(st, fakeAoC, fakeGH, func() time.Time { return now })
	tracker := state.NewTracker(state.DefaultStalenessThreshold, func() time.Time { return now })
	srv := New(tracker, solverclient.NewFakeClient(), DefaultSolveTimeout, WithVault(mgr))
	handler := NewHTTPHandler(tracker, "v1.0.0", WithHTTPVault(mgr))

	scrape := func() string {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /metrics status = %d, want 200", rec.Code)
		}
		return rec.Body.String()
	}

	if body := scrape(); !strings.Contains(body, "aoc_agentic_session_valid 0") {
		t.Fatalf("cold start /metrics missing aoc_agentic_session_valid 0:\n%s", body)
	}

	fakeAoC.SetValidSession("good-tok")
	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 3, 2025: 0}})
	fakeAoC.SetStars(2015, &aoc.StarCalendar{Year: 2015, Stars: map[int32]int32{1: 2, 2: 1}})
	if _, err := srv.SetCookie(context.Background(), &pb.SetCookieRequest{Session: "good-tok"}); err != nil {
		t.Fatalf("SetCookie(valid) error = %v", err)
	}

	bodyValid := scrape()
	for _, want := range []string{
		"aoc_agentic_session_valid 1",
		`aoc_agentic_stars_total{year="2015"} 3`,
		`aoc_agentic_stars_total{year="2025"} 0`,
	} {
		if !strings.Contains(bodyValid, want) {
			t.Fatalf("valid /metrics missing %q in:\n%s", want, bodyValid)
		}
	}

	// Trip circuit breaker via invalid SetCookie -> aoc_agentic_session_valid drops to 0.
	_, err := srv.SetCookie(context.Background(), &pb.SetCookieRequest{Session: "bad-tok"})
	assertStatusCode(t, err, codes.Unauthenticated, "")
	if bodyExpired := scrape(); !strings.Contains(bodyExpired, "aoc_agentic_session_valid 0") {
		t.Fatalf("expired /metrics missing aoc_agentic_session_valid 0:\n%s", bodyExpired)
	}
}

type fakeReconciler struct {
	postResp *pb.PostNextProblemResponse
	postErr  error

	unstickResp       *pb.UnstickPuzzleResponse
	unstickErr        error
	lastUnstickPuzzle *pb.PuzzleKey

	activeIssue           *pb.ActiveIssueStatus
	dryRunSubmit          bool
	nextSubmitAllowedUnix int64

	backfillSummary *reconciler.BackfillSummary
	backfillErr     error
	backfillCalls   int
	lastBackfill    struct {
		entries   []reconciler.BackfillEntry
		overwrite bool
		dryRun    bool
	}
}

func (f *fakeReconciler) BackfillAttempts(_ context.Context, entries []reconciler.BackfillEntry, overwrite, dryRun bool) (*reconciler.BackfillSummary, error) {
	f.backfillCalls++
	f.lastBackfill.entries = entries
	f.lastBackfill.overwrite = overwrite
	f.lastBackfill.dryRun = dryRun
	return f.backfillSummary, f.backfillErr
}

func (f *fakeReconciler) PostNextProblem(_ context.Context) (*pb.PostNextProblemResponse, error) {
	return f.postResp, f.postErr
}

func (f *fakeReconciler) UnstickPuzzle(_ context.Context, p *pb.PuzzleKey) (*pb.UnstickPuzzleResponse, error) {
	f.lastUnstickPuzzle = p
	return f.unstickResp, f.unstickErr
}

func (f *fakeReconciler) Status() (*pb.ActiveIssueStatus, bool, int64) {
	return f.activeIssue, f.dryRunSubmit, f.nextSubmitAllowedUnix
}

func TestPostNextProblem(t *testing.T) {
	t.Run("unconfigured reconciler returns FailedPrecondition", func(t *testing.T) {
		srv := New(nil, nil, DefaultSolveTimeout)
		_, err := srv.PostNextProblem(context.Background(), &pb.PostNextProblemRequest{})
		assertStatusCode(t, err, codes.FailedPrecondition, "reconciler")
	})

	t.Run("maps error types to gRPC status codes", func(t *testing.T) {
		cases := []struct {
			name     string
			err      error
			wantCode codes.Code
		}{
			{
				name:     "session unconfigured",
				err:      vault.ErrSessionUnconfigured,
				wantCode: codes.FailedPrecondition,
			},
			{
				name:     "session expired",
				err:      vault.ErrSessionExpired,
				wantCode: codes.FailedPrecondition,
			},
			{
				name:     "auth expired",
				err:      aoc.ErrAuthExpired,
				wantCode: codes.FailedPrecondition,
			},
			{
				name:     "context canceled",
				err:      context.Canceled,
				wantCode: codes.Canceled,
			},
			{
				name:     "wrapped context canceled",
				err:      fmt.Errorf("wrapped: %w", context.Canceled),
				wantCode: codes.Canceled,
			},
			{
				name:     "context deadline exceeded",
				err:      context.DeadlineExceeded,
				wantCode: codes.DeadlineExceeded,
			},
			{
				name:     "wrapped context deadline exceeded",
				err:      fmt.Errorf("wrapped: %w", context.DeadlineExceeded),
				wantCode: codes.DeadlineExceeded,
			},
			{
				name:     "transient storage unavailable",
				err:      vault.ErrStorageUnavailable,
				wantCode: codes.Unavailable,
			},
			{
				name:     "transient github error",
				err:      errors.New("githubridge rpc timeout"),
				wantCode: codes.Unavailable,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(&fakeReconciler{postErr: tc.err}))
				_, err := srv.PostNextProblem(context.Background(), &pb.PostNextProblemRequest{})
				assertStatusCode(t, err, tc.wantCode, "")
			})
		}
	})

	t.Run("returns structured responses for all actions", func(t *testing.T) {
		actions := []struct {
			name string
			resp *pb.PostNextProblemResponse
		}{
			{
				name: "created",
				resp: &pb.PostNextProblemResponse{
					Action: pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED,
					ActiveIssue: &pb.ActiveIssueStatus{
						HasActive: true,
						IssueId:   101,
						Puzzle:    &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
						Phase:     pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
					},
					Reason: "created_issue",
				},
			},
			{
				name: "already_active",
				resp: &pb.PostNextProblemResponse{
					Action: pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ALREADY_ACTIVE,
					ActiveIssue: &pb.ActiveIssueStatus{
						HasActive: true,
						IssueId:   101,
						Puzzle:    &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
						Phase:     pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY,
					},
					Reason: "active_issue_exists",
				},
			},
			{
				name: "adopted",
				resp: &pb.PostNextProblemResponse{
					Action: pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ADOPTED,
					ActiveIssue: &pb.ActiveIssueStatus{
						HasActive: true,
						IssueId:   102,
						Puzzle:    &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
						Phase:     pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
					},
					Reason: "adopted_open_issue",
				},
			},
			{
				name: "auto_claimed",
				resp: &pb.PostNextProblemResponse{
					Action:        pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED,
					ClaimedPuzzle: &pb.PuzzleKey{Year: 2015, Day: 25, Part: 2},
					Reason:        "final_day_part2_auto_claimed",
				},
			},
			{
				name: "none",
				resp: &pb.PostNextProblemResponse{
					Action:      pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE,
					ActiveIssue: &pb.ActiveIssueStatus{HasActive: false},
					Reason:      "all_puzzles_solved",
				},
			},
		}

		for _, tc := range actions {
			t.Run(tc.name, func(t *testing.T) {
				srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(&fakeReconciler{postResp: tc.resp}))
				got, err := srv.PostNextProblem(context.Background(), &pb.PostNextProblemRequest{})
				if err != nil {
					t.Fatalf("PostNextProblem() error = %v", err)
				}
				if got.GetAction() != tc.resp.GetAction() {
					t.Fatalf("Action = %v, want %v", got.GetAction(), tc.resp.GetAction())
				}
				if got.GetReason() != tc.resp.GetReason() {
					t.Fatalf("Reason = %q, want %q", got.GetReason(), tc.resp.GetReason())
				}
				if tc.resp.GetActiveIssue() != nil && got.GetActiveIssue().GetIssueId() != tc.resp.GetActiveIssue().GetIssueId() {
					t.Fatalf("ActiveIssue.IssueId = %d, want %d", got.GetActiveIssue().GetIssueId(), tc.resp.GetActiveIssue().GetIssueId())
				}
				if tc.resp.GetClaimedPuzzle() != nil && got.GetClaimedPuzzle().GetDay() != tc.resp.GetClaimedPuzzle().GetDay() {
					t.Fatalf("ClaimedPuzzle.Day = %d, want %d", got.GetClaimedPuzzle().GetDay(), tc.resp.GetClaimedPuzzle().GetDay())
				}
			})
		}
	})

	t.Run("nil response with nil error returns empty response", func(t *testing.T) {
		srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(&fakeReconciler{}))
		got, err := srv.PostNextProblem(context.Background(), &pb.PostNextProblemRequest{})
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		if got == nil {
			t.Fatalf("PostNextProblem() returned nil response, want non-nil empty response")
		}
	})
}

func TestGetStatus_WithReconciler(t *testing.T) {
	now := time.Date(2025, 12, 1, 12, 0, 0, 0, time.UTC)
	st := store.NewMemoryStore()
	fakeAoC := aoc.NewFakeClient()
	fakeAoC.SetValidSession("tok")
	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 1}})
	fakeAoC.SetStars(2015, &aoc.StarCalendar{Year: 2015, Stars: map[int32]int32{1: 1}})
	mgr := vault.NewManager(st, fakeAoC, github.NewFakeClient(), func() time.Time { return now })
	if _, err := mgr.SetCookie(context.Background(), "tok"); err != nil {
		t.Fatalf("SetCookie() error = %v", err)
	}

	tracker := state.NewTracker(state.DefaultStalenessThreshold, func() time.Time { return now })
	rec := &fakeReconciler{
		activeIssue: &pb.ActiveIssueStatus{
			HasActive:  true,
			IssueId:    77,
			Puzzle:     &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
			Phase:      pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_COOLDOWN,
			AgeSeconds: 12.5,
		},
		dryRunSubmit:          true,
		nextSubmitAllowedUnix: 1764590460,
	}

	srv := New(tracker, solverclient.NewFakeClient(), DefaultSolveTimeout, WithVault(mgr), WithReconciler(rec))
	if _, err := srv.RegisterSolver(context.Background(), &pb.RegisterSolverRequest{
		BuildVersion: "v1.2.3",
		Capabilities: []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 2}},
	}); err != nil {
		t.Fatalf("RegisterSolver() error = %v", err)
	}

	resp, err := srv.GetStatus(context.Background(), &pb.GetStatusRequest{})
	if err != nil {
		t.Fatalf("GetStatus() error = %v", err)
	}
	if resp.GetControllerBuildVersion() != version.Get() || !resp.GetSolver().GetRegistered() {
		t.Fatalf("GetStatus did not preserve controller/solver fields: %+v", resp)
	}
	if resp.GetSession().GetState() != pb.SessionState_SESSION_STATE_VALID || resp.GetStars().GetTotalStars() != 1 {
		t.Fatalf("GetStatus did not preserve vault fields: %+v", resp)
	}
	if !resp.GetNextPuzzle().GetHasNext() || resp.GetNextPuzzle().GetPuzzle().GetPart() != 2 {
		t.Fatalf("NextPuzzle = %+v, want 2015-1-2", resp.GetNextPuzzle())
	}
	if !resp.GetActiveIssue().GetHasActive() || resp.GetActiveIssue().GetIssueId() != 77 {
		t.Fatalf("ActiveIssue = %+v, want issue_id=77", resp.GetActiveIssue())
	}
	if resp.GetActiveIssue().GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_COOLDOWN {
		t.Fatalf("ActiveIssue.Phase = %v, want WAITING_COOLDOWN", resp.GetActiveIssue().GetPhase())
	}
	if !resp.GetDryRunSubmit() {
		t.Fatalf("DryRunSubmit = false, want true")
	}
	if resp.GetNextSubmitAllowedUnix() != 1764590460 {
		t.Fatalf("NextSubmitAllowedUnix = %d, want 1764590460", resp.GetNextSubmitAllowedUnix())
	}

	// Without reconciler configured, M3 status fields remain zero/nil.
	srvNoRec := New(tracker, solverclient.NewFakeClient(), DefaultSolveTimeout)
	respNoRec, err := srvNoRec.GetStatus(context.Background(), &pb.GetStatusRequest{})
	if err != nil {
		t.Fatalf("GetStatus() without reconciler error = %v", err)
	}
	if respNoRec.GetActiveIssue() != nil || respNoRec.GetDryRunSubmit() || respNoRec.GetNextSubmitAllowedUnix() != 0 {
		t.Fatalf("expected zero reconciler status fields when unconfigured, got %+v", respNoRec)
	}
	if len(respNoRec.GetStuckPuzzles()) != 0 {
		t.Fatalf("expected empty StuckPuzzles when vault unconfigured, got %+v", respNoRec.GetStuckPuzzles())
	}
}

func TestUnstickPuzzle(t *testing.T) {
	t.Run("nil request or nil puzzle returns InvalidArgument", func(t *testing.T) {
		srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(&fakeReconciler{}))

		_, err := srv.UnstickPuzzle(context.Background(), nil)
		assertStatusCode(t, err, codes.InvalidArgument, "puzzle")

		_, err = srv.UnstickPuzzle(context.Background(), &pb.UnstickPuzzleRequest{})
		assertStatusCode(t, err, codes.InvalidArgument, "puzzle")
	})

	t.Run("unconfigured reconciler returns FailedPrecondition", func(t *testing.T) {
		srv := New(nil, nil, DefaultSolveTimeout)
		_, err := srv.UnstickPuzzle(context.Background(), &pb.UnstickPuzzleRequest{
			Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		})
		assertStatusCode(t, err, codes.FailedPrecondition, "reconciler")
	})

	t.Run("maps error types to gRPC status codes", func(t *testing.T) {
		cases := []struct {
			name     string
			err      error
			wantCode codes.Code
		}{
			{
				name:     "invalid puzzle key",
				err:      vault.ErrInvalidPuzzleKey,
				wantCode: codes.InvalidArgument,
			},
			{
				name:     "wrapped invalid puzzle key",
				err:      fmt.Errorf("bad puzzle: %w", vault.ErrInvalidPuzzleKey),
				wantCode: codes.InvalidArgument,
			},
			{
				name:     "not stuck",
				err:      vault.ErrNotStuck,
				wantCode: codes.FailedPrecondition,
			},
			{
				name:     "already solved",
				err:      vault.ErrAlreadySolved,
				wantCode: codes.FailedPrecondition,
			},
			{
				name:     "context canceled",
				err:      context.Canceled,
				wantCode: codes.Canceled,
			},
			{
				name:     "wrapped context canceled",
				err:      fmt.Errorf("wrapped: %w", context.Canceled),
				wantCode: codes.Canceled,
			},
			{
				name:     "context deadline exceeded",
				err:      context.DeadlineExceeded,
				wantCode: codes.DeadlineExceeded,
			},
			{
				name:     "wrapped context deadline exceeded",
				err:      fmt.Errorf("wrapped: %w", context.DeadlineExceeded),
				wantCode: codes.DeadlineExceeded,
			},
			{
				name:     "transient storage unavailable",
				err:      vault.ErrStorageUnavailable,
				wantCode: codes.Unavailable,
			},
			{
				name:     "generic error",
				err:      errors.New("pstore rpc timeout"),
				wantCode: codes.Unavailable,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(&fakeReconciler{unstickErr: tc.err}))
				_, err := srv.UnstickPuzzle(context.Background(), &pb.UnstickPuzzleRequest{
					Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1},
				})
				assertStatusCode(t, err, tc.wantCode, "")
			})
		}
	})

	t.Run("forwards puzzle and returns response on success", func(t *testing.T) {
		rec := &fakeReconciler{
			unstickResp: &pb.UnstickPuzzleResponse{
				Puzzle:              &pb.PuzzleKey{Year: 2015, Day: 3, Part: 2},
				IssueId:             88,
				PreviousReason:      "wrong_answer",
				RemainingStuckCount: 1,
			},
		}
		srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(rec))
		wantPuzzle := &pb.PuzzleKey{Year: 2015, Day: 3, Part: 2}
		got, err := srv.UnstickPuzzle(context.Background(), &pb.UnstickPuzzleRequest{Puzzle: wantPuzzle})
		if err != nil {
			t.Fatalf("UnstickPuzzle() error = %v", err)
		}
		if rec.lastUnstickPuzzle != wantPuzzle {
			t.Fatalf("reconciler received puzzle %+v, want %+v", rec.lastUnstickPuzzle, wantPuzzle)
		}
		if got.GetPuzzle().GetYear() != 2015 || got.GetPuzzle().GetDay() != 3 || got.GetPuzzle().GetPart() != 2 {
			t.Fatalf("Puzzle = %+v, want 2015-3-2", got.GetPuzzle())
		}
		if got.GetIssueId() != 88 || got.GetPreviousReason() != "wrong_answer" || got.GetRemainingStuckCount() != 1 {
			t.Fatalf("unexpected response: %+v", got)
		}
	})

	t.Run("nil response with nil error returns empty response", func(t *testing.T) {
		srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(&fakeReconciler{}))
		got, err := srv.UnstickPuzzle(context.Background(), &pb.UnstickPuzzleRequest{
			Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		})
		if err != nil {
			t.Fatalf("UnstickPuzzle() error = %v", err)
		}
		if got == nil {
			t.Fatalf("UnstickPuzzle() returned nil response, want non-nil empty response")
		}
	})
}

func TestGetStatus_StuckPuzzlesAndRetryFields(t *testing.T) {
	now := time.Date(2025, 12, 1, 12, 0, 0, 0, time.UTC)
	st := store.NewMemoryStore()
	fakeAoC := aoc.NewFakeClient()
	fakeAoC.SetValidSession("tok")
	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 0}})
	fakeAoC.SetStars(2015, &aoc.StarCalendar{Year: 2015, Stars: map[int32]int32{}})
	mgr := vault.NewManager(st, fakeAoC, github.NewFakeClient(), func() time.Time { return now })
	if _, err := mgr.SetCookie(context.Background(), "tok"); err != nil {
		t.Fatalf("SetCookie() error = %v", err)
	}

	// Park out of puzzle order to verify oldest-first sorting in GetStatus.
	if err := mgr.ParkPuzzle(context.Background(), &pb.StuckEntry{
		Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1},
		IssueId:      202,
		Reason:       "timeout",
		ParkedAtUnix: 1700000200,
	}); err != nil {
		t.Fatalf("ParkPuzzle(2015-2-1) error = %v", err)
	}
	if err := mgr.ParkPuzzle(context.Background(), &pb.StuckEntry{
		Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
		IssueId:      201,
		Reason:       "wrong_answer",
		ParkedAtUnix: 1700000100,
	}); err != nil {
		t.Fatalf("ParkPuzzle(2015-1-2) error = %v", err)
	}

	tracker := state.NewTracker(state.DefaultStalenessThreshold, func() time.Time { return now })
	rec := &fakeReconciler{
		activeIssue: &pb.ActiveIssueStatus{
			HasActive:             true,
			IssueId:               303,
			Puzzle:                &pb.PuzzleKey{Year: 2015, Day: 3, Part: 1},
			Phase:                 pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
			WrongAnswerRetries:    2,
			MaxWrongAnswerRetries: 5,
			RuntimeRetries:        1,
			MaxRuntimeRetries:     3,
			AttemptCycle:          4,
		},
	}

	srv := New(tracker, solverclient.NewFakeClient(), DefaultSolveTimeout, WithVault(mgr), WithReconciler(rec))
	resp, err := srv.GetStatus(context.Background(), &pb.GetStatusRequest{})
	if err != nil {
		t.Fatalf("GetStatus() error = %v", err)
	}

	gotStuck := resp.GetStuckPuzzles()
	if len(gotStuck) != 2 {
		t.Fatalf("len(StuckPuzzles) = %d, want 2: %+v", len(gotStuck), gotStuck)
	}
	if gotStuck[0].GetPuzzle().GetYear() != 2015 || gotStuck[0].GetPuzzle().GetDay() != 1 || gotStuck[0].GetPuzzle().GetPart() != 2 ||
		gotStuck[0].GetIssueId() != 201 || gotStuck[0].GetReason() != "wrong_answer" || gotStuck[0].GetParkedAtUnix() != 1700000100 {
		t.Fatalf("StuckPuzzles[0] = %+v, want 2015-1-2 issue=201 wrong_answer @1700000100", gotStuck[0])
	}
	if gotStuck[1].GetPuzzle().GetYear() != 2015 || gotStuck[1].GetPuzzle().GetDay() != 2 || gotStuck[1].GetPuzzle().GetPart() != 1 ||
		gotStuck[1].GetIssueId() != 202 || gotStuck[1].GetReason() != "timeout" || gotStuck[1].GetParkedAtUnix() != 1700000200 {
		t.Fatalf("StuckPuzzles[1] = %+v, want 2015-2-1 issue=202 timeout @1700000200", gotStuck[1])
	}

	ai := resp.GetActiveIssue()
	if ai.GetWrongAnswerRetries() != 2 || ai.GetMaxWrongAnswerRetries() != 5 ||
		ai.GetRuntimeRetries() != 1 || ai.GetMaxRuntimeRetries() != 3 || ai.GetAttemptCycle() != 4 {
		t.Fatalf("ActiveIssue retry fields = %+v, want wrong=2/5 runtime=1/3 cycle=4", ai)
	}
}

func TestHTTPHandler_VaultStuckMetrics(t *testing.T) {
	now := time.Date(2025, 12, 1, 12, 0, 0, 0, time.UTC)
	st := store.NewMemoryStore()
	mgr := vault.NewManager(st, aoc.NewFakeClient(), github.NewFakeClient(), func() time.Time { return now })
	tracker := state.NewTracker(state.DefaultStalenessThreshold, func() time.Time { return now })

	for _, entry := range []*pb.StuckEntry{
		{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}, IssueId: 11, Reason: "wrong_answer", ParkedAtUnix: now.Unix()},
		{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2}, IssueId: 12, Reason: "wrong_answer", ParkedAtUnix: now.Unix()},
		{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1}, IssueId: 13, Reason: "timeout", ParkedAtUnix: now.Unix()},
	} {
		if err := mgr.ParkPuzzle(context.Background(), entry); err != nil {
			t.Fatalf("ParkPuzzle(%+v) error = %v", entry, err)
		}
	}

	handler := NewHTTPHandler(tracker, "v1.0.0", WithHTTPVault(mgr))
	scrape := func() string {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("GET /metrics status = %d, want 200", rr.Code)
		}
		return rr.Body.String()
	}

	body := scrape()
	for _, want := range []string{
		`aoc_agentic_puzzles_stuck_total{reason="timeout"} 1`,
		`aoc_agentic_puzzles_stuck_total{reason="wrong_answer"} 2`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/metrics missing %q in:\n%s", want, body)
		}
	}

	if _, _, err := mgr.UnstickPuzzle(context.Background(), 2015, 2, 1); err != nil {
		t.Fatalf("UnstickPuzzle() error = %v", err)
	}
	bodyAfter := scrape()
	if !strings.Contains(bodyAfter, `aoc_agentic_puzzles_stuck_total{reason="wrong_answer"} 2`) {
		t.Fatalf("/metrics missing remaining wrong_answer stuck gauge after unstick:\n%s", bodyAfter)
	}
	if strings.Contains(bodyAfter, `aoc_agentic_puzzles_stuck_total{reason="timeout"}`) {
		t.Fatalf("/metrics unexpectedly retained unstuck timeout series:\n%s", bodyAfter)
	}
}

func TestHTTPHandler_ReconcilerAndRecorderMetrics(t *testing.T) {
	now := time.Date(2025, 12, 1, 12, 0, 0, 0, time.UTC)
	tracker := state.NewTracker(state.DefaultStalenessThreshold, func() time.Time { return now })
	rec := metrics.NewRecorder()

	var mu sync.Mutex
	var snap metrics.ReconcilerMetricsSnapshot
	provider := metrics.ReconcilerMetricsProviderFunc(func() metrics.ReconcilerMetricsSnapshot {
		mu.Lock()
		defer mu.Unlock()
		return snap
	})

	handler := NewHTTPHandler(tracker, "v1.0.0", WithHTTPReconciler(provider), WithMetricsRecorder(rec))

	scrape := func() string {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("GET /metrics status = %d, want 200", rr.Code)
		}
		return rr.Body.String()
	}

	if body := scrape(); !strings.Contains(body, "aoc_agentic_active_issue_age_seconds 0") {
		t.Fatalf("inactive /metrics missing aoc_agentic_active_issue_age_seconds 0:\n%s", body)
	}

	mu.Lock()
	snap = metrics.ReconcilerMetricsSnapshot{
		HasActiveIssue:        true,
		ActiveIssueAgeSeconds: 42.5,
	}
	mu.Unlock()

	rec.RecordSubmission("correct")
	rec.RecordSubmission("wrong")
	rec.ObserveSolveDuration(metrics.SolveResultOK, 25*time.Millisecond)

	body := scrape()
	for _, want := range []string{
		"aoc_agentic_active_issue_age_seconds 42.5",
		`aoc_agentic_submissions_total{outcome="correct"} 1`,
		`aoc_agentic_submissions_total{outcome="wrong"} 1`,
		`aoc_agentic_solve_duration_ms_count{result="ok"} 1`,
		`aoc_agentic_solve_duration_ms_sum{result="ok"} 25`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("/metrics missing %q in:\n%s", want, body)
		}
	}

	// Verify real *reconciler.Reconciler satisfies both WithReconciler and WithHTTPReconciler.
	st := store.NewMemoryStore()
	fakeAoC := aoc.NewFakeClient()
	fakeGH := github.NewFakeClient()
	throttle := aoc.NewThrottle(st, time.Millisecond, func() time.Time { return now })
	mgr := vault.NewManager(st, fakeAoC, fakeGH, func() time.Time { return now })
	realRec := reconciler.New(reconciler.Deps{
		Store:    st,
		Vault:    mgr,
		Throttle: throttle,
		GitHub:   fakeGH,
		Tracker:  tracker,
		Solver:   solverclient.NewFakeClient(),
	}, reconciler.Config{
		DryRunSubmit: true,
		Recorder:     rec,
		Now:          func() time.Time { return now },
	})
	_ = New(tracker, solverclient.NewFakeClient(), DefaultSolveTimeout, WithVault(mgr), WithReconciler(realRec))
	realHandler := NewHTTPHandler(tracker, "v1.0.0", WithHTTPVault(mgr), WithHTTPReconciler(realRec), WithMetricsRecorder(rec))
	rr := httptest.NewRecorder()
	realHandler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "aoc_agentic_active_issue_age_seconds 0") {
		t.Fatalf("real reconciler /metrics unexpected response (status=%d):\n%s", rr.Code, rr.Body.String())
	}
}

func backfillReq(overwrite, dryRun bool, entries ...*pb.AttemptsEntry) *pb.BackfillAttemptsRequest {
	return &pb.BackfillAttemptsRequest{Entries: entries, Overwrite: overwrite, DryRun: dryRun}
}

func attemptsEntry(year, day, part, attempts int32) *pb.AttemptsEntry {
	return &pb.AttemptsEntry{Puzzle: &pb.PuzzleKey{Year: year, Day: day, Part: part}, Attempts: attempts}
}

func TestBackfillAttempts(t *testing.T) {
	t.Run("unconfigured reconciler returns FailedPrecondition", func(t *testing.T) {
		srv := New(nil, nil, DefaultSolveTimeout)
		_, err := srv.BackfillAttempts(context.Background(), backfillReq(false, false, attemptsEntry(2015, 1, 1, 2)))
		assertStatusCode(t, err, codes.FailedPrecondition, "reconciler")
	})

	t.Run("nil request or nil puzzle key returns InvalidArgument without calling reconciler", func(t *testing.T) {
		fake := &fakeReconciler{backfillSummary: &reconciler.BackfillSummary{}}
		srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(fake))

		_, err := srv.BackfillAttempts(context.Background(), nil)
		assertStatusCode(t, err, codes.InvalidArgument, "")

		_, err = srv.BackfillAttempts(context.Background(), backfillReq(false, false,
			attemptsEntry(2015, 1, 1, 2),
			&pb.AttemptsEntry{Puzzle: nil, Attempts: 3},
		))
		assertStatusCode(t, err, codes.InvalidArgument, "puzzle")

		_, err = srv.BackfillAttempts(context.Background(), backfillReq(false, false, nil))
		assertStatusCode(t, err, codes.InvalidArgument, "")

		if fake.backfillCalls != 0 {
			t.Fatalf("reconciler called %d times, want 0", fake.backfillCalls)
		}
	})

	t.Run("converts entries and passes flags through", func(t *testing.T) {
		for _, tc := range []struct{ overwrite, dryRun bool }{
			{false, false}, {true, false}, {false, true}, {true, true},
		} {
			fake := &fakeReconciler{backfillSummary: &reconciler.BackfillSummary{}}
			srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(fake))
			_, err := srv.BackfillAttempts(context.Background(), backfillReq(tc.overwrite, tc.dryRun,
				attemptsEntry(2015, 1, 1, 2),
				attemptsEntry(2024, 25, 2, 5),
			))
			if err != nil {
				t.Fatalf("BackfillAttempts() error = %v", err)
			}
			want := []reconciler.BackfillEntry{
				{Year: 2015, Day: 1, Part: 1, Attempts: 2},
				{Year: 2024, Day: 25, Part: 2, Attempts: 5},
			}
			if len(fake.lastBackfill.entries) != len(want) {
				t.Fatalf("entries = %+v, want %+v", fake.lastBackfill.entries, want)
			}
			for i := range want {
				if fake.lastBackfill.entries[i] != want[i] {
					t.Fatalf("entries[%d] = %+v, want %+v", i, fake.lastBackfill.entries[i], want[i])
				}
			}
			if fake.lastBackfill.overwrite != tc.overwrite || fake.lastBackfill.dryRun != tc.dryRun {
				t.Fatalf("flags = overwrite:%v dryRun:%v, want overwrite:%v dryRun:%v",
					fake.lastBackfill.overwrite, fake.lastBackfill.dryRun, tc.overwrite, tc.dryRun)
			}
		}
	})

	t.Run("maps every status and per-entry fields and counts", func(t *testing.T) {
		summary := &reconciler.BackfillSummary{
			Results: []reconciler.BackfillResult{
				{Year: 2015, Day: 1, Part: 1, Status: reconciler.BackfillStatusUpdated, PreviousAttempts: 0, NewAttempts: 3},
				{Year: 2015, Day: 1, Part: 2, Status: reconciler.BackfillStatusUnchanged, PreviousAttempts: 2, NewAttempts: 2},
				{Year: 2015, Day: 2, Part: 1, Status: reconciler.BackfillStatusSkippedExisting, PreviousAttempts: 4, NewAttempts: 2},
				{Year: 2015, Day: 2, Part: 2, Status: reconciler.BackfillStatusInvalid, NewAttempts: 0, Reason: "attempts must be >= 1, got 0"},
				{Year: 2015, Day: 3, Part: 1, Status: reconciler.BackfillStatusUnspecified},
			},
			Updated: 1, Unchanged: 1, Skipped: 1, Invalid: 1,
		}
		fake := &fakeReconciler{backfillSummary: summary}
		srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(fake))

		got, err := srv.BackfillAttempts(context.Background(), backfillReq(false, false, attemptsEntry(2015, 1, 1, 3)))
		if err != nil {
			t.Fatalf("BackfillAttempts() error = %v", err)
		}

		if got.GetUpdated() != 1 || got.GetSkipped() != 1 || got.GetUnchanged() != 1 || got.GetInvalid() != 1 {
			t.Fatalf("counts = updated:%d skipped:%d unchanged:%d invalid:%d, want 1/1/1/1",
				got.GetUpdated(), got.GetSkipped(), got.GetUnchanged(), got.GetInvalid())
		}
		wantStatuses := []pb.BackfillStatus{
			pb.BackfillStatus_BACKFILL_STATUS_UPDATED,
			pb.BackfillStatus_BACKFILL_STATUS_UNCHANGED,
			pb.BackfillStatus_BACKFILL_STATUS_SKIPPED_EXISTING,
			pb.BackfillStatus_BACKFILL_STATUS_INVALID,
			pb.BackfillStatus_BACKFILL_STATUS_UNSPECIFIED,
		}
		if len(got.GetResults()) != len(wantStatuses) {
			t.Fatalf("len(results) = %d, want %d", len(got.GetResults()), len(wantStatuses))
		}
		for i, r := range got.GetResults() {
			src := summary.Results[i]
			if r.GetStatus() != wantStatuses[i] {
				t.Errorf("results[%d].status = %v, want %v", i, r.GetStatus(), wantStatuses[i])
			}
			p := r.GetPuzzle()
			if p.GetYear() != src.Year || p.GetDay() != src.Day || p.GetPart() != src.Part {
				t.Errorf("results[%d].puzzle = %v, want %d/%d/%d", i, p, src.Year, src.Day, src.Part)
			}
			if r.GetPreviousAttempts() != src.PreviousAttempts || r.GetNewAttempts() != src.NewAttempts {
				t.Errorf("results[%d] attempts = %d->%d, want %d->%d", i,
					r.GetPreviousAttempts(), r.GetNewAttempts(), src.PreviousAttempts, src.NewAttempts)
			}
			if r.GetReason() != src.Reason {
				t.Errorf("results[%d].reason = %q, want %q", i, r.GetReason(), src.Reason)
			}
		}
	})

	t.Run("nil summary yields empty response", func(t *testing.T) {
		srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(&fakeReconciler{}))
		got, err := srv.BackfillAttempts(context.Background(), backfillReq(false, false, attemptsEntry(2015, 1, 1, 2)))
		if err != nil {
			t.Fatalf("BackfillAttempts() error = %v", err)
		}
		if got == nil || len(got.GetResults()) != 0 {
			t.Fatalf("response = %+v, want empty non-nil", got)
		}
	})

	t.Run("maps errors to gRPC status codes", func(t *testing.T) {
		cases := []struct {
			name     string
			err      error
			wantCode codes.Code
		}{
			{"storage unavailable", fmt.Errorf("%w: write solutions: boom", vault.ErrStorageUnavailable), codes.Internal},
			{"unexpected", errors.New("boom"), codes.Internal},
			{"invalid puzzle key", vault.ErrInvalidPuzzleKey, codes.InvalidArgument},
			{"canceled", context.Canceled, codes.Canceled},
			{"deadline exceeded", context.DeadlineExceeded, codes.DeadlineExceeded},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(&fakeReconciler{backfillErr: tc.err}))
				got, err := srv.BackfillAttempts(context.Background(), backfillReq(false, false, attemptsEntry(2015, 1, 1, 2)))
				assertStatusCode(t, err, tc.wantCode, "")
				if got != nil {
					t.Fatalf("response = %+v, want nil on error", got)
				}
			})
		}
	})

	t.Run("works against the real reconciler end to end", func(t *testing.T) {
		now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
		st := store.NewMemoryStore()
		fakeGH := github.NewFakeClient()
		mgr := vault.NewManager(st, aoc.NewFakeClient(), fakeGH, func() time.Time { return now })
		rec := reconciler.New(reconciler.Deps{
			Store:    st,
			Vault:    mgr,
			Throttle: aoc.NewThrottle(st, time.Millisecond, func() time.Time { return now }),
			GitHub:   fakeGH,
			Tracker:  state.NewTracker(state.DefaultStalenessThreshold, nil),
			Solver:   solverclient.NewFakeClient(),
		}, reconciler.Config{DryRunSubmit: true, Now: func() time.Time { return now }})
		srv := New(nil, nil, DefaultSolveTimeout, WithReconciler(rec))

		// No stored solution exists, so the entry must come back INVALID (not an RPC error).
		got, err := srv.BackfillAttempts(context.Background(), backfillReq(false, true, attemptsEntry(2015, 1, 1, 2)))
		if err != nil {
			t.Fatalf("BackfillAttempts() error = %v", err)
		}
		if got.GetInvalid() != 1 || len(got.GetResults()) != 1 ||
			got.GetResults()[0].GetStatus() != pb.BackfillStatus_BACKFILL_STATUS_INVALID {
			t.Fatalf("response = %+v, want one INVALID result", got)
		}
	})
}
