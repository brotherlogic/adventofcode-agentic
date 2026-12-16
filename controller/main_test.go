package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	"github.com/brotherlogic/adventofcode-agentic/controller/github"
	"github.com/brotherlogic/adventofcode-agentic/controller/reconciler"
	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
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
	if cfg.webAddr != ":8080" {
		t.Fatalf("webAddr = %q, want :8080", cfg.webAddr)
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
	if cfg.aocBaseURL != aoc.DefaultBaseURL {
		t.Fatalf("aocBaseURL = %q, want %q", cfg.aocBaseURL, aoc.DefaultBaseURL)
	}
	if cfg.aocContact != aoc.DefaultContact {
		t.Fatalf("aocContact = %q, want %q", cfg.aocContact, aoc.DefaultContact)
	}
	if cfg.aocMinInterval != aoc.DefaultMinInterval {
		t.Fatalf("aocMinInterval = %v, want %v", cfg.aocMinInterval, aoc.DefaultMinInterval)
	}
	if cfg.githubOwner != "brotherlogic" {
		t.Fatalf("githubOwner = %q, want brotherlogic", cfg.githubOwner)
	}
	if cfg.githubRepo != "adventofcode-agentic" {
		t.Fatalf("githubRepo = %q, want adventofcode-agentic", cfg.githubRepo)
	}
	if cfg.githubCaller != "adventofcode-agentic-controller" {
		t.Fatalf("githubCaller = %q, want adventofcode-agentic-controller", cfg.githubCaller)
	}
	if !cfg.dryRunSubmit {
		t.Fatalf("dryRunSubmit = %v, want true", cfg.dryRunSubmit)
	}
	if cfg.reconcileInterval != reconciler.DefaultReconcileInterval {
		t.Fatalf("reconcileInterval = %v, want %v", cfg.reconcileInterval, reconciler.DefaultReconcileInterval)
	}
	if cfg.maxWrongAnswerRetries != reconciler.DefaultMaxWrongAnswerRetries {
		t.Fatalf("maxWrongAnswerRetries = %d, want %d", cfg.maxWrongAnswerRetries, reconciler.DefaultMaxWrongAnswerRetries)
	}
	if cfg.maxWrongAnswerRetries != 5 {
		t.Fatalf("maxWrongAnswerRetries = %d, want 5", cfg.maxWrongAnswerRetries)
	}
	if cfg.maxRuntimeRetries != reconciler.DefaultMaxRuntimeRetries {
		t.Fatalf("maxRuntimeRetries = %d, want %d", cfg.maxRuntimeRetries, reconciler.DefaultMaxRuntimeRetries)
	}
	if cfg.maxRuntimeRetries != 3 {
		t.Fatalf("maxRuntimeRetries = %d, want 3", cfg.maxRuntimeRetries)
	}
	if cfg.cycle2MaxWrongAnswerRetries != reconciler.DefaultCycle2MaxWrongAnswerRetries {
		t.Fatalf("cycle2MaxWrongAnswerRetries = %d, want %d", cfg.cycle2MaxWrongAnswerRetries, reconciler.DefaultCycle2MaxWrongAnswerRetries)
	}
	if cfg.cycle2MaxWrongAnswerRetries != 8 {
		t.Fatalf("cycle2MaxWrongAnswerRetries = %d, want 8", cfg.cycle2MaxWrongAnswerRetries)
	}
	if cfg.cycle2MaxRuntimeRetries != reconciler.DefaultCycle2MaxRuntimeRetries {
		t.Fatalf("cycle2MaxRuntimeRetries = %d, want %d", cfg.cycle2MaxRuntimeRetries, reconciler.DefaultCycle2MaxRuntimeRetries)
	}
	if cfg.cycle2MaxRuntimeRetries != 5 {
		t.Fatalf("cycle2MaxRuntimeRetries = %d, want 5", cfg.cycle2MaxRuntimeRetries)
	}
	if cfg.cycle3MaxWrongAnswerRetries != reconciler.DefaultCycle3MaxWrongAnswerRetries {
		t.Fatalf("cycle3MaxWrongAnswerRetries = %d, want %d", cfg.cycle3MaxWrongAnswerRetries, reconciler.DefaultCycle3MaxWrongAnswerRetries)
	}
	if cfg.cycle3MaxWrongAnswerRetries != 10 {
		t.Fatalf("cycle3MaxWrongAnswerRetries = %d, want 10", cfg.cycle3MaxWrongAnswerRetries)
	}
	if cfg.cycle3MaxRuntimeRetries != reconciler.DefaultCycle3MaxRuntimeRetries {
		t.Fatalf("cycle3MaxRuntimeRetries = %d, want %d", cfg.cycle3MaxRuntimeRetries, reconciler.DefaultCycle3MaxRuntimeRetries)
	}
	if cfg.cycle3MaxRuntimeRetries != 6 {
		t.Fatalf("cycle3MaxRuntimeRetries = %d, want 6", cfg.cycle3MaxRuntimeRetries)
	}
	if cfg.maxAutoCycles != reconciler.DefaultMaxAutoCycles {
		t.Fatalf("maxAutoCycles = %d, want %d", cfg.maxAutoCycles, reconciler.DefaultMaxAutoCycles)
	}
	if cfg.maxAutoCycles != 3 {
		t.Fatalf("maxAutoCycles = %d, want 3", cfg.maxAutoCycles)
	}
	if cfg.autoRetryCooldown != reconciler.DefaultAutoRetryCooldown {
		t.Fatalf("autoRetryCooldown = %v, want %v", cfg.autoRetryCooldown, reconciler.DefaultAutoRetryCooldown)
	}
	if cfg.autoRetryCooldown != time.Hour {
		t.Fatalf("autoRetryCooldown = %v, want 1h", cfg.autoRetryCooldown)
	}
	if cfg.solverLabel != reconciler.DefaultSolverLabel {
		t.Fatalf("solverLabel = %q, want %q", cfg.solverLabel, reconciler.DefaultSolverLabel)
	}
	if cfg.solverLabel != "seraphine-adventofcode-agentic-solve" {
		t.Fatalf("solverLabel = %q, want seraphine-adventofcode-agentic-solve", cfg.solverLabel)
	}
	if cfg.orphanSweepInterval != reconciler.DefaultOrphanSweepInterval {
		t.Fatalf("orphanSweepInterval = %v, want %v", cfg.orphanSweepInterval, reconciler.DefaultOrphanSweepInterval)
	}
	if cfg.orphanSweepInterval != 5*time.Minute {
		t.Fatalf("orphanSweepInterval = %v, want 5m", cfg.orphanSweepInterval)
	}
	if cfg.staleIssueThreshold != reconciler.DefaultStaleIssueThreshold {
		t.Fatalf("staleIssueThreshold = %v, want %v", cfg.staleIssueThreshold, reconciler.DefaultStaleIssueThreshold)
	}
	if cfg.staleIssueThreshold != time.Hour {
		t.Fatalf("staleIssueThreshold = %v, want 1h", cfg.staleIssueThreshold)
	}
	if cfg.orphanHoldLabels == nil {
		t.Fatalf("orphanHoldLabels = nil, want non-nil default slice")
	}
	if !slices.Equal(cfg.orphanHoldLabels, reconciler.DefaultHoldLabels()) {
		t.Fatalf("orphanHoldLabels = %v, want %v", cfg.orphanHoldLabels, reconciler.DefaultHoldLabels())
	}
}

