package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

type fakeControllerClient struct {
	pb.ControllerServiceClient

	getStatusFn       func(ctx context.Context, in *pb.GetStatusRequest) (*pb.GetStatusResponse, error)
	solvePuzzleFn     func(ctx context.Context, in *pb.SolvePuzzleRequest) (*pb.SolvePuzzleResponse, error)
	getPuzzleSpecFn   func(ctx context.Context, in *pb.GetPuzzleSpecRequest) (*pb.GetPuzzleSpecResponse, error)
	setCookieFn       func(ctx context.Context, in *pb.SetCookieRequest) (*pb.SetCookieResponse, error)
	postNextProblemFn func(ctx context.Context, in *pb.PostNextProblemRequest) (*pb.PostNextProblemResponse, error)
	unstickPuzzleFn   func(ctx context.Context, in *pb.UnstickPuzzleRequest) (*pb.UnstickPuzzleResponse, error)

	lastStatusCtx  context.Context
	lastStatusReq  *pb.GetStatusRequest
	lastSolveCtx   context.Context
	lastSolveReq   *pb.SolvePuzzleRequest
	lastSpecCtx    context.Context
	lastSpecReq    *pb.GetPuzzleSpecRequest
	lastCookieCtx  context.Context
	lastCookieReq  *pb.SetCookieRequest
	lastNextCtx    context.Context
	lastNextReq    *pb.PostNextProblemRequest
	lastUnstickCtx context.Context
	lastUnstickReq *pb.UnstickPuzzleRequest
}

func (f *fakeControllerClient) GetStatus(ctx context.Context, in *pb.GetStatusRequest, _ ...grpc.CallOption) (*pb.GetStatusResponse, error) {
	f.lastStatusCtx = ctx
	f.lastStatusReq = in
	if f.getStatusFn != nil {
		return f.getStatusFn(ctx, in)
	}
	return &pb.GetStatusResponse{}, nil
}

func (f *fakeControllerClient) SolvePuzzle(ctx context.Context, in *pb.SolvePuzzleRequest, _ ...grpc.CallOption) (*pb.SolvePuzzleResponse, error) {
	f.lastSolveCtx = ctx
	f.lastSolveReq = in
	if f.solvePuzzleFn != nil {
		return f.solvePuzzleFn(ctx, in)
	}
	return &pb.SolvePuzzleResponse{}, nil
}

func (f *fakeControllerClient) GetPuzzleSpec(ctx context.Context, in *pb.GetPuzzleSpecRequest, _ ...grpc.CallOption) (*pb.GetPuzzleSpecResponse, error) {
	f.lastSpecCtx = ctx
	f.lastSpecReq = in
	if f.getPuzzleSpecFn != nil {
		return f.getPuzzleSpecFn(ctx, in)
	}
	return &pb.GetPuzzleSpecResponse{}, nil
}

func (f *fakeControllerClient) SetCookie(ctx context.Context, in *pb.SetCookieRequest, _ ...grpc.CallOption) (*pb.SetCookieResponse, error) {
	f.lastCookieCtx = ctx
	f.lastCookieReq = in
	if f.setCookieFn != nil {
		return f.setCookieFn(ctx, in)
	}
	return &pb.SetCookieResponse{}, nil
}

func (f *fakeControllerClient) PostNextProblem(ctx context.Context, in *pb.PostNextProblemRequest, _ ...grpc.CallOption) (*pb.PostNextProblemResponse, error) {
	f.lastNextCtx = ctx
	f.lastNextReq = in
	if f.postNextProblemFn != nil {
		return f.postNextProblemFn(ctx, in)
	}
	return &pb.PostNextProblemResponse{}, nil
}

func (f *fakeControllerClient) UnstickPuzzle(ctx context.Context, in *pb.UnstickPuzzleRequest, _ ...grpc.CallOption) (*pb.UnstickPuzzleResponse, error) {
	f.lastUnstickCtx = ctx
	f.lastUnstickReq = in
	if f.unstickPuzzleFn != nil {
		return f.unstickPuzzleFn(ctx, in)
	}
	return &pb.UnstickPuzzleResponse{}, nil
}

func newTestApp(client *fakeControllerClient, dialErr error, env map[string]string, stdin string) (*App, *bytes.Buffer, *bytes.Buffer, *string) {
	var stdout, stderr bytes.Buffer
	var dialedAddr string

	app := &App{
		Stdout: &stdout,
		Stderr: &stderr,
		Stdin:  strings.NewReader(stdin),
		Getenv: func(key string) string {
			if env == nil {
				return ""
			}
			return env[key]
		},
		Dial: func(_ context.Context, addr string) (pb.ControllerServiceClient, func() error, error) {
			dialedAddr = addr
			if dialErr != nil {
				return nil, nil, dialErr
			}
			return client, func() error { return nil }, nil
		},
	}
	return app, &stdout, &stderr, &dialedAddr
}

