// Package server implements the Controller gRPC ControllerService and HTTP
// health/metrics handlers.
package server

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	"github.com/brotherlogic/adventofcode-agentic/controller/metrics"
	"github.com/brotherlogic/adventofcode-agentic/controller/reconciler"
	"github.com/brotherlogic/adventofcode-agentic/controller/solverclient"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	"github.com/brotherlogic/adventofcode-agentic/internal/version"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

// DefaultSolveTimeout is the default deadline applied to SolvePuzzle RPCs.
const DefaultSolveTimeout = 60 * time.Second

// Reconciler is the narrow subset of controller/reconciler.Reconciler
// required by Server for PostNextProblem, UnstickPuzzle, BackfillAttempts, and expanded GetStatus RPCs.
type Reconciler interface {
	PostNextProblem(ctx context.Context) (*pb.PostNextProblemResponse, error)
	UnstickPuzzle(ctx context.Context, p *pb.PuzzleKey) (*pb.UnstickPuzzleResponse, error)
	BackfillAttempts(ctx context.Context, entries []reconciler.BackfillEntry, overwrite, dryRun bool) (*reconciler.BackfillSummary, error)
	Status() (active *pb.ActiveIssueStatus, dryRun bool, nextSubmitAllowedUnix int64)
}

// Option configures optional Server dependencies.
type Option func(*Server)

// WithVault attaches an AoC vault Manager to Server for GetPuzzleSpec, SetCookie,
// and expanded GetStatus RPCs.
func WithVault(mgr *vault.Manager) Option {
	return func(s *Server) {
		s.vault = mgr
	}
}

// WithReconciler attaches a Reconciler to Server for PostNextProblem and expanded
// GetStatus RPCs.
func WithReconciler(r Reconciler) Option {
	return func(s *Server) {
		s.reconciler = r
	}
}

// Server implements pb.ControllerServiceServer backed by an in-memory solver
// state tracker, a SolverClient, an optional AoC vault Manager, and an optional
// Reconciler.
type Server struct {
	pb.UnimplementedControllerServiceServer
	tracker      *state.Tracker
	solver       solverclient.SolverClient
	vault        *vault.Manager
	reconciler   Reconciler
	solveTimeout time.Duration
}

// New constructs a Server with the given tracker, solver client, and per-solve
// timeout. Non-positive solveTimeout falls back to DefaultSolveTimeout.
func New(tracker *state.Tracker, solver solverclient.SolverClient, solveTimeout time.Duration, opts ...Option) *Server {
	if tracker == nil {
		tracker = state.NewTracker(state.DefaultStalenessThreshold, nil)
	}
	if solveTimeout <= 0 {
		solveTimeout = DefaultSolveTimeout
	}
	s := &Server{
		tracker:      tracker,
		solver:       solver,
		solveTimeout: solveTimeout,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// RegisterSolver validates the solver's build version and capabilities,
// normalizes the capability list, and updates the live solver tracker.
func (s *Server) RegisterSolver(_ context.Context, req *pb.RegisterSolverRequest) (*pb.RegisterSolverResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}

	buildVersion := strings.TrimSpace(req.GetBuildVersion())
	if buildVersion == "" {
		return nil, status.Error(codes.InvalidArgument, "build_version must not be empty")
	}

	normalized, err := puzzle.NormalizeKeys(req.GetCapabilities())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid capabilities: %v", err)
	}

	acceptedAt := s.tracker.Register(buildVersion, normalized)
	return &pb.RegisterSolverResponse{
		AcceptedAtUnix: acceptedAt.Unix(),
	}, nil
}