func TestParseConfigValidation(t *testing.T) {
	cfg, err := parseConfig([]string{
		"--web-addr=127.0.0.1:9090",
		"--aoc-base-url=http://127.0.0.1:8888",
		"--aoc-contact=ops@example.com",
		"--aoc-min-interval=2s",
		"--github-owner=myorg",
		"--github-repo=myrepo",
		"--github-caller=mycaller",
		"--dry-run-submit=false",
		"--reconcile-interval=5s",
		"--max-wrong-answer-retries=7",
		"--max-runtime-retries=4",
		"--cycle2-max-wrong-answer-retries=9",
		"--cycle2-max-runtime-retries=6",
		"--cycle3-max-wrong-answer-retries=12",
		"--cycle3-max-runtime-retries=7",
		"--max-auto-cycles=4",
		"--auto-retry-cooldown=30m",
		"--solver-label=custom-solve",
		"--orphan-sweep-interval=2m",
		"--stale-issue-threshold=30m",
		"--orphan-hold-labels= custom-hold-1 , , custom-hold-2 ",
	})
	if err != nil {
		t.Fatalf("parseConfig(valid overrides) error = %v", err)
	}
	if cfg.webAddr != "127.0.0.1:9090" || cfg.aocBaseURL != "http://127.0.0.1:8888" || cfg.aocContact != "ops@example.com" ||
		cfg.aocMinInterval != 2*time.Second || cfg.githubOwner != "myorg" ||
		cfg.githubRepo != "myrepo" || cfg.githubCaller != "mycaller" ||
		cfg.dryRunSubmit || cfg.reconcileInterval != 5*time.Second ||
		cfg.maxWrongAnswerRetries != 7 || cfg.maxRuntimeRetries != 4 ||
		cfg.cycle2MaxWrongAnswerRetries != 9 || cfg.cycle2MaxRuntimeRetries != 6 ||
		cfg.cycle3MaxWrongAnswerRetries != 12 || cfg.cycle3MaxRuntimeRetries != 7 ||
		cfg.maxAutoCycles != 4 || cfg.autoRetryCooldown != 30*time.Minute ||
		cfg.solverLabel != "custom-solve" ||
		cfg.orphanSweepInterval != 2*time.Minute ||
		cfg.staleIssueThreshold != 30*time.Minute ||
		cfg.orphanHoldLabels == nil ||
		!slices.Equal(cfg.orphanHoldLabels, []string{"custom-hold-1", "custom-hold-2"}) {
		t.Fatalf("unexpected overridden config: %+v", cfg)
	}

	emptyHoldCfg, err := parseConfig([]string{"--orphan-hold-labels="})
	if err != nil {
		t.Fatalf("parseConfig(--orphan-hold-labels=) error = %v", err)
	}
	if emptyHoldCfg.orphanHoldLabels == nil || len(emptyHoldCfg.orphanHoldLabels) != 0 {
		t.Fatalf("orphanHoldLabels = %#v, want non-nil empty slice", emptyHoldCfg.orphanHoldLabels)
	}

	blankHoldCfg, err := parseConfig([]string{"--orphan-hold-labels= , , "})
	if err != nil {
		t.Fatalf("parseConfig(--orphan-hold-labels= , , ) error = %v", err)
	}
	if blankHoldCfg.orphanHoldLabels == nil || len(blankHoldCfg.orphanHoldLabels) != 0 {
		t.Fatalf("orphanHoldLabels = %#v, want non-nil empty slice", blankHoldCfg.orphanHoldLabels)
	}

	disabledAutoCfg, err := parseConfig([]string{"--max-auto-cycles=1"})
	if err != nil {
		t.Fatalf("parseConfig(--max-auto-cycles=1) error = %v", err)
	}
	if disabledAutoCfg.maxAutoCycles != 1 {
		t.Fatalf("maxAutoCycles = %d, want 1", disabledAutoCfg.maxAutoCycles)
	}

	badArgs := [][]string{
		{"--web-addr="},
		{"--web-addr=   "},
		{"--aoc-base-url=   "},
		{"--aoc-contact="},
		{"--aoc-min-interval=0s"},
		{"--aoc-min-interval=-1s"},
		{"--github-owner="},
		{"--github-repo=   "},
		{"--github-caller="},
		{"--reconcile-interval=0s"},
		{"--reconcile-interval=-1s"},
		{"--max-wrong-answer-retries=0"},
		{"--max-wrong-answer-retries=-1"},
		{"--max-runtime-retries=0"},
		{"--max-runtime-retries=-2"},
		{"--cycle2-max-wrong-answer-retries=0"},
		{"--cycle2-max-wrong-answer-retries=-1"},
		{"--cycle2-max-runtime-retries=0"},
		{"--cycle2-max-runtime-retries=-1"},
		{"--cycle3-max-wrong-answer-retries=0"},
		{"--cycle3-max-wrong-answer-retries=-1"},
		{"--cycle3-max-runtime-retries=0"},
		{"--cycle3-max-runtime-retries=-1"},
		{"--max-auto-cycles=0"},
		{"--max-auto-cycles=-1"},
		{"--auto-retry-cooldown=0s"},
		{"--auto-retry-cooldown=-1m"},
		{"--solver-label="},
		{"--solver-label=   "},
		{"--orphan-sweep-interval=0s"},
		{"--orphan-sweep-interval=-1s"},
		{"--stale-issue-threshold=0s"},
		{"--stale-issue-threshold=-1m"},
	}
	for _, args := range badArgs {
		if _, err := parseConfig(args); err == nil {
			t.Fatalf("parseConfig(%v) succeeded, want validation error", args)
		}
	}
	if _, err := parseConfig([]string{"--web-addr=   "}); err == nil || !strings.Contains(err.Error(), "--web-addr must not be empty") {
		t.Fatalf("parseConfig(--web-addr=   ) err = %v, want --web-addr must not be empty", err)
	}
}

