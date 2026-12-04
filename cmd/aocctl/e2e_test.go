package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	controllerserver "github.com/brotherlogic/adventofcode-agentic/controller/server"
	"github.com/brotherlogic/adventofcode-agentic/controller/solverclient"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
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
	var stdout, stderr bytes.Buffer
	app := NewApp()
	app.Stdout = &stdout
	app.Stderr = &stderr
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