func TestApp_GlobalFlagsAndDefaults(t *testing.T) {
	t.Run("default addr without env var", func(t *testing.T) {
		client := &fakeControllerClient{
			getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
				return &pb.GetStatusResponse{
					ControllerBuildVersion: "v1.0.0",
					Solver:                 &pb.SolverStatus{},
				}, nil
			},
		}
		app, _, stderr, dialedAddr := newTestApp(client, nil, nil, "")
		code := app.Run(context.Background(), []string{"status"})
		if code != 0 {
			t.Fatalf("Run() exit code = %d, stderr = %q", code, stderr.String())
		}
		if *dialedAddr != DefaultAddr {
			t.Fatalf("dialed addr = %q, want %q", *dialedAddr, DefaultAddr)
		}
	})

	t.Run("default addr from AOCCTL_ADDR env var trimmed", func(t *testing.T) {
		client := &fakeControllerClient{
			getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
				return &pb.GetStatusResponse{
					ControllerBuildVersion: "v1.0.0",
					Solver:                 &pb.SolverStatus{},
				}, nil
			},
		}
		app, _, stderr, dialedAddr := newTestApp(client, nil, map[string]string{EnvAddr: "  controller.internal:50051 \n"}, "")
		code := app.Run(context.Background(), []string{"status"})
		if code != 0 {
			t.Fatalf("Run() exit code = %d, stderr = %q", code, stderr.String())
		}
		if *dialedAddr != "controller.internal:50051" {
			t.Fatalf("dialed addr = %q, want %q", *dialedAddr, "controller.internal:50051")
		}
	})

	t.Run("explicit --addr overrides env before and after subcommand", func(t *testing.T) {
		for _, args := range [][]string{
			{"--addr", "before:9000", "status"},
			{"status", "--addr", "after:9001"},
		} {
			client := &fakeControllerClient{
				getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
					return &pb.GetStatusResponse{
						ControllerBuildVersion: "v1.0.0",
						Solver:                 &pb.SolverStatus{},
					}, nil
				},
			}
			app, _, stderr, dialedAddr := newTestApp(client, nil, map[string]string{EnvAddr: "env:50051"}, "")
			code := app.Run(context.Background(), args)
			if code != 0 {
				t.Fatalf("args=%v exit code = %d, stderr = %q", args, code, stderr.String())
			}
			want := "before:9000"
			if args[0] == "status" {
				want = "after:9001"
			}
			if *dialedAddr != want {
				t.Fatalf("args=%v dialed addr = %q, want %q", args, *dialedAddr, want)
			}
		}
	})

	t.Run("default timeouts for status (10s) and solve (65s) plus override", func(t *testing.T) {
		client := &fakeControllerClient{
			getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
				return &pb.GetStatusResponse{Solver: &pb.SolverStatus{}}, nil
			},
			solvePuzzleFn: func(_ context.Context, _ *pb.SolvePuzzleRequest) (*pb.SolvePuzzleResponse, error) {
				return &pb.SolvePuzzleResponse{Answer: "123"}, nil
			},
		}

		app, _, stderr, _ := newTestApp(client, nil, nil, "")
		if code := app.Run(context.Background(), []string{"status"}); code != 0 {
			t.Fatalf("status exit code = %d, stderr = %q", code, stderr.String())
		}
		dl, ok := client.lastStatusCtx.Deadline()
		if !ok {
			t.Fatalf("expected deadline on status RPC context")
		}
		if rem := time.Until(dl); rem < 8*time.Second || rem > 11*time.Second {
			t.Fatalf("status timeout remaining = %v, want ~%v", rem, DefaultStatusTimeout)
		}

		app, _, stderr, _ = newTestApp(client, nil, nil, "")
		if code := app.Run(context.Background(), []string{"solve", "--year", "0", "--day", "0", "--part", "1"}); code != 0 {
			t.Fatalf("solve exit code = %d, stderr = %q", code, stderr.String())
		}
		dl, ok = client.lastSolveCtx.Deadline()
		if !ok {
			t.Fatalf("expected deadline on solve RPC context")
		}
		if rem := time.Until(dl); rem < 63*time.Second || rem > 66*time.Second {
			t.Fatalf("solve timeout remaining = %v, want ~%v", rem, DefaultSolveTimeout)
		}

		app, _, stderr, _ = newTestApp(client, nil, nil, "")
		if code := app.Run(context.Background(), []string{"--timeout", "3s", "solve", "--year", "0", "--day", "0", "--part", "1"}); code != 0 {
			t.Fatalf("solve with --timeout exit code = %d, stderr = %q", code, stderr.String())
		}
		dl, ok = client.lastSolveCtx.Deadline()
		if !ok {
			t.Fatalf("expected deadline on solve RPC context with --timeout")
		}
		if rem := time.Until(dl); rem < 1*time.Second || rem > 4*time.Second {
			t.Fatalf("custom solve timeout remaining = %v, want ~3s", rem)
		}
	})

	t.Run("help output lists all subcommands", func(t *testing.T) {
		app, stdout, stderr, _ := newTestApp(&fakeControllerClient{}, nil, nil, "")
		if code := app.Run(context.Background(), []string{"help"}); code != 0 {
			t.Fatalf("help exit code = %d, stderr = %q", code, stderr.String())
		}
		out := stdout.String()
		for _, sub := range []string{"status", "solve", "spec", "cookie", "next", "unstick"} {
			if !strings.Contains(out, sub) {
				t.Errorf("help output missing %q:\n%s", sub, out)
			}
		}

		app, stdout, stderr, _ = newTestApp(&fakeControllerClient{}, nil, nil, "")
		if code := app.Run(context.Background(), []string{"--help"}); code != 0 {
			t.Fatalf("--help exit code = %d, stdout = %q", code, stdout.String())
		}
		errOut := stderr.String()
		for _, sub := range []string{"status", "solve", "spec", "cookie", "next", "unstick"} {
			if !strings.Contains(errOut, sub) {
				t.Errorf("--help output missing %q:\n%s", sub, errOut)
			}
		}
	})

	t.Run("invalid global args, non-positive timeout, and subcommand errors", func(t *testing.T) {
		cases := [][]string{
			{},
			{"unknown"},
			{"--timeout", "0s", "status"},
			{"--timeout", "-5s", "solve", "--year", "0", "--day", "0", "--part", "1"},
			{"status", "extra-arg"},
			{"solve", "--year", "0", "--day", "0", "--part", "1", "extra-arg"},
		}
		for _, args := range cases {
			client := &fakeControllerClient{}
			app, _, stderr, _ := newTestApp(client, nil, nil, "")
			code := app.Run(context.Background(), args)
			if code == 0 {
				t.Fatalf("args=%v exit code = 0, want non-zero", args)
			}
			if strings.TrimSpace(stderr.String()) == "" {
				t.Fatalf("args=%v expected error output on stderr", args)
			}
		}
	})
}

func TestApp_Status(t *testing.T) {
	t.Run("registered healthy solver prints sorted capabilities", func(t *testing.T) {
		client := &fakeControllerClient{
			getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
				return &pb.GetStatusResponse{
					ControllerBuildVersion: "v0.1.0",
					Solver: &pb.SolverStatus{
						Registered:          true,
						Healthy:             true,
						BuildVersion:        "v0.1.2",
						HeartbeatAgeSeconds: 12.34,
						Capabilities: []*pb.PuzzleKey{
							{Year: 2024, Day: 1, Part: 2},
							{Year: 0, Day: 0, Part: 1},
							{Year: 2024, Day: 1, Part: 1},
						},
					},
				}, nil
			},
		}
		app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
		code := app.Run(context.Background(), []string{"status"})
		if code != 0 {
			t.Fatalf("status exit code = %d, stderr = %q", code, stderr.String())
		}

		out := stdout.String()
		for _, want := range []string{
			"Controller Version: v0.1.0",
			"Solver State: registered",
			"Solver Health: healthy",
			"Solver Version: v0.1.2",
			"Heartbeat Age: 12.3s",
			"Capabilities: (0, 0, 1), (2024, 1, 1), (2024, 1, 2)",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout missing %q\nfull output:\n%s", want, out)
			}
		}
	})

	t.Run("registered stale solver", func(t *testing.T) {
		client := &fakeControllerClient{
			getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
				return &pb.GetStatusResponse{
					ControllerBuildVersion: "v0.1.0",
					Solver: &pb.SolverStatus{
						Registered:          true,
						Healthy:             false,
						BuildVersion:        "v0.1.2",
						HeartbeatAgeSeconds: 95.0,
					},
				}, nil
			},
		}
		app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
		code := app.Run(context.Background(), []string{"status"})
		if code != 0 {
			t.Fatalf("status exit code = %d, stderr = %q", code, stderr.String())
		}
		out := stdout.String()
		if !strings.Contains(out, "Solver State: registered") || !strings.Contains(out, "Solver Health: stale") {
			t.Fatalf("unexpected stale status output:\n%s", out)
		}
	})

	t.Run("unregistered solver", func(t *testing.T) {
		client := &fakeControllerClient{
			getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
				return &pb.GetStatusResponse{
					ControllerBuildVersion: "v0.1.0",
					Solver: &pb.SolverStatus{
						Registered: false,
						Healthy:    false,
					},
				}, nil
			},
		}
		app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
		code := app.Run(context.Background(), []string{"status"})
		if code != 0 {
			t.Fatalf("status exit code = %d, stderr = %q", code, stderr.String())
		}
		out := stdout.String()
		for _, want := range []string{
			"Solver State: unregistered",
			"Solver Health: stale",
			"Solver Version: none",
			"Heartbeat Age: n/a",
			"Capabilities: none",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout missing %q\nfull output:\n%s", want, out)
			}
		}
	})

	t.Run("dial error and rpc errors fail cleanly", func(t *testing.T) {
		app, _, stderr, _ := newTestApp(&fakeControllerClient{}, errors.New("connection refused"), nil, "")
		if code := app.Run(context.Background(), []string{"status"}); code == 0 {
			t.Fatalf("expected non-zero exit code on dial error")
		} else if !strings.Contains(stderr.String(), "connection refused") {
			t.Fatalf("stderr = %q, want connection refused", stderr.String())
		}

		for _, errCase := range []struct {
			err  error
			want string
		}{
			{status.Error(codes.Unavailable, "connection refused"), "unavailable"},
			{status.Error(codes.DeadlineExceeded, "timed out"), "timed out"},
		} {
			client := &fakeControllerClient{
				getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
					return nil, errCase.err
				},
			}
			app, _, stderr, _ := newTestApp(client, nil, nil, "")
			if code := app.Run(context.Background(), []string{"status"}); code == 0 {
				t.Fatalf("err=%v exit code = 0, want non-zero", errCase.err)
			} else if !strings.Contains(strings.ToLower(stderr.String()), errCase.want) {
				t.Fatalf("stderr = %q, want substring %q", stderr.String(), errCase.want)
			}
		}
	})
}

