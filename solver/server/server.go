// Package server implements the SolverService gRPC server backed by a puzzle
// registry, with request validation, timeout enforcement, and panic recovery.
package server

import (
	"context"
	"errors"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	"github.com/brotherlogic/adventofcode-agentic/internal/version"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// DefaultTimeout is applied to Solve calls when no positive timeout is configured
// or when the caller context has no shorter deadline.
const DefaultTimeout = 60 * time.Second

// Server implements pb.SolverServiceServer.
type Server struct {
	pb.UnimplementedSolverServiceServer
	reg            *registry.Registry
	defaultTimeout time.Duration
}

// New constructs a SolverService Server backed by reg (or registry.Default() if nil)
// and defaultTimeout (or DefaultTimeout if <= 0).
func New(reg *registry.Registry, defaultTimeout time.Duration) *Server {
	if reg == nil {
		reg = registry.Default()
	}
	if defaultTimeout <= 0 {
		defaultTimeout = DefaultTimeout
	}
	return &Server{
		reg:            reg,
		defaultTimeout: defaultTimeout,
	}
}

// GetCapabilities returns the current build version and deterministically sorted
// puzzle capabilities registered in the solver registry.
func (s *Server) GetCapabilities(_ context.Context, _ *pb.GetCapabilitiesRequest) (*pb.GetCapabilitiesResponse, error) {
	keys := s.reg.Capabilities()
	caps := make([]*pb.PuzzleKey, 0, len(keys))
	for _, k := range keys {
		caps = append(caps, &pb.PuzzleKey{
			Year: k.Year,
			Day:  k.Day,
			Part: k.Part,
		})
	}
	return &pb.GetCapabilitiesResponse{
		BuildVersion: version.Get(),
		Capabilities: caps,
	}, nil
}

type solveResult struct {
	answer   string
	err      error
	panicked bool
	panicVal any
}

// Solve validates the puzzle coordinates, looks up the solver, enforces timeout
// and panic recovery, and returns the computed answer and execution metadata.
func (s *Server) Solve(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "solve request is nil")
	}
	p := req.GetPuzzle()
	if err := puzzle.ValidateKey(p); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid puzzle key: %v", err)
	}

	key := registry.Key{
		Year: p.GetYear(),
		Day:  p.GetDay(),
		Part: p.GetPart(),
	}
	fn, ok := s.reg.Lookup(key)
	if !ok {
		return nil, status.Errorf(codes.Unimplemented, "puzzle (%d, %d, %d) is not registered", key.Year, key.Day, key.Part)
	}

	if err := ctx.Err(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, status.Errorf(codes.DeadlineExceeded, "puzzle (%d, %d, %d) timed out: %v", key.Year, key.Day, key.Part, err)
		}
		return nil, status.Errorf(codes.Canceled, "puzzle (%d, %d, %d) canceled: %v", key.Year, key.Day, key.Part, err)
	}

	solveCtx, cancel := context.WithTimeout(ctx, s.defaultTimeout)
	defer cancel()

	start := time.Now()
	resCh := make(chan solveResult, 1)
	input := string(req.GetData())

	go func() {
		var res solveResult
		defer func() {
			if r := recover(); r != nil {
				res.panicked = true
				res.panicVal = r
			}
			resCh <- res
		}()
		res.answer, res.err = fn(solveCtx, input)
	}()

	select {
	case res := <-resCh:
		if res.panicked {
			return nil, status.Errorf(codes.Internal, "puzzle (%d, %d, %d) panicked: %v", key.Year, key.Day, key.Part, res.panicVal)
		}
		if res.err != nil {
			if errors.Is(res.err, context.DeadlineExceeded) || errors.Is(solveCtx.Err(), context.DeadlineExceeded) {
				return nil, status.Errorf(codes.DeadlineExceeded, "puzzle (%d, %d, %d) timed out: %v", key.Year, key.Day, key.Part, res.err)
			}
			if errors.Is(res.err, context.Canceled) || errors.Is(solveCtx.Err(), context.Canceled) {
				return nil, status.Errorf(codes.Canceled, "puzzle (%d, %d, %d) canceled: %v", key.Year, key.Day, key.Part, res.err)
			}
			if _, isStatus := status.FromError(res.err); isStatus {
				return nil, res.err
			}
			return nil, status.Errorf(codes.Internal, "puzzle (%d, %d, %d) failed: %v", key.Year, key.Day, key.Part, res.err)
		}
		elapsed := time.Since(start)
		return &pb.SolveResponse{
			Answer:       res.answer,
			DurationMs:   elapsed.Milliseconds(),
			DurationUs:   max(elapsed.Microseconds(), 1),
			BuildVersion: version.Get(),
		}, nil
	case <-solveCtx.Done():
		if errors.Is(solveCtx.Err(), context.DeadlineExceeded) {
			return nil, status.Errorf(codes.DeadlineExceeded, "puzzle (%d, %d, %d) timed out: %v", key.Year, key.Day, key.Part, solveCtx.Err())
		}
		return nil, status.Errorf(codes.Canceled, "puzzle (%d, %d, %d) canceled: %v", key.Year, key.Day, key.Part, solveCtx.Err())
	}
}
