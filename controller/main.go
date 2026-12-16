// Command controller runs the Unified Controller gRPC, HTTP metrics/health, and read-only web dashboard servers.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"google.golang.org/grpc"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	"github.com/brotherlogic/adventofcode-agentic/controller/github"
	"github.com/brotherlogic/adventofcode-agentic/controller/metrics"
	"github.com/brotherlogic/adventofcode-agentic/controller/reconciler"
	"github.com/brotherlogic/adventofcode-agentic/controller/server"
	"github.com/brotherlogic/adventofcode-agentic/controller/solverclient"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	"github.com/brotherlogic/adventofcode-agentic/controller/web"
	"github.com/brotherlogic/adventofcode-agentic/internal/version"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

const defaultHydrationTimeout = 5 * time.Second

type config struct {
	grpcAddr                    string
	metricsAddr                 string
	webAddr                     string
	solverAddr                  string
	stalenessThreshold          time.Duration
	solveTimeout                time.Duration
	maxMsgBytes                 int
	aocBaseURL                  string
	aocContact                  string
	aocMinInterval              time.Duration
	githubOwner                 string
	githubRepo                  string
	githubCaller                string
	dryRunSubmit                bool
	reconcileInterval           time.Duration
	maxWrongAnswerRetries       int
	maxRuntimeRetries           int
	cycle2MaxWrongAnswerRetries int
	cycle2MaxRuntimeRetries     int
	cycle3MaxWrongAnswerRetries int
	cycle3MaxRuntimeRetries     int
	maxAutoCycles               int
	autoRetryCooldown           time.Duration
	solverLabel                 string
	orphanSweepInterval         time.Duration
	staleIssueThreshold         time.Duration
	orphanHoldLabels            []string
}