func TestApp_Solve(t *testing.T) {
	t.Run("day 0 defaults to empty input", func(t *testing.T) {
		client := &fakeControllerClient{
			solvePuzzleFn: func(_ context.Context, in *pb.SolvePuzzleRequest) (*pb.SolvePuzzleResponse, error) {
				return &pb.SolvePuzzleResponse{
					Answer:             "123",
					DurationMs:         4,
					SolverBuildVersion: "v0.1.0",
				}, nil
			},
		}
		app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
		code := app.Run(context.Background(), []string{"solve", "--year", "0", "--day", "0", "--part", "1"})
		if code != 0 {
			t.Fatalf("solve exit code = %d, stderr = %q", code, stderr.String())
		}
		if client.lastSolveReq == nil || client.lastSolveReq.GetPuzzle() == nil {
			t.Fatalf("SolvePuzzleRequest was not captured")
		}
		p := client.lastSolveReq.GetPuzzle()
		if p.GetYear() != 0 || p.GetDay() != 0 || p.GetPart() != 1 {
			t.Fatalf("puzzle = (%d, %d, %d), want (0, 0, 1)", p.GetYear(), p.GetDay(), p.GetPart())
		}
		if len(client.lastSolveReq.GetInput()) != 0 {
			t.Fatalf("input len = %d, want 0", len(client.lastSolveReq.GetInput()))
		}
		out := stdout.String()
		for _, want := range []string{"Answer: 123", "Duration: 4ms", "Solver Version: v0.1.0"} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout missing %q\nfull output:\n%s", want, out)
			}
		}
	})

	t.Run("explicit --input forwards exact bytes", func(t *testing.T) {
		client := &fakeControllerClient{
			solvePuzzleFn: func(_ context.Context, _ *pb.SolvePuzzleRequest) (*pb.SolvePuzzleResponse, error) {
				return &pb.SolvePuzzleResponse{Answer: "ok", SolverBuildVersion: "dev"}, nil
			},
		}
		app, _, stderr, _ := newTestApp(client, nil, nil, "")
		code := app.Run(context.Background(), []string{"solve", "--year", "2024", "--day", "2", "--part", "1", "--input", "hello\nworld"})
		if code != 0 {
			t.Fatalf("solve exit code = %d, stderr = %q", code, stderr.String())
		}
		if string(client.lastSolveReq.GetInput()) != "hello\nworld" {
			t.Fatalf("input = %q, want %q", string(client.lastSolveReq.GetInput()), "hello\nworld")
		}
	})

	t.Run("explicit --input-file reads file bytes", func(t *testing.T) {
		tmpPath := filepath.Join(t.TempDir(), "input.txt")
		wantBytes := []byte("line1\nline2\x00\xff")
		if err := os.WriteFile(tmpPath, wantBytes, 0o600); err != nil {
			t.Fatalf("WriteFile error = %v", err)
		}

		client := &fakeControllerClient{
			solvePuzzleFn: func(_ context.Context, _ *pb.SolvePuzzleRequest) (*pb.SolvePuzzleResponse, error) {
				return &pb.SolvePuzzleResponse{Answer: "ok", SolverBuildVersion: "dev"}, nil
			},
		}
		app, _, stderr, _ := newTestApp(client, nil, nil, "")
		code := app.Run(context.Background(), []string{"solve", "--year", "2024", "--day", "2", "--part", "1", "--input-file", tmpPath})
		if code != 0 {
			t.Fatalf("solve exit code = %d, stderr = %q", code, stderr.String())
		}
		if !bytes.Equal(client.lastSolveReq.GetInput(), wantBytes) {
			t.Fatalf("input = %v, want %v", client.lastSolveReq.GetInput(), wantBytes)
		}
	})

	t.Run("--input-file - reads from stdin", func(t *testing.T) {
		client := &fakeControllerClient{
			solvePuzzleFn: func(_ context.Context, _ *pb.SolvePuzzleRequest) (*pb.SolvePuzzleResponse, error) {
				return &pb.SolvePuzzleResponse{Answer: "ok", SolverBuildVersion: "dev"}, nil
			},
		}
		app, _, stderr, _ := newTestApp(client, nil, nil, "stdin-line1\nstdin-line2\n")
		code := app.Run(context.Background(), []string{"solve", "--year", "2024", "--day", "3", "--part", "2", "--input-file", "-"})
		if code != 0 {
			t.Fatalf("solve exit code = %d, stderr = %q", code, stderr.String())
		}
		if string(client.lastSolveReq.GetInput()) != "stdin-line1\nstdin-line2\n" {
			t.Fatalf("input = %q, want %q", string(client.lastSolveReq.GetInput()), "stdin-line1\nstdin-line2\n")
		}
	})

	t.Run("missing required flags, missing file, and mutually exclusive input flags", func(t *testing.T) {
		cases := [][]string{
			{"solve", "--day", "0", "--part", "1"},
			{"solve", "--year", "0", "--part", "1"},
			{"solve", "--year", "0", "--day", "0"},
			{"solve", "--year", "0", "--day", "0", "--part", "1", "--input", "a", "--input-file", "b"},
			{"solve", "--year", "0", "--day", "0", "--part", "1", "--input", "", "--input-file", "-"},
			{"solve", "--year", "0", "--day", "0", "--part", "1", "--input-file", filepath.Join(t.TempDir(), "does-not-exist.txt")},
		}
		for _, args := range cases {
			client := &fakeControllerClient{}
			app, _, stderr, _ := newTestApp(client, nil, nil, "")
			code := app.Run(context.Background(), args)
			if code == 0 {
				t.Fatalf("args=%v exit code = 0, want non-zero", args)
			}
			if strings.TrimSpace(stderr.String()) == "" {
				t.Fatalf("args=%v expected error output on stderr", args)
			}
		}
	})

	t.Run("rpc error codes map to readable stderr errors", func(t *testing.T) {
		cases := []struct {
			name    string
			dialErr error
			rpcErr  error
			want    string
		}{
			{name: "InvalidArgument", rpcErr: status.Error(codes.InvalidArgument, "bad puzzle key"), want: "invalid argument"},
			{name: "Unimplemented", rpcErr: status.Error(codes.Unimplemented, "puzzle not registered"), want: "not implemented"},
			{name: "Unavailable", rpcErr: status.Error(codes.Unavailable, "super solver is not registered"), want: "unavailable"},
			{name: "DeadlineExceeded", rpcErr: status.Error(codes.DeadlineExceeded, "puzzle timed out"), want: "timed out"},
			{name: "ResourceExhausted", rpcErr: status.Error(codes.ResourceExhausted, "message too large"), want: "size limit"},
			{name: "DialError", dialErr: errors.New("dial tcp 127.0.0.1:50051: connect: connection refused"), want: "connection refused"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				client := &fakeControllerClient{
					solvePuzzleFn: func(_ context.Context, _ *pb.SolvePuzzleRequest) (*pb.SolvePuzzleResponse, error) {
						return nil, tc.rpcErr
					},
				}
				app, _, stderr, _ := newTestApp(client, tc.dialErr, nil, "")
				code := app.Run(context.Background(), []string{"solve", "--year", "0", "--day", "0", "--part", "1"})
				if code == 0 {
					t.Fatalf("exit code = 0, want non-zero")
				}
				if !strings.Contains(strings.ToLower(stderr.String()), tc.want) {
					t.Fatalf("stderr = %q, want substring %q", stderr.String(), tc.want)
				}
			})
		}
	})
}

