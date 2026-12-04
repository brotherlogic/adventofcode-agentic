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

	getStatusFn   func(ctx context.Context, in *pb.GetStatusRequest) (*pb.GetStatusResponse, error)
	solvePuzzleFn func(ctx context.Context, in *pb.SolvePuzzleRequest) (*pb.SolvePuzzleResponse, error)

	lastStatusCtx context.Context
	lastSolveCtx  context.Context
	lastSolveReq  *pb.SolvePuzzleRequest
}

func (f *fakeControllerClient) GetStatus(ctx context.Context, in *pb.GetStatusRequest, _ ...grpc.CallOption) (*pb.GetStatusResponse, error) {
	f.lastStatusCtx = ctx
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