// GetStatus returns the Controller's build version, current Super Solver status,
// and (when a vault Manager is configured) AoC session, star summary, and next puzzle.
func (s *Server) GetStatus(ctx context.Context, req *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
	snap := s.tracker.Status()

	var lastHeartbeatUnix int64
	if snap.Registered {
		lastHeartbeatUnix = snap.LastSeen.Unix()
	}

	resp := &pb.GetStatusResponse{
		ControllerBuildVersion: version.Get(),
		Solver: &pb.SolverStatus{
			Registered:          snap.Registered,
			Healthy:             snap.Healthy,
			BuildVersion:        snap.BuildVersion,
			Capabilities:        snap.Capabilities,
			LastHeartbeatUnix:   lastHeartbeatUnix,
			HeartbeatAgeSeconds: snap.HeartbeatAge.Seconds(),
		},
	}

	if s.vault != nil {
		vs, err := s.vault.Status(ctx, req.GetForceSync())
		if err != nil {
			switch {
			case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
				return nil, status.FromContextError(err).Err()
			case errors.Is(err, vault.ErrSessionExpired), errors.Is(err, aoc.ErrAuthExpired):
				return nil, status.Error(codes.FailedPrecondition, err.Error())
			default:
				return nil, status.Errorf(codes.Unavailable, "vault status unavailable: %v", err)
			}
		}
		if vs != nil {
			resp.Session = vs.Session
			resp.Stars = vs.Stars
			resp.NextPuzzle = vs.NextPuzzle
		}
		if stuck := s.vault.StuckEntries(); len(stuck) > 0 {
			resp.StuckPuzzles = make([]*pb.StuckPuzzleStatus, 0, len(stuck))
			for _, entry := range stuck {
				if entry == nil {
					continue
				}
				var pk *pb.PuzzleKey
				if p := entry.GetPuzzle(); p != nil {
					pk = &pb.PuzzleKey{
						Year: p.GetYear(),
						Day:  p.GetDay(),
						Part: p.GetPart(),
					}
				}
				resp.StuckPuzzles = append(resp.StuckPuzzles, &pb.StuckPuzzleStatus{
					Puzzle:       pk,
					IssueId:      entry.GetIssueId(),
					Reason:       entry.GetReason(),
					ParkedAtUnix: entry.GetParkedAtUnix(),
				})
			}
		}
	}

	if s.reconciler != nil {
		active, dryRun, nextSubmitAllowedUnix := s.reconciler.Status()
		resp.ActiveIssue = active
		resp.DryRunSubmit = dryRun
		resp.NextSubmitAllowedUnix = nextSubmitAllowedUnix
	}

	return resp, nil
}

// PostNextProblem triggers puzzle issue creation or final-day Part 2 auto-claim
// via the configured Reconciler.
func (s *Server) PostNextProblem(ctx context.Context, _ *pb.PostNextProblemRequest) (*pb.PostNextProblemResponse, error) {
	if s.reconciler == nil {
		return nil, status.Error(codes.FailedPrecondition, "reconciler is not configured")
	}

	resp, err := s.reconciler.PostNextProblem(ctx)
	if err != nil {
		switch {
		case errors.Is(err, context.Canceled):
			return nil, status.Error(codes.Canceled, err.Error())
		case errors.Is(err, context.DeadlineExceeded):
			return nil, status.Error(codes.DeadlineExceeded, err.Error())
		case errors.Is(err, vault.ErrSessionUnconfigured),
			errors.Is(err, vault.ErrSessionExpired),
			errors.Is(err, aoc.ErrAuthExpired):
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		default:
			return nil, status.Errorf(codes.Unavailable, "post next problem unavailable: %v", err)
		}
	}
	if resp == nil {
		return &pb.PostNextProblemResponse{}, nil
	}
	return resp, nil
}