func TestApp_StatusM2FieldsAndSync(t *testing.T) {
	t.Run("sync flag sets ForceSync and bumps default timeout to 120s unless overridden", func(t *testing.T) {
		client := &fakeControllerClient{
			getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
				return &pb.GetStatusResponse{Solver: &pb.SolverStatus{}}, nil
			},
		}

		app, _, stderr, _ := newTestApp(client, nil, nil, "")
		if code := app.Run(context.Background(), []string{"status"}); code != 0 {
			t.Fatalf("status exit code = %d, stderr = %q", code, stderr.String())
		}
		if client.lastStatusReq.GetForceSync() {
			t.Fatalf("expected ForceSync=false for plain status")
		}

		app, _, stderr, _ = newTestApp(client, nil, nil, "")
		if code := app.Run(context.Background(), []string{"status", "--sync"}); code != 0 {
			t.Fatalf("status --sync exit code = %d, stderr = %q", code, stderr.String())
		}
		if !client.lastStatusReq.GetForceSync() {
			t.Fatalf("expected ForceSync=true for status --sync")
		}
		dl, ok := client.lastStatusCtx.Deadline()
		if !ok {
			t.Fatalf("expected deadline on status --sync RPC context")
		}
		if rem := time.Until(dl); rem < 118*time.Second || rem > 121*time.Second {
			t.Fatalf("status --sync timeout remaining = %v, want ~%v", rem, DefaultStatusSyncTimeout)
		}

		for _, args := range [][]string{
			{"--timeout", "5s", "status", "--sync"},
			{"status", "--sync", "--timeout", "5s"},
		} {
			app, _, stderr, _ = newTestApp(client, nil, nil, "")
			if code := app.Run(context.Background(), args); code != 0 {
				t.Fatalf("args=%v exit code = %d, stderr = %q", args, code, stderr.String())
			}
			dl, ok := client.lastStatusCtx.Deadline()
			if !ok {
				t.Fatalf("args=%v expected deadline", args)
			}
			if rem := time.Until(dl); rem < 3*time.Second || rem > 6*time.Second {
				t.Fatalf("args=%v timeout remaining = %v, want ~5s", args, rem)
			}
		}
	})

	t.Run("renders unconfigured, valid synced, and expired circuit-broken states", func(t *testing.T) {
		cases := []struct {
			name    string
			resp    *pb.GetStatusResponse
			wants   []string
			forbids []string
		}{
			{
				name: "unconfigured and not synced",
				resp: &pb.GetStatusResponse{
					ControllerBuildVersion: "v0.9.0",
					Solver:                 &pb.SolverStatus{},
					Session:                &pb.SessionStatus{State: pb.SessionState_SESSION_STATE_UNCONFIGURED},
					Stars:                  &pb.StarSummary{TotalStars: 0},
					NextPuzzle:             &pb.NextPuzzleStatus{HasNext: false, Reason: "session_unconfigured"},
				},
				wants: []string{
					"Controller Version: v0.9.0",
					"Solver State: unregistered",
					"AoC Session: unconfigured",
					"Stars: 0 (not synced)",
					"Next Puzzle: none (session_unconfigured)",
				},
				forbids: []string{"Alert Issue:"},
			},
			{
				name: "valid synced with next puzzle",
				resp: &pb.GetStatusResponse{
					ControllerBuildVersion: "v0.9.0",
					Solver:                 &pb.SolverStatus{Registered: true, Healthy: true, BuildVersion: "v0.9.0"},
					Session:                &pb.SessionStatus{State: pb.SessionState_SESSION_STATE_VALID},
					Stars: &pb.StarSummary{
						TotalStars: 5,
						Years: []*pb.YearStars{
							{Year: 2025, Stars: 2, MaxStars: 24},
							{Year: 2015, Stars: 3, MaxStars: 50},
						},
					},
					NextPuzzle: &pb.NextPuzzleStatus{
						HasNext: true,
						Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 2, Part: 2},
						Reason:  "eligible",
					},
				},
				wants: []string{
					"Solver State: registered",
					"Solver Health: healthy",
					"AoC Session: valid",
					"Stars: 5 (2015: 3/50, 2025: 2/24)",
					"Next Puzzle: 2015 Day 2 Part 2",
				},
				forbids: []string{"Alert Issue:"},
			},
			{
				name: "expired circuit-broken with alert issue",
				resp: &pb.GetStatusResponse{
					ControllerBuildVersion: "v0.9.0",
					Solver:                 &pb.SolverStatus{},
					Session:                &pb.SessionStatus{State: pb.SessionState_SESSION_STATE_EXPIRED, AlertIssueId: 99},
					Stars:                  &pb.StarSummary{TotalStars: 0},
					NextPuzzle:             &pb.NextPuzzleStatus{HasNext: false, Reason: "session_expired"},
				},
				wants: []string{
					"AoC Session: expired (circuit-broken)",
					"Alert Issue: #99",
					"Stars: 0 (not synced)",
					"Next Puzzle: none (session_expired)",
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				client := &fakeControllerClient{
					getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
						return tc.resp, nil
					},
				}
				app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
				code := app.Run(context.Background(), []string{"status"})
				if code != 0 {
					t.Fatalf("status exit code = %d, stderr = %q", code, stderr.String())
				}
				out := stdout.String()
				for _, w := range tc.wants {
					if !strings.Contains(out, w) {
						t.Errorf("stdout missing %q\nfull output:\n%s", w, out)
					}
				}
				for _, f := range tc.forbids {
					if strings.Contains(out, f) {
						t.Errorf("stdout unexpectedly contains %q\nfull output:\n%s", f, out)
					}
				}
			})
		}
	})
}

