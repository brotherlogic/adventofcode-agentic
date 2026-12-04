package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

func TestParseConfigDefaults(t *testing.T) {
	cfg, err := parseConfig(nil)
	if err != nil {
		t.Fatalf("parseConfig(nil) error = %v", err)
	}
	if cfg.grpcAddr != ":50051" {
		t.Fatalf("grpcAddr = %q, want :50051", cfg.grpcAddr)
	}
	if cfg.metricsAddr != ":8081" {
		t.Fatalf("metricsAddr = %q, want :8081", cfg.metricsAddr)
	}
	if cfg.solverAddr != "solver:50052" {
		t.Fatalf("solverAddr = %q, want solver:50052", cfg.solverAddr)
	}
	if cfg.stalenessThreshold != 90*time.Second {
		t.Fatalf("stalenessThreshold = %v, want 90s", cfg.stalenessThreshold)
	}
	if cfg.solveTimeout != 60*time.Second {
		t.Fatalf("solveTimeout = %v, want 60s", cfg.solveTimeout)
	}
	if cfg.maxMsgBytes != 16777216 {
		t.Fatalf("maxMsgBytes = %d, want 16777216", cfg.maxMsgBytes)
	}
}

func TestRun_StartsServesAndShutsDownGracefully(t *testing.T) {
	cfg, err := parseConfig([]string{
		"--grpc-addr=127.0.0.1:0",
		"--metrics-addr=127.0.0.1:0",
		"--solver-addr=127.0.0.1:1",
	})
	if err != nil {
		t.Fatalf("parseConfig() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	type addrs struct {
		grpc    string
		metrics string
	}
	readyCh := make(chan addrs, 1)
	errCh := make(chan error, 1)

	go func() {
		errCh <- run(ctx, cfg, func(grpcAddr, metricsAddr string) {
			readyCh <- addrs{grpc: grpcAddr, metrics: metricsAddr}
		})
	}()

	var bound addrs
	select {
	case bound = <-readyCh:
	case runErr := <-errCh:
		t.Fatalf("run() exited prematurely: %v", runErr)
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for controller startup")
	}

	httpClient := &http.Client{Timeout: 3 * time.Second}
	defer httpClient.CloseIdleConnections()

	// Verify /healthz returns 200 OK.
	healthResp, err := httpClient.Get("http://" + bound.metrics + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz error = %v", err)
	}
	_ = healthResp.Body.Close()
	if healthResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200", healthResp.StatusCode)
	}

	// Verify /metrics returns 200 OK with expected cold-start metrics.
	metricsResp, err := httpClient.Get("http://" + bound.metrics + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics error = %v", err)
	}
	metricsBody, err := io.ReadAll(metricsResp.Body)
	_ = metricsResp.Body.Close()
	if err != nil {
		t.Fatalf("reading /metrics body error = %v", err)
	}
	if metricsResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /metrics status = %d, want 200", metricsResp.StatusCode)
	}
	for _, want := range []string{"aoc_agentic_controller_info", "aoc_agentic_solver_registered 0"} {
		if !strings.Contains(string(metricsBody), want) {
			t.Fatalf("/metrics missing %q in:\n%s", want, string(metricsBody))
		}
	}

	// Verify gRPC ControllerService.GetStatus succeeds on cold start.
	conn, err := grpc.NewClient(bound.grpc, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("grpc.NewClient() error = %v", err)
	}

	client := pb.NewControllerServiceClient(conn)
	callCtx, callCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer callCancel()

	statusResp, err := client.GetStatus(callCtx, &pb.GetStatusRequest{})
	if err != nil {
		_ = conn.Close()
		t.Fatalf("GetStatus() RPC error = %v", err)
	}
	if statusResp.GetSolver().GetRegistered() {
		_ = conn.Close()
		t.Fatalf("GetStatus().Solver.Registered = true, want false")
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("conn.Close() error = %v", err)
	}
	httpClient.CloseIdleConnections()

	// Trigger graceful shutdown and verify run() exits cleanly.
	cancel()
	select {
	case runErr := <-errCh:
		if runErr != nil {
			t.Fatalf("run() returned error on shutdown: %v", runErr)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for graceful shutdown")
	}
}
