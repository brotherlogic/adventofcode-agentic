// Package main implements the aocctl operator CLI for inspecting Controller
// status and invoking on-demand puzzle solves.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

const (
	// DefaultAddr is the fallback Controller gRPC address when AOCCTL_ADDR and --addr are unset.
	DefaultAddr = "localhost:50051"
	// EnvAddr is the environment variable overriding DefaultAddr.
	EnvAddr = "AOCCTL_ADDR"
	// DefaultStatusTimeout is the default RPC timeout for `aocctl status`.
	DefaultStatusTimeout = 10 * time.Second
	// DefaultSolveTimeout is the default RPC timeout for `aocctl solve`.
	DefaultSolveTimeout = 65 * time.Second
	// DefaultMaxMsgSize is the 16 MiB gRPC send/receive message limit.
	DefaultMaxMsgSize = 16 << 20
)

// DialFunc dials the Controller gRPC endpoint and returns a client and close callback.
type DialFunc func(ctx context.Context, addr string) (pb.ControllerServiceClient, func() error, error)

// App encapsulates I/O streams, environment lookup, and gRPC dialing for aocctl.
type App struct {
	Stdout io.Writer
	Stderr io.Writer
	Stdin  io.Reader
	Getenv func(string) string
	Dial   DialFunc
}

// NewApp returns an App configured with standard OS streams, env lookup, and gRPC dialer.
func NewApp() *App {
	return &App{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Stdin:  os.Stdin,
		Getenv: os.Getenv,
		Dial:   defaultDial,
	}
}

func defaultDial(_ context.Context, addr string) (pb.ControllerServiceClient, func() error, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(DefaultMaxMsgSize),
			grpc.MaxCallSendMsgSize(DefaultMaxMsgSize),
		),
	)
	if err != nil {
		return nil, nil, err
	}
	return pb.NewControllerServiceClient(conn), conn.Close, nil
}

func (a *App) withDefaults() App {
	cfg := *a
	if cfg.Stdout == nil {
		cfg.Stdout = os.Stdout
	}
	if cfg.Stderr == nil {
		cfg.Stderr = os.Stderr
	}
	if cfg.Stdin == nil {
		cfg.Stdin = os.Stdin
	}
	if cfg.Getenv == nil {
		cfg.Getenv = os.Getenv
	}
	if cfg.Dial == nil {
		cfg.Dial = defaultDial
	}
	return cfg
}

// Run parses CLI arguments, executes the requested subcommand, and returns a process exit code.
func (a *App) Run(ctx context.Context, args []string) int {
	app := a.withDefaults()
	if ctx == nil {
		ctx = context.Background()
	}

	addr := strings.TrimSpace(app.Getenv(EnvAddr))
	if addr == "" {
		addr = DefaultAddr
	}
	var timeout time.Duration

	rootFS := flag.NewFlagSet("aocctl", flag.ContinueOnError)
	rootFS.SetOutput(app.Stderr)
	registerCommonFlags(rootFS, &addr, &timeout)
	rootFS.Usage = func() {
		printRootUsage(app.Stderr)
	}

	if err := rootFS.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	timeoutSet := visitedFlags(rootFS)["timeout"]
	rest := rootFS.Args()
	if len(rest) == 0 {
		_, _ = fmt.Fprintln(app.Stderr, "error: missing subcommand (expected 'status' or 'solve')")
		printRootUsage(app.Stderr)
		return 2
	}

	subcmd := rest[0]
	subArgs := rest[1:]

	switch subcmd {
	case "status":
		if !timeoutSet {
			timeout = DefaultStatusTimeout
		}
		return app.runStatus(ctx, addr, timeout, subArgs)
	case "solve":
		if !timeoutSet {
			timeout = DefaultSolveTimeout
		}
		return app.runSolve(ctx, addr, timeout, subArgs)
	case "help", "-h", "--help":
		printRootUsage(app.Stdout)
		return 0
	default:
		_, _ = fmt.Fprintf(app.Stderr, "error: unknown subcommand %q\n", subcmd)
		printRootUsage(app.Stderr)
		return 2
	}
}

func registerCommonFlags(fs *flag.FlagSet, addr *string, timeout *time.Duration) {
	fs.StringVar(addr, "addr", *addr, "Controller gRPC address (default from AOCCTL_ADDR or localhost:50051)")
	fs.DurationVar(timeout, "timeout", *timeout, "RPC timeout duration")
}