func TestApp_Spec(t *testing.T) {
	t.Run("writes only clean prose with trailing newline and uses 30s default timeout", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			prose     string
			wantExact string
		}{
			{
				name:      "appends newline when missing",
				prose:     "## --- Day 1: Not Quite Lisp ---\n\nSanta is trying.",
				wantExact: "## --- Day 1: Not Quite Lisp ---\n\nSanta is trying.\n",
			},
			{
				name:      "preserves single trailing newline",
				prose:     "## --- Day 1: Not Quite Lisp ---\n\nSanta is trying.\n",
				wantExact: "## --- Day 1: Not Quite Lisp ---\n\nSanta is trying.\n",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				client := &fakeControllerClient{
					getPuzzleSpecFn: func(_ context.Context, _ *pb.GetPuzzleSpecRequest) (*pb.GetPuzzleSpecResponse, error) {
						return &pb.GetPuzzleSpecResponse{
							Puzzle:    &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
							Prose:     tc.prose,
							FromCache: true,
						}, nil
					},
				}
				app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
				code := app.Run(context.Background(), []string{"spec", "--year", "2015", "--day", "1", "--part", "1"})
				if code != 0 {
					t.Fatalf("spec exit code = %d, stderr = %q", code, stderr.String())
				}
				if stdout.String() != tc.wantExact {
					t.Fatalf("stdout = %q, want %q", stdout.String(), tc.wantExact)
				}
				if stderr.String() != "" {
					t.Fatalf("unexpected stderr = %q", stderr.String())
				}
				p := client.lastSpecReq.GetPuzzle()
				if p.GetYear() != 2015 || p.GetDay() != 1 || p.GetPart() != 1 {
					t.Fatalf("puzzle = (%d, %d, %d), want (2015, 1, 1)", p.GetYear(), p.GetDay(), p.GetPart())
				}
				dl, ok := client.lastSpecCtx.Deadline()
				if !ok {
					t.Fatalf("expected deadline on spec RPC context")
				}
				if rem := time.Until(dl); rem < 28*time.Second || rem > 31*time.Second {
					t.Fatalf("spec timeout remaining = %v, want ~%v", rem, DefaultSpecTimeout)
				}
			})
		}
	})

	t.Run("explicit --timeout overrides DefaultSpecTimeout", func(t *testing.T) {
		client := &fakeControllerClient{
			getPuzzleSpecFn: func(_ context.Context, _ *pb.GetPuzzleSpecRequest) (*pb.GetPuzzleSpecResponse, error) {
				return &pb.GetPuzzleSpecResponse{Prose: "ok"}, nil
			},
		}
		app, _, stderr, _ := newTestApp(client, nil, nil, "")
		if code := app.Run(context.Background(), []string{"spec", "--year", "2015", "--day", "1", "--part", "1", "--timeout", "7s"}); code != 0 {
			t.Fatalf("spec exit code = %d, stderr = %q", code, stderr.String())
		}
		dl, ok := client.lastSpecCtx.Deadline()
		if !ok {
			t.Fatalf("expected deadline on spec RPC context")
		}
		if rem := time.Until(dl); rem < 5*time.Second || rem > 8*time.Second {
			t.Fatalf("spec timeout remaining = %v, want ~7s", rem)
		}
	})

	t.Run("missing required flags or extra args exit 2", func(t *testing.T) {
		cases := [][]string{
			{"spec", "--day", "1", "--part", "1"},
			{"spec", "--year", "2015", "--part", "1"},
			{"spec", "--year", "2015", "--day", "1"},
			{"spec", "--year", "2015", "--day", "1", "--part", "1", "extra"},
		}
		for _, args := range cases {
			client := &fakeControllerClient{}
			app, _, stderr, _ := newTestApp(client, nil, nil, "")
			if code := app.Run(context.Background(), args); code != 2 {
				t.Fatalf("args=%v exit code = %d, want 2", args, code)
			}
			if strings.TrimSpace(stderr.String()) == "" {
				t.Fatalf("args=%v expected error output on stderr", args)
			}
		}
	})

	t.Run("maps FailedPrecondition and Unauthenticated cleanly", func(t *testing.T) {
		for _, tc := range []struct {
			err  error
			want string
		}{
			{status.Error(codes.FailedPrecondition, "within 24-hour release buffer"), "precondition"},
			{status.Error(codes.Unauthenticated, "cookie invalid"), "authentication"},
		} {
			client := &fakeControllerClient{
				getPuzzleSpecFn: func(_ context.Context, _ *pb.GetPuzzleSpecRequest) (*pb.GetPuzzleSpecResponse, error) {
					return nil, tc.err
				},
			}
			app, _, stderr, _ := newTestApp(client, nil, nil, "")
			if code := app.Run(context.Background(), []string{"spec", "--year", "2025", "--day", "1", "--part", "1"}); code != 1 {
				t.Fatalf("err=%v exit code = %d, want 1", tc.err, code)
			}
			if !strings.Contains(strings.ToLower(stderr.String()), tc.want) {
				t.Fatalf("stderr = %q, want substring %q", stderr.String(), tc.want)
			}
		}
	})
}

func TestApp_Cookie(t *testing.T) {
	t.Run("accepts positional token and stdin dash, trims whitespace, never echoes secret", func(t *testing.T) {
		const secret = "super-secret-cookie-xyz"
		cases := []struct {
			name  string
			args  []string
			stdin string
		}{
			{
				name: "positional",
				args: []string{"cookie", "  " + secret + "  "},
			},
			{
				name:  "stdin dash",
				args:  []string{"cookie", "-"},
				stdin: "\n  " + secret + "\t\n",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				client := &fakeControllerClient{
					setCookieFn: func(_ context.Context, _ *pb.SetCookieRequest) (*pb.SetCookieResponse, error) {
						return &pb.SetCookieResponse{
							Session:            &pb.SessionStatus{State: pb.SessionState_SESSION_STATE_VALID},
							Stars:              &pb.StarSummary{TotalStars: 14},
							ClosedAlertIssueId: 42,
							Warning:            "issue close delayed",
						}, nil
					},
				}
				app, stdout, stderr, _ := newTestApp(client, nil, nil, tc.stdin)
				code := app.Run(context.Background(), tc.args)
				if code != 0 {
					t.Fatalf("cookie exit code = %d, stderr = %q", code, stderr.String())
				}
				if client.lastCookieReq.GetSession() != secret {
					t.Fatalf("SetCookieRequest.Session = %q, want %q", client.lastCookieReq.GetSession(), secret)
				}
				dl, ok := client.lastCookieCtx.Deadline()
				if !ok {
					t.Fatalf("expected deadline on cookie RPC context")
				}
				if rem := time.Until(dl); rem < 118*time.Second || rem > 121*time.Second {
					t.Fatalf("cookie timeout remaining = %v, want ~%v", rem, DefaultCookieTimeout)
				}
				out := stdout.String()
				for _, want := range []string{
					"Session Status: valid",
					"Total Stars: 14",
					"Closed Alert Issue: #42",
				} {
					if !strings.Contains(out, want) {
						t.Errorf("stdout missing %q:\n%s", want, out)
					}
				}
				if !strings.Contains(stderr.String(), "Warning: issue close delayed") {
					t.Errorf("stderr missing warning: %q", stderr.String())
				}
				if strings.Contains(out, secret) || strings.Contains(stderr.String(), secret) {
					t.Fatalf("raw secret token leaked in output: stdout=%q stderr=%q", out, stderr.String())
				}
			})
		}
	})

	t.Run("omits Closed Alert Issue and Warning when zero/empty", func(t *testing.T) {
		client := &fakeControllerClient{
			setCookieFn: func(_ context.Context, _ *pb.SetCookieRequest) (*pb.SetCookieResponse, error) {
				return &pb.SetCookieResponse{
					Session: &pb.SessionStatus{State: pb.SessionState_SESSION_STATE_VALID},
					Stars:   &pb.StarSummary{TotalStars: 0},
				}, nil
			},
		}
		app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
		if code := app.Run(context.Background(), []string{"cookie", "valid-token-only"}); code != 0 {
			t.Fatalf("cookie exit code = %d, stderr = %q", code, stderr.String())
		}
		if strings.Contains(stdout.String(), "Closed Alert Issue:") {
			t.Fatalf("unexpected Closed Alert Issue line in %q", stdout.String())
		}
		if stderr.String() != "" {
			t.Fatalf("unexpected stderr %q", stderr.String())
		}
	})

	t.Run("rejects missing, extra, or empty cookie args locally with exit 2 and no RPC", func(t *testing.T) {
		cases := []struct {
			name  string
			args  []string
			stdin string
		}{
			{name: "missing arg", args: []string{"cookie"}},
			{name: "extra args", args: []string{"cookie", "tok1", "tok2"}},
			{name: "empty positional", args: []string{"cookie", "   \t  "}},
			{name: "empty stdin", args: []string{"cookie", "-"}, stdin: " \n\t "},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				dialed := false
				client := &fakeControllerClient{}
				app, stdout, stderr, _ := newTestApp(client, nil, nil, tc.stdin)
				origDial := app.Dial
				app.Dial = func(ctx context.Context, addr string) (pb.ControllerServiceClient, func() error, error) {
					dialed = true
					return origDial(ctx, addr)
				}
				code := app.Run(context.Background(), tc.args)
				if code != 2 {
					t.Fatalf("exit code = %d, want 2 (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
				}
				if dialed || client.lastCookieReq != nil {
					t.Fatalf("expected no RPC dial on local validation error")
				}
			})
		}
	})

	t.Run("unauthenticated failure exits 1 and never echoes raw token", func(t *testing.T) {
		const secret = "bad-secret-token-999"
		client := &fakeControllerClient{
			setCookieFn: func(_ context.Context, _ *pb.SetCookieRequest) (*pb.SetCookieResponse, error) {
				return nil, status.Error(codes.Unauthenticated, "AoC session cookie is invalid or expired ("+secret+")")
			},
		}
		app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
		code := app.Run(context.Background(), []string{"cookie", secret})
		if code != 1 {
			t.Fatalf("exit code = %d, want 1", code)
		}
		if strings.Contains(stdout.String(), secret) || strings.Contains(stderr.String(), secret) {
			t.Fatalf("raw secret leaked on failure: stdout=%q stderr=%q", stdout.String(), stderr.String())
		}
		if !strings.Contains(strings.ToLower(stderr.String()), "authentication") {
			t.Fatalf("stderr = %q, want formatted authentication error", stderr.String())
		}
	})
}