func parseConfig(args []string) (config, error) {
	fs := flag.NewFlagSet("controller", flag.ContinueOnError)
	var cfg config
	fs.StringVar(&cfg.grpcAddr, "grpc-addr", ":50051", "gRPC listen address")
	fs.StringVar(&cfg.metricsAddr, "metrics-addr", ":8081", "HTTP metrics and healthz listen address")
	fs.StringVar(&cfg.webAddr, "web-addr", ":8080", "HTTP read-only web dashboard listen address")
	fs.StringVar(&cfg.solverAddr, "solver-addr", "solver:50052", "Super Solver gRPC address")
	fs.DurationVar(&cfg.stalenessThreshold, "staleness-threshold", state.DefaultStalenessThreshold, "Super Solver heartbeat staleness threshold")
	fs.DurationVar(&cfg.solveTimeout, "solve-timeout", server.DefaultSolveTimeout, "Default timeout applied to SolvePuzzle RPCs")
	fs.IntVar(&cfg.maxMsgBytes, "max-msg-bytes", solverclient.DefaultMaxMsgSize, "Maximum gRPC message size in bytes")
	fs.StringVar(&cfg.aocBaseURL, "aoc-base-url", aoc.DefaultBaseURL, "Advent of Code base URL")
	fs.StringVar(&cfg.aocContact, "aoc-contact", aoc.DefaultContact, "Advent of Code User-Agent contact")
	fs.DurationVar(&cfg.aocMinInterval, "aoc-min-interval", aoc.DefaultMinInterval, "Minimum interval between outbound AoC requests")
	fs.StringVar(&cfg.githubOwner, "github-owner", "brotherlogic", "GitHub repository owner for alert issues")
	fs.StringVar(&cfg.githubRepo, "github-repo", "adventofcode-agentic", "GitHub repository name for alert issues")
	fs.StringVar(&cfg.githubCaller, "github-caller", "adventofcode-agentic-controller", "GitHubridge caller identifier")
	fs.BoolVar(&cfg.dryRunSubmit, "dry-run-submit", true, "Execute full solve and throttle checks without submitting answers live to AoC")
	fs.DurationVar(&cfg.reconcileInterval, "reconcile-interval", reconciler.DefaultReconcileInterval, "Interval between periodic puzzle reconciliation ticks")
	fs.IntVar(&cfg.maxWrongAnswerRetries, "max-wrong-answer-retries", reconciler.DefaultMaxWrongAnswerRetries, "Maximum wrong-answer retries before parking a puzzle as stuck")
	fs.IntVar(&cfg.maxRuntimeRetries, "max-runtime-retries", reconciler.DefaultMaxRuntimeRetries, "Maximum runtime/timeout retries before parking a puzzle as stuck")
	fs.IntVar(&cfg.cycle2MaxWrongAnswerRetries, "cycle2-max-wrong-answer-retries", reconciler.DefaultCycle2MaxWrongAnswerRetries, "Maximum wrong-answer retries for attempt cycle 2 before parking a puzzle as stuck")
	fs.IntVar(&cfg.cycle2MaxRuntimeRetries, "cycle2-max-runtime-retries", reconciler.DefaultCycle2MaxRuntimeRetries, "Maximum runtime/timeout retries for attempt cycle 2 before parking a puzzle as stuck")
	fs.IntVar(&cfg.cycle3MaxWrongAnswerRetries, "cycle3-max-wrong-answer-retries", reconciler.DefaultCycle3MaxWrongAnswerRetries, "Maximum wrong-answer retries for attempt cycle 3 and above before parking a puzzle as stuck")
	fs.IntVar(&cfg.cycle3MaxRuntimeRetries, "cycle3-max-runtime-retries", reconciler.DefaultCycle3MaxRuntimeRetries, "Maximum runtime/timeout retries for attempt cycle 3 and above before parking a puzzle as stuck")
	fs.IntVar(&cfg.maxAutoCycles, "max-auto-cycles", reconciler.DefaultMaxAutoCycles, "Maximum attempt cycle automatically triggered for parked puzzles (1 disables auto-retries)")
	fs.DurationVar(&cfg.autoRetryCooldown, "auto-retry-cooldown", reconciler.DefaultAutoRetryCooldown, "Minimum duration a puzzle must remain parked before automatic clean-slate retry")
	fs.StringVar(&cfg.solverLabel, "solver-label", reconciler.DefaultSolverLabel, "GitHub label used for solver baton-pass")
	fs.DurationVar(&cfg.orphanSweepInterval, "orphan-sweep-interval", reconciler.DefaultOrphanSweepInterval, "Interval between periodic orphan puzzle issue audit sweeps")
	fs.DurationVar(&cfg.staleIssueThreshold, "stale-issue-threshold", reconciler.DefaultStaleIssueThreshold, "Elapsed duration in waiting_for_deploy before flagging an active issue as stalled")
	var orphanHoldLabelsRaw string
	fs.StringVar(&orphanHoldLabelsRaw, "orphan-hold-labels", strings.Join(reconciler.DefaultHoldLabels(), ","), "Comma-separated list of GitHub hold labels excluded from orphan auto-close")

	if err := fs.Parse(args); err != nil {
		return config{}, err
	}
	if strings.TrimSpace(cfg.grpcAddr) == "" {
		return config{}, errors.New("--grpc-addr must not be empty")
	}
	if strings.TrimSpace(cfg.metricsAddr) == "" {
		return config{}, errors.New("--metrics-addr must not be empty")
	}
	if strings.TrimSpace(cfg.webAddr) == "" {
		return config{}, errors.New("--web-addr must not be empty")
	}
	if strings.TrimSpace(cfg.solverAddr) == "" {
		return config{}, errors.New("--solver-addr must not be empty")
	}
	if cfg.stalenessThreshold <= 0 {
		return config{}, errors.New("--staleness-threshold must be positive")
	}
	if cfg.solveTimeout <= 0 {
		return config{}, errors.New("--solve-timeout must be positive")
	}
	if cfg.maxMsgBytes <= 0 {
		return config{}, errors.New("--max-msg-bytes must be positive")
	}
	if strings.TrimSpace(cfg.aocBaseURL) == "" {
		return config{}, errors.New("--aoc-base-url must not be empty")
	}
	if strings.TrimSpace(cfg.aocContact) == "" {
		return config{}, errors.New("--aoc-contact must not be empty")
	}
	if cfg.aocMinInterval <= 0 {
		return config{}, errors.New("--aoc-min-interval must be positive")
	}
	if strings.TrimSpace(cfg.githubOwner) == "" {
		return config{}, errors.New("--github-owner must not be empty")
	}
	if strings.TrimSpace(cfg.githubRepo) == "" {
		return config{}, errors.New("--github-repo must not be empty")
	}
	if strings.TrimSpace(cfg.githubCaller) == "" {
		return config{}, errors.New("--github-caller must not be empty")
	}
	if cfg.reconcileInterval <= 0 {
		return config{}, errors.New("--reconcile-interval must be positive")
	}
	if cfg.maxWrongAnswerRetries <= 0 {
		return config{}, errors.New("--max-wrong-answer-retries must be positive")
	}
	if cfg.maxRuntimeRetries <= 0 {
		return config{}, errors.New("--max-runtime-retries must be positive")
	}
	if cfg.cycle2MaxWrongAnswerRetries <= 0 {
		return config{}, errors.New("--cycle2-max-wrong-answer-retries must be positive")
	}
	if cfg.cycle2MaxRuntimeRetries <= 0 {
		return config{}, errors.New("--cycle2-max-runtime-retries must be positive")
	}
	if cfg.cycle3MaxWrongAnswerRetries <= 0 {
		return config{}, errors.New("--cycle3-max-wrong-answer-retries must be positive")
	}
	if cfg.cycle3MaxRuntimeRetries <= 0 {
		return config{}, errors.New("--cycle3-max-runtime-retries must be positive")
	}
	if cfg.maxAutoCycles < 1 {
		return config{}, errors.New("--max-auto-cycles must be at least 1")
	}
	if cfg.autoRetryCooldown <= 0 {
		return config{}, errors.New("--auto-retry-cooldown must be positive")
	}
	if strings.TrimSpace(cfg.solverLabel) == "" {
		return config{}, errors.New("--solver-label must not be empty")
	}
	if cfg.orphanSweepInterval <= 0 {
		return config{}, errors.New("--orphan-sweep-interval must be positive")
	}
	if cfg.staleIssueThreshold <= 0 {
		return config{}, errors.New("--stale-issue-threshold must be positive")
	}
	cfg.orphanHoldLabels = make([]string, 0)
	for _, raw := range strings.Split(orphanHoldLabelsRaw, ",") {
		if trimmed := strings.TrimSpace(raw); trimmed != "" {
			cfg.orphanHoldLabels = append(cfg.orphanHoldLabels, trimmed)
		}
	}
	return cfg, nil
}