func visitedFlags(fs *flag.FlagSet) map[string]bool {
	seen := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		seen[f.Name] = true
	})
	return seen
}

func printRootUsage(w io.Writer) {
	_, _ = fmt.Fprintln(w, "Usage: aocctl [--addr <host:port>] [--timeout <duration>] <status|solve> [flags]")
	_, _ = fmt.Fprintln(w, "Subcommands:")
	_, _ = fmt.Fprintln(w, "  status  Inspect Controller and Super Solver registration/health status")
	_, _ = fmt.Fprintln(w, "  solve   Execute an on-demand puzzle solve via Controller")
}

func (a App) runStatus(ctx context.Context, addr string, timeout time.Duration, args []string) int {
	fs := flag.NewFlagSet("aocctl status", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	registerCommonFlags(fs, &addr, &timeout)

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(a.Stderr, "error: unexpected arguments for status: %v\n", fs.Args())
		return 2
	}

	var resp *pb.GetStatusResponse
	if code := a.callController(ctx, "status", addr, timeout, func(callCtx context.Context, client pb.ControllerServiceClient) error {
		var err error
		resp, err = client.GetStatus(callCtx, &pb.GetStatusRequest{})
		return err
	}); code != 0 {
		return code
	}

	ctrlVer := strings.TrimSpace(resp.GetControllerBuildVersion())
	if ctrlVer == "" {
		ctrlVer = "unknown"
	}

	ss := resp.GetSolver()
	regState := "unregistered"
	healthState := "stale"
	solverVer := "none"
	heartbeatAge := "n/a"
	capsText := "none"

	if ss != nil && ss.GetRegistered() {
		regState = "registered"
		if ss.GetHealthy() {
			healthState = "healthy"
		}
		if v := strings.TrimSpace(ss.GetBuildVersion()); v != "" {
			solverVer = v
		}
		heartbeatAge = fmt.Sprintf("%.1fs", ss.GetHeartbeatAgeSeconds())
		capsText = formatCapabilities(ss.GetCapabilities())
	}

	_, _ = fmt.Fprintf(a.Stdout, "Controller Version: %s\n", ctrlVer)
	_, _ = fmt.Fprintf(a.Stdout, "Solver State: %s\n", regState)
	_, _ = fmt.Fprintf(a.Stdout, "Solver Health: %s\n", healthState)
	_, _ = fmt.Fprintf(a.Stdout, "Solver Version: %s\n", solverVer)
	_, _ = fmt.Fprintf(a.Stdout, "Heartbeat Age: %s\n", heartbeatAge)
	_, _ = fmt.Fprintf(a.Stdout, "Capabilities: %s\n", capsText)
	return 0
}

func (a App) runSolve(ctx context.Context, addr string, timeout time.Duration, args []string) int {
	fs := flag.NewFlagSet("aocctl solve", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	registerCommonFlags(fs, &addr, &timeout)

	var year, day, part int
	var inputText, inputFile string
	fs.IntVar(&year, "year", 0, "Puzzle year (required; use 0 for smoke puzzle)")
	fs.IntVar(&day, "day", 0, "Puzzle day (required; use 0 for smoke puzzle)")
	fs.IntVar(&part, "part", 0, "Puzzle part (required; 1 or 2)")
	fs.StringVar(&inputText, "input", "", "Inline puzzle input text")
	fs.StringVar(&inputFile, "input-file", "", "Path to puzzle input file, or '-' for stdin")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(a.Stderr, "error: unexpected arguments for solve: %v\n", fs.Args())
		return 2
	}

	seen := visitedFlags(fs)
	var missing []string
	for _, reqFlag := range []string{"year", "day", "part"} {
		if !seen[reqFlag] {
			missing = append(missing, "--"+reqFlag)
		}
	}
	if len(missing) > 0 {
		_, _ = fmt.Fprintf(a.Stderr, "error: missing required flags: %s\n", strings.Join(missing, ", "))
		return 2
	}
	if seen["input"] && seen["input-file"] {
		_, _ = fmt.Fprintln(a.Stderr, "error: --input and --input-file are mutually exclusive")
		return 2
	}

	inputBytes, err := readSolveInput(seen["input"], inputText, seen["input-file"], inputFile, a.Stdin)
	if err != nil {
		_, _ = fmt.Fprintf(a.Stderr, "error: %v\n", err)
		return 1
	}

	var resp *pb.SolvePuzzleResponse
	if code := a.callController(ctx, "solve", addr, timeout, func(callCtx context.Context, client pb.ControllerServiceClient) error {
		var callErr error
		resp, callErr = client.SolvePuzzle(callCtx, &pb.SolvePuzzleRequest{
			Puzzle: &pb.PuzzleKey{
				Year: int32(year),
				Day:  int32(day),
				Part: int32(part),
			},
			Input: inputBytes,
		})
		return callErr
	}); code != 0 {
		return code
	}

	_, _ = fmt.Fprintf(a.Stdout, "Answer: %s\n", resp.GetAnswer())
	_, _ = fmt.Fprintf(a.Stdout, "Duration: %dms\n", resp.GetDurationMs())
	_, _ = fmt.Fprintf(a.Stdout, "Solver Version: %s\n", resp.GetSolverBuildVersion())
	return 0
}