func TestApp_Next(t *testing.T) {
	t.Run("default timeout is 30s and supports --timeout override", func(t *testing.T) {
		client := &fakeControllerClient{
			postNextProblemFn: func(_ context.Context, _ *pb.PostNextProblemRequest) (*pb.PostNextProblemResponse, error) {
				return &pb.PostNextProblemResponse{
					Action: pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE,
					Reason: "no_eligible_puzzle",
				}, nil
			},
		}

		app, _, stderr, _ := newTestApp(client, nil, nil, "")
		if code := app.Run(context.Background(), []string{"next"}); code != 0 {
			t.Fatalf("next exit code = %d, stderr = %q", code, stderr.String())
		}
		dl, ok := client.lastNextCtx.Deadline()
		if !ok {
			t.Fatalf("expected deadline on next RPC context")
		}
		if rem := time.Until(dl); rem < 28*time.Second || rem > DefaultNextTimeout+time.Second {
			t.Fatalf("next timeout remaining = %v, want ~%v", rem, DefaultNextTimeout)
		}

		for _, args := range [][]string{
			{"--timeout", "5s", "next"},
			{"next", "--timeout", "5s"},
		} {
			app, _, stderr, _ = newTestApp(client, nil, nil, "")
			if code := app.Run(context.Background(), args); code != 0 {
				t.Fatalf("args=%v exit code = %d, stderr = %q", args, code, stderr.String())
			}
			dl, ok = client.lastNextCtx.Deadline()
			if !ok {
				t.Fatalf("args=%v expected deadline on next RPC context", args)
			}
			if rem := time.Until(dl); rem < 3*time.Second || rem > 6*time.Second {
				t.Fatalf("args=%v timeout remaining = %v, want ~5s", args, rem)
			}
		}
	})

	t.Run("renders all five PostNextProblemAction variants", func(t *testing.T) {
		cases := []struct {
			name    string
			resp    *pb.PostNextProblemResponse
			wants   []string
			forbids []string
		}{
			{
				name: "created",
				resp: &pb.PostNextProblemResponse{
					Action: pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED,
					ActiveIssue: &pb.ActiveIssueStatus{
						HasActive: true,
						IssueId:   101,
						Puzzle:    &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
						Phase:     pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
					},
					Reason: "created",
				},
				wants: []string{
					"Action: created",
					"Issue: #101",
					"Puzzle: 2015 Day 1 Part 1",
					"Reason: created",
				},
			},
			{
				name: "already_active",
				resp: &pb.PostNextProblemResponse{
					Action: pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ALREADY_ACTIVE,
					ActiveIssue: &pb.ActiveIssueStatus{
						HasActive: true,
						IssueId:   101,
						Puzzle:    &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
						Phase:     pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY,
					},
					Reason: "active_issue_exists",
				},
				wants: []string{
					"Action: already_active",
					"Issue: #101",
					"Puzzle: 2015 Day 1 Part 1",
					"Reason: active_issue_exists",
				},
			},
			{
				name: "adopted",
				resp: &pb.PostNextProblemResponse{
					Action: pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ADOPTED,
					ActiveIssue: &pb.ActiveIssueStatus{
						HasActive: true,
						IssueId:   77,
						Puzzle:    &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1},
						Phase:     pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
					},
					Reason: "adopted_existing_issue",
				},
				wants: []string{
					"Action: adopted",
					"Issue: #77",
					"Puzzle: 2015 Day 2 Part 1",
					"Reason: adopted_existing_issue",
				},
			},
			{
				name: "auto_claimed",
				resp: &pb.PostNextProblemResponse{
					Action:        pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED,
					ClaimedPuzzle: &pb.PuzzleKey{Year: 2015, Day: 25, Part: 2},
					Reason:        "final_day_part2_auto_claimed",
				},
				wants: []string{
					"Action: auto_claimed",
					"Puzzle: 2015 Day 25 Part 2",
					"Reason: final_day_part2_auto_claimed",
				},
				forbids: []string{"Issue:"},
			},
			{
				name: "none",
				resp: &pb.PostNextProblemResponse{
					Action: pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE,
					Reason: "no_eligible_puzzle",
				},
				wants: []string{
					"Action: none",
					"Reason: no_eligible_puzzle",
				},
				forbids: []string{"Issue:", "Puzzle:"},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				client := &fakeControllerClient{
					postNextProblemFn: func(_ context.Context, _ *pb.PostNextProblemRequest) (*pb.PostNextProblemResponse, error) {
						return tc.resp, nil
					},
				}
				app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
				code := app.Run(context.Background(), []string{"next"})
				if code != 0 {
					t.Fatalf("next exit code = %d, stderr = %q", code, stderr.String())
				}
				out := stdout.String()
				for _, w := range tc.wants {
					if !strings.Contains(out, w) {
						t.Errorf("stdout missing %q\nfull output:\n%s", w, out)
					}
				}
				for _, f := range tc.forbids {
					if strings.Contains(out, f) {
						t.Errorf("stdout unexpectedly contains %q\nfull output:\n%s", f, out)
					}
				}
			})
		}
	})

	t.Run("formats FailedPrecondition error with exit code 1", func(t *testing.T) {
		client := &fakeControllerClient{
			postNextProblemFn: func(_ context.Context, _ *pb.PostNextProblemRequest) (*pb.PostNextProblemResponse, error) {
				return nil, status.Error(codes.FailedPrecondition, "session expired")
			},
		}
		app, _, stderr, _ := newTestApp(client, nil, nil, "")
		code := app.Run(context.Background(), []string{"next"})
		if code != 1 {
			t.Fatalf("exit code = %d, want 1", code)
		}
		errOut := stderr.String()
		if !strings.Contains(errOut, "precondition not met") || !strings.Contains(errOut, "session expired") {
			t.Fatalf("unexpected stderr = %q", errOut)
		}
	})

	t.Run("rejects invalid positional args and unknown flags with exit code 2", func(t *testing.T) {
		for _, args := range [][]string{
			{"next", "extra"},
			{"next", "--bogus"},
		} {
			dialed := false
			client := &fakeControllerClient{}
			app, _, stderr, _ := newTestApp(client, nil, nil, "")
			origDial := app.Dial
			app.Dial = func(ctx context.Context, addr string) (pb.ControllerServiceClient, func() error, error) {
				dialed = true
				return origDial(ctx, addr)
			}
			code := app.Run(context.Background(), args)
			if code != 2 {
				t.Fatalf("args=%v exit code = %d, want 2 (stderr=%q)", args, code, stderr.String())
			}
			if strings.TrimSpace(stderr.String()) == "" {
				t.Fatalf("args=%v expected error output on stderr", args)
			}
			if dialed || client.lastNextReq != nil {
				t.Fatalf("args=%v expected no RPC dial on local validation error", args)
			}
		}
	})

	t.Run("next --help exits 0", func(t *testing.T) {
		app, _, _, _ := newTestApp(&fakeControllerClient{}, nil, nil, "")
		if code := app.Run(context.Background(), []string{"next", "--help"}); code != 0 {
			t.Fatalf("next --help exit code = %d, want 0", code)
		}
	})
}

