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
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	"github.com/brotherlogic/adventofcode-agentic/controller/github"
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
	code, _, stderr = runCLI(context.Background(), "--addr", ctrlAddr, "solve", "--year", "2024", "--day", "1", "--part", "1")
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