// UnstickPuzzle clears a parked puzzle's stuck state and resets its retry
// budgets via the configured Reconciler.
func (s *Server) UnstickPuzzle(ctx context.Context, req *pb.UnstickPuzzleRequest) (*pb.UnstickPuzzleResponse, error) {
	if req == nil || req.GetPuzzle() == nil {
		return nil, status.Error(codes.InvalidArgument, "puzzle must not be nil")
	}
	if s.reconciler == nil {
		return nil, status.Error(codes.FailedPrecondition, "reconciler is not configured")
	}

	resp, err := s.reconciler.UnstickPuzzle(ctx, req.GetPuzzle())
	if err != nil {
		switch {
		case errors.Is(err, vault.ErrInvalidPuzzleKey):
			return nil, status.Errorf(codes.InvalidArgument, "invalid puzzle: %v", err)
		case errors.Is(err, vault.ErrNotStuck), errors.Is(err, vault.ErrAlreadySolved):
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			return nil, status.FromContextError(err).Err()
		default:
			return nil, status.Errorf(codes.Unavailable, "unstick puzzle unavailable: %v", err)
		}
	}
	if resp == nil {
		return &pb.UnstickPuzzleResponse{}, nil
	}
	return resp, nil
}

// BackfillAttempts records per-puzzle submission-attempt counts on stored
// solutions via the configured Reconciler. It is a thin wrapper: the request is
// converted to reconciler entries and the per-entry results and counts are
// mapped back onto the response. Per-entry validation problems are reported as
// BACKFILL_STATUS_INVALID results rather than RPC errors.
func (s *Server) BackfillAttempts(ctx context.Context, req *pb.BackfillAttemptsRequest) (*pb.BackfillAttemptsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}
	entries := make([]reconciler.BackfillEntry, 0, len(req.GetEntries()))
	for i, e := range req.GetEntries() {
		if e.GetPuzzle() == nil {
			return nil, status.Errorf(codes.InvalidArgument, "entries[%d]: puzzle must not be nil", i)
		}
		p := e.GetPuzzle()
		entries = append(entries, reconciler.BackfillEntry{
			Year:     p.GetYear(),
			Day:      p.GetDay(),
			Part:     p.GetPart(),
			Attempts: e.GetAttempts(),
		})
	}
	if s.reconciler == nil {
		return nil, status.Error(codes.FailedPrecondition, "reconciler is not configured")
	}

	summary, err := s.reconciler.BackfillAttempts(ctx, entries, req.GetOverwrite(), req.GetDryRun())
	if err != nil {
		switch {
		case errors.Is(err, vault.ErrInvalidPuzzleKey):
			return nil, status.Errorf(codes.InvalidArgument, "invalid puzzle: %v", err)
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			return nil, status.FromContextError(err).Err()
		default:
			return nil, status.Errorf(codes.Internal, "backfill attempts: %v", err)
		}
	}

	resp := &pb.BackfillAttemptsResponse{}
	if summary == nil {
		return resp, nil
	}
	resp.Results = make([]*pb.BackfillResult, 0, len(summary.Results))
	for _, r := range summary.Results {
		resp.Results = append(resp.Results, &pb.BackfillResult{
			Puzzle:           &pb.PuzzleKey{Year: r.Year, Day: r.Day, Part: r.Part},
			Status:           backfillStatusToProto(r.Status),
			PreviousAttempts: r.PreviousAttempts,
			NewAttempts:      r.NewAttempts,
			Reason:           r.Reason,
		})
	}
	resp.Updated = summary.Updated
	resp.Skipped = summary.Skipped
	resp.Unchanged = summary.Unchanged
	resp.Invalid = summary.Invalid
	return resp, nil
}

func backfillStatusToProto(st reconciler.BackfillStatus) pb.BackfillStatus {
	switch st {
	case reconciler.BackfillStatusUpdated:
		return pb.BackfillStatus_BACKFILL_STATUS_UPDATED
	case reconciler.BackfillStatusUnchanged:
		return pb.BackfillStatus_BACKFILL_STATUS_UNCHANGED
	case reconciler.BackfillStatusSkippedExisting:
		return pb.BackfillStatus_BACKFILL_STATUS_SKIPPED_EXISTING
	case reconciler.BackfillStatusInvalid:
		return pb.BackfillStatus_BACKFILL_STATUS_INVALID
	default:
		return pb.BackfillStatus_BACKFILL_STATUS_UNSPECIFIED
	}
}

