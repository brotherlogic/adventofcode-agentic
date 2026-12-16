package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	"github.com/brotherlogic/adventofcode-agentic/controller/github"
	"github.com/brotherlogic/adventofcode-agentic/controller/metrics"
	"github.com/brotherlogic/adventofcode-agentic/controller/reconciler"
	controllerserver "github.com/brotherlogic/adventofcode-agentic/controller/server"
	"github.com/brotherlogic/adventofcode-agentic/controller/solverclient"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	"github.com/brotherlogic/adventofcode-agentic/internal/version"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"github.com/brotherlogic/adventofcode-agentic/solver/heartbeat"
	_ "github.com/brotherlogic/adventofcode-agentic/solver/puzzles"
	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
	solverserver "github.com/brotherlogic/adventofcode-agentic/solver/server"
)

func waitUntil(t *testing.T, timeout time.Duration, desc string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out after %v waiting for %s", timeout, desc)
}

type startedController struct {
	grpcAddr    string
	metricsAddr string
	tracker     *state.Tracker
	grpcSrv     *grpc.Server
	httpSrv     *http.Server
	grpcDone    chan error
	httpDone    chan error
	stopOnce    sync.Once
}

func startControllerAt(t *testing.T, grpcAddr string, solverAddr string) *startedController {
	t.Helper()

	grpcLis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		t.Fatalf("listen gRPC %q: %v", grpcAddr, err)
	}
	httpLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_ = grpcLis.Close()
		t.Fatalf("listen HTTP: %v", err)
	}

	tracker := state.NewTracker(state.DefaultStalenessThreshold, nil)
	sc, err := solverclient.NewGRPCClient(solverAddr)
	if err != nil {
		_ = grpcLis.Close()
		_ = httpLis.Close()
		t.Fatalf("NewGRPCClient(%q): %v", solverAddr, err)
	}
	t.Cleanup(func() {
		_ = sc.Close()
	})

	grpcSrv := grpc.NewServer(
		grpc.MaxRecvMsgSize(solverclient.DefaultMaxMsgSize),
		grpc.MaxSendMsgSize(solverclient.DefaultMaxMsgSize),
	)
	pb.RegisterControllerServiceServer(grpcSrv, controllerserver.New(tracker, sc, controllerserver.DefaultSolveTimeout))

	httpSrv := &http.Server{
		Handler:           controllerserver.NewHTTPHandler(tracker, version.Get()),
		ReadHeaderTimeout: 5 * time.Second,
	}

	grpcDone := make(chan error, 1)
	go func() {
		grpcDone <- grpcSrv.Serve(grpcLis)
	}()

	httpDone := make(chan error, 1)
	go func() {
		httpDone <- httpSrv.Serve(httpLis)
	}()

	ctrl := &startedController{
		grpcAddr:    grpcLis.Addr().String(),
		metricsAddr: httpLis.Addr().String(),
		tracker:     tracker,
		grpcSrv:     grpcSrv,
		httpSrv:     httpSrv,
		grpcDone:    grpcDone,
		httpDone:    httpDone,
	}
	t.Cleanup(func() {
		ctrl.stop()
	})
	return ctrl
}

func (c *startedController) stop() {
	c.stopOnce.Do(func() {
		c.grpcSrv.Stop()
		<-c.grpcDone
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = c.httpSrv.Shutdown(ctx)
		<-c.httpDone
	})
}

func runCLI(ctx context.Context, args ...string) (int, string, string) {
	return runCLIWithStdin(ctx, "", args...)
}

func runCLIWithStdin(ctx context.Context, stdin string, args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	app := NewApp()
	app.Stdout = &stdout
	app.Stderr = &stderr
	app.Stdin = strings.NewReader(stdin)
	code := app.Run(ctx, args)
	return code, stdout.String(), stderr.String()
}

