// Package reconciler implements the controller's persistent single-active-issue
// state machine, baton pass, dry-run/live AoC submission lifecycle, and
// final-day Part 2 auto-claim.
package reconciler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	"github.com/brotherlogic/adventofcode-agentic/controller/github"
	"github.com/brotherlogic/adventofcode-agentic/controller/metrics"
	"github.com/brotherlogic/adventofcode-agentic/controller/solverclient"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

const (
	// DefaultReconcileInterval is the default periodic reconciliation interval.
	DefaultReconcileInterval = 30 * time.Second
	// DefaultSolveTimeout is the default per-solve timeout when invoking Super Solver.
	DefaultSolveTimeout = 60 * time.Second
	// DefaultAssignee is the default GitHub assignee applied to puzzle issues.
	DefaultAssignee = "brotherlogic-automation"
	// DefaultSolverLabel is the default baton-pass label applied to puzzle issues.
	DefaultSolverLabel = "seraphine-solver"
	// AutoClaimBuildVersion is recorded in VerifiedSolution for final-day Part 2 auto-claims.
	AutoClaimBuildVersion = "auto-claim"
)

var _ metrics.ReconcilerMetricsProvider = (*Reconciler)(nil)

// Deps groups the narrow collaborator dependencies of Reconciler.
type Deps struct {
	Store    store.Store
	Vault    *vault.Manager
	Throttle *aoc.Throttle
	GitHub   github.GitHubClient
	Tracker  *state.Tracker
	Solver   solverclient.SolverClient
}

// Config configures Reconciler behavior and defaults.
type Config struct {
	DryRunSubmit      bool
	ReconcileInterval time.Duration
	SolveTimeout      time.Duration
	Assignee          string
	SolverLabel       string
	Now               func() time.Time
	Logger            *slog.Logger
	Recorder          *metrics.Recorder
}

// Reconciler drives the single-active-issue lifecycle, dry-run/live AoC
// submission, crash/drift recovery, and final-day Part 2 auto-claim.
type Reconciler struct {
	deps Deps
	cfg  Config

	reconcileMu           sync.Mutex
	hydrated              bool
	solutions             *pb.StoredSolutionsMap
	dryRunAutoClaimLogged map[string]struct{}
	needsLabelRepair      map[int64]bool

	snapMu            sync.RWMutex
	activeIssue       *pb.StoredActiveIssue
	nextSubmitAllowed time.Time
}

// New constructs a Reconciler with default configuration applied for unset fields.
func New(deps Deps, cfg Config) *Reconciler {
	if cfg.ReconcileInterval <= 0 {
		cfg.ReconcileInterval = DefaultReconcileInterval
	}
	if cfg.SolveTimeout <= 0 {
		cfg.SolveTimeout = DefaultSolveTimeout
	}
	if strings.TrimSpace(cfg.Assignee) == "" {
		cfg.Assignee = DefaultAssignee
	}
	if strings.TrimSpace(cfg.SolverLabel) == "" {
		cfg.SolverLabel = DefaultSolverLabel
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	return &Reconciler{
		deps:                  deps,
		cfg:                   cfg,
		solutions:             &pb.StoredSolutionsMap{Entries: make(map[string]*pb.VerifiedSolution)},
		dryRunAutoClaimLogged: make(map[string]struct{}),
		needsLabelRepair:      make(map[int64]bool),
	}
}

// Hydrate loads persisted active issue state, verified solutions, and submit
// cooldowns from pstore into memory.
func (r *Reconciler) Hydrate(ctx context.Context) error {
	r.reconcileMu.Lock()
	defer r.reconcileMu.Unlock()
	return r.hydrateLocked(ctx)
}

func (r *Reconciler) hydrateLocked(ctx context.Context) error {
	if r.deps.Store == nil {
		return vault.ErrStorageUnavailable
	}

	var active *pb.StoredActiveIssue
	rawActive, err := r.deps.Store.Read(ctx, vault.KeyActiveIssue)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: read active issue: %v", vault.ErrStorageUnavailable, err)
		}
	} else if len(rawActive) > 0 {
		var parsed pb.StoredActiveIssue
		if err := proto.Unmarshal(rawActive, &parsed); err != nil {
			return fmt.Errorf("%w: unmarshal active issue: %v", vault.ErrStorageUnavailable, err)
		}
		if parsed.GetIssueId() > 0 && parsed.GetPuzzle() != nil {
			active = &parsed
		}
	}

	solutions := &pb.StoredSolutionsMap{Entries: make(map[string]*pb.VerifiedSolution)}
	rawSolutions, err := r.deps.Store.Read(ctx, vault.KeySolutions)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: read solutions: %v", vault.ErrStorageUnavailable, err)
		}
	} else if len(rawSolutions) > 0 {
		var parsed pb.StoredSolutionsMap
		if err := proto.Unmarshal(rawSolutions, &parsed); err != nil {
			return fmt.Errorf("%w: unmarshal solutions: %v", vault.ErrStorageUnavailable, err)
		}
		if parsed.Entries == nil {
			parsed.Entries = make(map[string]*pb.VerifiedSolution)
		}
		solutions = &parsed
	}

	var nextAllowed time.Time
	if r.deps.Throttle != nil {
		nextAllowed, err = r.deps.Throttle.NextSubmitAllowedAt(ctx)
		if err != nil {
			return fmt.Errorf("reconciler: read submit cooldown: %w", err)
		}
	}

	r.solutions = solutions
	r.hydrated = true

	r.snapMu.Lock()
	r.activeIssue = cloneStoredActiveIssue(active)
	r.nextSubmitAllowed = nextAllowed
	r.snapMu.Unlock()
	return nil
}

