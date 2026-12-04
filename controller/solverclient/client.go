// Package solverclient defines the controller's boundary for calling the Go Super Solver.
package solverclient

import (
	"context"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

// DefaultMaxMsgSize is the default 16 MiB gRPC send/receive message size limit.
const DefaultMaxMsgSize = 16 << 20

// SolverClient is the narrow interface used by the controller to invoke SolverService.
type SolverClient interface {
	Solve(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error)
	GetCapabilities(ctx context.Context, req *pb.GetCapabilitiesRequest) (*pb.GetCapabilitiesResponse, error)
}