func TestApp_StatusM3Fields(t *testing.T) {
	fixedNow := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)

	t.Run("renders dry-run true, active issue, and active cooldown", func(t *testing.T) {
		client := &fakeControllerClient{
			getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
				return &pb.GetStatusResponse{
					ControllerBuildVersion: "v0.18.0",
					Solver:                 &pb.SolverStatus{},
					Session:                &pb.SessionStatus{State: pb.SessionState_SESSION_STATE_VALID},
					Stars:                  &pb.StarSummary{TotalStars: 0},
					NextPuzzle:             &pb.NextPuzzleStatus{HasNext: true, Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}},
					DryRunSubmit:           true,
					ActiveIssue: &pb.ActiveIssueStatus{
						HasActive:  true,
						IssueId:    42,
						Puzzle:     &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
						Phase:      pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
						AgeSeconds: 125,
					},
					NextSubmitAllowedUnix: fixedNow.Add(90 * time.Second).Unix(),
				}, nil
			},
		}
		app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
		app.Now = func() time.Time { return fixedNow }

		if code := app.Run(context.Background(), []string{"status"}); code != 0 {
			t.Fatalf("status exit code = %d, stderr = %q", code, stderr.String())
		}
		out := stdout.String()
		for _, want := range []string{
			"Dry-Run Submit: true",
			"Active Issue: #42 (2015 Day 1 Part 1, phase=coding, age=2m5s)",
			"Submit Cooldown: active (1m30s remaining, until 2026-01-15T12:01:30Z)",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout missing %q\nfull output:\n%s", want, out)
			}
		}
	})

	t.Run("renders dry-run false, no active issue, and no cooldown", func(t *testing.T) {
		for _, cooldownUnix := range []int64{0, fixedNow.Add(-10 * time.Second).Unix()} {
			client := &fakeControllerClient{
				getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
					return &pb.GetStatusResponse{
						ControllerBuildVersion: "v0.18.0",
						Solver:                 &pb.SolverStatus{},
						DryRunSubmit:           false,
						NextSubmitAllowedUnix:  cooldownUnix,
					}, nil
				},
			}
			app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
			app.Now = func() time.Time { return fixedNow }

			if code := app.Run(context.Background(), []string{"status"}); code != 0 {
				t.Fatalf("status exit code = %d, stderr = %q", code, stderr.String())
			}
			out := stdout.String()
			for _, want := range []string{
				"Dry-Run Submit: false",
				"Active Issue: none",
				"Submit Cooldown: none",
			} {
				if !strings.Contains(out, want) {
					t.Errorf("cooldownUnix=%d stdout missing %q\nfull output:\n%s", cooldownUnix, want, out)
				}
			}
		}
	})

	t.Run("renders all remaining active issue phases", func(t *testing.T) {
		phases := []struct {
			phase pb.ActiveIssuePhase
			want  string
		}{
			{pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY, "phase=waiting_for_deploy"},
			{pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_COOLDOWN, "phase=waiting_cooldown"},
			{pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_VALIDATING, "phase=validating"},
			{pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_MANUAL_FOLLOWUP, "phase=manual_followup"},
		}
		for _, tc := range phases {
			client := &fakeControllerClient{
				getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
					return &pb.GetStatusResponse{
						ControllerBuildVersion: "v0.18.0",
						Solver:                 &pb.SolverStatus{},
						ActiveIssue: &pb.ActiveIssueStatus{
							HasActive:  true,
							IssueId:    9,
							Puzzle:     &pb.PuzzleKey{Year: 2015, Day: 3, Part: 2},
							Phase:      tc.phase,
							AgeSeconds: 5,
						},
					}, nil
				},
			}
			app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
			app.Now = func() time.Time { return fixedNow }

			if code := app.Run(context.Background(), []string{"status"}); code != 0 {
				t.Fatalf("status exit code = %d, stderr = %q", code, stderr.String())
			}
			if !strings.Contains(stdout.String(), tc.want) {
				t.Errorf("stdout missing %q\nfull output:\n%s", tc.want, stdout.String())
			}
		}
	})
}