func (r *Reconciler) ensureHydratedLocked(ctx context.Context) error {
	if r.hydrated {
		return nil
	}
	return r.hydrateLocked(ctx)
}

// Run executes an immediate reconciliation tick after startup, then reconciles
// on ReconcileInterval until ctx is canceled.
func (r *Reconciler) Run(ctx context.Context) {
	if err := r.ReconcileOnce(ctx); err != nil && ctx.Err() == nil {
		r.cfg.Logger.Warn("reconciler tick failed", "err", err)
	}

	ticker := time.NewTicker(r.cfg.ReconcileInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.ReconcileOnce(ctx); err != nil && ctx.Err() == nil {
				r.cfg.Logger.Warn("reconciler tick failed", "err", err)
			}
		}
	}
}

// ReconcileOnce executes a single serialized reconciliation cycle.
func (r *Reconciler) ReconcileOnce(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.reconcileMu.Lock()
	defer r.reconcileMu.Unlock()

	if err := r.ensureHydratedLocked(ctx); err != nil {
		return err
	}
	if _, _, err := r.refreshCooldownLocked(ctx); err != nil {
		return err
	}

	_, sessionState, _, err := r.deps.Vault.NextEligiblePuzzle(ctx)
	if err != nil {
		return err
	}
	if sessionState != pb.SessionState_SESSION_STATE_VALID {
		return nil
	}

	active := r.activeIssueSnapshot()
	if active == nil {
		_, err := r.ensureOrPostNextLocked(ctx)
		if errors.Is(err, vault.ErrSessionExpired) || errors.Is(err, vault.ErrSessionUnconfigured) {
			return nil
		}
		return err
	}

	return r.reconcileActiveIssueLocked(ctx, active)
}

// PostNextProblem ensures the next eligible puzzle has an active GitHub issue
// (or auto-claims final-day Part 2), returning a structured action response.
func (r *Reconciler) PostNextProblem(ctx context.Context) (*pb.PostNextProblemResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.reconcileMu.Lock()
	defer r.reconcileMu.Unlock()

	if err := r.ensureHydratedLocked(ctx); err != nil {
		return nil, err
	}
	if _, _, err := r.refreshCooldownLocked(ctx); err != nil {
		return nil, err
	}

	_, sessionState, _, err := r.deps.Vault.NextEligiblePuzzle(ctx)
	if err != nil {
		return nil, err
	}
	switch sessionState {
	case pb.SessionState_SESSION_STATE_UNCONFIGURED:
		return nil, vault.ErrSessionUnconfigured
	case pb.SessionState_SESSION_STATE_EXPIRED:
		return nil, vault.ErrSessionExpired
	}

	if active := r.activeIssueSnapshot(); active != nil {
		p := active.GetPuzzle()
		if p != nil && r.deps.Vault.IsPuzzleSolved(p.GetYear(), p.GetDay(), p.GetPart()) {
			if err := r.closeAndClearActiveLocked(ctx, active.GetIssueId()); err != nil {
				return nil, err
			}
			return r.ensureOrPostNextLocked(ctx)
		}

		iss, err := r.deps.GitHub.GetIssue(ctx, active.GetIssueId())
		switch {
		case errors.Is(err, github.ErrIssueNotFound) || (err == nil && iss.State == github.IssueStateClosed):
			if cerr := r.clearActiveIssueLocked(ctx); cerr != nil {
				return nil, cerr
			}
			return r.ensureOrPostNextLocked(ctx)
		case err != nil:
			return nil, err
		default:
			return &pb.PostNextProblemResponse{
				Action:      pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ALREADY_ACTIVE,
				ActiveIssue: r.activeStatusSnapshot(),
				Reason:      "active_issue_exists",
			}, nil
		}
	}

	return r.ensureOrPostNextLocked(ctx)
}