type runDeps struct {
	store          store.Store
	gh             github.GitHubClient
	hydrateTimeout time.Duration
}

func run(ctx context.Context, cfg config, onReady func(grpcAddr, metricsAddr, webAddr string)) error {
	return runWithDeps(ctx, cfg, runDeps{
		store:          store.NewLazyPStore(nil),
		gh:             github.NewLazyGithubridge(nil, cfg.githubOwner, cfg.githubRepo, cfg.githubCaller),
		hydrateTimeout: defaultHydrationTimeout,
	}, onReady)
}

func runWithDeps(ctx context.Context, cfg config, deps runDeps, onReady func(grpcAddr, metricsAddr, webAddr string)) error {
	tracker := state.NewTracker(cfg.stalenessThreshold, nil)

	st := deps.store
	if st == nil {
		st = store.NewLazyPStore(nil)
	}
	ghClient := deps.gh
	if ghClient == nil {
		ghClient = github.NewLazyGithubridge(nil, cfg.githubOwner, cfg.githubRepo, cfg.githubCaller)
	}
	hydrateTimeout := deps.hydrateTimeout
	if hydrateTimeout <= 0 {
		hydrateTimeout = defaultHydrationTimeout
	}

	throttle := aoc.NewThrottle(st, cfg.aocMinInterval, nil)
	aocClient := aoc.NewHTTPClient(aoc.HTTPConfig{
		BaseURL:  cfg.aocBaseURL,
		Contact:  cfg.aocContact,
		Throttle: throttle,
	})
	vaultMgr := vault.NewManager(st, aocClient, ghClient, nil)

	solverClient, err := solverclient.NewGRPCClient(cfg.solverAddr, solverclient.WithMaxMsgSize(cfg.maxMsgBytes))
	if err != nil {
		return fmt.Errorf("creating solver client: %w", err)
	}
	defer func() {
		if closeErr := solverClient.Close(); closeErr != nil {
			log.Printf("error closing solver client: %v", closeErr)
		}
	}()

	recorder := metrics.NewRecorder()
	rec := reconciler.New(reconciler.Deps{
		Store:    st,
		Vault:    vaultMgr,
		Throttle: throttle,
		GitHub:   ghClient,
		Tracker:  tracker,
		Solver:   solverClient,
	}, reconciler.Config{
		DryRunSubmit:                cfg.dryRunSubmit,
		ReconcileInterval:           cfg.reconcileInterval,
		SolveTimeout:                cfg.solveTimeout,
		SolverLabel:                 cfg.solverLabel,
		MaxWrongAnswerRetries:       cfg.maxWrongAnswerRetries,
		MaxRuntimeRetries:           cfg.maxRuntimeRetries,
		MaxAutoCycles:               cfg.maxAutoCycles,
		AutoRetryCooldown:           cfg.autoRetryCooldown,
		Cycle2MaxWrongAnswerRetries: cfg.cycle2MaxWrongAnswerRetries,
		Cycle2MaxRuntimeRetries:     cfg.cycle2MaxRuntimeRetries,
		Cycle3MaxWrongAnswerRetries: cfg.cycle3MaxWrongAnswerRetries,
		Cycle3MaxRuntimeRetries:     cfg.cycle3MaxRuntimeRetries,
		OrphanSweepInterval:         cfg.orphanSweepInterval,
		StaleIssueThreshold:         cfg.staleIssueThreshold,
		HoldLabels:                  cfg.orphanHoldLabels,
		Recorder:                    recorder,
	})

	hydrateCtx, hydrateCancel := context.WithTimeout(ctx, hydrateTimeout)
	if err := vaultMgr.Hydrate(hydrateCtx); err != nil {
		log.Printf("warning: initial vault pstore hydration deferred: %v", err)
	}
	if err := rec.Hydrate(hydrateCtx); err != nil {
		log.Printf("warning: initial reconciler pstore hydration deferred: %v", err)
	}
	hydrateCancel()

	grpcLis, err := net.Listen("tcp", cfg.grpcAddr)
	if err != nil {
		return fmt.Errorf("listening on gRPC addr %q: %w", cfg.grpcAddr, err)
	}
	httpLis, err := net.Listen("tcp", cfg.metricsAddr)
	if err != nil {
		_ = grpcLis.Close()
		return fmt.Errorf("listening on metrics addr %q: %w", cfg.metricsAddr, err)
	}
	webLis, err := net.Listen("tcp", cfg.webAddr)
	if err != nil {
		_ = httpLis.Close()
		_ = grpcLis.Close()
		return fmt.Errorf("listening on web addr %q: %w", cfg.webAddr, err)
	}

	grpcSrv := grpc.NewServer(
		grpc.MaxRecvMsgSize(cfg.maxMsgBytes),
		grpc.MaxSendMsgSize(cfg.maxMsgBytes),
	)
	pb.RegisterControllerServiceServer(grpcSrv, server.New(
		tracker,
		solverClient,
		cfg.solveTimeout,
		server.WithVault(vaultMgr),
		server.WithReconciler(rec),
	))

	httpSrv := &http.Server{
		Handler: server.NewHTTPHandler(
			tracker,
			version.Get(),
			server.WithHTTPVault(vaultMgr),
			server.WithHTTPReconciler(rec),
			server.WithMetricsRecorder(recorder),
		),
		ReadHeaderTimeout: 5 * time.Second,
	}

	webSrv := &http.Server{
		Handler: web.NewHandler(web.Config{
			Vault:                  vaultMgr,
			Reconciler:             rec,
			Solver:                 tracker,
			ControllerBuildVersion: version.Get(),
			GitHubOwner:            cfg.githubOwner,
			GitHubRepo:             cfg.githubRepo,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if onReady != nil {
		onReady(grpcLis.Addr().String(), httpLis.Addr().String(), webLis.Addr().String())
	}

	reconcileCtx, reconcileCancel := context.WithCancel(ctx)
	defer reconcileCancel()

	serveErrCh := make(chan error, 3)
	var wg sync.WaitGroup
	wg.Add(4)

	go func() {
		defer wg.Done()
		if err := grpcSrv.Serve(grpcLis); err != nil {
			serveErrCh <- fmt.Errorf("gRPC server: %w", err)
		}
	}()

	go func() {
		defer wg.Done()
		if err := httpSrv.Serve(httpLis); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErrCh <- fmt.Errorf("HTTP server: %w", err)
		}
	}()

	go func() {
		defer wg.Done()
		if err := webSrv.Serve(webLis); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErrCh <- fmt.Errorf("web HTTP server: %w", err)
		}
	}()

	go func() {
		defer wg.Done()
		rec.Run(reconcileCtx)
	}()

	var runErr error
	select {
	case <-ctx.Done():
	case runErr = <-serveErrCh:
	}
	reconcileCancel()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var shutdownWG sync.WaitGroup
	shutdownWG.Add(3)

	go func() {
		defer shutdownWG.Done()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP server graceful shutdown error: %v", err)
			_ = httpSrv.Close()
		}
	}()

	go func() {
		defer shutdownWG.Done()
		if err := webSrv.Shutdown(shutdownCtx); err != nil {
			log.Printf("web HTTP server graceful shutdown error: %v", err)
			_ = webSrv.Close()
		}
	}()

	go func() {
		defer shutdownWG.Done()
		stopped := make(chan struct{})
		go func() {
			grpcSrv.GracefulStop()
			close(stopped)
		}()
		select {
		case <-stopped:
		case <-shutdownCtx.Done():
			grpcSrv.Stop()
			<-stopped
		}
	}()

	shutdownWG.Wait()
	wg.Wait()
	close(serveErrCh)
	if runErr == nil {
		for err := range serveErrCh {
			if err != nil {
				runErr = err
				break
			}
		}
	}
	return runErr
}

func main() {
	cfg, err := parseConfig(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		log.Fatalf("invalid flags: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	onReady := func(grpcAddr, metricsAddr, webAddr string) {
		log.Printf("controller starting (version=%s, grpc=%s, metrics=%s, web=%s, solver=%s, dry_run=%t, reconcile_interval=%s, solver_label=%s, orphan_sweep_interval=%s, stale_issue_threshold=%s)",
			version.Get(), grpcAddr, metricsAddr, webAddr, cfg.solverAddr, cfg.dryRunSubmit, cfg.reconcileInterval, cfg.solverLabel, cfg.orphanSweepInterval, cfg.staleIssueThreshold)
	}
	if err := run(ctx, cfg, onReady); err != nil {
		log.Fatalf("controller exited with error: %v", err)
	}
}