// GetPuzzleSpec returns clean Markdown-style puzzle prose for the requested
// AoC puzzle part (never puzzle input).
func (s *Server) GetPuzzleSpec(ctx context.Context, req *pb.GetPuzzleSpecRequest) (*pb.GetPuzzleSpecResponse, error) {
	if req == nil || req.GetPuzzle() == nil {
		return nil, status.Error(codes.InvalidArgument, "puzzle must not be nil")
	}
	if s.vault == nil {
		return nil, status.Error(codes.FailedPrecondition, "vault manager is not configured")
	}

	p := req.GetPuzzle()
	prose, fromCache, err := s.vault.GetPuzzleSpec(ctx, p.GetYear(), p.GetDay(), p.GetPart())
	if err != nil {
		switch {
		case errors.Is(err, vault.ErrInvalidPuzzleKey):
			return nil, status.Errorf(codes.InvalidArgument, "invalid puzzle: %v", err)
		case errors.Is(err, vault.ErrNotYetEligible),
			errors.Is(err, vault.ErrPart2Locked),
			errors.Is(err, vault.ErrSessionUnconfigured),
			errors.Is(err, vault.ErrSessionExpired):
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		case errors.Is(err, vault.ErrNotFound), errors.Is(err, aoc.ErrNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			return nil, status.FromContextError(err).Err()
		case errors.Is(err, aoc.ErrParseFailed):
			return nil, status.Errorf(codes.Internal, "failed to parse puzzle spec: %v", err)
		default:
			return nil, status.Errorf(codes.Unavailable, "puzzle spec unavailable: %v", err)
		}
	}

	return &pb.GetPuzzleSpecResponse{
		Puzzle: &pb.PuzzleKey{
			Year: p.GetYear(),
			Day:  p.GetDay(),
			Part: p.GetPart(),
		},
		Prose:     prose,
		FromCache: fromCache,
	}, nil
}

// SetCookie validates a raw AoC session cookie, activates or trips the session
// circuit breaker, auto-closes alert issues on recovery, and syncs star calendars.
func (s *Server) SetCookie(ctx context.Context, req *pb.SetCookieRequest) (*pb.SetCookieResponse, error) {
	if req == nil || strings.TrimSpace(req.GetSession()) == "" {
		return nil, status.Error(codes.InvalidArgument, "session must not be empty")
	}
	if s.vault == nil {
		return nil, status.Error(codes.FailedPrecondition, "vault manager is not configured")
	}

	rawToken := req.GetSession()
	outcome, err := s.vault.SetCookie(ctx, rawToken)
	if err != nil {
		switch {
		case errors.Is(err, vault.ErrInvalidCookieArg):
			return nil, status.Error(codes.InvalidArgument, "session must not be empty")
		case errors.Is(err, vault.ErrSessionExpired), errors.Is(err, aoc.ErrAuthExpired):
			return nil, status.Error(codes.Unauthenticated, "AoC session cookie is invalid or expired")
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			return nil, status.FromContextError(err).Err()
		default:
			return nil, status.Errorf(codes.Unavailable, "failed to validate AoC session cookie: %s", sanitizeSecret(err.Error(), rawToken))
		}
	}

	return &pb.SetCookieResponse{
		Session:            outcome.Session,
		Stars:              outcome.Stars,
		ClosedAlertIssueId: outcome.ClosedAlertIssueID,
		Warning:            sanitizeSecret(outcome.Warning, rawToken),
	}, nil
}

func sanitizeSecret(msg, secret string) string {
	if msg == "" || secret == "" {
		return msg
	}
	out := strings.ReplaceAll(msg, secret, "[REDACTED]")
	if trimmed := strings.TrimSpace(secret); trimmed != "" {
		out = strings.ReplaceAll(out, trimmed, "[REDACTED]")
	}
	return out
}

// SolvePuzzle validates the requested puzzle key, checks Super Solver
// availability, enforces the solve timeout, and forwards the request to SolverService.
func (s *Server) SolvePuzzle(ctx context.Context, req *pb.SolvePuzzleRequest) (*pb.SolvePuzzleResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}
	p := req.GetPuzzle()
	if err := puzzle.ValidateKey(p); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid puzzle: %v", err)
	}

	snap := s.tracker.Status()
	if !snap.Registered {
		return nil, status.Error(codes.Unavailable, "super solver is not registered")
	}
	if !snap.Healthy {
		return nil, status.Error(codes.Unavailable, "super solver heartbeat is stale")
	}
	if s.solver == nil {
		return nil, status.Error(codes.Unavailable, "solver client is not configured")
	}

	solveCtx, cancel := context.WithTimeout(ctx, s.solveTimeout)
	defer cancel()

	resp, err := s.solver.Solve(solveCtx, &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{
			Year: p.GetYear(),
			Day:  p.GetDay(),
			Part: p.GetPart(),
		},
		Data: req.GetInput(),
	})
	if err != nil {
		if st, ok := status.FromError(err); ok {
			return nil, st.Err()
		}
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return nil, status.FromContextError(err).Err()
		}
		if solveCtx.Err() != nil {
			return nil, status.FromContextError(solveCtx.Err()).Err()
		}
		return nil, status.Errorf(codes.Internal, "solver error: %v", err)
	}
	if resp == nil {
		return nil, status.Error(codes.Internal, "solver returned empty response")
	}

	return &pb.SolvePuzzleResponse{
		Answer:             resp.GetAnswer(),
		DurationMs:         resp.GetDurationMs(),
		DurationUs:         resp.GetDurationUs(),
		SolverBuildVersion: resp.GetBuildVersion(),
	}, nil
}