// Status returns a lock-safe point-in-time snapshot of the active issue,
// dry-run setting, and next submit allowed timestamp.
func (r *Reconciler) Status() (*pb.ActiveIssueStatus, bool, int64) {
	r.snapMu.RLock()
	defer r.snapMu.RUnlock()

	var nextUnix int64
	if !r.nextSubmitAllowed.IsZero() {
		nextUnix = r.nextSubmitAllowed.Unix()
	}
	return buildActiveIssueStatus(r.activeIssue, r.cfg.Now()), r.cfg.DryRunSubmit, nextUnix
}

// MetricsSnapshot returns a lock-safe active issue snapshot for Prometheus scraping.
func (r *Reconciler) MetricsSnapshot() metrics.ReconcilerMetricsSnapshot {
	r.snapMu.RLock()
	defer r.snapMu.RUnlock()

	if r.activeIssue == nil {
		return metrics.ReconcilerMetricsSnapshot{}
	}
	age := max(r.cfg.Now().Sub(time.Unix(r.activeIssue.GetOpenedAtUnix(), 0)).Seconds(), 0)
	return metrics.ReconcilerMetricsSnapshot{
		HasActiveIssue:        true,
		ActiveIssueAgeSeconds: age,
	}
}

// ReconcilerMetricsSnapshot implements metrics.ReconcilerMetricsProvider.
func (r *Reconciler) ReconcilerMetricsSnapshot() metrics.ReconcilerMetricsSnapshot {
	return r.MetricsSnapshot()
}

func (r *Reconciler) ensureOrPostNextLocked(ctx context.Context) (*pb.PostNextProblemResponse, error) {
	nextKey, sessionState, reason, err := r.deps.Vault.NextEligiblePuzzle(ctx)
	if err != nil {
		return nil, err
	}
	switch sessionState {
	case pb.SessionState_SESSION_STATE_UNCONFIGURED:
		return nil, vault.ErrSessionUnconfigured
	case pb.SessionState_SESSION_STATE_EXPIRED:
		return nil, vault.ErrSessionExpired
	}
	if nextKey == nil {
		return &pb.PostNextProblemResponse{
			Action:      pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE,
			ActiveIssue: &pb.ActiveIssueStatus{HasActive: false},
			Reason:      reason,
		}, nil
	}

	y, d, p := nextKey.GetYear(), nextKey.GetDay(), nextKey.GetPart()
	if puzzle.IsFinalDayPart2(y, d, p) {
		return r.autoClaimFinalDayPart2Locked(ctx, y, d)
	}

	openIssues, err := r.deps.GitHub.ListOpenIssues(ctx)
	if err != nil {
		return nil, err
	}
	for _, iss := range openIssues {
		parsed, ok := puzzle.ParseIssueTitle(iss.Title)
		if !ok || parsed.GetYear() != y || parsed.GetDay() != d || parsed.GetPart() != p {
			continue
		}
		openedAt := iss.OpenedAtUnix
		if openedAt <= 0 {
			openedAt = r.cfg.Now().Unix()
		}
		phase := pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY
		if slices.Contains(iss.Labels, r.cfg.SolverLabel) {
			phase = pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING
		}
		adopted := &pb.StoredActiveIssue{
			IssueId:       iss.Number,
			Puzzle:        clonePuzzleKey(nextKey),
			OpenedAtUnix:  openedAt,
			Phase:         phase,
			UpdatedAtUnix: r.cfg.Now().Unix(),
		}
		if err := r.saveActiveIssueLocked(ctx, adopted); err != nil {
			return nil, err
		}
		return &pb.PostNextProblemResponse{
			Action:      pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ADOPTED,
			ActiveIssue: r.activeStatusSnapshot(),
			Reason:      "adopted_existing_issue",
		}, nil
	}

	nowUnix := r.cfg.Now().Unix()
	id, createErr := r.deps.GitHub.CreateIssue(ctx, github.CreateIssueRequest{
		Title:     puzzle.FormatIssueTitle(y, d, p),
		Body:      formatIssueBody(y, d, p),
		Labels:    []string{r.cfg.SolverLabel},
		Assignees: []string{r.cfg.Assignee},
	})
	if id <= 0 {
		return nil, createErr
	}

	created := &pb.StoredActiveIssue{
		IssueId:       id,
		Puzzle:        clonePuzzleKey(nextKey),
		OpenedAtUnix:  nowUnix,
		Phase:         pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
		UpdatedAtUnix: nowUnix,
	}
	if err := r.saveActiveIssueLocked(ctx, created); err != nil {
		return nil, err
	}
	if createErr != nil {
		r.needsLabelRepair[id] = true
		return nil, createErr
	}

	return &pb.PostNextProblemResponse{
		Action:      pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED,
		ActiveIssue: r.activeStatusSnapshot(),
		Reason:      "created",
	}, nil
}

