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
	// DefaultStatusSyncTimeout is the default RPC timeout for `aocctl status --sync`.
	DefaultStatusSyncTimeout = 120 * time.Second
	// DefaultSolveTimeout is the default RPC timeout for `aocctl solve`.
	DefaultSolveTimeout = 65 * time.Second
	// DefaultSpecTimeout is the default RPC timeout for `aocctl spec`.
	DefaultSpecTimeout = 30 * time.Second
	// DefaultCookieTimeout is the default RPC timeout for `aocctl cookie`.
	DefaultCookieTimeout = 120 * time.Second
	// DefaultNextTimeout is the default RPC timeout for `aocctl next`.
	DefaultNextTimeout = 30 * time.Second
	// DefaultUnstickTimeout is the default RPC timeout for `aocctl unstick`.
	DefaultUnstickTimeout = 30 * time.Second
	// DefaultBackfillTimeout is the default RPC timeout for `aocctl backfill-attempts`.
	DefaultBackfillTimeout = 60 * time.Second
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
	Now    func() time.Time
	// GH runs the operator's gh CLI (used by backfill-attempts); defaults to the gh binary on PATH.
	GH GHRunner
}

// NewApp returns an App configured with standard OS streams, env lookup, and gRPC dialer.
func NewApp() *App {
	return &App{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Stdin:  os.Stdin,
		Getenv: os.Getenv,
		Dial:   defaultDial,
		Now:    time.Now,
		GH:     defaultGH,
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
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.GH == nil {
		cfg.GH = defaultGH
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
		_, _ = fmt.Fprintln(app.Stderr, "error: missing subcommand (expected 'status', 'solve', 'spec', 'cookie', 'next', 'unstick', or 'backfill-attempts')")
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
		return app.runStatus(ctx, addr, timeout, timeoutSet, subArgs)
	case "solve":
		if !timeoutSet {
			timeout = DefaultSolveTimeout
		}
		return app.runSolve(ctx, addr, timeout, subArgs)
	case "spec":
		if !timeoutSet {
			timeout = DefaultSpecTimeout
		}
		return app.runSpec(ctx, addr, timeout, subArgs)
	case "cookie":
		if !timeoutSet {
			timeout = DefaultCookieTimeout
		}
		return app.runCookie(ctx, addr, timeout, subArgs)
	case "next":
		if !timeoutSet {
			timeout = DefaultNextTimeout
		}
		return app.runNext(ctx, addr, timeout, subArgs)
	case "unstick":
		if !timeoutSet {
			timeout = DefaultUnstickTimeout
		}
		return app.runUnstick(ctx, addr, timeout, subArgs)
	case "backfill-attempts":
		if !timeoutSet {
			timeout = DefaultBackfillTimeout
		}
		return app.runBackfillAttempts(ctx, addr, timeout, subArgs)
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
	_, _ = fmt.Fprintln(w, "Usage: aocctl [--addr <host:port>] [--timeout <duration>] <status|solve|spec|cookie|next|unstick|backfill-attempts> [flags]")
	_, _ = fmt.Fprintln(w, "Subcommands:")
	_, _ = fmt.Fprintln(w, "  status   Inspect Controller, Super Solver, and AoC session/star status")
	_, _ = fmt.Fprintln(w, "  solve    Execute an on-demand puzzle solve via Controller")
	_, _ = fmt.Fprintln(w, "  spec     Fetch clean Markdown puzzle prose without puzzle input")
	_, _ = fmt.Fprintln(w, "  cookie   Configure and validate the AoC session cookie")
	_, _ = fmt.Fprintln(w, "  next     Open or adopt the next eligible puzzle issue (or auto-claim final-day Part 2)")
	_, _ = fmt.Fprintln(w, "  unstick  Unpark a stuck puzzle and reset its cycle retry budget")
	_, _ = fmt.Fprintln(w, "  backfill-attempts  Backfill per-puzzle AoC attempt counts from closed GitHub issue history (uses gh)")
}

func (a App) runStatus(ctx context.Context, addr string, timeout time.Duration, rootTimeoutSet bool, args []string) int {
	fs := flag.NewFlagSet("aocctl status", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	registerCommonFlags(fs, &addr, &timeout)

	var syncFlag bool
	fs.BoolVar(&syncFlag, "sync", false, "Force a live Advent of Code star calendar sync")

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

	if syncFlag && !rootTimeoutSet && !visitedFlags(fs)["timeout"] {
		timeout = DefaultStatusSyncTimeout
	}

	var resp *pb.GetStatusResponse
	if code := a.callController(ctx, "status", addr, timeout, func(callCtx context.Context, client pb.ControllerServiceClient) error {
		var err error
		resp, err = client.GetStatus(callCtx, &pb.GetStatusRequest{ForceSync: syncFlag})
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

	sess := resp.GetSession()
	_, _ = fmt.Fprintf(a.Stdout, "AoC Session: %s\n", formatSessionState(sess.GetState()))
	if alertID := sess.GetAlertIssueId(); alertID > 0 {
		_, _ = fmt.Fprintf(a.Stdout, "Alert Issue: #%d\n", alertID)
	}
	stars := resp.GetStars()
	_, _ = fmt.Fprintf(a.Stdout, "Stars: %d (%s)\n", stars.GetTotalStars(), formatStarSummary(stars))
	_, _ = fmt.Fprintf(a.Stdout, "Next Puzzle: %s\n", formatNextPuzzle(resp.GetNextPuzzle()))
	_, _ = fmt.Fprintf(a.Stdout, "Dry-Run Submit: %t\n", resp.GetDryRunSubmit())
	_, _ = fmt.Fprintf(a.Stdout, "Active Issue: %s\n", formatActiveIssue(resp.GetActiveIssue()))
	_, _ = fmt.Fprintf(a.Stdout, "Submit Cooldown: %s\n", formatSubmitCooldown(resp.GetNextSubmitAllowedUnix(), a.Now()))
	_, _ = fmt.Fprint(a.Stdout, formatStuckPuzzles(resp.GetStuckPuzzles()))
	return 0
}

func (a App) runNext(ctx context.Context, addr string, timeout time.Duration, args []string) int {
	fs := flag.NewFlagSet("aocctl next", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	registerCommonFlags(fs, &addr, &timeout)

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(a.Stderr, "error: unexpected arguments for next: %v\n", fs.Args())
		return 2
	}

	var resp *pb.PostNextProblemResponse
	if code := a.callController(ctx, "next", addr, timeout, func(callCtx context.Context, client pb.ControllerServiceClient) error {
		var callErr error
		resp, callErr = client.PostNextProblem(callCtx, &pb.PostNextProblemRequest{})
		return callErr
	}); code != 0 {
		return code
	}

	_, _ = fmt.Fprintf(a.Stdout, "Action: %s\n", formatPostNextAction(resp.GetAction()))
	active := resp.GetActiveIssue()
	if active != nil && active.GetIssueId() > 0 {
		_, _ = fmt.Fprintf(a.Stdout, "Issue: #%d\n", active.GetIssueId())
	}
	var targetPuzzle *pb.PuzzleKey
	if active != nil && active.GetPuzzle() != nil {
		targetPuzzle = active.GetPuzzle()
	} else if resp.GetClaimedPuzzle() != nil {
		targetPuzzle = resp.GetClaimedPuzzle()
	}
	if targetPuzzle != nil {
		_, _ = fmt.Fprintf(a.Stdout, "Puzzle: %d Day %d Part %d\n", targetPuzzle.GetYear(), targetPuzzle.GetDay(), targetPuzzle.GetPart())
	}
	if reason := strings.TrimSpace(resp.GetReason()); reason != "" {
		_, _ = fmt.Fprintf(a.Stdout, "Reason: %s\n", reason)
	}
	return 0
}

func (a App) runUnstick(ctx context.Context, addr string, timeout time.Duration, args []string) int {
	fs := flag.NewFlagSet("aocctl unstick", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	registerCommonFlags(fs, &addr, &timeout)

	var year, day, part int
	fs.IntVar(&year, "year", 0, "Puzzle year (required)")
	fs.IntVar(&day, "day", 0, "Puzzle day (required)")
	fs.IntVar(&part, "part", 0, "Puzzle part (required; 1 or 2)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(a.Stderr, "error: unexpected arguments for unstick: %v\n", fs.Args())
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

	reqPuzzle := &pb.PuzzleKey{
		Year: int32(year),
		Day:  int32(day),
		Part: int32(part),
	}
	var resp *pb.UnstickPuzzleResponse
	if code := a.callController(ctx, "unstick", addr, timeout, func(callCtx context.Context, client pb.ControllerServiceClient) error {
		var callErr error
		resp, callErr = client.UnstickPuzzle(callCtx, &pb.UnstickPuzzleRequest{Puzzle: reqPuzzle})
		return callErr
	}); code != 0 {
		return code
	}

	target := resp.GetPuzzle()
	if target == nil {
		target = reqPuzzle
	}
	_, _ = fmt.Fprintf(a.Stdout, "Unstuck: %d Day %d Part %d\n", target.GetYear(), target.GetDay(), target.GetPart())
	if issueID := resp.GetIssueId(); issueID > 0 {
		_, _ = fmt.Fprintf(a.Stdout, "Issue: #%d\n", issueID)
	}
	prevReason := strings.TrimSpace(resp.GetPreviousReason())
	if prevReason == "" {
		prevReason = "unknown"
	}
	_, _ = fmt.Fprintf(a.Stdout, "Previous Reason: %s\n", prevReason)
	_, _ = fmt.Fprintf(a.Stdout, "Remaining Stuck: %d\n", resp.GetRemainingStuckCount())
	return 0
}

func (a App) runSpec(ctx context.Context, addr string, timeout time.Duration, args []string) int {
	fs := flag.NewFlagSet("aocctl spec", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	registerCommonFlags(fs, &addr, &timeout)

	var year, day, part int
	fs.IntVar(&year, "year", 0, "Puzzle year (required)")
	fs.IntVar(&day, "day", 0, "Puzzle day (required)")
	fs.IntVar(&part, "part", 0, "Puzzle part (required; 1 or 2)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(a.Stderr, "error: unexpected arguments for spec: %v\n", fs.Args())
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

	var resp *pb.GetPuzzleSpecResponse
	if code := a.callController(ctx, "spec", addr, timeout, func(callCtx context.Context, client pb.ControllerServiceClient) error {
		var callErr error
		resp, callErr = client.GetPuzzleSpec(callCtx, &pb.GetPuzzleSpecRequest{
			Puzzle: &pb.PuzzleKey{
				Year: int32(year),
				Day:  int32(day),
				Part: int32(part),
			},
		})
		return callErr
	}); code != 0 {
		return code
	}

	prose := resp.GetProse()
	if prose != "" && !strings.HasSuffix(prose, "\n") {
		prose += "\n"
	}
	_, _ = io.WriteString(a.Stdout, prose)
	return 0
}

func (a App) runCookie(ctx context.Context, addr string, timeout time.Duration, args []string) int {
	fs := flag.NewFlagSet("aocctl cookie", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	registerCommonFlags(fs, &addr, &timeout)

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 1 {
		_, _ = fmt.Fprintln(a.Stderr, "error: cookie requires exactly 1 positional argument (<session> or '-')")
		return 2
	}

	arg := fs.Arg(0)
	var token string
	if arg == "-" {
		data, err := io.ReadAll(a.Stdin)
		if err != nil {
			_, _ = fmt.Fprintf(a.Stderr, "error: reading session cookie from stdin: %v\n", err)
			return 1
		}
		token = strings.TrimSpace(string(data))
	} else {
		token = strings.TrimSpace(arg)
	}
	if token == "" {
		_, _ = fmt.Fprintln(a.Stderr, "error: session cookie must not be empty")
		return 2
	}

	var resp *pb.SetCookieResponse
	if code := a.callController(ctx, "cookie", addr, timeout, func(callCtx context.Context, client pb.ControllerServiceClient) error {
		var callErr error
		resp, callErr = client.SetCookie(callCtx, &pb.SetCookieRequest{Session: token})
		if callErr != nil {
			return sanitizeStatusError(callErr, token)
		}
		return nil
	}); code != 0 {
		return code
	}

	sessionText := "valid"
	if resp.GetSession() != nil {
		sessionText = formatSessionState(resp.GetSession().GetState())
	}
	_, _ = fmt.Fprintf(a.Stdout, "Session Status: %s\n", sessionText)
	_, _ = fmt.Fprintf(a.Stdout, "Total Stars: %d\n", resp.GetStars().GetTotalStars())
	if closedID := resp.GetClosedAlertIssueId(); closedID > 0 {
		_, _ = fmt.Fprintf(a.Stdout, "Closed Alert Issue: #%d\n", closedID)
	}
	if warning := strings.TrimSpace(sanitizeSecret(resp.GetWarning(), token)); warning != "" {
		_, _ = fmt.Fprintf(a.Stderr, "Warning: %s\n", warning)
	}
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

func formatSessionState(s pb.SessionState) string {
	switch s {
	case pb.SessionState_SESSION_STATE_VALID:
		return "valid"
	case pb.SessionState_SESSION_STATE_EXPIRED:
		return "expired (circuit-broken)"
	default:
		return "unconfigured"
	}
}

func formatStarSummary(stars *pb.StarSummary) string {
	if stars == nil || len(stars.GetYears()) == 0 {
		return "not synced"
	}
	years := make([]*pb.YearStars, 0, len(stars.GetYears()))
	for _, ys := range stars.GetYears() {
		if ys != nil {
			years = append(years, ys)
		}
	}
	if len(years) == 0 {
		return "not synced"
	}
	slices.SortFunc(years, func(a, b *pb.YearStars) int {
		return int(a.GetYear() - b.GetYear())
	})
	parts := make([]string, len(years))
	for i, ys := range years {
		parts[i] = fmt.Sprintf("%d: %d/%d", ys.GetYear(), ys.GetStars(), ys.GetMaxStars())
	}
	return strings.Join(parts, ", ")
}

func formatNextPuzzle(np *pb.NextPuzzleStatus) string {
	if np != nil && np.GetHasNext() && np.GetPuzzle() != nil {
		p := np.GetPuzzle()
		return fmt.Sprintf("%d Day %d Part %d", p.GetYear(), p.GetDay(), p.GetPart())
	}
	reason := strings.TrimSpace(np.GetReason())
	if reason == "" {
		reason = "unknown"
	}
	return fmt.Sprintf("none (%s)", reason)
}

func formatPostNextAction(a pb.PostNextProblemAction) string {
	switch a {
	case pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED:
		return "created"
	case pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ALREADY_ACTIVE:
		return "already_active"
	case pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ADOPTED:
		return "adopted"
	case pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED:
		return "auto_claimed"
	case pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE:
		return "none"
	default:
		return "unknown"
	}
}

func formatActiveIssue(ai *pb.ActiveIssueStatus) string {
	if ai == nil || !ai.GetHasActive() {
		return "none"
	}
	p := ai.GetPuzzle()
	if ai.GetMaxWrongAnswerRetries() > 0 || ai.GetMaxRuntimeRetries() > 0 {
		return fmt.Sprintf(
			"#%d (%d Day %d Part %d, phase=%s, age=%s, wrong=%d/%d, runtime=%d/%d, cycle=%d)",
			ai.GetIssueId(),
			p.GetYear(),
			p.GetDay(),
			p.GetPart(),
			formatActiveIssuePhase(ai.GetPhase()),
			formatAgeSeconds(ai.GetAgeSeconds()),
			ai.GetWrongAnswerRetries(),
			ai.GetMaxWrongAnswerRetries(),
			ai.GetRuntimeRetries(),
			ai.GetMaxRuntimeRetries(),
			max(ai.GetAttemptCycle(), 1),
		)
	}
	return fmt.Sprintf(
		"#%d (%d Day %d Part %d, phase=%s, age=%s)",
		ai.GetIssueId(),
		p.GetYear(),
		p.GetDay(),
		p.GetPart(),
		formatActiveIssuePhase(ai.GetPhase()),
		formatAgeSeconds(ai.GetAgeSeconds()),
	)
}

func formatStuckPuzzles(entries []*pb.StuckPuzzleStatus) string {
	filtered := make([]*pb.StuckPuzzleStatus, 0, len(entries))
	for _, entry := range entries {
		if entry != nil {
			filtered = append(filtered, entry)
		}
	}
	if len(filtered) == 0 {
		return "Stuck Puzzles: none\n"
	}
	slices.SortFunc(filtered, func(a, b *pb.StuckPuzzleStatus) int {
		return puzzle.CompareKeys(a.GetPuzzle(), b.GetPuzzle())
	})
	var b strings.Builder
	b.WriteString("Stuck Puzzles:\n")
	for _, entry := range filtered {
		p := entry.GetPuzzle()
		reason := strings.TrimSpace(entry.GetReason())
		if reason == "" {
			reason = "unknown"
		}
		if issueID := entry.GetIssueId(); issueID > 0 {
			fmt.Fprintf(&b, "  %d Day %d Part %d (#%d, reason=%s)\n", p.GetYear(), p.GetDay(), p.GetPart(), issueID, reason)
		} else {
			fmt.Fprintf(&b, "  %d Day %d Part %d (reason=%s)\n", p.GetYear(), p.GetDay(), p.GetPart(), reason)
		}
	}
	return b.String()
}

func formatActiveIssuePhase(phase pb.ActiveIssuePhase) string {
	switch phase {
	case pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING:
		return "coding"
	case pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY:
		return "waiting_for_deploy"
	case pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_COOLDOWN:
		return "waiting_cooldown"
	case pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_VALIDATING:
		return "validating"
	case pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_MANUAL_FOLLOWUP:
		return "manual_followup"
	default:
		return "unknown"
	}
}

func formatAgeSeconds(secs float64) string {
	if secs <= 0 {
		return "0s"
	}
	d := time.Duration(secs * float64(time.Second)).Round(time.Second)
	return d.String()
}

func formatSubmitCooldown(allowedUnix int64, now time.Time) string {
	if allowedUnix <= 0 {
		return "none"
	}
	until := time.Unix(allowedUnix, 0).UTC()
	rem := until.Sub(now.UTC())
	if rem <= 0 {
		return "none"
	}
	return fmt.Sprintf("active (%s remaining, until %s)", rem.Round(time.Second), until.Format(time.RFC3339))
}

func sanitizeSecret(msg, secret string) string {
	if msg == "" || secret == "" {
		return msg
	}
	return strings.ReplaceAll(msg, secret, "[REDACTED]")
}

func sanitizeStatusError(err error, secret string) error {
	if err == nil || secret == "" {
		return err
	}
	if st, ok := status.FromError(err); ok {
		return status.Error(st.Code(), sanitizeSecret(st.Message(), secret))
	}
	return errors.New(sanitizeSecret(err.Error(), secret))
}

func formatRPCError(op, addr string, err error) string {
	if st, ok := status.FromError(err); ok {
		switch st.Code() {
		case codes.InvalidArgument:
			return fmt.Sprintf("%s failed (invalid argument): %s", op, st.Message())
		case codes.FailedPrecondition:
			return fmt.Sprintf("%s failed (precondition not met): %s", op, st.Message())
		case codes.Unauthenticated:
			return fmt.Sprintf("%s failed (authentication failed): %s", op, st.Message())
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