func readSolveInput(hasInput bool, inputText string, hasFile bool, inputFile string, stdin io.Reader) ([]byte, error) {
	if hasInput {
		return []byte(inputText), nil
	}
	if !hasFile {
		return nil, nil
	}
	if inputFile == "-" {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return nil, fmt.Errorf("reading stdin input: %w", err)
		}
		return data, nil
	}
	data, err := os.ReadFile(inputFile)
	if err != nil {
		return nil, fmt.Errorf("reading input file %q: %w", inputFile, err)
	}
	return data, nil
}

func (a App) callController(
	ctx context.Context,
	op string,
	addr string,
	timeout time.Duration,
	fn func(context.Context, pb.ControllerServiceClient) error,
) int {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		_, _ = fmt.Fprintln(a.Stderr, "error: --addr must not be empty")
		return 2
	}
	if timeout <= 0 {
		_, _ = fmt.Fprintf(a.Stderr, "error: --timeout must be positive (got %v)\n", timeout)
		return 2
	}

	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	client, closeFn, err := a.Dial(callCtx, addr)
	if err != nil {
		_, _ = fmt.Fprintf(a.Stderr, "error: %s\n", formatRPCError(op, addr, err))
		return 1
	}
	if closeFn != nil {
		defer func() {
			_ = closeFn()
		}()
	}

	if err := fn(callCtx, client); err != nil {
		_, _ = fmt.Fprintf(a.Stderr, "error: %s\n", formatRPCError(op, addr, err))
		return 1
	}
	return 0
}

func formatCapabilities(caps []*pb.PuzzleKey) string {
	if len(caps) == 0 {
		return "none"
	}

	sorted := make([]*pb.PuzzleKey, 0, len(caps))
	for _, k := range caps {
		if k == nil {
			continue
		}
		sorted = append(sorted, &pb.PuzzleKey{
			Year: k.GetYear(),
			Day:  k.GetDay(),
			Part: k.GetPart(),
		})
	}
	if len(sorted) == 0 {
		return "none"
	}

	slices.SortFunc(sorted, puzzle.CompareKeys)
	parts := make([]string, len(sorted))
	for i, k := range sorted {
		parts[i] = fmt.Sprintf("(%d, %d, %d)", k.GetYear(), k.GetDay(), k.GetPart())
	}
	return strings.Join(parts, ", ")
}

func formatRPCError(op, addr string, err error) string {
	if st, ok := status.FromError(err); ok {
		switch st.Code() {
		case codes.InvalidArgument:
			return fmt.Sprintf("%s failed (invalid argument): %s", op, st.Message())
		case codes.Unimplemented:
			return fmt.Sprintf("%s failed (not implemented): %s", op, st.Message())
		case codes.Unavailable:
			return fmt.Sprintf("%s failed (unavailable at %s): %s", op, addr, st.Message())
		case codes.DeadlineExceeded:
			return fmt.Sprintf("%s failed (timed out calling %s): %s", op, addr, st.Message())
		case codes.ResourceExhausted:
			return fmt.Sprintf("%s failed (exceeded size limit): %s", op, st.Message())
		default:
			return fmt.Sprintf("%s failed (%s): %s", op, st.Code(), st.Message())
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Sprintf("%s failed (timed out calling %s): %v", op, addr, err)
	}
	return fmt.Sprintf("%s failed (connecting to %s): %v", op, addr, err)
}