func (r *Reconciler) autoClaimFinalDayPart2Locked(ctx context.Context, year, day int32) (*pb.PostNextProblemResponse, error) {
	rem, _, err := r.refreshCooldownLocked(ctx)
	if err != nil {
		return nil, err
	}
	if rem > 0 {
		return &pb.PostNextProblemResponse{
			Action:      pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE,
			ActiveIssue: &pb.ActiveIssueStatus{HasActive: false},
			Reason:      "cooldown_active",
		}, nil
	}

	if r.cfg.DryRunSubmit {
		key := puzzle.KeyString(year, day, 2)
		if _, logged := r.dryRunAutoClaimLogged[key]; !logged {
			r.cfg.Logger.Info("dry-run final-day part 2 auto-claim", "year", year, "day", day, "part", 2)
			r.dryRunAutoClaimLogged[key] = struct{}{}
		}
		return &pb.PostNextProblemResponse{
			Action:      pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE,
			ActiveIssue: &pb.ActiveIssueStatus{HasActive: false},
			Reason:      "dry_run_auto_claim",
		}, nil
	}

	res, err := r.deps.Vault.SubmitAnswer(ctx, year, day, 2, "0")
	if err != nil {
		if errors.Is(err, vault.ErrSessionExpired) || errors.Is(err, vault.ErrSessionUnconfigured) {
			return nil, err
		}
		if err2 := r.setCooldownLocked(ctx, aoc.DefaultErrorBackoff); err2 != nil {
			r.cfg.Logger.Warn("failed to persist auto-claim error backoff", "err", err2)
		}
		return nil, err
	}

	r.cfg.Recorder.RecordSubmission(string(res.Outcome))
	claimedKey := &pb.PuzzleKey{Year: year, Day: day, Part: 2}

	switch res.Outcome {
	case aoc.OutcomeCorrect:
		if err := r.deps.Vault.RecordSolvedStar(ctx, year, day, 2); err != nil {
			return nil, err
		}
		if err := r.saveSolutionLocked(ctx, claimedKey, "0", AutoClaimBuildVersion, 0); err != nil {
			return nil, err
		}
		return &pb.PostNextProblemResponse{
			Action:        pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED,
			ActiveIssue:   &pb.ActiveIssueStatus{HasActive: false},
			ClaimedPuzzle: claimedKey,
			Reason:        "auto_claimed",
		}, nil
	case aoc.OutcomeAlreadySolved:
		if err := r.deps.Vault.ResyncYear(ctx, year); err != nil {
			return nil, err
		}
		if err := r.saveSolutionLocked(ctx, claimedKey, "0", AutoClaimBuildVersion, 0); err != nil {
			return nil, err
		}
		return &pb.PostNextProblemResponse{
			Action:        pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED,
			ActiveIssue:   &pb.ActiveIssueStatus{HasActive: false},
			ClaimedPuzzle: claimedKey,
			Reason:        "already_solved",
		}, nil
	case aoc.OutcomeAuthExpired:
		return nil, vault.ErrSessionExpired
	default:
		wait := res.WaitDuration
		if wait <= 0 {
			wait = aoc.DefaultSubmitCooldown
		}
		if err := r.setCooldownLocked(ctx, wait); err != nil {
			return nil, err
		}
		return &pb.PostNextProblemResponse{
			Action:      pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE,
			ActiveIssue: &pb.ActiveIssueStatus{HasActive: false},
			Reason:      string(res.Outcome),
		}, nil
	}
}