func TestE2E_FullVerticalSlice(t *testing.T) {
	// 1. Boot real Super Solver gRPC server on ephemeral port.
	solverLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen solver: %v", err)
	}
	solverAddr := solverLis.Addr().String()

	reg := registry.Default()
	solverGRPC := grpc.NewServer(
		grpc.MaxRecvMsgSize(solverclient.DefaultMaxMsgSize),
		grpc.MaxSendMsgSize(solverclient.DefaultMaxMsgSize),
	)
	pb.RegisterSolverServiceServer(solverGRPC, solverserver.New(reg, solverserver.DefaultTimeout))
	solverServeDone := make(chan error, 1)
	go func() {
		solverServeDone <- solverGRPC.Serve(solverLis)
	}()
	t.Cleanup(func() {
		solverGRPC.Stop()
		<-solverServeDone
	})

	// 2. Boot Controller #1 on ephemeral ports.
	ctrl1 := startControllerAt(t, "127.0.0.1:0", solverAddr)
	ctrlAddr := ctrl1.grpcAddr

	// 3. Start Super Solver registration/heartbeat loop targeting ctrlAddr.
	ctrlConn, err := grpc.NewClient(
		ctrlAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc.NewClient(%q): %v", ctrlAddr, err)
	}
	t.Cleanup(func() {
		_ = ctrlConn.Close()
	})
	ctrlClient := pb.NewControllerServiceClient(ctrlConn)

	keys := reg.Capabilities()
	caps := make([]*pb.PuzzleKey, 0, len(keys))
	for _, k := range keys {
		caps = append(caps, &pb.PuzzleKey{Year: k.Year, Day: k.Day, Part: k.Part})
	}

	hbCtx, cancelHB := context.WithCancel(context.Background())
	hbDone := make(chan struct{})
	go func() {
		defer close(hbDone)
		heartbeat.RunWithInitialBackoff(
			hbCtx,
			func(ctx context.Context, req *pb.RegisterSolverRequest) error {
				callCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
				defer cancel()
				_, err := ctrlClient.RegisterSolver(callCtx, req)
				return err
			},
			version.Get(),
			caps,
			50*time.Millisecond,
			20*time.Millisecond,
		)
	}()
	t.Cleanup(func() {
		cancelHB()
		<-hbDone
	})

	// Scenario 1: Automatic startup registration of Super Solver with Controller.
	waitUntil(t, 5*time.Second, "initial solver registration", func() bool {
		snap := ctrl1.tracker.Status()
		return snap.Registered && snap.Healthy
	})

	// Scenario 2: aocctl status reports registered, healthy solver with capability (0, 0, 1).
	code, stdout, stderr := runCLI(context.Background(), "--addr", ctrlAddr, "status")
	if code != 0 {
		t.Fatalf("aocctl status exit code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{
		"Solver State: registered",
		"Solver Health: healthy",
		"Capabilities: (0, 0, 1)",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("aocctl status output missing %q:\n%s", want, stdout)
		}
	}

	// Scenario 3: aocctl solve --year 0 --day 0 --part 1 returns "123".
	code, stdout, stderr = runCLI(context.Background(), "--addr", ctrlAddr, "solve", "--year", "0", "--day", "0", "--part", "1")
	if code != 0 {
		t.Fatalf("aocctl solve exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Answer: 123") {
		t.Fatalf("aocctl solve output missing Answer: 123:\n%s", stdout)
	}

	// Verify unregistered puzzle returns non-zero exit code and readable unimplemented error.
	code, _, stderr = runCLI(context.Background(), "--addr", ctrlAddr, "solve", "--year", "9999", "--day", "1", "--part", "1")
	if code == 0 {
		t.Fatalf("aocctl solve for unregistered puzzle exited 0, want non-zero")
	}
	if !strings.Contains(strings.ToLower(stderr), "not implemented") {
		t.Fatalf("aocctl solve unregistered stderr = %q, want 'not implemented'", stderr)
	}

	// Scenario 4: Scraping Controller /metrics reports aoc_agentic_solver_healthy == 1 and aoc_agentic_solver_info.
	resp, err := http.Get("http://" + ctrl1.metricsAddr + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	metricsBytes, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("read /metrics body: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /metrics status = %d, want 200", resp.StatusCode)
	}
	metricsBody := string(metricsBytes)
	wantInfoLine := fmt.Sprintf(`aoc_agentic_solver_info{build_version=%q} 1`, version.Get())
	for _, want := range []string{
		"aoc_agentic_solver_healthy 1",
		"aoc_agentic_solver_registered 1",
		wantInfoLine,
	} {
		if !strings.Contains(metricsBody, want) {
			t.Fatalf("/metrics missing %q:\n%s", want, metricsBody)
		}
	}

	// Scenario 5: Simulated Controller restart (fresh Tracker on same address) heals automatically.
	ctrl1.stop()
	ctrl2 := startControllerAt(t, ctrlAddr, solverAddr)

	// Wait for Super Solver heartbeat to heal Controller #2 without restarting Super Solver.
	waitUntil(t, 10*time.Second, "solver re-registration after controller restart", func() bool {
		snap := ctrl2.tracker.Status()
		return snap.Registered && snap.Healthy
	})

	code, stdout, stderr = runCLI(context.Background(), "--addr", ctrlAddr, "status")
	if code != 0 {
		t.Fatalf("post-restart aocctl status exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Solver State: registered") || !strings.Contains(stdout, "Solver Health: healthy") {
		t.Fatalf("post-restart aocctl status unexpected output:\n%s", stdout)
	}

	code, stdout, stderr = runCLI(context.Background(), "--addr", ctrlAddr, "solve", "--year", "0", "--day", "0", "--part", "1")
	if code != 0 {
		t.Fatalf("post-restart aocctl solve exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Answer: 123") {
		t.Fatalf("post-restart aocctl solve missing Answer: 123:\n%s", stdout)
	}

	// Scenario 6: aocctl status against an unreachable address fails promptly with clear error and non-zero exit code.
	closedLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen closed probe: %v", err)
	}
	closedAddr := closedLis.Addr().String()
	_ = closedLis.Close()

	start := time.Now()
	code, _, stderr = runCLI(context.Background(), "--addr", closedAddr, "--timeout", "2s", "status")
	elapsed := time.Since(start)
	if code == 0 {
		t.Fatalf("aocctl status against unreachable addr exited 0, want non-zero")
	}
	if elapsed > 5*time.Second {
		t.Fatalf("aocctl status against unreachable addr took %v, expected prompt failure", elapsed)
	}
	if strings.TrimSpace(stderr) == "" {
		t.Fatalf("expected readable error on stderr for unreachable controller")
	}
}

func readTestdataFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "controller", "aoc", "testdata", name))
	if err != nil {
		t.Fatalf("read fixture %q: %v", name, err)
	}
	return data
}

func scrapeMetrics(t *testing.T, metricsAddr string) string {
	t.Helper()
	resp, err := http.Get("http://" + metricsAddr + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read /metrics: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /metrics status = %d, want 200", resp.StatusCode)
	}
	return string(body)
}