type httpConfig struct {
	aocProvider        metrics.AoCMetricsProvider
	reconcilerProvider metrics.ReconcilerMetricsProvider
	recorder           *metrics.Recorder
}

// HTTPOption configures optional dependencies for NewHTTPHandler.
type HTTPOption func(*httpConfig)

// WithAoCMetricsProvider wires an AoCMetricsProvider into the HTTP /metrics collector.
func WithAoCMetricsProvider(p metrics.AoCMetricsProvider) HTTPOption {
	return func(cfg *httpConfig) {
		cfg.aocProvider = p
	}
}

// WithHTTPReconciler wires a ReconcilerMetricsProvider into the HTTP /metrics collector.
func WithHTTPReconciler(p metrics.ReconcilerMetricsProvider) HTTPOption {
	return func(cfg *httpConfig) {
		cfg.reconcilerProvider = p
	}
}

// WithMetricsRecorder registers a metrics.Recorder on the HTTP /metrics registry.
func WithMetricsRecorder(r *metrics.Recorder) HTTPOption {
	return func(cfg *httpConfig) {
		cfg.recorder = r
	}
}

// WithHTTPVault wires a vault.Manager's Snapshot() into the HTTP /metrics collector.
func WithHTTPVault(mgr *vault.Manager) HTTPOption {
	return func(cfg *httpConfig) {
		if mgr == nil {
			cfg.aocProvider = nil
			return
		}
		cfg.aocProvider = metrics.AoCMetricsProviderFunc(func() metrics.AoCMetricsSnapshot {
			snap := mgr.Snapshot()
			return metrics.AoCMetricsSnapshot{
				SessionValid:  snap.SessionValid,
				YearStars:     snap.YearStars,
				StuckByReason: snap.StuckByReason,
			}
		})
	}
}

// NewHTTPHandler constructs an HTTP handler serving Prometheus /metrics and /healthz.
func NewHTTPHandler(tracker *state.Tracker, controllerVersion string, opts ...HTTPOption) http.Handler {
	var cfg httpConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	reg := prometheus.NewRegistry()
	reg.MustRegister(metrics.NewCollector(
		tracker,
		controllerVersion,
		metrics.WithAoCMetricsProvider(cfg.aocProvider),
		metrics.WithReconcilerMetricsProvider(cfg.reconcilerProvider),
	))
	if cfg.recorder != nil {
		reg.MustRegister(cfg.recorder)
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	return mux
}