func (r *Reconciler) reconcileActiveIssueLocked(ctx context.Context, active *pb.StoredActiveIssue) error {
	p := active.GetPuzzle()
	y, d, part := p.GetYear(), p.GetDay(), p.GetPart()

	// Crash-recovery guard: if vault already knows this puzzle is solved, close and advance.
	if r.deps.Vault.IsPuzzleSolved(y, d, part) {
		if err := r.closeAndClearActiveLocked(ctx, active.GetIssueId()); err != nil {
			return err
		}
		_, err := r.ensureOrPostNextLocked(ctx)
		return err
	}

	iss, err := r.deps.GitHub.GetIssue(ctx, active.GetIssueId())
	if errors.Is(err, github.ErrIssueNotFound) || (err == nil && iss.State == github.IssueStateClosed) {
		return r.clearActiveIssueLocked(ctx)
	}
	if err != nil {
		return err
	}

	if r.needsLabelRepair[active.GetIssueId()] {
		if !slices.Contains(iss.Labels, r.cfg.SolverLabel) {
			if err := r.deps.GitHub.AddLabel(ctx, active.GetIssueId(), r.cfg.SolverLabel); err != nil {
				return err
			}
		}
		delete(r.needsLabelRepair, active.GetIssueId())
		return r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING)
	}

	if slices.Contains(iss.Labels, r.cfg.SolverLabel) {
		return r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING)
	}

	snap := r.deps.Tracker.Status()
	if !snap.Registered || !snap.Healthy || !hasCapability(snap.Capabilities, p) {
		return r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY)
	}

	if r.cfg.DryRunSubmit {
		if active.GetLastDryRunVersion() != "" && active.GetLastDryRunVersion() == snap.BuildVersion {
			return nil
		}
	} else {
		if active.GetLastTestedVersion() != "" && active.GetLastTestedVersion() == snap.BuildVersion {
			return nil
		}
		rem, _, err := r.refreshCooldownLocked(ctx)
		if err != nil {
			return err
		}
		if rem > 0 {
			return r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_COOLDOWN)
		}
	}

	if err := r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_VALIDATING); err != nil {
		return err
	}

	inputBytes, err := r.deps.Vault.GetPuzzleInput(ctx, y, d)
	if err != nil {
		if errors.Is(err, vault.ErrSessionExpired) || errors.Is(err, vault.ErrSessionUnconfigured) {
			return nil
		}
		return err
	}

	solveCtx, cancel := context.WithTimeout(ctx, r.cfg.SolveTimeout)
	defer cancel()

	start := time.Now()
	solveResp, solveErr := r.deps.Solver.Solve(solveCtx, &pb.SolveRequest{
		Puzzle: clonePuzzleKey(p),
		Data:   inputBytes,
	})
	elapsed := time.Since(start)
	if elapsed < 0 {
		elapsed = 0
	}

	if solveErr != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if st, ok := status.FromError(solveErr); ok && st.Code() == codes.Unavailable {
			r.cfg.Recorder.ObserveSolveDuration(metrics.SolveResultError, elapsed)
			return solveErr
		}
		isTimeout := errors.Is(solveCtx.Err(), context.DeadlineExceeded) || errors.Is(solveErr, context.DeadlineExceeded)
		if !isTimeout {
			if st, ok := status.FromError(solveErr); ok && st.Code() == codes.DeadlineExceeded {
				isTimeout = true
			}
		}
		resultLabel := metrics.SolveResultError
		reason := "solver_error"
		if isTimeout {
			resultLabel = metrics.SolveResultTimeout
			reason = "solver_timeout"
		}
		r.cfg.Recorder.ObserveSolveDuration(resultLabel, elapsed)
		return r.handleSolveFailureLocked(ctx, active, snap.BuildVersion, elapsed.Milliseconds(), reason, solveErr.Error(), inputBytes)
	}

	trimmedAnswer := strings.TrimSpace(solveResp.GetAnswer())
	if trimmedAnswer == "" {
		r.cfg.Recorder.ObserveSolveDuration(metrics.SolveResultEmptyAnswer, elapsed)
		return r.handleSolveFailureLocked(ctx, active, snap.BuildVersion, elapsed.Milliseconds(), "empty_answer", "solver returned an empty answer", inputBytes)
	}

	r.cfg.Recorder.ObserveSolveDuration(metrics.SolveResultOK, elapsed)

	durationMs := solveResp.GetDurationMs()
	if durationMs <= 0 {
		durationMs = elapsed.Milliseconds()
	}

	if r.cfg.DryRunSubmit {
		rem, _, err := r.refreshCooldownLocked(ctx)
		if err != nil {
			return err
		}
		r.cfg.Logger.Info("dry-run solve completed",
			"year", y,
			"day", d,
			"part", part,
			"build_version", snap.BuildVersion,
			"duration_ms", durationMs,
			"answer", trimmedAnswer,
			"cooldown_remaining", rem,
		)
		updated := cloneStoredActiveIssue(active)
		updated.LastDryRunVersion = snap.BuildVersion
		updated.UpdatedAtUnix = r.cfg.Now().Unix()
		return r.saveActiveIssueLocked(ctx, updated)
	}

	return r.submitLiveAnswerLocked(ctx, active, snap.BuildVersion, durationMs, trimmedAnswer)
}

