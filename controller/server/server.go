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

	"github.com/brotherlogic/adventofcode-agentic/controller/metrics"
	"github.com/brotherlogic/adventofcode-agentic/controller/solverclient"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	"github.com/brotherlogic/adventofcode-agentic/internal/version"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

// DefaultSolveTimeout is the default deadline applied to SolvePuzzle RPCs.
const DefaultSolveTimeout = 60 * time.Second

// Server implements pb.ControllerServiceServer backed by an in-memory solver
// state tracker and a SolverClient.
type Server struct {
	pb.UnimplementedControllerServiceServer
	tracker      *state.Tracker
	solver       solverclient.SolverClient
	solveTimeout time.Duration
}

// New constructs a Server with the given tracker, solver client, and per-solve
// timeout. Non-positive solveTimeout falls back to DefaultSolveTimeout.
func New(tracker *state.Tracker, solver solverclient.SolverClient, solveTimeout time.Duration) *Server {
	if tracker == nil {
		tracker = state.NewTracker(state.DefaultStalenessThreshold, nil)
	}
	if solveTimeout <= 0 {
		solveTimeout = DefaultSolveTimeout
	}
	return &Server{
		tracker:      tracker,
		solver:       solver,
		solveTimeout: solveTimeout,
	}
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

// GetStatus returns the Controller's build version and current Super Solver status.
func (s *Server) GetStatus(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
	snap := s.tracker.Status()

	var lastHeartbeatUnix int64
	if snap.Registered {
		lastHeartbeatUnix = snap.LastSeen.Unix()
	}

	return &pb.GetStatusResponse{
		ControllerBuildVersion: version.Get(),
		Solver: &pb.SolverStatus{
			Registered:          snap.Registered,
			Healthy:             snap.Healthy,
			BuildVersion:        snap.BuildVersion,
			Capabilities:        snap.Capabilities,
			LastHeartbeatUnix:   lastHeartbeatUnix,
			HeartbeatAgeSeconds: snap.HeartbeatAge.Seconds(),
		},
	}, nil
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
		SolverBuildVersion: resp.GetBuildVersion(),
	}, nil
}

// NewHTTPHandler constructs an HTTP handler serving Prometheus /metrics and /healthz.
func NewHTTPHandler(tracker *state.Tracker, controllerVersion string) http.Handler {
	reg := prometheus.NewRegistry()
	reg.MustRegister(metrics.NewCollector(tracker, controllerVersion))

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	return mux
}