func TestE2E_M2AoCVaultAndCLI(t *testing.T) {
	const validSession = "valid-e2e-session-token"
	const invalidSession = "invalid-e2e-token"

	eventsFresh := readTestdataFixture(t, "events_fresh.html")
	eventsUnauth := readTestdataFixture(t, "events_unauthenticated.html")
	day1Part1Only := readTestdataFixture(t, "day_part1_only.html")
	dayUnauth := readTestdataFixture(t, "day_unauthenticated.html")

	var aocRequests atomic.Int64
	aocSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		aocRequests.Add(1)
		cookie, err := r.Cookie("session")
		authenticated := err == nil && cookie.Value == validSession

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/events":
			if authenticated {
				_, _ = w.Write(eventsFresh)
			} else {
				_, _ = w.Write(eventsUnauth)
			}
		case "/2015/day/1":
			if authenticated {
				_, _ = w.Write(day1Part1Only)
			} else {
				_, _ = w.Write(dayUnauth)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer aocSrv.Close()

	memStore := store.NewMemoryStore()
	ghFake := github.NewFakeClient()
	throttle := aoc.NewThrottle(memStore, time.Millisecond, nil)
	aocClient := aoc.NewHTTPClient(aoc.HTTPConfig{
		BaseURL:  aocSrv.URL,
		Contact:  "e2e-test@example.com",
		Throttle: throttle,
	})
	fixedNow := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)
	vaultMgr := vault.NewManager(memStore, aocClient, ghFake, func() time.Time { return fixedNow })
	if err := vaultMgr.Hydrate(context.Background()); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	grpcLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen gRPC: %v", err)
	}
	httpLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_ = grpcLis.Close()
		t.Fatalf("listen HTTP: %v", err)
	}

	tracker := state.NewTracker(state.DefaultStalenessThreshold, nil)
	grpcSrv := grpc.NewServer(
		grpc.MaxRecvMsgSize(solverclient.DefaultMaxMsgSize),
		grpc.MaxSendMsgSize(solverclient.DefaultMaxMsgSize),
	)
	pb.RegisterControllerServiceServer(grpcSrv, controllerserver.New(
		tracker,
		nil,
		controllerserver.DefaultSolveTimeout,
		controllerserver.WithVault(vaultMgr),
	))

	httpSrv := &http.Server{
		Handler:           controllerserver.NewHTTPHandler(tracker, version.Get(), controllerserver.WithHTTPVault(vaultMgr)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	grpcDone := make(chan error, 1)
	go func() { grpcDone <- grpcSrv.Serve(grpcLis) }()
	httpDone := make(chan error, 1)
	go func() { httpDone <- httpSrv.Serve(httpLis) }()

	t.Cleanup(func() {
		grpcSrv.Stop()
		<-grpcDone
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
		<-httpDone
	})

	ctrlAddr := grpcLis.Addr().String()
	metricsAddr := httpLis.Addr().String()

	// 1. Cold start: status is unconfigured/not synced, /metrics shows aoc_agentic_session_valid 0, 0 AoC HTTP calls.
	code, stdout, stderr := runCLI(context.Background(), "--addr", ctrlAddr, "status")
	if code != 0 {
		t.Fatalf("cold-start status exit code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{
		"AoC Session: unconfigured",
		"Stars: 0 (not synced)",
		"Next Puzzle: none (session_unconfigured)",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("cold-start status missing %q:\n%s", want, stdout)
		}
	}
	if metrics := scrapeMetrics(t, metricsAddr); !strings.Contains(metrics, "aoc_agentic_session_valid 0") {
		t.Fatalf("cold-start /metrics missing aoc_agentic_session_valid 0:\n%s", metrics)
	}
	if got := aocRequests.Load(); got != 0 {
		t.Fatalf("cold-start AoC HTTP requests = %d, want 0", got)
	}

	// 2. Push valid cookie via positional arg and '-' stdin; verify /metrics session_valid 1 and per-year stars.
	code, stdout, stderr = runCLI(context.Background(), "--addr", ctrlAddr, "cookie", validSession)
	if code != 0 {
		t.Fatalf("positional cookie exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Session Status: valid") || !strings.Contains(stdout, "Total Stars: 0") {
		t.Fatalf("unexpected positional cookie stdout:\n%s", stdout)
	}
	if strings.Contains(stdout, validSession) || strings.Contains(stderr, validSession) {
		t.Fatalf("raw cookie leaked in positional cookie output")
	}

	code, stdout, stderr = runCLIWithStdin(context.Background(), "  "+validSession+"\n", "--addr", ctrlAddr, "cookie", "-")
	if code != 0 {
		t.Fatalf("stdin cookie exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Session Status: valid") {
		t.Fatalf("unexpected stdin cookie stdout:\n%s", stdout)
	}
	if strings.Contains(stdout, validSession) || strings.Contains(stderr, validSession) {
		t.Fatalf("raw cookie leaked in stdin cookie output")
	}

	metricsBody := scrapeMetrics(t, metricsAddr)
	for _, want := range []string{
		"aoc_agentic_session_valid 1",
		`aoc_agentic_stars_total{year="2015"} 0`,
		`aoc_agentic_stars_total{year="2025"} 0`,
	} {
		if !strings.Contains(metricsBody, want) {
			t.Fatalf("/metrics missing %q:\n%s", want, metricsBody)
		}
	}

	// 3. First `aocctl spec` returns clean Markdown prose; second hits pstore with zero additional AoC requests.
	code, spec1, stderr := runCLI(context.Background(), "--addr", ctrlAddr, "spec", "--year", "2015", "--day", "1", "--part", "1")
	if code != 0 {
		t.Fatalf("first spec exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(spec1, "--- Day 1: Not Quite Lisp ---") || !strings.HasSuffix(spec1, "\n") {
		t.Fatalf("unexpected first spec stdout:\n%q", spec1)
	}
	reqsAfterFirstSpec := aocRequests.Load()

	code, spec2, stderr := runCLI(context.Background(), "--addr", ctrlAddr, "spec", "--year", "2015", "--day", "1", "--part", "1")
	if code != 0 {
		t.Fatalf("second spec exit code = %d, stderr = %q", code, stderr)
	}
	if spec2 != spec1 {
		t.Fatalf("cached spec mismatch:\ngot:\n%s\nwant:\n%s", spec2, spec1)
	}
	if got := aocRequests.Load(); got != reqsAfterFirstSpec {
		t.Fatalf("second spec made %d AoC HTTP requests, want 0 (before=%d after=%d)", got-reqsAfterFirstSpec, reqsAfterFirstSpec, got)
	}

	// 4. `aocctl status` displays synced star summary and Next Puzzle: 2015 Day 1 Part 1.
	code, stdout, stderr = runCLI(context.Background(), "--addr", ctrlAddr, "status")
	if code != 0 {
		t.Fatalf("synced status exit code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{
		"AoC Session: valid",
		"2015: 0/50",
		"Next Puzzle: 2015 Day 1 Part 1",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("synced status missing %q:\n%s", want, stdout)
		}
	}

	// 5. Invalid cookie trips circuit breaker, creates single unlabeled alert issue, and valid cookie auto-closes it.
	code, stdout, stderr = runCLI(context.Background(), "--addr", ctrlAddr, "cookie", invalidSession)
	if code == 0 {
		t.Fatalf("invalid cookie exit code = 0, want non-zero")
	}
	if strings.Contains(stdout, invalidSession) || strings.Contains(stderr, invalidSession) {
		t.Fatalf("invalid cookie leaked in output: stdout=%q stderr=%q", stdout, stderr)
	}
	if metrics := scrapeMetrics(t, metricsAddr); !strings.Contains(metrics, "aoc_agentic_session_valid 0") {
		t.Fatalf("tripped /metrics missing aoc_agentic_session_valid 0:\n%s", metrics)
	}

	openIssues, err := ghFake.ListOpenIssues(context.Background())
	if err != nil {
		t.Fatalf("ListOpenIssues() error = %v", err)
	}
	if len(openIssues) != 1 {
		t.Fatalf("open alert issues = %d, want 1", len(openIssues))
	}
	alertIssue := openIssues[0]
	if alertIssue.Title != vault.AlertIssueTitle {
		t.Fatalf("alert issue title = %q, want %q", alertIssue.Title, vault.AlertIssueTitle)
	}
	if len(alertIssue.Labels) != 0 {
		t.Fatalf("alert issue labels = %v, want none", alertIssue.Labels)
	}
	if strings.Contains(alertIssue.Body, invalidSession) {
		t.Fatalf("alert issue body leaked raw token")
	}

	code, stdout, stderr = runCLI(context.Background(), "--addr", ctrlAddr, "status")
	if code != 0 {
		t.Fatalf("tripped status exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "AoC Session: expired (circuit-broken)") ||
		!strings.Contains(stdout, fmt.Sprintf("Alert Issue: #%d", alertIssue.Number)) {
		t.Fatalf("tripped status unexpected:\n%s", stdout)
	}

	code, stdout, stderr = runCLIWithStdin(context.Background(), validSession+"\n", "--addr", ctrlAddr, "cookie", "-")
	if code != 0 {
		t.Fatalf("recovery cookie exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Session Status: valid") ||
		!strings.Contains(stdout, fmt.Sprintf("Closed Alert Issue: #%d", alertIssue.Number)) {
		t.Fatalf("recovery cookie stdout unexpected:\n%s", stdout)
	}
	if metrics := scrapeMetrics(t, metricsAddr); !strings.Contains(metrics, "aoc_agentic_session_valid 1") {
		t.Fatalf("recovered /metrics missing aoc_agentic_session_valid 1:\n%s", metrics)
	}
	openAfter, err := ghFake.ListOpenIssues(context.Background())
	if err != nil {
		t.Fatalf("ListOpenIssues() after recovery error = %v", err)
	}
	if len(openAfter) != 0 {
		t.Fatalf("open alert issues after recovery = %d, want 0", len(openAfter))
	}
}

func TestE2E_M3GitHubIssueLoopAndSubmission(t *testing.T) {
	const validSession = "valid-m3-e2e-session"
	const puzzleInput = "(((()\n"

	eventsFresh := readTestdataFixture(t, "events_fresh.html")
	eventsUnauth := readTestdataFixture(t, "events_unauthenticated.html")
	day1Part1Only := readTestdataFixture(t, "day_part1_only.html")
	day1Part1And2 := readTestdataFixture(t, "day_part1_and_part2.html")
	dayUnauth := readTestdataFixture(t, "day_unauthenticated.html")
	submitCorrect := readTestdataFixture(t, "submit_correct.html")

	var part1Solved atomic.Bool
	var submitPosts atomic.Int64
	aocSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		authenticated := err == nil && cookie.Value == validSession

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/events":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if authenticated {
				_, _ = w.Write(eventsFresh)
			} else {
				_, _ = w.Write(eventsUnauth)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/2015/day/1":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if !authenticated {
				_, _ = w.Write(dayUnauth)
				return
			}
			if part1Solved.Load() {
				_, _ = w.Write(day1Part1And2)
			} else {
				_, _ = w.Write(day1Part1Only)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/2015/day/1/input":
			if !authenticated {
				http.Error(w, "unauthenticated", http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, puzzleInput)
		case r.Method == http.MethodPost && r.URL.Path == "/2015/day/1/answer":
			if !authenticated {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write(dayUnauth)
				return
			}
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if r.FormValue("level") != "1" || r.FormValue("answer") != "232" {
				http.Error(w, fmt.Sprintf("unexpected submission level=%q answer=%q", r.FormValue("level"), r.FormValue("answer")), http.StatusBadRequest)
				return
			}
			submitPosts.Add(1)
			part1Solved.Store(true)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(submitCorrect)
		default:
			http.NotFound(w, r)
		}
	}))
	defer aocSrv.Close()

	memStore := store.NewMemoryStore()
	ghFake := github.NewFakeClient()
	throttle := aoc.NewThrottle(memStore, time.Millisecond, nil)
	aocClient := aoc.NewHTTPClient(aoc.HTTPConfig{
		BaseURL:  aocSrv.URL,
		Contact:  "m3-e2e@example.com",
		Throttle: throttle,
	})
	tracker := state.NewTracker(state.DefaultStalenessThreshold, nil)
	solverFake := solverclient.NewFakeClient()
	fixedNow := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)

	startM3Controller := func(dryRun bool) (string, string, *reconciler.Reconciler, func()) {
		vaultMgr := vault.NewManager(memStore, aocClient, ghFake, func() time.Time { return fixedNow })
		if err := vaultMgr.Hydrate(context.Background()); err != nil {
			t.Fatalf("vault.Hydrate() error = %v", err)
		}
		recMetrics := metrics.NewRecorder()
		rec := reconciler.New(
			reconciler.Deps{
				Store:    memStore,
				Vault:    vaultMgr,
				Throttle: throttle,
				GitHub:   ghFake,
				Tracker:  tracker,
				Solver:   solverFake,
			},
			reconciler.Config{
				DryRunSubmit:      dryRun,
				ReconcileInterval: time.Hour,
				SolveTimeout:      5 * time.Second,
				Now:               func() time.Time { return fixedNow },
				Recorder:          recMetrics,
			},
		)
		if err := rec.Hydrate(context.Background()); err != nil {
			t.Fatalf("reconciler.Hydrate() error = %v", err)
		}

		grpcLis, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen gRPC: %v", err)
		}
		httpLis, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			_ = grpcLis.Close()
			t.Fatalf("listen HTTP: %v", err)
		}

		grpcSrv := grpc.NewServer(
			grpc.MaxRecvMsgSize(solverclient.DefaultMaxMsgSize),
			grpc.MaxSendMsgSize(solverclient.DefaultMaxMsgSize),
		)
		pb.RegisterControllerServiceServer(grpcSrv, controllerserver.New(
			tracker,
			solverFake,
			controllerserver.DefaultSolveTimeout,
			controllerserver.WithVault(vaultMgr),
			controllerserver.WithReconciler(rec),
		))
		httpSrv := &http.Server{
			Handler: controllerserver.NewHTTPHandler(
				tracker,
				version.Get(),
				controllerserver.WithHTTPVault(vaultMgr),
				controllerserver.WithHTTPReconciler(rec),
				controllerserver.WithMetricsRecorder(recMetrics),
			),
			ReadHeaderTimeout: 5 * time.Second,
		}

		grpcDone := make(chan error, 1)
		go func() { grpcDone <- grpcSrv.Serve(grpcLis) }()
		httpDone := make(chan error, 1)
		go func() { httpDone <- httpSrv.Serve(httpLis) }()

		var once sync.Once
		stop := func() {
			once.Do(func() {
				grpcSrv.Stop()
				<-grpcDone
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				_ = httpSrv.Shutdown(ctx)
				<-httpDone
			})
		}
		t.Cleanup(stop)
		return grpcLis.Addr().String(), httpLis.Addr().String(), rec, stop
	}

	ctx := context.Background()

	// 1. Start dry-run Controller and configure AoC session cookie.
	dryAddr, _, recDry, stopDry := startM3Controller(true)
	code, stdout, stderr := runCLIWithStdin(ctx, validSession+"\n", "--addr", dryAddr, "cookie", "-")
	if code != 0 {
		t.Fatalf("cookie exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Session Status: valid") {
		t.Fatalf("unexpected cookie stdout:\n%s", stdout)
	}

	// 2. `aocctl next` opens metadata-only `Solve 2015 Day 1 Part 1` with `seraphine-adventofcode-agentic-solve`.
	code, stdout, stderr = runCLI(ctx, "--addr", dryAddr, "next")
	if code != 0 {
		t.Fatalf("aocctl next exit code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{
		"Action: created",
		"Issue: #1",
		"Puzzle: 2015 Day 1 Part 1",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("aocctl next stdout missing %q:\n%s", want, stdout)
		}
	}

	iss1, err := ghFake.GetIssue(ctx, 1)
	if err != nil {
		t.Fatalf("GetIssue(1) error = %v", err)
	}
	if iss1.Title != "Solve 2015 Day 1 Part 1" {
		t.Fatalf("issue #1 title = %q, want %q", iss1.Title, "Solve 2015 Day 1 Part 1")
	}
	if len(iss1.Labels) != 1 || iss1.Labels[0] != reconciler.DefaultSolverLabel {
		t.Fatalf("issue #1 labels = %v, want [%s]", iss1.Labels, reconciler.DefaultSolverLabel)
	}
	if len(iss1.Assignees) != 1 || iss1.Assignees[0] != reconciler.DefaultAssignee {
		t.Fatalf("issue #1 assignees = %v, want [%s]", iss1.Assignees, reconciler.DefaultAssignee)
	}
	if strings.Contains(iss1.Body, "Not Quite Lisp") || strings.Contains(iss1.Body, "(((()") {
		t.Fatalf("issue #1 body leaked puzzle prose or input:\n%s", iss1.Body)
	}

	// 3. `aocctl status` reports dry-run mode and active issue.
	code, stdout, stderr = runCLI(ctx, "--addr", dryAddr, "status")
	if code != 0 {
		t.Fatalf("dry-run status exit code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{
		"Dry-Run Submit: true",
		"Active Issue: #1 (2015 Day 1 Part 1, phase=coding, age=",
		"Submit Cooldown: none",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("dry-run status missing %q:\n%s", want, stdout)
		}
	}

	// 4. Remove `seraphine-adventofcode-agentic-solve` and roll out solver v1.0.0 capability -> dry-run solve only.
	if err := ghFake.RemoveLabel(ctx, 1, reconciler.DefaultSolverLabel); err != nil {
		t.Fatalf("RemoveLabel error = %v", err)
	}
	tracker.Register("v1.0.0", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	solverFake.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{
		Answer:       "232",
		DurationMs:   12,
		BuildVersion: "v1.0.0",
	})

	if err := recDry.ReconcileOnce(ctx); err != nil {
		t.Fatalf("dry-run ReconcileOnce() error = %v", err)
	}
	if got := len(solverFake.SolveCalls()); got != 1 {
		t.Fatalf("SolveCalls after dry-run = %d, want 1", got)
	}
	if got := submitPosts.Load(); got != 0 {
		t.Fatalf("AoC submit POSTs during dry-run = %d, want 0", got)
	}
	iss1AfterDry, err := ghFake.GetIssue(ctx, 1)
	if err != nil {
		t.Fatalf("GetIssue(1) after dry-run error = %v", err)
	}
	if iss1AfterDry.State != github.IssueStateOpen || len(iss1AfterDry.Comments) != 0 {
		t.Fatalf("issue #1 mutated during dry-run: state=%s comments=%d", iss1AfterDry.State, len(iss1AfterDry.Comments))
	}

	// Second dry-run tick on same version is deduplicated.
	if err := recDry.ReconcileOnce(ctx); err != nil {
		t.Fatalf("second dry-run ReconcileOnce() error = %v", err)
	}
	if got := len(solverFake.SolveCalls()); got != 1 {
		t.Fatalf("SolveCalls after second dry-run = %d, want 1 (dedup)", got)
	}

	// 5. Switch to live mode (`--dry-run-submit=false`) on the same solver version v1.0.0.
	stopDry()
	liveAddr, liveMetricsAddr, recLive, _ := startM3Controller(false)

	code, stdout, stderr = runCLI(ctx, "--addr", liveAddr, "status")
	if code != 0 {
		t.Fatalf("live status before reconcile exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Dry-Run Submit: false") || !strings.Contains(stdout, "Active Issue: #1 (2015 Day 1 Part 1,") {
		t.Fatalf("live status before reconcile unexpected:\n%s", stdout)
	}

	if err := recLive.ReconcileOnce(ctx); err != nil {
		t.Fatalf("live ReconcileOnce() error = %v", err)
	}
	if got := submitPosts.Load(); got != 1 {
		t.Fatalf("AoC submit POSTs after live reconcile = %d, want 1", got)
	}
	if got := len(solverFake.SolveCalls()); got != 2 {
		t.Fatalf("SolveCalls after live reconcile = %d, want 2", got)
	}

	metricsBody := scrapeMetrics(t, liveMetricsAddr)
	for _, want := range []string{
		`aoc_agentic_stars_total{year="2015"} 1`,
		`aoc_agentic_submissions_total{outcome="correct"} 1`,
		`aoc_agentic_solve_duration_ms_count{result="ok"} 1`,
	} {
		if !strings.Contains(metricsBody, want) {
			t.Fatalf("live /metrics missing %q:\n%s", want, metricsBody)
		}
	}

	iss1AfterLive, err := ghFake.GetIssue(ctx, 1)
	if err != nil {
		t.Fatalf("GetIssue(1) after live error = %v", err)
	}
	if iss1AfterLive.State != github.IssueStateClosed {
		t.Fatalf("issue #1 state after live = %s, want closed", iss1AfterLive.State)
	}
	if len(iss1AfterLive.Comments) != 1 {
		t.Fatalf("issue #1 comments = %d, want 1", len(iss1AfterLive.Comments))
	}
	commentBody := iss1AfterLive.Comments[0].Body
	if !strings.Contains(commentBody, "v1.0.0") || !strings.Contains(commentBody, "12ms") {
		t.Fatalf("issue #1 verified comment missing version/duration:\n%s", commentBody)
	}
	if strings.Contains(commentBody, "(((()") {
		t.Fatalf("issue #1 verified comment leaked puzzle input:\n%s", commentBody)
	}

	openAfterLive, err := ghFake.ListOpenIssues(ctx)
	if err != nil {
		t.Fatalf("ListOpenIssues() after live error = %v", err)
	}
	if len(openAfterLive) != 1 {
		t.Fatalf("open issues after live = %d, want 1", len(openAfterLive))
	}
	iss2 := openAfterLive[0]
	if iss2.Number != 2 || iss2.Title != "Solve 2015 Day 1 Part 2" {
		t.Fatalf("next open issue = #%d %q, want #2 %q", iss2.Number, iss2.Title, "Solve 2015 Day 1 Part 2")
	}
	if len(iss2.Labels) != 1 || iss2.Labels[0] != reconciler.DefaultSolverLabel {
		t.Fatalf("issue #2 labels = %v, want [%s]", iss2.Labels, reconciler.DefaultSolverLabel)
	}
	if len(iss2.Assignees) != 1 || iss2.Assignees[0] != reconciler.DefaultAssignee {
		t.Fatalf("issue #2 assignees = %v, want [%s]", iss2.Assignees, reconciler.DefaultAssignee)
	}
	if strings.Contains(iss2.Body, "enter the basement") || strings.Contains(iss2.Body, "(((()") {
		t.Fatalf("issue #2 body leaked puzzle prose or input:\n%s", iss2.Body)
	}

	code, stdout, stderr = runCLI(ctx, "--addr", liveAddr, "status")
	if code != 0 {
		t.Fatalf("live status after Part 1 exit code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{
		"Dry-Run Submit: false",
		"Active Issue: #2 (2015 Day 1 Part 2, phase=coding, age=",
		"2015: 1/50",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("live status after Part 1 missing %q:\n%s", want, stdout)
		}
	}

	// 6. `aocctl spec --year 2015 --day 1 --part 2` immediately returns unlocked Part 2 prose.
	code, part2Spec, stderr := runCLI(ctx, "--addr", liveAddr, "spec", "--year", "2015", "--day", "1", "--part", "2")
	if code != 0 {
		t.Fatalf("spec part 2 exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(part2Spec, "--- Part Two ---") || !strings.Contains(part2Spec, "enter the basement") {
		t.Fatalf("unexpected Part 2 spec output:\n%s", part2Spec)
	}
}

func TestE2E_M4FailureRetryParkUnstickAndReuse(t *testing.T) {
	const validSession = "valid-m4-e2e-session"
	const day1Input = "(((()\n"
	const day2Input = "2x3x4\n"

	eventsFresh := readTestdataFixture(t, "events_fresh.html")
	eventsUnauth := readTestdataFixture(t, "events_unauthenticated.html")
	day1Part1Only := readTestdataFixture(t, "day_part1_only.html")
	day1Part1And2 := readTestdataFixture(t, "day_part1_and_part2.html")
	dayUnauth := readTestdataFixture(t, "day_unauthenticated.html")
	submitTooHigh := readTestdataFixture(t, "submit_too_high.html")
	submitCorrect := readTestdataFixture(t, "submit_correct.html")

	var day1Solved atomic.Bool
	var day1SubmitPosts atomic.Int64
	var day2SubmitPosts atomic.Int64
	aocSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		authenticated := err == nil && cookie.Value == validSession

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/events":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if authenticated {
				_, _ = w.Write(eventsFresh)
			} else {
				_, _ = w.Write(eventsUnauth)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/2015/day/1":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if !authenticated {
				_, _ = w.Write(dayUnauth)
				return
			}
			if day1Solved.Load() {
				_, _ = w.Write(day1Part1And2)
			} else {
				_, _ = w.Write(day1Part1Only)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/2015/day/2":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if !authenticated {
				_, _ = w.Write(dayUnauth)
				return
			}
			_, _ = w.Write(day1Part1Only)
		case r.Method == http.MethodGet && r.URL.Path == "/2015/day/1/input":
			if !authenticated {
				http.Error(w, "unauthenticated", http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, day1Input)
		case r.Method == http.MethodGet && r.URL.Path == "/2015/day/2/input":
			if !authenticated {
				http.Error(w, "unauthenticated", http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, day2Input)
		case r.Method == http.MethodPost && r.URL.Path == "/2015/day/1/answer":
			if !authenticated {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write(dayUnauth)
				return
			}
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if r.FormValue("level") != "1" {
				http.Error(w, fmt.Sprintf("unexpected day 1 level=%q", r.FormValue("level")), http.StatusBadRequest)
				return
			}
			day1SubmitPosts.Add(1)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			switch r.FormValue("answer") {
			case "999":
				_, _ = w.Write(submitTooHigh)
			case "232":
				day1Solved.Store(true)
				_, _ = w.Write(submitCorrect)
			default:
				http.Error(w, fmt.Sprintf("unexpected day 1 answer=%q", r.FormValue("answer")), http.StatusBadRequest)
			}
		case r.Method == http.MethodPost && r.URL.Path == "/2015/day/2/answer":
			if !authenticated {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write(dayUnauth)
				return
			}
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if r.FormValue("level") != "1" || r.FormValue("answer") != "58" {
				http.Error(w, fmt.Sprintf("unexpected day 2 submission level=%q answer=%q", r.FormValue("level"), r.FormValue("answer")), http.StatusBadRequest)
				return
			}
			day2SubmitPosts.Add(1)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(submitCorrect)
		default:
			http.NotFound(w, r)
		}
	}))
	defer aocSrv.Close()

	var clockMu sync.Mutex
	curTime := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)
	clockNow := func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return curTime
	}
	advanceClock := func(d time.Duration) {
		clockMu.Lock()
		defer clockMu.Unlock()
		curTime = curTime.Add(d)
	}

	memStore := store.NewMemoryStore()
	ghFake := github.NewFakeClient()
	throttle := aoc.NewThrottle(memStore, time.Nanosecond, clockNow)
	aocClient := aoc.NewHTTPClient(aoc.HTTPConfig{
		BaseURL:  aocSrv.URL,
		Contact:  "m4-e2e@example.com",
		Throttle: throttle,
	})
	vaultMgr := vault.NewManager(memStore, aocClient, ghFake, clockNow)
	if err := vaultMgr.Hydrate(context.Background()); err != nil {
		t.Fatalf("vault.Hydrate() error = %v", err)
	}
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clockNow)
	solverFake := solverclient.NewFakeClient()
	recMetrics := metrics.NewRecorder()
	rec := reconciler.New(
		reconciler.Deps{
			Store:    memStore,
			Vault:    vaultMgr,
			Throttle: throttle,
			GitHub:   ghFake,
			Tracker:  tracker,
			Solver:   solverFake,
		},
		reconciler.Config{
			DryRunSubmit:          false,
			ReconcileInterval:     time.Hour,
			SolveTimeout:          5 * time.Second,
			MaxWrongAnswerRetries: 2,
			MaxRuntimeRetries:     2,
			Now:                   clockNow,
			Recorder:              recMetrics,
		},
	)
	if err := rec.Hydrate(context.Background()); err != nil {
		t.Fatalf("reconciler.Hydrate() error = %v", err)
	}

	grpcLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen gRPC: %v", err)
	}
	httpLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_ = grpcLis.Close()
		t.Fatalf("listen HTTP: %v", err)
	}

	grpcSrv := grpc.NewServer(
		grpc.MaxRecvMsgSize(solverclient.DefaultMaxMsgSize),
		grpc.MaxSendMsgSize(solverclient.DefaultMaxMsgSize),
	)
	pb.RegisterControllerServiceServer(grpcSrv, controllerserver.New(
		tracker,
		solverFake,
		controllerserver.DefaultSolveTimeout,
		controllerserver.WithVault(vaultMgr),
		controllerserver.WithReconciler(rec),
	))
	httpSrv := &http.Server{
		Handler: controllerserver.NewHTTPHandler(
			tracker,
			version.Get(),
			controllerserver.WithHTTPVault(vaultMgr),
			controllerserver.WithHTTPReconciler(rec),
			controllerserver.WithMetricsRecorder(recMetrics),
		),
		ReadHeaderTimeout: 5 * time.Second,
	}

	grpcDone := make(chan error, 1)
	go func() { grpcDone <- grpcSrv.Serve(grpcLis) }()
	httpDone := make(chan error, 1)
	go func() { httpDone <- httpSrv.Serve(httpLis) }()

	t.Cleanup(func() {
		grpcSrv.Stop()
		<-grpcDone
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
		<-httpDone
	})

	ctrlAddr := grpcLis.Addr().String()
	metricsAddr := httpLis.Addr().String()
	ctx := context.Background()

	runCLIAtClock := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		app := NewApp()
		app.Stdout = &stdout
		app.Stderr = &stderr
		app.Now = clockNow
		code := app.Run(ctx, args)
		return code, stdout.String(), stderr.String()
	}

	// 1. Configure AoC session cookie and open Issue #1 (2015 Day 1 Part 1).
	code, stdout, stderr := runCLIWithStdin(ctx, validSession+"\n", "--addr", ctrlAddr, "cookie", "-")
	if code != 0 {
		t.Fatalf("cookie exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Session Status: valid") {
		t.Fatalf("unexpected cookie stdout:\n%s", stdout)
	}

	code, stdout, stderr = runCLIAtClock("--addr", ctrlAddr, "next")
	if code != 0 {
		t.Fatalf("aocctl next exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Action: created") || !strings.Contains(stdout, "Issue: #1") {
		t.Fatalf("unexpected aocctl next stdout:\n%s", stdout)
	}

	// 2. Runtime error retry: 0 AoC submits, seraphine-adventofcode-agentic-solve re-applied, status shows runtime=1/2.
	if err := ghFake.RemoveLabel(ctx, 1, reconciler.DefaultSolverLabel); err != nil {
		t.Fatalf("RemoveLabel(#1) error = %v", err)
	}
	tracker.Register("v1.0.1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	solverFake.SetSolveError(status.Error(codes.Internal, "panic: index out of range"))

	if err := rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce (runtime_error) error = %v", err)
	}
	if got := day1SubmitPosts.Load(); got != 0 {
		t.Fatalf("day 1 submit POSTs after runtime_error = %d, want 0", got)
	}
	iss1, err := ghFake.GetIssue(ctx, 1)
	if err != nil {
		t.Fatalf("GetIssue(1) error = %v", err)
	}
	if iss1.State != github.IssueStateOpen || !slices.Contains(iss1.Labels, reconciler.DefaultSolverLabel) {
		t.Fatalf("issue #1 after runtime_error: state=%s labels=%v", iss1.State, iss1.Labels)
	}
	if len(iss1.Comments) != 1 {
		t.Fatalf("issue #1 comments after runtime_error = %d, want 1", len(iss1.Comments))
	}
	c1 := iss1.Comments[0].Body
	if !strings.Contains(c1, "runtime_error") || !strings.Contains(c1, "v1.0.1") || strings.Contains(c1, "(((()") {
		t.Fatalf("unexpected runtime_error diagnostic comment:\n%s", c1)
	}

	code, stdout, stderr = runCLIAtClock("--addr", ctrlAddr, "status")
	if code != 0 {
		t.Fatalf("status after runtime_error exit code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{
		"Active Issue: #1 (2015 Day 1 Part 1, phase=coding, age=0s, wrong=0/2, runtime=1/2, cycle=1)",
		"Stuck Puzzles: none",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("status after runtime_error missing %q:\n%s", want, stdout)
		}
	}

	// 3. Wrong answer retry (TOO_HIGH): 1 AoC submit, seraphine-adventofcode-agentic-solve re-applied, status shows wrong=1/2.
	if err := ghFake.RemoveLabel(ctx, 1, reconciler.DefaultSolverLabel); err != nil {
		t.Fatalf("RemoveLabel(#1) error = %v", err)
	}
	solverFake.SetSolveError(nil)
	tracker.Register("v1.0.2", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	solverFake.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{
		Answer:       "999",
		DurationMs:   15,
		BuildVersion: "v1.0.2",
	})

	if err := rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce (TOO_HIGH) error = %v", err)
	}
	if got := day1SubmitPosts.Load(); got != 1 {
		t.Fatalf("day 1 submit POSTs after TOO_HIGH = %d, want 1", got)
	}
	iss1, err = ghFake.GetIssue(ctx, 1)
	if err != nil {
		t.Fatalf("GetIssue(1) error = %v", err)
	}
	if iss1.State != github.IssueStateOpen || !slices.Contains(iss1.Labels, reconciler.DefaultSolverLabel) {
		t.Fatalf("issue #1 after TOO_HIGH: state=%s labels=%v", iss1.State, iss1.Labels)
	}
	if len(iss1.Comments) != 2 {
		t.Fatalf("issue #1 comments after TOO_HIGH = %d, want 2", len(iss1.Comments))
	}
	c2 := iss1.Comments[1].Body
	if !strings.Contains(c2, "wrong_answer_too_high") || !strings.Contains(c2, "< 999") {
		t.Fatalf("unexpected TOO_HIGH diagnostic comment:\n%s", c2)
	}

	code, stdout, stderr = runCLIAtClock("--addr", ctrlAddr, "status")
	if code != 0 {
		t.Fatalf("status after TOO_HIGH exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "wrong=1/2, runtime=1/2, cycle=1") {
		t.Fatalf("status after TOO_HIGH missing retry counts:\n%s", stdout)
	}

	// 4. Duplicate-answer guard + budget exhaustion -> parks Issue #1 and advances to Issue #2.
	advanceClock(2 * time.Minute)
	if err := ghFake.RemoveLabel(ctx, 1, reconciler.DefaultSolverLabel); err != nil {
		t.Fatalf("RemoveLabel(#1) error = %v", err)
	}
	tracker.Register("v1.0.3", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	solverFake.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{
		Answer:       "999",
		DurationMs:   11,
		BuildVersion: "v1.0.3",
	})

	if err := rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce (duplicate park) error = %v", err)
	}
	if got := day1SubmitPosts.Load(); got != 1 {
		t.Fatalf("day 1 submit POSTs after duplicate answer = %d, want 1 (0 extra submits)", got)
	}
	iss1, err = ghFake.GetIssue(ctx, 1)
	if err != nil {
		t.Fatalf("GetIssue(1) after park error = %v", err)
	}
	if iss1.State != github.IssueStateOpen {
		t.Fatalf("issue #1 state after park = %s, want open", iss1.State)
	}
	if slices.Contains(iss1.Labels, reconciler.DefaultSolverLabel) {
		t.Fatalf("parked issue #1 still carries %s: %v", reconciler.DefaultSolverLabel, iss1.Labels)
	}
	if !slices.Contains(iss1.Labels, reconciler.DefaultStuckLabel) || !slices.Contains(iss1.Labels, "failure:duplicate_answer") {
		t.Fatalf("parked issue #1 labels = %v, want stuck and failure:duplicate_answer", iss1.Labels)
	}
	if len(iss1.Comments) != 3 {
		t.Fatalf("issue #1 comments after park = %d, want 3", len(iss1.Comments))
	}
	c3 := iss1.Comments[2].Body
	if !strings.Contains(c3, "duplicate_answer") || !strings.Contains(c3, "aocctl unstick") {
		t.Fatalf("unexpected parked summary comment:\n%s", c3)
	}

	iss2, err := ghFake.GetIssue(ctx, 2)
	if err != nil {
		t.Fatalf("GetIssue(2) after park advance error = %v", err)
	}
	if iss2.State != github.IssueStateOpen || iss2.Title != "Solve 2015 Day 2 Part 1" || !slices.Contains(iss2.Labels, reconciler.DefaultSolverLabel) {
		t.Fatalf("unexpected issue #2 after park advance: %+v", iss2)
	}

	if metricsBody := scrapeMetrics(t, metricsAddr); !strings.Contains(metricsBody, `aoc_agentic_puzzles_stuck_total{reason="duplicate_answer"} 1`) {
		t.Fatalf("/metrics missing stuck gauge:\n%s", metricsBody)
	}

	// 5. aocctl status displays stuck puzzle and active Issue #2 retry counts.
	code, stdout, stderr = runCLIAtClock("--addr", ctrlAddr, "status")
	if code != 0 {
		t.Fatalf("status while parked exit code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{
		"Active Issue: #2 (2015 Day 2 Part 1, phase=coding, age=0s, wrong=0/2, runtime=0/2, cycle=1)",
		"Stuck Puzzles:\n  2015 Day 1 Part 1 (#1, reason=duplicate_answer)",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("status while parked missing %q:\n%s", want, stdout)
		}
	}

	// 6. aocctl unstick unparks 2015 Day 1 Part 1 without disturbing active Issue #2.
	code, stdout, stderr = runCLIAtClock("--addr", ctrlAddr, "unstick", "--year", "2015", "--day", "1", "--part", "1")
	if code != 0 {
		t.Fatalf("aocctl unstick exit code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{
		"Unstuck: 2015 Day 1 Part 1",
		"Issue: #1",
		"Previous Reason: duplicate_answer",
		"Remaining Stuck: 0",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("aocctl unstick stdout missing %q:\n%s", want, stdout)
		}
	}

	code, stdout, stderr = runCLIAtClock("--addr", ctrlAddr, "status")
	if code != 0 {
		t.Fatalf("status after unstick exit code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{
		"Active Issue: #2 (2015 Day 2 Part 1, phase=coding, age=0s, wrong=0/2, runtime=0/2, cycle=1)",
		"Stuck Puzzles: none",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("status after unstick missing %q:\n%s", want, stdout)
		}
	}
	if metricsBody := scrapeMetrics(t, metricsAddr); strings.Contains(metricsBody, `aoc_agentic_puzzles_stuck_total{reason="duplicate_answer"}`) {
		t.Fatalf("/metrics still contains unstuck series:\n%s", metricsBody)
	}

	// 7. Solving Issue #2 closes parked Issue #1 and opens fresh Cycle 2 Issue #3.
	if err := ghFake.RemoveLabel(ctx, 2, reconciler.DefaultSolverLabel); err != nil {
		t.Fatalf("RemoveLabel(#2) error = %v", err)
	}
	tracker.Register("v1.0.4", []*pb.PuzzleKey{
		{Year: 2015, Day: 1, Part: 1},
		{Year: 2015, Day: 2, Part: 1},
	})
	solverFake.SetSolveResponse(2015, 2, 1, &pb.SolveResponse{
		Answer:       "58",
		DurationMs:   8,
		BuildVersion: "v1.0.4",
	})

	if err := rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce (Day 2 Part 1 solve) error = %v", err)
	}
	if got := day2SubmitPosts.Load(); got != 1 {
		t.Fatalf("day 2 submit POSTs = %d, want 1", got)
	}
	iss2After, err := ghFake.GetIssue(ctx, 2)
	if err != nil {
		t.Fatalf("GetIssue(2) after solve error = %v", err)
	}
	if iss2After.State != github.IssueStateClosed {
		t.Fatalf("issue #2 state = %s, want closed", iss2After.State)
	}

	iss1ClosedPrior, err := ghFake.GetIssue(ctx, 1)
	if err != nil {
		t.Fatalf("GetIssue(1) after clean-slate cycle 2 error = %v", err)
	}
	if iss1ClosedPrior.State != github.IssueStateClosed {
		t.Fatalf("prior parked issue #1 state = %s, want closed", iss1ClosedPrior.State)
	}
	if !slices.Contains(iss1ClosedPrior.Labels, reconciler.DefaultStuckLabel) || !slices.Contains(iss1ClosedPrior.Labels, "failure:duplicate_answer") {
		t.Fatalf("prior issue #1 lost stuck/failure labels: %v", iss1ClosedPrior.Labels)
	}
	if len(iss1ClosedPrior.Comments) != 5 {
		t.Fatalf("prior issue #1 comments = %d, want 5", len(iss1ClosedPrior.Comments))
	}
	if !strings.Contains(iss1ClosedPrior.Comments[3].Body, "Cycle `2`") || !strings.Contains(iss1ClosedPrior.Comments[3].Body, "closing this prior cycle issue") {
		t.Fatalf("prior issue #1 missing cycle transition comment:\n%s", iss1ClosedPrior.Comments[3].Body)
	}
	if !strings.Contains(iss1ClosedPrior.Comments[4].Body, "#3") {
		t.Fatalf("prior issue #1 missing cross-link comment to #3:\n%s", iss1ClosedPrior.Comments[4].Body)
	}

	iss3Cycle2, err := ghFake.GetIssue(ctx, 3)
	if err != nil {
		t.Fatalf("GetIssue(3) after clean-slate cycle 2 error = %v", err)
	}
	if iss3Cycle2.State != github.IssueStateOpen || iss3Cycle2.Title != "Solve 2015 Day 1 Part 1" {
		t.Fatalf("fresh issue #3 unexpected: state=%s title=%q", iss3Cycle2.State, iss3Cycle2.Title)
	}
	if !slices.Contains(iss3Cycle2.Labels, reconciler.DefaultSolverLabel) {
		t.Fatalf("fresh issue #3 missing %s: %v", reconciler.DefaultSolverLabel, iss3Cycle2.Labels)
	}
	if !strings.Contains(iss3Cycle2.Body, "Clean-Slate Retry Cycle 2") ||
		!strings.Contains(iss3Cycle2.Body, "wrong answers `0/8`, runtime/timeout `0/5`") {
		t.Fatalf("fresh issue #3 missing clean-slate cycle 2 body:\n%s", iss3Cycle2.Body)
	}

	code, stdout, stderr = runCLIAtClock("--addr", ctrlAddr, "status")
	if code != 0 {
		t.Fatalf("status after clean-slate cycle 2 exit code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Active Issue: #3 (2015 Day 1 Part 1, phase=coding, age=0s, wrong=0/8, runtime=0/5, cycle=2)") {
		t.Fatalf("status after clean-slate cycle 2 missing cycle=2 active issue:\n%s", stdout)
	}

	// 8. Verified CORRECT solve closes Issue #3 and opens Issue #4 (2015 Day 1 Part 2).
	advanceClock(time.Second)
	if err := ghFake.RemoveLabel(ctx, 3, reconciler.DefaultSolverLabel); err != nil {
		t.Fatalf("RemoveLabel(#3) before final solve error = %v", err)
	}
	tracker.Register("v1.0.5", []*pb.PuzzleKey{
		{Year: 2015, Day: 1, Part: 1},
		{Year: 2015, Day: 2, Part: 1},
	})
	solverFake.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{
		Answer:       "232",
		DurationMs:   9,
		BuildVersion: "v1.0.5",
	})

	if err := rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce (Day 1 Part 1 verified solve) error = %v", err)
	}
	if got := day1SubmitPosts.Load(); got != 2 {
		t.Fatalf("day 1 submit POSTs after verified solve = %d, want 2", got)
	}
	iss3Closed, err := ghFake.GetIssue(ctx, 3)
	if err != nil {
		t.Fatalf("GetIssue(3) after final solve error = %v", err)
	}
	if iss3Closed.State != github.IssueStateClosed {
		t.Fatalf("issue #3 state after verified solve = %s, want closed", iss3Closed.State)
	}
	if len(iss3Closed.Comments) != 1 || !strings.Contains(iss3Closed.Comments[0].Body, "v1.0.5") {
		t.Fatalf("issue #3 missing final verified comment: %+v", iss3Closed.Comments)
	}

	openFinal, err := ghFake.ListOpenIssues(ctx)
	if err != nil {
		t.Fatalf("ListOpenIssues() after final solve error = %v", err)
	}
	if len(openFinal) != 1 || openFinal[0].Number != 4 || openFinal[0].Title != "Solve 2015 Day 1 Part 2" {
		t.Fatalf("unexpected open issues after final solve: %+v", openFinal)
	}
	if !slices.Contains(openFinal[0].Labels, reconciler.DefaultSolverLabel) {
		t.Fatalf("issue #4 missing %s: %v", reconciler.DefaultSolverLabel, openFinal[0].Labels)
	}
}