func (r *Reconciler) handleSolveFailureLocked(ctx context.Context, active *pb.StoredActiveIssue, buildVersion string, durationMs int64, reason, rawErr string, puzzleInput []byte) error {
	updated := cloneStoredActiveIssue(active)
	updated.UpdatedAtUnix = r.cfg.Now().Unix()

	if r.cfg.DryRunSubmit {
		r.cfg.Logger.Warn("dry-run solve failed",
			"issue_id", active.GetIssueId(),
			"build_version", buildVersion,
			"reason", reason,
			"duration_ms", durationMs,
		)
		updated.LastDryRunVersion = buildVersion
		return r.saveActiveIssueLocked(ctx, updated)
	}

	p := active.GetPuzzle()
	comment := formatSolverErrorComment(p.GetYear(), p.GetDay(), p.GetPart(), buildVersion, durationMs, reason, rawErr, puzzleInput)
	if err := r.deps.GitHub.CommentOnIssue(ctx, active.GetIssueId(), comment); err != nil {
		return err
	}
	updated.LastTestedVersion = buildVersion
	updated.Phase = pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_MANUAL_FOLLOWUP
	return r.saveActiveIssueLocked(ctx, updated)
}

func (r *Reconciler) submitLiveAnswerLocked(ctx context.Context, active *pb.StoredActiveIssue, buildVersion string, durationMs int64, trimmedAnswer string) error {
	p := active.GetPuzzle()
	y, d, part := p.GetYear(), p.GetDay(), p.GetPart()

	res, err := r.deps.Vault.SubmitAnswer(ctx, y, d, part, trimmedAnswer)
	if err != nil {
		if errors.Is(err, vault.ErrSessionExpired) || errors.Is(err, vault.ErrSessionUnconfigured) {
			return nil
		}
		if err2 := r.setCooldownLocked(ctx, aoc.DefaultErrorBackoff); err2 != nil {
			r.cfg.Logger.Warn("failed to persist submit error backoff", "err", err2)
		}
		if uerr := r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_COOLDOWN); uerr != nil {
			r.cfg.Logger.Warn("failed to persist waiting_cooldown phase", "err", uerr)
		}
		return err
	}

	r.cfg.Recorder.RecordSubmission(string(res.Outcome))

	switch res.Outcome {
	case aoc.OutcomeCorrect:
		if err := r.saveSolutionLocked(ctx, p, trimmedAnswer, buildVersion, durationMs); err != nil {
			return err
		}
		if err := r.deps.Vault.RecordSolvedStar(ctx, y, d, part); err != nil {
			return err
		}
		if err := r.deps.GitHub.CommentOnIssue(ctx, active.GetIssueId(), formatVerifiedComment(y, d, part, buildVersion, durationMs)); err != nil {
			return err
		}
		if err := r.closeAndClearActiveLocked(ctx, active.GetIssueId()); err != nil {
			return err
		}
		_, err := r.ensureOrPostNextLocked(ctx)
		return err

	case aoc.OutcomeAlreadySolved:
		if err := r.deps.Vault.ResyncYear(ctx, y); err != nil {
			if errors.Is(err, vault.ErrSessionExpired) {
				return nil
			}
			return err
		}
		if err := r.deps.GitHub.CommentOnIssue(ctx, active.GetIssueId(), formatAlreadySolvedComment(y, d, part, buildVersion)); err != nil {
			return err
		}
		if err := r.closeAndClearActiveLocked(ctx, active.GetIssueId()); err != nil {
			return err
		}
		_, err := r.ensureOrPostNextLocked(ctx)
		return err

	case aoc.OutcomeRateLimited:
		wait := res.WaitDuration
		if wait <= 0 {
			wait = aoc.DefaultSubmitCooldown
		}
		if err := r.setCooldownLocked(ctx, wait); err != nil {
			return err
		}
		return r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_COOLDOWN)

	case aoc.OutcomeAuthExpired:
		return nil

	case aoc.OutcomeTooHigh, aoc.OutcomeTooLow, aoc.OutcomeWrong:
		wait := res.WaitDuration
		if wait <= 0 {
			wait = aoc.DefaultSubmitCooldown
		}
		if err := r.setCooldownLocked(ctx, wait); err != nil {
			return err
		}
		comment := formatIncorrectComment(y, d, part, res.Outcome, buildVersion, durationMs, wait)
		if err := r.deps.GitHub.CommentOnIssue(ctx, active.GetIssueId(), comment); err != nil {
			return err
		}
		updated := cloneStoredActiveIssue(active)
		updated.LastTestedVersion = buildVersion
		updated.Phase = pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_MANUAL_FOLLOWUP
		updated.UpdatedAtUnix = r.cfg.Now().Unix()
		return r.saveActiveIssueLocked(ctx, updated)

	default:
		if err := r.setCooldownLocked(ctx, aoc.DefaultErrorBackoff); err != nil {
			return err
		}
		return fmt.Errorf("reconciler: unexpected AoC submit outcome %q", res.Outcome)
	}
}