func TestApp_Unstick(t *testing.T) {
	t.Run("default timeout is 30s and supports --timeout override", func(t *testing.T) {
		client := &fakeControllerClient{
			unstickPuzzleFn: func(_ context.Context, in *pb.UnstickPuzzleRequest) (*pb.UnstickPuzzleResponse, error) {
				return &pb.UnstickPuzzleResponse{
					Puzzle:              in.GetPuzzle(),
					IssueId:             12,
					PreviousReason:      "wrong_answer",
					RemainingStuckCount: 2,
				}, nil
			},
		}

		app, _, stderr, _ := newTestApp(client, nil, nil, "")
		if code := app.Run(context.Background(), []string{"unstick", "--year", "2015", "--day", "1", "--part", "1"}); code != 0 {
			t.Fatalf("unstick exit code = %d, stderr = %q", code, stderr.String())
		}
		dl, ok := client.lastUnstickCtx.Deadline()
		if !ok {
			t.Fatalf("expected deadline on unstick RPC context")
		}
		if rem := time.Until(dl); rem < 28*time.Second || rem > DefaultUnstickTimeout+time.Second {
			t.Fatalf("unstick timeout remaining = %v, want ~%v", rem, DefaultUnstickTimeout)
		}

		for _, args := range [][]string{
			{"--timeout", "5s", "unstick", "--year", "2015", "--day", "1", "--part", "1"},
			{"unstick", "--timeout", "5s", "--year", "2015", "--day", "1", "--part", "1"},
		} {
			app, _, stderr, _ = newTestApp(client, nil, nil, "")
			if code := app.Run(context.Background(), args); code != 0 {
				t.Fatalf("args=%v exit code = %d, stderr = %q", args, code, stderr.String())
			}
			dl, ok = client.lastUnstickCtx.Deadline()
			if !ok {
				t.Fatalf("args=%v expected deadline on unstick RPC context", args)
			}
			if rem := time.Until(dl); rem < 3*time.Second || rem > 6*time.Second {
				t.Fatalf("args=%v timeout remaining = %v, want ~5s", args, rem)
			}
		}
	})

	t.Run("valid invocation prints coordinates, issue ID, previous reason, and remaining stuck count", func(t *testing.T) {
		client := &fakeControllerClient{
			unstickPuzzleFn: func(_ context.Context, in *pb.UnstickPuzzleRequest) (*pb.UnstickPuzzleResponse, error) {
				return &pb.UnstickPuzzleResponse{
					Puzzle:              in.GetPuzzle(),
					IssueId:             12,
					PreviousReason:      "wrong_answer",
					RemainingStuckCount: 2,
				}, nil
			},
		}

		app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
		code := app.Run(context.Background(), []string{"unstick", "--year", "2015", "--day", "1", "--part", "1"})
		if code != 0 {
			t.Fatalf("unstick exit code = %d, stderr = %q", code, stderr.String())
		}
		p := client.lastUnstickReq.GetPuzzle()
		if p == nil || p.GetYear() != 2015 || p.GetDay() != 1 || p.GetPart() != 1 {
			t.Fatalf("UnstickPuzzleRequest.Puzzle = %v, want (2015, 1, 1)", p)
		}
		out := stdout.String()
		for _, want := range []string{
			"Unstuck: 2015 Day 1 Part 1",
			"Issue: #12",
			"Previous Reason: wrong_answer",
			"Remaining Stuck: 2",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout missing %q\nfull output:\n%s", want, out)
			}
		}
		if stderr.String() != "" {
			t.Errorf("unexpected stderr = %q", stderr.String())
		}
	})

	t.Run("omits Issue line when IssueId <= 0 and handles fallback puzzle/reason", func(t *testing.T) {
		client := &fakeControllerClient{
			unstickPuzzleFn: func(_ context.Context, _ *pb.UnstickPuzzleRequest) (*pb.UnstickPuzzleResponse, error) {
				return &pb.UnstickPuzzleResponse{
					Puzzle:              nil,
					IssueId:             0,
					PreviousReason:      "",
					RemainingStuckCount: 0,
				}, nil
			},
		}

		app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
		code := app.Run(context.Background(), []string{"unstick", "--year", "2016", "--day", "3", "--part", "2"})
		if code != 0 {
			t.Fatalf("unstick exit code = %d, stderr = %q", code, stderr.String())
		}
		out := stdout.String()
		for _, want := range []string{
			"Unstuck: 2016 Day 3 Part 2",
			"Previous Reason: unknown",
			"Remaining Stuck: 0",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout missing %q\nfull output:\n%s", want, out)
			}
		}
		if strings.Contains(out, "Issue:") {
			t.Errorf("stdout unexpectedly contains Issue line:\n%s", out)
		}
	})

	t.Run("missing required flags, unexpected args, and unknown flags exit 2 without dialing", func(t *testing.T) {
		cases := [][]string{
			{"unstick"},
			{"unstick", "--day", "1", "--part", "1"},
			{"unstick", "--year", "2015", "--part", "1"},
			{"unstick", "--year", "2015", "--day", "1"},
			{"unstick", "--year", "2015", "--day", "1", "--part", "1", "extra"},
			{"unstick", "--bogus"},
		}
		for _, args := range cases {
			dialed := false
			client := &fakeControllerClient{}
			app, _, stderr, _ := newTestApp(client, nil, nil, "")
			origDial := app.Dial
			app.Dial = func(ctx context.Context, addr string) (pb.ControllerServiceClient, func() error, error) {
				dialed = true
				return origDial(ctx, addr)
			}
			code := app.Run(context.Background(), args)
			if code != 2 {
				t.Fatalf("args=%v exit code = %d, want 2 (stderr=%q)", args, code, stderr.String())
			}
			if strings.TrimSpace(stderr.String()) == "" {
				t.Fatalf("args=%v expected error output on stderr", args)
			}
			if dialed || client.lastUnstickReq != nil {
				t.Fatalf("args=%v expected no RPC dial on local validation error", args)
			}
		}
	})

	t.Run("unstick --help exits 0", func(t *testing.T) {
		app, _, _, _ := newTestApp(&fakeControllerClient{}, nil, nil, "")
		if code := app.Run(context.Background(), []string{"unstick", "--help"}); code != 0 {
			t.Fatalf("unstick --help exit code = %d, want 0", code)
		}
	})

	t.Run("gRPC errors map to exit code 1 with readable stderr", func(t *testing.T) {
		cases := []struct {
			name   string
			rpcErr error
			want   string
		}{
			{name: "InvalidArgument", rpcErr: status.Error(codes.InvalidArgument, "invalid puzzle"), want: "invalid argument"},
			{name: "FailedPrecondition", rpcErr: status.Error(codes.FailedPrecondition, "puzzle is not stuck"), want: "precondition not met"},
			{name: "Unavailable", rpcErr: status.Error(codes.Unavailable, "storage down"), want: "unavailable"},
			{name: "DeadlineExceeded", rpcErr: status.Error(codes.DeadlineExceeded, "timed out"), want: "timed out"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				client := &fakeControllerClient{
					unstickPuzzleFn: func(_ context.Context, _ *pb.UnstickPuzzleRequest) (*pb.UnstickPuzzleResponse, error) {
						return nil, tc.rpcErr
					},
				}
				app, _, stderr, _ := newTestApp(client, nil, nil, "")
				code := app.Run(context.Background(), []string{"unstick", "--year", "2015", "--day", "1", "--part", "1"})
				if code != 1 {
					t.Fatalf("exit code = %d, want 1", code)
				}
				if !strings.Contains(strings.ToLower(stderr.String()), tc.want) {
					t.Fatalf("stderr = %q, want substring %q", stderr.String(), tc.want)
				}
			})
		}
	})
}

func TestApp_StatusM4Fields(t *testing.T) {
	fixedNow := time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC)

	t.Run("renders active issue retry progress and sorted stuck puzzles", func(t *testing.T) {
		client := &fakeControllerClient{
			getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
				return &pb.GetStatusResponse{
					ControllerBuildVersion: "v0.21.0",
					Solver:                 &pb.SolverStatus{},
					ActiveIssue: &pb.ActiveIssueStatus{
						HasActive:             true,
						IssueId:               42,
						Puzzle:                &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
						Phase:                 pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
						AgeSeconds:            125,
						WrongAnswerRetries:    2,
						MaxWrongAnswerRetries: 5,
						RuntimeRetries:        1,
						MaxRuntimeRetries:     3,
						AttemptCycle:          2,
					},
					StuckPuzzles: []*pb.StuckPuzzleStatus{
						{
							Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 3, Part: 1},
							IssueId: 0,
							Reason:  "timeout",
						},
						{
							Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1},
							IssueId: 4,
							Reason:  "runtime_error",
						},
						{
							Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
							IssueId: 1,
							Reason:  "wrong_answer",
						},
					},
				}, nil
			},
		}
		app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
		app.Now = func() time.Time { return fixedNow }

		if code := app.Run(context.Background(), []string{"status"}); code != 0 {
			t.Fatalf("status exit code = %d, stderr = %q", code, stderr.String())
		}
		out := stdout.String()
		for _, want := range []string{
			"Active Issue: #42 (2015 Day 1 Part 1, phase=coding, age=2m5s, wrong=2/5, runtime=1/3, cycle=2)",
			"Stuck Puzzles:\n  2015 Day 1 Part 1 (#1, reason=wrong_answer)\n  2015 Day 2 Part 1 (#4, reason=runtime_error)\n  2015 Day 3 Part 1 (reason=timeout)",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("stdout missing %q\nfull output:\n%s", want, out)
			}
		}
	})

	t.Run("renders Stuck Puzzles: none when empty", func(t *testing.T) {
		client := &fakeControllerClient{
			getStatusFn: func(_ context.Context, _ *pb.GetStatusRequest) (*pb.GetStatusResponse, error) {
				return &pb.GetStatusResponse{
					ControllerBuildVersion: "v0.21.0",
					Solver:                 &pb.SolverStatus{},
				}, nil
			},
		}
		app, stdout, stderr, _ := newTestApp(client, nil, nil, "")
		app.Now = func() time.Time { return fixedNow }

		if code := app.Run(context.Background(), []string{"status"}); code != 0 {
			t.Fatalf("status exit code = %d, stderr = %q", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "Stuck Puzzles: none") {
			t.Fatalf("stdout missing 'Stuck Puzzles: none'\nfull output:\n%s", stdout.String())
		}
	})
}