type unreachableStore struct {
	delay time.Duration
}

func (u unreachableStore) waitAndFail(ctx context.Context) error {
	if u.delay > 0 {
		timer := time.NewTimer(u.delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	return errors.New("pstore connection refused")
}

func (u unreachableStore) Read(ctx context.Context, _ string) ([]byte, error) {
	return nil, u.waitAndFail(ctx)
}

func (u unreachableStore) Write(context.Context, string, []byte) error {
	return errors.New("pstore connection refused")
}

func (u unreachableStore) Delete(context.Context, string) error {
	return errors.New("pstore connection refused")
}

func (u unreachableStore) GetKeys(ctx context.Context, _ string) ([]string, error) {
	return nil, u.waitAndFail(ctx)
}

func TestRun_ResilientStartupWhenPStoreUnreachable(t *testing.T) {
	for _, tc := range []struct {
		name           string
		store          unreachableStore
		hydrateTimeout time.Duration
	}{
		{
			name:           "immediate_pstore_error",
			store:          unreachableStore{},
			hydrateTimeout: time.Second,
		},
		{
			name:           "slow_pstore_hits_hydration_timeout",
			store:          unreachableStore{delay: 120 * time.Millisecond},
			hydrateTimeout: 40 * time.Millisecond,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := parseConfig([]string{
				"--grpc-addr=127.0.0.1:0",
				"--metrics-addr=127.0.0.1:0",
				"--web-addr=127.0.0.1:0",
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
				web     string
			}
			readyCh := make(chan addrs, 1)
			errCh := make(chan error, 1)

			go func() {
				errCh <- runWithDeps(ctx, cfg, runDeps{
					store:          tc.store,
					gh:             github.NewFakeClient(),
					hydrateTimeout: tc.hydrateTimeout,
				}, func(grpcAddr, metricsAddr, webAddr string) {
					readyCh <- addrs{grpc: grpcAddr, metrics: metricsAddr, web: webAddr}
				})
			}()

			var bound addrs
			select {
			case bound = <-readyCh:
			case runErr := <-errCh:
				t.Fatalf("runWithDeps() exited prematurely: %v", runErr)
			case <-time.After(3 * time.Second):
				t.Fatalf("timed out waiting for resilient controller startup")
			}

			httpClient := &http.Client{Timeout: 3 * time.Second}
			defer httpClient.CloseIdleConnections()

			hResp, err := httpClient.Get("http://" + bound.metrics + "/healthz")
			if err != nil {
				t.Fatalf("GET /healthz error = %v", err)
			}
			_ = hResp.Body.Close()
			if hResp.StatusCode != http.StatusOK {
				t.Fatalf("GET /healthz status = %d, want 200", hResp.StatusCode)
			}

			mResp, err := httpClient.Get("http://" + bound.metrics + "/metrics")
			if err != nil {
				t.Fatalf("GET /metrics error = %v", err)
			}
			mBody, _ := io.ReadAll(mResp.Body)
			_ = mResp.Body.Close()
			if mResp.StatusCode != http.StatusOK {
				t.Fatalf("GET /metrics status = %d, want 200", mResp.StatusCode)
			}
			if !strings.Contains(string(mBody), "aoc_agentic_session_valid 0") {
				t.Fatalf("/metrics missing aoc_agentic_session_valid 0:\n%s", string(mBody))
			}

			conn, err := grpc.NewClient(bound.grpc, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				t.Fatalf("grpc.NewClient() error = %v", err)
			}
			client := pb.NewControllerServiceClient(conn)
			callCtx, callCancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer callCancel()

			if _, err := client.RegisterSolver(callCtx, &pb.RegisterSolverRequest{
				BuildVersion: "v0.1.0",
				Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
			}); err != nil {
				_ = conn.Close()
				t.Fatalf("RegisterSolver() error = %v", err)
			}

			stResp, err := client.GetStatus(callCtx, &pb.GetStatusRequest{})
			if err != nil {
				_ = conn.Close()
				t.Fatalf("GetStatus() error = %v", err)
			}
			if !stResp.GetSolver().GetRegistered() {
				_ = conn.Close()
				t.Fatalf("expected registered solver even when pstore unreachable")
			}
			if stResp.GetSession().GetState() != pb.SessionState_SESSION_STATE_UNCONFIGURED {
				_ = conn.Close()
				t.Fatalf("Session.State = %v, want UNCONFIGURED", stResp.GetSession().GetState())
			}
			if stResp.GetNextPuzzle().GetReason() != "storage_unavailable" {
				_ = conn.Close()
				t.Fatalf("NextPuzzle.Reason = %q, want storage_unavailable", stResp.GetNextPuzzle().GetReason())
			}
			_ = conn.Close()
			httpClient.CloseIdleConnections()

			cancel()
			select {
			case runErr := <-errCh:
				if runErr != nil {
					t.Fatalf("runWithDeps() returned error on shutdown: %v", runErr)
				}
			case <-time.After(3 * time.Second):
				t.Fatalf("timed out waiting for shutdown")
			}
		})
	}
}

func TestRun_StartsServesAndShutsDownGracefully(t *testing.T) {
	cfg, err := parseConfig([]string{
		"--grpc-addr=127.0.0.1:0",
		"--metrics-addr=127.0.0.1:0",
		"--web-addr=127.0.0.1:0",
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
		web     string
	}
	readyCh := make(chan addrs, 1)
	errCh := make(chan error, 1)

	go func() {
		errCh <- run(ctx, cfg, func(grpcAddr, metricsAddr, webAddr string) {
			readyCh <- addrs{grpc: grpcAddr, metrics: metricsAddr, web: webAddr}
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

	if bound.web == "" || bound.web == bound.metrics || bound.web == bound.grpc {
		t.Fatalf("expected distinct bound web address, got %+v", bound)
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

	// Verify web port serves / and /api/summary with 200 OK and no-store caching.
	webRootResp, err := httpClient.Get("http://" + bound.web + "/")
	if err != nil {
		t.Fatalf("GET web / error = %v", err)
	}
	webRootBody, err := io.ReadAll(webRootResp.Body)
	_ = webRootResp.Body.Close()
	if err != nil {
		t.Fatalf("reading web / body error = %v", err)
	}
	if webRootResp.StatusCode != http.StatusOK {
		t.Fatalf("GET web / status = %d, want 200", webRootResp.StatusCode)
	}
	if got := webRootResp.Header.Get("Cache-Control"); got != "no-store" {
		t.Fatalf("GET web / Cache-Control = %q, want no-store", got)
	}
	if len(webRootBody) == 0 {
		t.Fatalf("GET web / returned empty body")
	}

	apiSummaryResp, err := httpClient.Get("http://" + bound.web + "/api/summary")
	if err != nil {
		t.Fatalf("GET web /api/summary error = %v", err)
	}
	apiSummaryBody, err := io.ReadAll(apiSummaryResp.Body)
	_ = apiSummaryResp.Body.Close()
	if err != nil {
		t.Fatalf("reading web /api/summary body error = %v", err)
	}
	if apiSummaryResp.StatusCode != http.StatusOK {
		t.Fatalf("GET web /api/summary status = %d, want 200", apiSummaryResp.StatusCode)
	}
	var summaryPayload map[string]any
	if err := json.Unmarshal(apiSummaryBody, &summaryPayload); err != nil {
		t.Fatalf("unmarshaling /api/summary JSON: %v\nbody=%s", err, string(apiSummaryBody))
	}
	if _, ok := summaryPayload["controller_build_version"]; !ok {
		t.Fatalf("/api/summary missing controller_build_version: %v", summaryPayload)
	}
	if _, ok := summaryPayload["overall"]; !ok {
		t.Fatalf("/api/summary missing overall: %v", summaryPayload)
	}

	// Verify port isolation between metrics and web listeners.
	webMetricsResp, err := httpClient.Get("http://" + bound.web + "/metrics")
	if err != nil {
		t.Fatalf("GET web /metrics error = %v", err)
	}
	_ = webMetricsResp.Body.Close()
	if webMetricsResp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET web /metrics status = %d, want 404", webMetricsResp.StatusCode)
	}

	for _, metricsPath := range []string{"/", "/api/summary"} {
		isolatedResp, err := httpClient.Get("http://" + bound.metrics + metricsPath)
		if err != nil {
			t.Fatalf("GET metrics %s error = %v", metricsPath, err)
		}
		_ = isolatedResp.Body.Close()
		if isolatedResp.StatusCode != http.StatusNotFound {
			t.Fatalf("GET metrics %s status = %d, want 404", metricsPath, isolatedResp.StatusCode)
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

func TestRun_ReconcilerLifecycleAndGracefulShutdown(t *testing.T) {
	cfg, err := parseConfig([]string{
		"--grpc-addr=127.0.0.1:0",
		"--metrics-addr=127.0.0.1:0",
		"--web-addr=127.0.0.1:0",
		"--solver-addr=127.0.0.1:1",
		"--dry-run-submit=true",
		"--reconcile-interval=20ms",
	})
	if err != nil {
		t.Fatalf("parseConfig() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	type addrs struct {
		grpc    string
		metrics string
		web     string
	}
	readyCh := make(chan addrs, 1)
	errCh := make(chan error, 1)

	go func() {
		errCh <- runWithDeps(ctx, cfg, runDeps{
			store:          store.NewMemoryStore(),
			gh:             github.NewFakeClient(),
			hydrateTimeout: time.Second,
		}, func(grpcAddr, metricsAddr, webAddr string) {
			readyCh <- addrs{grpc: grpcAddr, metrics: metricsAddr, web: webAddr}
		})
	}()

	var bound addrs
	select {
	case bound = <-readyCh:
	case runErr := <-errCh:
		t.Fatalf("runWithDeps() exited prematurely: %v", runErr)
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for controller startup")
	}

	httpClient := &http.Client{Timeout: 3 * time.Second}
	defer httpClient.CloseIdleConnections()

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
	if !strings.Contains(string(metricsBody), "aoc_agentic_active_issue_age_seconds 0") {
		t.Fatalf("/metrics missing aoc_agentic_active_issue_age_seconds 0:\n%s", string(metricsBody))
	}

	conn, err := grpc.NewClient(bound.grpc, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("grpc.NewClient() error = %v", err)
	}
	client := pb.NewControllerServiceClient(conn)
	callCtx, callCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer callCancel()

	stResp, err := client.GetStatus(callCtx, &pb.GetStatusRequest{})
	if err != nil {
		_ = conn.Close()
		t.Fatalf("GetStatus() error = %v", err)
	}
	if !stResp.GetDryRunSubmit() {
		_ = conn.Close()
		t.Fatalf("GetStatus().DryRunSubmit = false, want true")
	}
	if stResp.GetActiveIssue() == nil || stResp.GetActiveIssue().GetHasActive() {
		_ = conn.Close()
		t.Fatalf("GetStatus().ActiveIssue = %+v, want non-nil inactive", stResp.GetActiveIssue())
	}

	_, err = client.PostNextProblem(callCtx, &pb.PostNextProblemRequest{})
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.FailedPrecondition {
		_ = conn.Close()
		t.Fatalf("PostNextProblem() err = %v, want FailedPrecondition (session unconfigured)", err)
	}

	_, err = client.UnstickPuzzle(callCtx, &pb.UnstickPuzzleRequest{
		Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
	})
	st, ok = status.FromError(err)
	if !ok || st.Code() != codes.FailedPrecondition {
		_ = conn.Close()
		t.Fatalf("UnstickPuzzle() err = %v, want FailedPrecondition (not stuck)", err)
	}

	_ = conn.Close()
	httpClient.CloseIdleConnections()

	// Allow periodic reconciler ticks to execute under -race before canceling.
	time.Sleep(60 * time.Millisecond)

	cancel()
	select {
	case runErr := <-errCh:
		if runErr != nil {
			t.Fatalf("runWithDeps() returned error on shutdown: %v", runErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for graceful shutdown")
	}
}

func TestRunWithDeps_PassesRetryBudgetsToReconciler(t *testing.T) {
	cfg, err := parseConfig([]string{
		"--grpc-addr=127.0.0.1:0",
		"--metrics-addr=127.0.0.1:0",
		"--web-addr=127.0.0.1:0",
		"--solver-addr=127.0.0.1:1",
		"--reconcile-interval=1h",
		"--max-wrong-answer-retries=7",
		"--max-runtime-retries=4",
	})
	if err != nil {
		t.Fatalf("parseConfig() error = %v", err)
	}

	st := store.NewMemoryStore()
	activeBytes, err := proto.Marshal(&pb.StoredActiveIssue{
		IssueId:      42,
		Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		Phase:        pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
		OpenedAtUnix: time.Now().Unix(),
	})
	if err != nil {
		t.Fatalf("proto.Marshal() error = %v", err)
	}
	if err := st.Write(context.Background(), vault.KeyActiveIssue, activeBytes); err != nil {
		t.Fatalf("st.Write() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	type addrs struct {
		grpc    string
		metrics string
		web     string
	}
	readyCh := make(chan addrs, 1)
	errCh := make(chan error, 1)

	go func() {
		errCh <- runWithDeps(ctx, cfg, runDeps{
			store:          st,
			gh:             github.NewFakeClient(),
			hydrateTimeout: time.Second,
		}, func(grpcAddr, metricsAddr, webAddr string) {
			readyCh <- addrs{grpc: grpcAddr, metrics: metricsAddr, web: webAddr}
		})
	}()

	var bound addrs
	select {
	case bound = <-readyCh:
	case runErr := <-errCh:
		t.Fatalf("runWithDeps() exited prematurely: %v", runErr)
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for controller startup")
	}

	conn, err := grpc.NewClient(bound.grpc, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("grpc.NewClient() error = %v", err)
	}
	client := pb.NewControllerServiceClient(conn)
	callCtx, callCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer callCancel()

	resp, err := client.GetStatus(callCtx, &pb.GetStatusRequest{})
	_ = conn.Close()
	if err != nil {
		t.Fatalf("GetStatus() error = %v", err)
	}
	ai := resp.GetActiveIssue()
	if !ai.GetHasActive() || ai.GetMaxWrongAnswerRetries() != 7 || ai.GetMaxRuntimeRetries() != 4 {
		t.Fatalf("ActiveIssue = %+v, want HasActive=true MaxWrongAnswerRetries=7 MaxRuntimeRetries=4", ai)
	}

	cancel()
	select {
	case runErr := <-errCh:
		if runErr != nil {
			t.Fatalf("runWithDeps() returned error on shutdown: %v", runErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for graceful shutdown")
	}
}

func TestRunWithDeps_PassesSteppedRetryBudgetsToReconciler(t *testing.T) {
	for _, tc := range []struct {
		name             string
		cycle            int32
		wantWrongRetries int32
		wantRuntime      int32
	}{
		{
			name:             "cycle_2",
			cycle:            2,
			wantWrongRetries: 11,
			wantRuntime:      7,
		},
		{
			name:             "cycle_3",
			cycle:            3,
			wantWrongRetries: 14,
			wantRuntime:      9,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := parseConfig([]string{
				"--grpc-addr=127.0.0.1:0",
				"--metrics-addr=127.0.0.1:0",
				"--web-addr=127.0.0.1:0",
				"--solver-addr=127.0.0.1:1",
				"--reconcile-interval=1h",
				"--cycle2-max-wrong-answer-retries=11",
				"--cycle2-max-runtime-retries=7",
				"--cycle3-max-wrong-answer-retries=14",
				"--cycle3-max-runtime-retries=9",
				"--max-auto-cycles=2",
				"--auto-retry-cooldown=2h",
			})
			if err != nil {
				t.Fatalf("parseConfig() error = %v", err)
			}

			st := store.NewMemoryStore()
			activeBytes, err := proto.Marshal(&pb.StoredActiveIssue{
				IssueId:      42,
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
				Phase:        pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
				OpenedAtUnix: time.Now().Unix(),
			})
			if err != nil {
				t.Fatalf("proto.Marshal(active) error = %v", err)
			}
			if err := st.Write(context.Background(), vault.KeyActiveIssue, activeBytes); err != nil {
				t.Fatalf("st.Write(active) error = %v", err)
			}
			attemptsBytes, err := proto.Marshal(&pb.StoredPuzzleAttempts{
				Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
				Cycle:  tc.cycle,
			})
			if err != nil {
				t.Fatalf("proto.Marshal(attempts) error = %v", err)
			}
			if err := st.Write(context.Background(), vault.KeyAttempts(2015, 1, 1), attemptsBytes); err != nil {
				t.Fatalf("st.Write(attempts) error = %v", err)
			}

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			type addrs struct {
				grpc    string
				metrics string
				web     string
			}
			readyCh := make(chan addrs, 1)
			errCh := make(chan error, 1)

			go func() {
				errCh <- runWithDeps(ctx, cfg, runDeps{
					store:          st,
					gh:             github.NewFakeClient(),
					hydrateTimeout: time.Second,
				}, func(grpcAddr, metricsAddr, webAddr string) {
					readyCh <- addrs{grpc: grpcAddr, metrics: metricsAddr, web: webAddr}
				})
			}()

			var bound addrs
			select {
			case bound = <-readyCh:
			case runErr := <-errCh:
				t.Fatalf("runWithDeps() exited prematurely: %v", runErr)
			case <-time.After(5 * time.Second):
				t.Fatalf("timed out waiting for controller startup")
			}

			conn, err := grpc.NewClient(bound.grpc, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				t.Fatalf("grpc.NewClient() error = %v", err)
			}
			client := pb.NewControllerServiceClient(conn)
			callCtx, callCancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer callCancel()

			resp, err := client.GetStatus(callCtx, &pb.GetStatusRequest{})
			_ = conn.Close()
			if err != nil {
				t.Fatalf("GetStatus() error = %v", err)
			}
			ai := resp.GetActiveIssue()
			if !ai.GetHasActive() ||
				ai.GetAttemptCycle() != tc.cycle ||
				ai.GetMaxWrongAnswerRetries() != tc.wantWrongRetries ||
				ai.GetMaxRuntimeRetries() != tc.wantRuntime {
				t.Fatalf("ActiveIssue = %+v, want HasActive=true AttemptCycle=%d MaxWrongAnswerRetries=%d MaxRuntimeRetries=%d",
					ai, tc.cycle, tc.wantWrongRetries, tc.wantRuntime)
			}

			cancel()
			select {
			case runErr := <-errCh:
				if runErr != nil {
					t.Fatalf("runWithDeps() returned error on shutdown: %v", runErr)
				}
			case <-time.After(3 * time.Second):
				t.Fatalf("timed out waiting for graceful shutdown")
			}
		})
	}
}

func TestRunWithDeps_WebAddrBindFailureClosesPriorListeners(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	defer func() { _ = occupied.Close() }()

	cfg, err := parseConfig([]string{
		"--grpc-addr=127.0.0.1:0",
		"--metrics-addr=127.0.0.1:0",
		"--web-addr=" + occupied.Addr().String(),
		"--solver-addr=127.0.0.1:1",
	})
	if err != nil {
		t.Fatalf("parseConfig() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	readyCalled := false
	errCh := make(chan error, 1)
	go func() {
		errCh <- runWithDeps(ctx, cfg, runDeps{
			store:          store.NewMemoryStore(),
			gh:             github.NewFakeClient(),
			hydrateTimeout: time.Second,
		}, func(_, _, _ string) {
			readyCalled = true
		})
	}()

	select {
	case runErr := <-errCh:
		if runErr == nil || !strings.Contains(runErr.Error(), "listening on web addr") {
			t.Fatalf("runWithDeps() err = %v, want listening on web addr error", runErr)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for bind failure exit")
	}
	if readyCalled {
		t.Fatalf("onReady should not be called when web listener fails to bind")
	}
}