func (r *Reconciler) refreshCooldownLocked(ctx context.Context) (time.Duration, time.Time, error) {
	if r.deps.Throttle == nil {
		return 0, time.Time{}, nil
	}
	rem, until, err := r.deps.Throttle.SubmitCooldownRemaining(ctx)
	if err != nil {
		return 0, time.Time{}, err
	}
	r.snapMu.Lock()
	r.nextSubmitAllowed = until
	r.snapMu.Unlock()
	return rem, until, nil
}

func (r *Reconciler) setCooldownLocked(ctx context.Context, d time.Duration) error {
	if r.deps.Throttle == nil {
		return nil
	}
	until, err := r.deps.Throttle.SetSubmitCooldown(ctx, d)
	if err != nil {
		return err
	}
	r.snapMu.Lock()
	r.nextSubmitAllowed = until
	r.snapMu.Unlock()
	return nil
}

func (r *Reconciler) closeAndClearActiveLocked(ctx context.Context, issueID int64) error {
	if err := r.deps.GitHub.CloseIssue(ctx, issueID); err != nil && !errors.Is(err, github.ErrIssueNotFound) {
		return err
	}
	delete(r.needsLabelRepair, issueID)
	return r.clearActiveIssueLocked(ctx)
}

func (r *Reconciler) updateActivePhaseLocked(ctx context.Context, active *pb.StoredActiveIssue, phase pb.ActiveIssuePhase) error {
	if active.GetPhase() == phase {
		return nil
	}
	updated := cloneStoredActiveIssue(active)
	updated.Phase = phase
	updated.UpdatedAtUnix = r.cfg.Now().Unix()
	return r.saveActiveIssueLocked(ctx, updated)
}

func (r *Reconciler) saveActiveIssueLocked(ctx context.Context, st *pb.StoredActiveIssue) error {
	if r.deps.Store == nil {
		return vault.ErrStorageUnavailable
	}
	raw, err := proto.Marshal(st)
	if err != nil {
		return fmt.Errorf("%w: marshal active issue: %v", vault.ErrStorageUnavailable, err)
	}
	if err := r.deps.Store.Write(ctx, vault.KeyActiveIssue, raw); err != nil {
		return fmt.Errorf("%w: write active issue: %v", vault.ErrStorageUnavailable, err)
	}
	r.snapMu.Lock()
	r.activeIssue = cloneStoredActiveIssue(st)
	r.snapMu.Unlock()
	return nil
}

