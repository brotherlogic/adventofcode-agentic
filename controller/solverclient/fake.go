package solverclient

import (
	"context"
	"sync"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type puzzleCoord struct {
	year, day, part int32
}

// FakeClient is a thread-safe programmable SolverClient fake for unit tests.
type FakeClient struct {
	mu               sync.RWMutex
	responses        map[puzzleCoord]*pb.SolveResponse
	defaultResp      *pb.SolveResponse
	solveErr         error
	capsErr          error
	solveFn          func(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error)
	capsFn           func(ctx context.Context, req *pb.GetCapabilitiesRequest) (*pb.GetCapabilitiesResponse, error)
	blockUntilCancel bool
	buildVersion     string
	capabilities     []*pb.PuzzleKey
	solveCalls       []*pb.SolveRequest
	capsCalls        int
}

// NewFakeClient constructs a programmable SolverClient fake.
func NewFakeClient() *FakeClient {
	return &FakeClient{
		responses: make(map[puzzleCoord]*pb.SolveResponse),
	}
}

// SetSolveResponse configures a canned SolveResponse for (year, day, part).
func (f *FakeClient) SetSolveResponse(year, day, part int32, resp *pb.SolveResponse) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if resp == nil {
		delete(f.responses, puzzleCoord{year, day, part})
		return
	}
	f.responses[puzzleCoord{year, day, part}] = proto.Clone(resp).(*pb.SolveResponse)
}

// SetDefaultSolveResponse configures a fallback SolveResponse when no puzzle-specific entry matches.
func (f *FakeClient) SetDefaultSolveResponse(resp *pb.SolveResponse) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if resp == nil {
		f.defaultResp = nil
		return
	}
	f.defaultResp = proto.Clone(resp).(*pb.SolveResponse)
}

// SetSolveError configures a typed gRPC error returned by Solve.
func (f *FakeClient) SetSolveError(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.solveErr = err
}

// SetCapabilitiesError configures a typed gRPC error returned by GetCapabilities.
func (f *FakeClient) SetCapabilitiesError(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.capsErr = err
}

// SetSolveFunc installs a custom handler for Solve calls.
func (f *FakeClient) SetSolveFunc(fn func(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.solveFn = fn
}

// SetCapabilitiesFunc installs a custom handler for GetCapabilities calls.
func (f *FakeClient) SetCapabilitiesFunc(fn func(ctx context.Context, req *pb.GetCapabilitiesRequest) (*pb.GetCapabilitiesResponse, error)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.capsFn = fn
}

// SetBlockUntilCancel forces Solve and GetCapabilities to block until ctx.Done() for timeout tests.
func (f *FakeClient) SetBlockUntilCancel(block bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.blockUntilCancel = block
}

// SetCapabilities configures the buildVersion and capabilities returned by GetCapabilities.
func (f *FakeClient) SetCapabilities(buildVersion string, caps []*pb.PuzzleKey) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.buildVersion = buildVersion
	f.capabilities = clonePuzzleKeys(caps)
}

// SolveCalls returns deep copies of all SolveRequest values received.
func (f *FakeClient) SolveCalls() []*pb.SolveRequest {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]*pb.SolveRequest, len(f.solveCalls))
	for i, req := range f.solveCalls {
		out[i] = proto.Clone(req).(*pb.SolveRequest)
	}
	return out
}

// GetCapabilitiesCalls returns the number of GetCapabilities invocations.
func (f *FakeClient) GetCapabilitiesCalls() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.capsCalls
}

func clonePuzzleKeys(in []*pb.PuzzleKey) []*pb.PuzzleKey {
	out := make([]*pb.PuzzleKey, len(in))
	for i, k := range in {
		out[i] = proto.Clone(k).(*pb.PuzzleKey)
	}
	return out
}

// Solve executes the configured fake behavior for Solve.
func (f *FakeClient) Solve(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	f.mu.Lock()
	f.solveCalls = append(f.solveCalls, proto.Clone(req).(*pb.SolveRequest))
	block := f.blockUntilCancel
	fn := f.solveFn
	err := f.solveErr
	var resp *pb.SolveResponse
	if p := req.GetPuzzle(); p != nil {
		if r, ok := f.responses[puzzleCoord{p.GetYear(), p.GetDay(), p.GetPart()}]; ok {
			resp = proto.Clone(r).(*pb.SolveResponse)
		}
	}
	if resp == nil && f.defaultResp != nil {
		resp = proto.Clone(f.defaultResp).(*pb.SolveResponse)
	}
	f.mu.Unlock()

	if block {
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, status.FromContextError(ctxErr).Err()
	}
	if fn != nil {
		return fn(ctx, req)
	}
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, status.Error(codes.Unimplemented, "puzzle not implemented in fake solver")
	}
	return resp, nil
}

// GetCapabilities executes the configured fake behavior for GetCapabilities.
func (f *FakeClient) GetCapabilities(ctx context.Context, req *pb.GetCapabilitiesRequest) (*pb.GetCapabilitiesResponse, error) {
	f.mu.Lock()
	f.capsCalls++
	block := f.blockUntilCancel
	fn := f.capsFn
	err := f.capsErr
	ver := f.buildVersion
	caps := clonePuzzleKeys(f.capabilities)
	f.mu.Unlock()

	if block {
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, status.FromContextError(ctxErr).Err()
	}
	if fn != nil {
		return fn(ctx, req)
	}
	if err != nil {
		return nil, err
	}
	return &pb.GetCapabilitiesResponse{
		BuildVersion: ver,
		Capabilities: caps,
	}, nil
}