func (r *Reconciler) clearActiveIssueLocked(ctx context.Context) error {
	if r.deps.Store == nil {
		return vault.ErrStorageUnavailable
	}
	if err := r.deps.Store.Delete(ctx, vault.KeyActiveIssue); err != nil && !errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("%w: delete active issue: %v", vault.ErrStorageUnavailable, err)
	}
	r.snapMu.Lock()
	r.activeIssue = nil
	r.snapMu.Unlock()
	return nil
}

func (r *Reconciler) saveSolutionLocked(ctx context.Context, p *pb.PuzzleKey, answer, buildVersion string, durationMs int64) error {
	if r.deps.Store == nil {
		return vault.ErrStorageUnavailable
	}
	nextMap := proto.Clone(r.solutions).(*pb.StoredSolutionsMap)
	if nextMap == nil {
		nextMap = &pb.StoredSolutionsMap{}
	}
	if nextMap.Entries == nil {
		nextMap.Entries = make(map[string]*pb.VerifiedSolution)
	}
	key := puzzle.KeyString(p.GetYear(), p.GetDay(), p.GetPart())
	nextMap.Entries[key] = &pb.VerifiedSolution{
		Puzzle:       clonePuzzleKey(p),
		Answer:       answer,
		SolvedAtUnix: r.cfg.Now().Unix(),
		BuildVersion: buildVersion,
		DurationMs:   durationMs,
	}
	raw, err := proto.Marshal(nextMap)
	if err != nil {
		return fmt.Errorf("%w: marshal solutions: %v", vault.ErrStorageUnavailable, err)
	}
	if err := r.deps.Store.Write(ctx, vault.KeySolutions, raw); err != nil {
		return fmt.Errorf("%w: write solutions: %v", vault.ErrStorageUnavailable, err)
	}
	r.solutions = nextMap
	return nil
}

func (r *Reconciler) activeIssueSnapshot() *pb.StoredActiveIssue {
	r.snapMu.RLock()
	defer r.snapMu.RUnlock()
	return cloneStoredActiveIssue(r.activeIssue)
}

func (r *Reconciler) activeStatusSnapshot() *pb.ActiveIssueStatus {
	r.snapMu.RLock()
	defer r.snapMu.RUnlock()
	return buildActiveIssueStatus(r.activeIssue, r.cfg.Now())
}

func buildActiveIssueStatus(st *pb.StoredActiveIssue, now time.Time) *pb.ActiveIssueStatus {
	if st == nil {
		return &pb.ActiveIssueStatus{HasActive: false}
	}
	age := max(now.Sub(time.Unix(st.GetOpenedAtUnix(), 0)).Seconds(), 0)
	return &pb.ActiveIssueStatus{
		HasActive:          true,
		IssueId:            st.GetIssueId(),
		Puzzle:             clonePuzzleKey(st.GetPuzzle()),
		Phase:              st.GetPhase(),
		OpenedAtUnix:       st.GetOpenedAtUnix(),
		LastTestedVersion:  st.GetLastTestedVersion(),
		LastDryRunVersion:  st.GetLastDryRunVersion(),
		AgeSeconds:         age,
	}
}

func hasCapability(caps []*pb.PuzzleKey, target *pb.PuzzleKey) bool {
	if target == nil {
		return false
	}
	for _, c := range caps {
		if c.GetYear() == target.GetYear() &&
			c.GetDay() == target.GetDay() &&
			c.GetPart() == target.GetPart() {
			return true
		}
	}
	return false
}

func cloneStoredActiveIssue(st *pb.StoredActiveIssue) *pb.StoredActiveIssue {
	if st == nil {
		return nil
	}
	return proto.Clone(st).(*pb.StoredActiveIssue)
}

func clonePuzzleKey(k *pb.PuzzleKey) *pb.PuzzleKey {
	if k == nil {
		return nil
	}
	return &pb.PuzzleKey{
		Year: k.GetYear(),
		Day:  k.GetDay(),
		Part: k.GetPart(),
	}
}
