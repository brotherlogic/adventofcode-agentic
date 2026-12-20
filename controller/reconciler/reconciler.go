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
	DefaultSolverLabel = "seraphine-adventofcode-agentic-solve"
	// DefaultMaxWrongAnswerRetries is the default wrong-answer retry budget per attempt cycle.
	DefaultMaxWrongAnswerRetries = 5
	// DefaultMaxRuntimeRetries is the default runtime/timeout retry budget per attempt cycle.
	DefaultMaxRuntimeRetries = 3
	// DefaultMaxAutoCycles is the default maximum attempt cycle automatically triggered for parked puzzles.
	DefaultMaxAutoCycles = 3
	// DefaultAutoRetryCooldown is the default minimum time a puzzle must remain parked before automatic retry.
	DefaultAutoRetryCooldown = time.Hour
	// DefaultCycle2MaxWrongAnswerRetries is the default wrong-answer retry budget for attempt cycle 2.
	DefaultCycle2MaxWrongAnswerRetries = 8
	// DefaultCycle2MaxRuntimeRetries is the default runtime/timeout retry budget for attempt cycle 2.
	DefaultCycle2MaxRuntimeRetries = 5
	// DefaultCycle3MaxWrongAnswerRetries is the default wrong-answer retry budget for attempt cycle 3 and above.
	DefaultCycle3MaxWrongAnswerRetries = 10
	// DefaultCycle3MaxRuntimeRetries is the default runtime/timeout retry budget for attempt cycle 3 and above.
	DefaultCycle3MaxRuntimeRetries = 6
	// DefaultOrphanSweepInterval is the default periodic orphan issue audit sweep interval.
	DefaultOrphanSweepInterval = 5 * time.Minute
	// DefaultStaleIssueThreshold is the default elapsed time in WAITING_FOR_DEPLOY before flagging a stall.
	DefaultStaleIssueThreshold = time.Hour
	// DefaultOrphanCloseCooldown is the default in-memory suppression TTL after closing an orphan issue.
	DefaultOrphanCloseCooldown = 15 * time.Minute
	// AutoClaimBuildVersion is recorded in VerifiedSolution for final-day Part 2 auto-claims.
	AutoClaimBuildVersion = "auto-claim"
)

// DefaultHoldLabels returns a fresh slice of the default workflow hold labels
// protected from orphan auto-close.
func DefaultHoldLabels() []string {
	return []string{
		"seraphine-bug-analysis",
		"seraphine-bug",
		"seraphine-needs-requirements",
		"seraphine-needs-implementation-plan",
		"seraphine-break-down-issue",
		"seraphine-ready-to-implement",
	}
}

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
	DryRunSubmit          bool
	ReconcileInterval     time.Duration
	SolveTimeout          time.Duration
	Assignee              string
	SolverLabel           string
	StuckLabel            string
	MaxWrongAnswerRetries       int
	MaxRuntimeRetries           int
	MaxAutoCycles               int
	AutoRetryCooldown           time.Duration
	Cycle2MaxWrongAnswerRetries int
	Cycle2MaxRuntimeRetries     int
	Cycle3MaxWrongAnswerRetries int
	Cycle3MaxRuntimeRetries     int
	OrphanSweepInterval   time.Duration
	StaleIssueThreshold   time.Duration
	OrphanCloseCooldown   time.Duration
	HoldLabels            []string
	Now                   func() time.Time
	Logger                *slog.Logger
	Recorder              *metrics.Recorder
}

type activeRetrySnapshot struct {
	wrongAnswerRetries int32
	runtimeRetries     int32
	attemptCycle       int32
}

// SolutionSummary is a sanitized, read-only summary of a verified solution
// for dashboard display. It structurally omits the puzzle answer.
type SolutionSummary struct {
	Year         int32
	Day          int32
	Part         int32
	SolvedAtUnix int64
	BuildVersion string
	DurationMs   int64
	DurationUs   int64
	// Attempts is the total AoC submission attempts including the winning one; 0 means unset.
	Attempts int32
}

// DashboardSnapshot is a lock-safe, read-only point-in-time snapshot of
// reconciler state for the web dashboard.
type DashboardSnapshot struct {
	ActiveIssue           *pb.ActiveIssueStatus
	DryRunSubmit          bool
	NextSubmitAllowedUnix int64
	Solutions             map[string]SolutionSummary
}

// Reconciler drives the single-active-issue lifecycle, dry-run/live AoC
// submission, crash/drift recovery, and final-day Part 2 auto-claim.
type Reconciler struct {
	deps         Deps
	cfg          Config
	holdLabelSet map[string]struct{}

	reconcileMu           sync.Mutex
	hydrated              bool
	solutions             *pb.StoredSolutionsMap
	dryRunAutoClaimLogged map[string]struct{}
	needsLabelRepair      map[int64]bool
	transitionCommented   map[int64]bool
	lastSweepAt           time.Time
	orphanState           map[int64]orphanCleanupState

	snapMu            sync.RWMutex
	activeIssue       *pb.StoredActiveIssue
	activeRetry       activeRetrySnapshot
	nextSubmitAllowed time.Time
	solutionsSnap     map[string]SolutionSummary
	orphanedSnap      map[string]int32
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
	if strings.TrimSpace(cfg.StuckLabel) == "" {
		cfg.StuckLabel = DefaultStuckLabel
	}
	if cfg.MaxWrongAnswerRetries <= 0 {
		cfg.MaxWrongAnswerRetries = DefaultMaxWrongAnswerRetries
	}
	if cfg.MaxRuntimeRetries <= 0 {
		cfg.MaxRuntimeRetries = DefaultMaxRuntimeRetries
	}
	if cfg.MaxAutoCycles <= 0 {
		cfg.MaxAutoCycles = DefaultMaxAutoCycles
	}
	if cfg.AutoRetryCooldown <= 0 {
		cfg.AutoRetryCooldown = DefaultAutoRetryCooldown
	}
	if cfg.Cycle2MaxWrongAnswerRetries <= 0 {
		cfg.Cycle2MaxWrongAnswerRetries = DefaultCycle2MaxWrongAnswerRetries
	}
	if cfg.Cycle2MaxRuntimeRetries <= 0 {
		cfg.Cycle2MaxRuntimeRetries = DefaultCycle2MaxRuntimeRetries
	}
	if cfg.Cycle3MaxWrongAnswerRetries <= 0 {
		cfg.Cycle3MaxWrongAnswerRetries = DefaultCycle3MaxWrongAnswerRetries
	}
	if cfg.Cycle3MaxRuntimeRetries <= 0 {
		cfg.Cycle3MaxRuntimeRetries = DefaultCycle3MaxRuntimeRetries
	}
	if cfg.OrphanSweepInterval <= 0 {
		cfg.OrphanSweepInterval = DefaultOrphanSweepInterval
	}
	if cfg.StaleIssueThreshold <= 0 {
		cfg.StaleIssueThreshold = DefaultStaleIssueThreshold
	}
	if cfg.OrphanCloseCooldown <= 0 {
		cfg.OrphanCloseCooldown = DefaultOrphanCloseCooldown
	}
	if cfg.HoldLabels == nil {
		cfg.HoldLabels = DefaultHoldLabels()
	} else {
		cfg.HoldLabels = slices.Clone(cfg.HoldLabels)
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	holdLabelSet := make(map[string]struct{}, len(cfg.HoldLabels)+1)
	for _, lbl := range cfg.HoldLabels {
		if norm := strings.ToLower(strings.TrimSpace(lbl)); norm != "" {
			holdLabelSet[norm] = struct{}{}
		}
	}
	if norm := strings.ToLower(strings.TrimSpace(cfg.StuckLabel)); norm != "" {
		holdLabelSet[norm] = struct{}{}
	}

	return &Reconciler{
		deps:                  deps,
		cfg:                   cfg,
		holdLabelSet:          holdLabelSet,
		solutions:             &pb.StoredSolutionsMap{Entries: make(map[string]*pb.VerifiedSolution)},
		dryRunAutoClaimLogged: make(map[string]struct{}),
		needsLabelRepair:      make(map[int64]bool),
		transitionCommented:   make(map[int64]bool),
		orphanState:           make(map[int64]orphanCleanupState),
		solutionsSnap:         make(map[string]SolutionSummary),
		orphanedSnap:          make(map[string]int32),
	}
}

func (r *Reconciler) hasHoldLabel(labels []string) bool {
	for _, lbl := range labels {
		norm := strings.ToLower(strings.TrimSpace(lbl))
		if norm == "" {
			continue
		}
		if _, ok := r.holdLabelSet[norm]; ok {
			return true
		}
	}
	return false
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

	var activeRetry activeRetrySnapshot
	if active != nil && active.GetPuzzle() != nil {
		ap := active.GetPuzzle()
		attempts, err := r.loadAttemptsLocked(ctx, ap.GetYear(), ap.GetDay(), ap.GetPart())
		if err != nil {
			return err
		}
		activeRetry = retrySnapshotFromAttempts(attempts)
	}

	r.backfillAttemptsFromStoreLocked(ctx, solutions)
	solutionsSnap := buildSolutionsSnapshot(solutions)

	r.solutions = solutions
	r.hydrated = true

	r.snapMu.Lock()
	r.activeIssue = cloneStoredActiveIssue(active)
	r.activeRetry = activeRetry
	r.nextSubmitAllowed = nextAllowed
	r.solutionsSnap = solutionsSnap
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
		r.maybeSweepOrphansLocked(ctx, false)
		return nil
	}

	var reconcileErr error
	active := r.activeIssueSnapshot()
	if active == nil {
		_, reconcileErr = r.ensureOrPostNextLocked(ctx)
		if errors.Is(reconcileErr, vault.ErrSessionExpired) || errors.Is(reconcileErr, vault.ErrSessionUnconfigured) {
			reconcileErr = nil
		}
	} else {
		reconcileErr = r.reconcileActiveIssueLocked(ctx, active)
	}

	if ctx.Err() == nil {
		r.maybeSweepOrphansLocked(ctx, false)
	}
	return reconcileErr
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

// UnstickPuzzle clears a puzzle's parked stuck state in the vault, starts a new
// attempt cycle with reset retry budgets (while preserving rejected answers and
// inferred bounds), and leaves any currently active issue undisturbed.
func (r *Reconciler) UnstickPuzzle(ctx context.Context, p *pb.PuzzleKey) (*pb.UnstickPuzzleResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if p == nil {
		return nil, fmt.Errorf("%w: puzzle key is required", vault.ErrInvalidPuzzleKey)
	}
	y, d, part := p.GetYear(), p.GetDay(), p.GetPart()
	if err := puzzle.ValidateAoCKey(y, d, part); err != nil {
		return nil, fmt.Errorf("%w: %v", vault.ErrInvalidPuzzleKey, err)
	}

	r.reconcileMu.Lock()
	defer r.reconcileMu.Unlock()

	if err := r.ensureHydratedLocked(ctx); err != nil {
		return nil, err
	}

	removed, remaining, err := r.deps.Vault.UnstickPuzzle(ctx, y, d, part)
	if err != nil {
		return nil, err
	}

	if _, err := r.prepareNextCycleAttemptsLocked(ctx, y, d, part, removed.GetIssueId()); err != nil {
		return nil, err
	}

	return &pb.UnstickPuzzleResponse{
		Puzzle:              clonePuzzleKey(p),
		IssueId:             removed.GetIssueId(),
		PreviousReason:      removed.GetReason(),
		RemainingStuckCount: remaining,
	}, nil
}

func (r *Reconciler) prepareNextCycleAttemptsLocked(ctx context.Context, y, d, part int32, removedIssueID int64) (*pb.StoredPuzzleAttempts, error) {
	attempts, err := r.loadAttemptsLocked(ctx, y, d, part)
	if err != nil {
		return nil, err
	}
	if attempts.GetIssueId() <= 0 && removedIssueID > 0 {
		attempts.IssueId = removedIssueID
	}
	if attempts.GetCycle() <= 1 {
		attempts.Cycle = 2
	} else {
		attempts.Cycle++
	}
	attempts.WrongAnswerRetries = 0
	attempts.RuntimeRetries = 0
	attempts.LastRecordedVersion = ""
	if err := r.saveAttemptsLocked(ctx, attempts); err != nil {
		return nil, err
	}
	return attempts, nil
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
	return buildActiveIssueStatus(r.activeIssue, r.activeRetry, r.cfg, r.cfg.Now()), r.cfg.DryRunSubmit, nextUnix
}

// DashboardSnapshot returns a lock-safe, zero-I/O, answer-stripped snapshot
// of reconciler state for the read-only web dashboard.
func (r *Reconciler) DashboardSnapshot() DashboardSnapshot {
	r.snapMu.RLock()
	defer r.snapMu.RUnlock()

	var nextUnix int64
	if !r.nextSubmitAllowed.IsZero() {
		nextUnix = r.nextSubmitAllowed.Unix()
	}

	solutions := make(map[string]SolutionSummary, len(r.solutionsSnap))
	for k, v := range r.solutionsSnap {
		solutions[k] = v
	}

	return DashboardSnapshot{
		ActiveIssue:           buildActiveIssueStatus(r.activeIssue, r.activeRetry, r.cfg, r.cfg.Now()),
		DryRunSubmit:          r.cfg.DryRunSubmit,
		NextSubmitAllowedUnix: nextUnix,
		Solutions:             solutions,
	}
}

// MetricsSnapshot returns a lock-safe active issue and orphan audit snapshot
// for Prometheus scraping.
func (r *Reconciler) MetricsSnapshot() metrics.ReconcilerMetricsSnapshot {
	r.snapMu.RLock()
	defer r.snapMu.RUnlock()

	orphaned := make(map[string]int32, len(r.orphanedSnap))
	for reason, count := range r.orphanedSnap {
		orphaned[reason] = count
	}

	if r.activeIssue == nil {
		return metrics.ReconcilerMetricsSnapshot{
			OrphanedByReason: orphaned,
		}
	}

	now := r.cfg.Now()
	age := max(now.Sub(time.Unix(r.activeIssue.GetOpenedAtUnix(), 0)).Seconds(), 0)

	stalled := false
	if r.activeIssue.GetPhase() == pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY {
		sinceUnix := r.activeIssue.GetUpdatedAtUnix()
		if sinceUnix <= 0 {
			sinceUnix = r.activeIssue.GetOpenedAtUnix()
		}
		if sinceUnix > 0 && now.Sub(time.Unix(sinceUnix, 0)) >= r.cfg.StaleIssueThreshold {
			stalled = true
		}
	}

	return metrics.ReconcilerMetricsSnapshot{
		HasActiveIssue:        true,
		ActiveIssueAgeSeconds: age,
		ActiveIssueStalled:    stalled,
		OrphanedByReason:      orphaned,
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
		if r.cfg.MaxAutoCycles > 1 {
			cycleLookup := func(k *pb.PuzzleKey) (int32, error) {
				attempts, err := r.loadAttemptsLocked(ctx, k.GetYear(), k.GetDay(), k.GetPart())
				if err != nil {
					return 0, err
				}
				return attempts.GetCycle(), nil
			}
			candidate, ok, err := r.deps.Vault.SelectAutoRetryCandidate(ctx, cycleLookup, int32(r.cfg.MaxAutoCycles), r.cfg.AutoRetryCooldown)
			if err != nil {
				return nil, err
			}
			if ok && candidate != nil && candidate.GetPuzzle() != nil {
				cy, cd, cp := candidate.GetPuzzle().GetYear(), candidate.GetPuzzle().GetDay(), candidate.GetPuzzle().GetPart()
				removed, _, err := r.deps.Vault.UnstickPuzzle(ctx, cy, cd, cp)
				if err != nil {
					return nil, err
				}
				if _, err := r.prepareNextCycleAttemptsLocked(ctx, cy, cd, cp, removed.GetIssueId()); err != nil {
					return nil, err
				}
				nextKey = clonePuzzleKey(candidate.GetPuzzle())
			}
		}
		if nextKey == nil {
			return &pb.PostNextProblemResponse{
				Action:      pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE,
				ActiveIssue: &pb.ActiveIssueStatus{HasActive: false},
				Reason:      reason,
			}, nil
		}
	}

	y, d, p := nextKey.GetYear(), nextKey.GetDay(), nextKey.GetPart()
	if puzzle.IsFinalDayPart2(y, d, p) {
		return r.autoClaimFinalDayPart2Locked(ctx, y, d)
	}

	attempts, err := r.loadAttemptsLocked(ctx, y, d, p)
	if err != nil {
		return nil, err
	}

	priorIssueID := attempts.GetIssueId()

	// Step A: Close prior cycle's parked issue first so githubridge deduplication
	// against open issues with the same title does not block Cycle N >= 2 creation.
	if attempts.GetCycle() >= 2 && priorIssueID > 0 {
		iss, err := r.deps.GitHub.GetIssue(ctx, priorIssueID)
		if err != nil && !errors.Is(err, github.ErrIssueNotFound) {
			return nil, err
		}
		if err == nil && iss.State == github.IssueStateOpen {
			if !r.transitionCommented[priorIssueID] {
				if err := r.deps.GitHub.CommentOnIssue(ctx, priorIssueID, formatCycleTransitionComment(y, d, p, attempts.GetCycle())); err != nil {
					return nil, err
				}
				r.transitionCommented[priorIssueID] = true
			}
			if err := r.deps.GitHub.CloseIssue(ctx, priorIssueID); err != nil {
				return nil, err
			}
		}
		delete(r.transitionCommented, priorIssueID)
	}

	// Step B: Crash-recovery adoption of an already-open issue matching the canonical title.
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
			if err := r.ensureSolverAssigneeLocked(ctx, iss.Number, iss.Assignees); err != nil {
				return nil, err
			}
			phase = pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING
		}
		adopted := &pb.StoredActiveIssue{
			IssueId:       iss.Number,
			Puzzle:        clonePuzzleKey(nextKey),
			OpenedAtUnix:  openedAt,
			Phase:         phase,
			UpdatedAtUnix: r.cfg.Now().Unix(),
		}
		if attempts.GetCycle() >= 2 {
			adopted.LastTestedVersion = latestTestedBuildVersion(attempts)
		}
		if err := r.saveActiveIssueWithAttemptsLocked(ctx, adopted, attempts); err != nil {
			return nil, err
		}
		if hasAttemptHistory(attempts) && attempts.GetIssueId() != iss.Number {
			attempts.IssueId = iss.Number
			if err := r.saveAttemptsLocked(ctx, attempts); err != nil {
				return nil, err
			}
		}
		if attempts.GetCycle() >= 2 && priorIssueID > 0 && priorIssueID != iss.Number {
			if err := r.deps.GitHub.CommentOnIssue(ctx, priorIssueID, formatCrossLinkComment(y, d, p, attempts.GetCycle(), iss.Number)); err != nil {
				r.cfg.Logger.Warn("failed to post cross-link comment on closed prior issue",
					"prior_issue_id", priorIssueID,
					"new_issue_id", iss.Number,
					"cycle", attempts.GetCycle(),
					"err", err,
				)
			}
		}
		return &pb.PostNextProblemResponse{
			Action:      pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ADOPTED,
			ActiveIssue: r.activeStatusSnapshot(),
			Reason:      "adopted_existing_issue",
		}, nil
	}

	// Step C: Create a fresh GitHub issue (clean-slate body for Cycle >= 2).
	var body string
	if attempts.GetCycle() >= 2 {
		var puzzleInput []byte
		if len(attempts.GetRejectedAnswers()) > 0 {
			var err error
			puzzleInput, err = r.deps.Vault.GetPuzzleInput(ctx, y, d)
			if err != nil {
				return nil, err
			}
		}
		maxWrong, maxRuntime := effectiveBudgets(r.cfg, attempts.GetCycle())
		body = formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              y,
			Day:               d,
			Part:              p,
			Cycle:             attempts.GetCycle(),
			MaxWrongRetries:   maxWrong,
			MaxRuntimeRetries: maxRuntime,
			RejectedAnswers:   attempts.GetRejectedAnswers(),
			Bounds:            attempts.GetBounds(),
			PuzzleInput:       puzzleInput,
			SolverLabel:       r.cfg.SolverLabel,
		})
	} else {
		body = formatIssueBody(y, d, p, r.cfg.SolverLabel)
	}

	nowUnix := r.cfg.Now().Unix()
	id, createErr := r.deps.GitHub.CreateIssue(ctx, github.CreateIssueRequest{
		Title:     puzzle.FormatIssueTitle(y, d, p),
		Body:      body,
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
	if attempts.GetCycle() >= 2 {
		created.LastTestedVersion = latestTestedBuildVersion(attempts)
	}
	if err := r.saveActiveIssueWithAttemptsLocked(ctx, created, attempts); err != nil {
		return nil, err
	}
	if hasAttemptHistory(attempts) && attempts.GetIssueId() != id {
		attempts.IssueId = id
		if err := r.saveAttemptsLocked(ctx, attempts); err != nil {
			if createErr != nil {
				r.needsLabelRepair[id] = true
			}
			return nil, err
		}
	}
	if attempts.GetCycle() >= 2 && priorIssueID > 0 && priorIssueID != id {
		if err := r.deps.GitHub.CommentOnIssue(ctx, priorIssueID, formatCrossLinkComment(y, d, p, attempts.GetCycle(), id)); err != nil {
			r.cfg.Logger.Warn("failed to post cross-link comment on closed prior issue",
				"prior_issue_id", priorIssueID,
				"new_issue_id", id,
				"cycle", attempts.GetCycle(),
				"err", err,
			)
		}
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
		if errors.Is(err, aoc.ErrParseFailed) {
			if resyncErr := r.deps.Vault.ResyncYear(ctx, year); resyncErr != nil {
				if errors.Is(resyncErr, vault.ErrSessionExpired) || errors.Is(resyncErr, vault.ErrSessionUnconfigured) {
					return nil, resyncErr
				}
				r.cfg.Logger.Warn("failed to resync year after auto-claim parse failure", "year", year, "err", resyncErr)
			} else if r.deps.Vault.IsPuzzleSolved(year, day, 2) {
				r.cfg.Recorder.RecordSubmission(string(aoc.OutcomeCorrect))
				claimedKey := &pb.PuzzleKey{Year: year, Day: day, Part: 2}
				if saveErr := r.saveSolutionLocked(ctx, claimedKey, "0", AutoClaimBuildVersion, 0, 0, 0); saveErr != nil {
					return nil, saveErr
				}
				return &pb.PostNextProblemResponse{
					Action:        pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED,
					ActiveIssue:   &pb.ActiveIssueStatus{HasActive: false},
					ClaimedPuzzle: claimedKey,
					Reason:        "auto_claimed",
				}, nil
			}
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
		if err := r.saveSolutionLocked(ctx, claimedKey, "0", AutoClaimBuildVersion, 0, 0, 0); err != nil {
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
		if err := r.saveSolutionLocked(ctx, claimedKey, "0", AutoClaimBuildVersion, 0, 0, 0); err != nil {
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
		return r.advanceAndSweepOrphansLocked(ctx)
	}

	iss, err := r.deps.GitHub.GetIssue(ctx, active.GetIssueId())
	if errors.Is(err, github.ErrIssueNotFound) || (err == nil && iss.State == github.IssueStateClosed) {
		return r.clearActiveIssueLocked(ctx)
	}
	if err != nil {
		return err
	}

	if active.GetPendingAction() != pb.PendingIssueAction_PENDING_ISSUE_ACTION_UNSPECIFIED {
		return r.completePendingActionLocked(ctx, active, iss)
	}

	if r.needsLabelRepair[active.GetIssueId()] {
		if err := r.ensureSolverAssigneeLocked(ctx, active.GetIssueId(), iss.Assignees); err != nil {
			return err
		}
		if !slices.Contains(iss.Labels, r.cfg.SolverLabel) {
			if err := r.deps.GitHub.AddLabel(ctx, active.GetIssueId(), r.cfg.SolverLabel); err != nil {
				return err
			}
		}
		delete(r.needsLabelRepair, active.GetIssueId())
		return r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING)
	}

	snap := r.deps.Tracker.Status()
	if slices.Contains(iss.Labels, r.cfg.SolverLabel) {
		autoRecover := false
		if snap.Registered && snap.Healthy && hasCapability(snap.Capabilities, p) &&
			active.GetLastTestedVersion() == "" && active.GetLastDryRunVersion() == "" {
			attempts, err := r.loadAttemptsLocked(ctx, y, d, part)
			if err != nil {
				return err
			}
			autoRecover = !hasAttemptHistory(attempts)
		}
		if !autoRecover {
			if err := r.ensureSolverAssigneeLocked(ctx, active.GetIssueId(), iss.Assignees); err != nil {
				return err
			}
			return r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING)
		}
		r.cfg.Logger.Info("solver capability already deployed on first attempt; removing solver label",
			"issue_id", active.GetIssueId(),
			"year", y,
			"day", d,
			"part", part,
			"build_version", snap.BuildVersion,
			"label", r.cfg.SolverLabel,
		)
		if err := r.deps.GitHub.RemoveLabel(ctx, active.GetIssueId(), r.cfg.SolverLabel); err != nil {
			return err
		}
		iss.Labels = slices.DeleteFunc(slices.Clone(iss.Labels), func(lbl string) bool {
			return lbl == r.cfg.SolverLabel
		})
	}

	if !snap.Registered || !snap.Healthy || !hasCapability(snap.Capabilities, p) {
		return r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY)
	}

	if r.cfg.DryRunSubmit {
		if active.GetLastDryRunVersion() != "" && active.GetLastDryRunVersion() == snap.BuildVersion {
			return r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY)
		}
	} else {
		if active.GetLastTestedVersion() != "" && active.GetLastTestedVersion() == snap.BuildVersion {
			return r.updateActivePhaseLocked(ctx, active, pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY)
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
		// Tracker already verified this puzzle is registered for snap.BuildVersion, so
		// codes.Unimplemented indicates a transient rollout mismatch (e.g., RPC routed
		// to a terminating older solver pod) rather than a real solver runtime failure.
		if st, ok := status.FromError(solveErr); ok && (st.Code() == codes.Unavailable || st.Code() == codes.Unimplemented) {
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
		failureClass := FailureClassRuntimeError
		if isTimeout {
			resultLabel = metrics.SolveResultTimeout
			reason = "solver_timeout"
			failureClass = FailureClassTimeout
		}
		r.cfg.Recorder.ObserveSolveDuration(resultLabel, elapsed)
		if r.cfg.DryRunSubmit {
			return r.recordDryRunFailureLocked(ctx, active, snap.BuildVersion, elapsed.Milliseconds(), reason)
		}
		return r.recordFailureAndActLocked(ctx, active, iss, failureRecordInput{
			failureClass: failureClass,
			isRuntime:    true,
			buildVersion: snap.BuildVersion,
			durationMs:   elapsed.Milliseconds(),
			rawErr:       solveErr.Error(),
			puzzleInput:  inputBytes,
		})
	}

	trimmedAnswer := strings.TrimSpace(solveResp.GetAnswer())
	if trimmedAnswer == "" {
		r.cfg.Recorder.ObserveSolveDuration(metrics.SolveResultEmptyAnswer, elapsed)
		if r.cfg.DryRunSubmit {
			return r.recordDryRunFailureLocked(ctx, active, snap.BuildVersion, elapsed.Milliseconds(), "empty_answer")
		}
		return r.recordFailureAndActLocked(ctx, active, iss, failureRecordInput{
			failureClass: FailureClassRuntimeError,
			isRuntime:    true,
			buildVersion: snap.BuildVersion,
			durationMs:   elapsed.Milliseconds(),
			rawErr:       "solver returned an empty answer",
			puzzleInput:  inputBytes,
		})
	}

	r.cfg.Recorder.ObserveSolveDuration(metrics.SolveResultOK, elapsed)

	durationMs := solveResp.GetDurationMs()
	if durationMs <= 0 {
		durationMs = elapsed.Milliseconds()
	}
	// Do not fall back to RPC elapsed time so older solvers during rolling upgrades
	// do not pollute compute times with gRPC latency.
	durationUs := max(solveResp.GetDurationUs(), 0)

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
			"duration_us", durationUs,
			"answer", trimmedAnswer,
			"cooldown_remaining", rem,
		)
		updated := cloneStoredActiveIssue(active)
		updated.LastDryRunVersion = snap.BuildVersion
		updated.UpdatedAtUnix = r.cfg.Now().Unix()
		return r.saveActiveIssueLocked(ctx, updated)
	}

	return r.submitLiveAnswerLocked(ctx, active, iss, snap.BuildVersion, durationMs, durationUs, trimmedAnswer, inputBytes)
}

type failureRecordInput struct {
	failureClass string
	isRuntime    bool
	buildVersion string
	durationMs   int64
	cooldown     time.Duration
	aocOutcome   aoc.SubmitOutcome
	aocHint      string
	answer       string
	rawErr       string
	puzzleInput  []byte
}

func (r *Reconciler) recordDryRunFailureLocked(ctx context.Context, active *pb.StoredActiveIssue, buildVersion string, durationMs int64, reason string) error {
	r.cfg.Logger.Warn("dry-run solve failed",
		"issue_id", active.GetIssueId(),
		"build_version", buildVersion,
		"reason", reason,
		"duration_ms", durationMs,
	)
	updated := cloneStoredActiveIssue(active)
	updated.LastDryRunVersion = buildVersion
	updated.UpdatedAtUnix = r.cfg.Now().Unix()
	return r.saveActiveIssueLocked(ctx, updated)
}

func (r *Reconciler) submitLiveAnswerLocked(ctx context.Context, active *pb.StoredActiveIssue, iss *github.Issue, buildVersion string, durationMs, durationUs int64, trimmedAnswer string, puzzleInput []byte) error {
	p := active.GetPuzzle()
	y, d, part := p.GetYear(), p.GetDay(), p.GetPart()

	attempts, err := r.loadAttemptsLocked(ctx, y, d, part)
	if err != nil {
		return err
	}
	if priorHint, isDup := attempts.GetRejectedAnswers()[trimmedAnswer]; isDup {
		return r.recordFailureAndActLocked(ctx, active, iss, failureRecordInput{
			failureClass: FailureClassDuplicateAnswer,
			isRuntime:    false,
			buildVersion: buildVersion,
			durationMs:   durationMs,
			aocHint:      priorHint,
			answer:       trimmedAnswer,
			puzzleInput:  puzzleInput,
		})
	}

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
		if err := r.saveSolutionLocked(ctx, p, trimmedAnswer, buildVersion, durationMs, durationUs, countWrongAnswerSubmissions(attempts)+1); err != nil {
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
		return r.advanceAndSweepOrphansLocked(ctx)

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
		return r.advanceAndSweepOrphansLocked(ctx)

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
		return r.recordFailureAndActLocked(ctx, active, iss, failureRecordInput{
			failureClass: failureClassForOutcome(res.Outcome),
			isRuntime:    false,
			buildVersion: buildVersion,
			durationMs:   durationMs,
			cooldown:     wait,
			aocOutcome:   res.Outcome,
			aocHint:      string(res.Outcome),
			answer:       trimmedAnswer,
			puzzleInput:  puzzleInput,
		})

	default:
		if err := r.setCooldownLocked(ctx, aoc.DefaultErrorBackoff); err != nil {
			return err
		}
		return fmt.Errorf("reconciler: unexpected AoC submit outcome %q", res.Outcome)
	}
}

func (r *Reconciler) recordFailureAndActLocked(ctx context.Context, active *pb.StoredActiveIssue, iss *github.Issue, in failureRecordInput) error {
	p := active.GetPuzzle()
	y, d, part := p.GetYear(), p.GetDay(), p.GetPart()

	attempts, err := r.loadAttemptsLocked(ctx, y, d, part)
	if err != nil {
		return err
	}
	attempts.IssueId = active.GetIssueId()

	sanitizedAnswer := sanitizeAnswerText(in.answer, in.puzzleInput)
	sanitizedDetail := sanitizeErrorText(in.rawErr, in.puzzleInput)

	alreadyRecorded := attempts.GetLastRecordedCycle() == attempts.GetCycle() && attempts.GetLastRecordedVersion() == in.buildVersion
	if !alreadyRecorded {
		if in.isRuntime {
			attempts.RuntimeRetries++
		} else {
			attempts.WrongAnswerRetries++
		}
		if in.aocOutcome != "" {
			attempts.RejectedAnswers[in.answer] = string(in.aocOutcome)
			attempts.Bounds = updateBounds(attempts.Bounds, in.aocOutcome, in.answer)
		}
		attempts.Attempts = append(attempts.Attempts, &pb.PuzzleAttemptRecord{
			AttemptNumber:   int32(len(attempts.GetAttempts()) + 1),
			Cycle:           attempts.GetCycle(),
			BuildVersion:    sanitizeVersion(in.buildVersion),
			FailureClass:    in.failureClass,
			SanitizedAnswer: sanitizedAnswer,
			AocHint:         in.aocHint,
			DurationMs:      max(in.durationMs, 0),
			RecordedAtUnix:  r.cfg.Now().Unix(),
			SanitizedDetail: sanitizedDetail,
		})
		attempts.LastRecordedCycle = attempts.GetCycle()
		attempts.LastRecordedVersion = in.buildVersion
		if err := r.saveAttemptsLocked(ctx, attempts); err != nil {
			return err
		}
	}

	maxWrong, maxRuntime := effectiveBudgets(r.cfg, attempts.GetCycle())
	pendingAction := pb.PendingIssueAction_PENDING_ISSUE_ACTION_PARK
	if attempts.GetWrongAnswerRetries() < maxWrong &&
		attempts.GetRuntimeRetries() < maxRuntime {
		pendingAction = pb.PendingIssueAction_PENDING_ISSUE_ACTION_RETRY
	}

	updated := cloneStoredActiveIssue(active)
	updated.PendingAction = pendingAction
	updated.PendingFailureClass = in.failureClass
	updated.PendingParkReason = normalizeParkReason(in.failureClass)
	updated.PendingBuildVersion = in.buildVersion
	updated.PendingDurationMs = max(in.durationMs, 0)
	updated.PendingCooldownSeconds = int64(in.cooldown.Round(time.Second) / time.Second)
	updated.PendingErrorDetail = sanitizedDetail
	updated.PendingAnswer = sanitizedAnswer
	updated.UpdatedAtUnix = r.cfg.Now().Unix()

	if err := r.saveActiveIssueLocked(ctx, updated); err != nil {
		return err
	}
	return r.completePendingActionLocked(ctx, updated, iss)
}

func (r *Reconciler) completePendingActionLocked(ctx context.Context, active *pb.StoredActiveIssue, iss *github.Issue) error {
	p := active.GetPuzzle()
	y, d, part := p.GetYear(), p.GetDay(), p.GetPart()

	attempts, err := r.loadAttemptsLocked(ctx, y, d, part)
	if err != nil {
		return err
	}

	priorHint := priorHintForPending(attempts, active)
	maxWrong, maxRuntime := effectiveBudgets(r.cfg, attempts.GetCycle())

	switch active.GetPendingAction() {
	case pb.PendingIssueAction_PENDING_ISSUE_ACTION_RETRY:
		if err := r.ensureSolverAssigneeLocked(ctx, active.GetIssueId(), iss.Assignees); err != nil {
			return err
		}
		if !slices.Contains(iss.Labels, r.cfg.SolverLabel) {
			comment := formatFailureDiagnosticComment(failureDiagnosticParams{
				Year:               y,
				Day:                d,
				Part:               part,
				FailureClass:       active.GetPendingFailureClass(),
				BuildVersion:       active.GetPendingBuildVersion(),
				DurationMs:         active.GetPendingDurationMs(),
				Cooldown:           time.Duration(active.GetPendingCooldownSeconds()) * time.Second,
				WrongAnswerRetries: attempts.GetWrongAnswerRetries(),
				MaxWrongRetries:    maxWrong,
				RuntimeRetries:     attempts.GetRuntimeRetries(),
				MaxRuntimeRetries:  maxRuntime,
				Cycle:              attempts.GetCycle(),
				Answer:             active.GetPendingAnswer(),
				PriorHint:          priorHint,
				ErrorDetail:        active.GetPendingErrorDetail(),
				Bounds:             attempts.GetBounds(),
				Attempts:           attempts.GetAttempts(),
				SolverLabel:        r.cfg.SolverLabel,
			})
			if err := r.deps.GitHub.CommentOnIssue(ctx, active.GetIssueId(), comment); err != nil {
				return err
			}
			if err := r.deps.GitHub.AddLabel(ctx, active.GetIssueId(), r.cfg.SolverLabel); err != nil {
				return err
			}
		}

		updated := cloneStoredActiveIssue(active)
		updated.LastTestedVersion = active.GetPendingBuildVersion()
		updated.Phase = pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING
		clearPendingFields(updated)
		updated.UpdatedAtUnix = r.cfg.Now().Unix()
		return r.saveActiveIssueLocked(ctx, updated)

	case pb.PendingIssueAction_PENDING_ISSUE_ACTION_PARK:
		parkReason := normalizeParkReason(active.GetPendingParkReason())
		if strings.TrimSpace(active.GetPendingParkReason()) == "" {
			parkReason = normalizeParkReason(active.GetPendingFailureClass())
		}
		failLabel := FailureLabelPrefix + parkReason

		if !slices.Contains(iss.Labels, r.cfg.StuckLabel) {
			comment := formatStuckSummaryComment(stuckSummaryParams{
				Year:               y,
				Day:                d,
				Part:               part,
				FailureClass:       active.GetPendingFailureClass(),
				ParkReason:         parkReason,
				BuildVersion:       active.GetPendingBuildVersion(),
				DurationMs:         active.GetPendingDurationMs(),
				WrongAnswerRetries: attempts.GetWrongAnswerRetries(),
				MaxWrongRetries:    maxWrong,
				RuntimeRetries:     attempts.GetRuntimeRetries(),
				MaxRuntimeRetries:  maxRuntime,
				Cycle:              attempts.GetCycle(),
				Answer:             active.GetPendingAnswer(),
				PriorHint:          priorHint,
				ErrorDetail:        active.GetPendingErrorDetail(),
				Bounds:             attempts.GetBounds(),
				Attempts:           attempts.GetAttempts(),
				StuckLabel:         r.cfg.StuckLabel,
			})
			if err := r.deps.GitHub.CommentOnIssue(ctx, active.GetIssueId(), comment); err != nil {
				return err
			}
			if err := r.deps.GitHub.AddLabel(ctx, active.GetIssueId(), r.cfg.StuckLabel); err != nil {
				return err
			}
		}
		if !slices.Contains(iss.Labels, failLabel) {
			if err := r.deps.GitHub.AddLabel(ctx, active.GetIssueId(), failLabel); err != nil {
				return err
			}
		}
		if slices.Contains(iss.Labels, r.cfg.SolverLabel) {
			if err := r.deps.GitHub.RemoveLabel(ctx, active.GetIssueId(), r.cfg.SolverLabel); err != nil {
				return err
			}
		}

		if err := r.deps.Vault.ParkPuzzle(ctx, &pb.StuckEntry{
			Puzzle:       clonePuzzleKey(p),
			IssueId:      active.GetIssueId(),
			Reason:       parkReason,
			ParkedAtUnix: r.cfg.Now().Unix(),
		}); err != nil {
			return err
		}

		delete(r.needsLabelRepair, active.GetIssueId())
		if err := r.clearActiveIssueLocked(ctx); err != nil {
			return err
		}
		_, err := r.ensureOrPostNextLocked(ctx)
		return err

	default:
		return nil
	}
}

func priorHintForPending(attempts *pb.StoredPuzzleAttempts, active *pb.StoredActiveIssue) string {
	if active.GetPendingFailureClass() != FailureClassDuplicateAnswer {
		return ""
	}
	wantVer := sanitizeVersion(active.GetPendingBuildVersion())
	recs := attempts.GetAttempts()
	for i := len(recs) - 1; i >= 0; i-- {
		rec := recs[i]
		if rec != nil && rec.GetFailureClass() == FailureClassDuplicateAnswer && rec.GetBuildVersion() == wantVer {
			return rec.GetAocHint()
		}
	}
	return attempts.GetRejectedAnswers()[active.GetPendingAnswer()]
}

func clearPendingFields(st *pb.StoredActiveIssue) {
	st.PendingAction = pb.PendingIssueAction_PENDING_ISSUE_ACTION_UNSPECIFIED
	st.PendingFailureClass = ""
	st.PendingParkReason = ""
	st.PendingBuildVersion = ""
	st.PendingDurationMs = 0
	st.PendingCooldownSeconds = 0
	st.PendingErrorDetail = ""
	st.PendingAnswer = ""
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

func (r *Reconciler) ensureSolverAssigneeLocked(ctx context.Context, issueID int64, assignees []string) error {
	if r.cfg.Assignee == "" || slices.Contains(assignees, r.cfg.Assignee) {
		return nil
	}
	return r.deps.GitHub.AddAssignee(ctx, issueID, r.cfg.Assignee)
}

func (r *Reconciler) closeAndClearActiveLocked(ctx context.Context, issueID int64) error {
	if err := r.deps.GitHub.CloseIssue(ctx, issueID); err != nil && !errors.Is(err, github.ErrIssueNotFound) {
		return err
	}
	delete(r.needsLabelRepair, issueID)
	return r.clearActiveIssueLocked(ctx)
}

func (r *Reconciler) advanceAndSweepOrphansLocked(ctx context.Context) error {
	_, err := r.ensureOrPostNextLocked(ctx)
	if ctx.Err() == nil {
		r.maybeSweepOrphansLocked(ctx, true)
	}
	return err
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

func (r *Reconciler) saveActiveIssueWithAttemptsLocked(ctx context.Context, st *pb.StoredActiveIssue, attempts *pb.StoredPuzzleAttempts) error {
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
	r.activeRetry = retrySnapshotFromAttempts(attempts)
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
	r.activeRetry = activeRetrySnapshot{}
	r.snapMu.Unlock()
	return nil
}

func (r *Reconciler) loadAttemptsLocked(ctx context.Context, year, day, part int32) (*pb.StoredPuzzleAttempts, error) {
	if r.deps.Store == nil {
		return nil, vault.ErrStorageUnavailable
	}
	raw, err := r.deps.Store.Read(ctx, vault.KeyAttempts(year, day, part))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return &pb.StoredPuzzleAttempts{
				Puzzle:          &pb.PuzzleKey{Year: year, Day: day, Part: part},
				Cycle:           1,
				RejectedAnswers: make(map[string]string),
			}, nil
		}
		return nil, fmt.Errorf("%w: read attempts: %v", vault.ErrStorageUnavailable, err)
	}
	var parsed pb.StoredPuzzleAttempts
	if len(raw) > 0 {
		if err := proto.Unmarshal(raw, &parsed); err != nil {
			return nil, fmt.Errorf("%w: unmarshal attempts: %v", vault.ErrStorageUnavailable, err)
		}
	}
	if parsed.Puzzle == nil {
		parsed.Puzzle = &pb.PuzzleKey{Year: year, Day: day, Part: part}
	}
	if parsed.Cycle <= 0 {
		parsed.Cycle = 1
	}
	if parsed.RejectedAnswers == nil {
		parsed.RejectedAnswers = make(map[string]string)
	}
	return &parsed, nil
}

func (r *Reconciler) saveAttemptsLocked(ctx context.Context, attempts *pb.StoredPuzzleAttempts) error {
	if r.deps.Store == nil {
		return vault.ErrStorageUnavailable
	}
	if attempts == nil || attempts.GetPuzzle() == nil {
		return fmt.Errorf("%w: attempt puzzle key is required", vault.ErrInvalidPuzzleKey)
	}
	if attempts.Cycle <= 0 {
		attempts.Cycle = 1
	}
	attempts.UpdatedAtUnix = r.cfg.Now().Unix()

	raw, err := proto.Marshal(attempts)
	if err != nil {
		return fmt.Errorf("%w: marshal attempts: %v", vault.ErrStorageUnavailable, err)
	}
	p := attempts.GetPuzzle()
	if err := r.deps.Store.Write(ctx, vault.KeyAttempts(p.GetYear(), p.GetDay(), p.GetPart()), raw); err != nil {
		return fmt.Errorf("%w: write attempts: %v", vault.ErrStorageUnavailable, err)
	}

	r.snapMu.Lock()
	if r.activeIssue != nil && samePuzzleKey(r.activeIssue.GetPuzzle(), p) {
		r.activeRetry = retrySnapshotFromAttempts(attempts)
	}
	r.snapMu.Unlock()
	return nil
}

func retrySnapshotFromAttempts(a *pb.StoredPuzzleAttempts) activeRetrySnapshot {
	if a == nil {
		return activeRetrySnapshot{attemptCycle: 1}
	}
	return activeRetrySnapshot{
		wrongAnswerRetries: a.GetWrongAnswerRetries(),
		runtimeRetries:     a.GetRuntimeRetries(),
		attemptCycle:       max(a.GetCycle(), 1),
	}
}

func hasAttemptHistory(a *pb.StoredPuzzleAttempts) bool {
	if a == nil {
		return false
	}
	return a.GetIssueId() > 0 ||
		a.GetCycle() > 1 ||
		len(a.GetAttempts()) > 0 ||
		len(a.GetRejectedAnswers()) > 0 ||
		a.GetBounds() != nil
}

func samePuzzleKey(a, b *pb.PuzzleKey) bool {
	if a == nil || b == nil {
		return false
	}
	return a.GetYear() == b.GetYear() && a.GetDay() == b.GetDay() && a.GetPart() == b.GetPart()
}

func (r *Reconciler) saveSolutionLocked(ctx context.Context, p *pb.PuzzleKey, answer, buildVersion string, durationMs, durationUs int64, attempts int32) error {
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
	sol := &pb.VerifiedSolution{
		Puzzle:       clonePuzzleKey(p),
		Answer:       answer,
		SolvedAtUnix: r.cfg.Now().Unix(),
		BuildVersion: buildVersion,
		DurationMs:   durationMs,
		DurationUs:   durationUs,
		Attempts:     attempts,
	}
	nextMap.Entries[key] = sol
	raw, err := proto.Marshal(nextMap)
	if err != nil {
		return fmt.Errorf("%w: marshal solutions: %v", vault.ErrStorageUnavailable, err)
	}
	if err := r.deps.Store.Write(ctx, vault.KeySolutions, raw); err != nil {
		return fmt.Errorf("%w: write solutions: %v", vault.ErrStorageUnavailable, err)
	}
	r.solutions = nextMap
	summary := solutionSummaryFromProto(sol)
	r.snapMu.Lock()
	if r.solutionsSnap == nil {
		r.solutionsSnap = make(map[string]SolutionSummary)
	}
	r.solutionsSnap[key] = summary
	r.snapMu.Unlock()
	return nil
}

func solutionSummaryFromProto(sol *pb.VerifiedSolution) SolutionSummary {
	if sol == nil {
		return SolutionSummary{}
	}
	return SolutionSummary{
		Year:         sol.GetPuzzle().GetYear(),
		Day:          sol.GetPuzzle().GetDay(),
		Part:         sol.GetPuzzle().GetPart(),
		SolvedAtUnix: sol.GetSolvedAtUnix(),
		BuildVersion: sol.GetBuildVersion(),
		DurationMs:   sol.GetDurationMs(),
		DurationUs:   sol.GetDurationUs(),
		Attempts:     sol.GetAttempts(),
	}
}

func buildSolutionsSnapshot(m *pb.StoredSolutionsMap) map[string]SolutionSummary {
	entries := m.GetEntries()
	snap := make(map[string]SolutionSummary, len(entries))
	for k, sol := range entries {
		if sol == nil {
			continue
		}
		snap[k] = solutionSummaryFromProto(sol)
	}
	return snap
}

func (r *Reconciler) activeIssueSnapshot() *pb.StoredActiveIssue {
	r.snapMu.RLock()
	defer r.snapMu.RUnlock()
	return cloneStoredActiveIssue(r.activeIssue)
}

func (r *Reconciler) activeStatusSnapshot() *pb.ActiveIssueStatus {
	r.snapMu.RLock()
	defer r.snapMu.RUnlock()
	return buildActiveIssueStatus(r.activeIssue, r.activeRetry, r.cfg, r.cfg.Now())
}

func effectiveBudgets(cfg Config, cycle int32) (maxWrong int32, maxRuntime int32) {
	c1Wrong, c1Runtime := int32(cfg.MaxWrongAnswerRetries), int32(cfg.MaxRuntimeRetries)
	c2Wrong := max(int32(cfg.Cycle2MaxWrongAnswerRetries), c1Wrong)
	c2Runtime := max(int32(cfg.Cycle2MaxRuntimeRetries), c1Runtime)
	c3Wrong := max(int32(cfg.Cycle3MaxWrongAnswerRetries), c2Wrong)
	c3Runtime := max(int32(cfg.Cycle3MaxRuntimeRetries), c2Runtime)
	switch {
	case cycle <= 1:
		return c1Wrong, c1Runtime
	case cycle == 2:
		return c2Wrong, c2Runtime
	default:
		return c3Wrong, c3Runtime
	}
}

func buildActiveIssueStatus(st *pb.StoredActiveIssue, retry activeRetrySnapshot, cfg Config, now time.Time) *pb.ActiveIssueStatus {
	if st == nil {
		return &pb.ActiveIssueStatus{HasActive: false}
	}
	age := max(now.Sub(time.Unix(st.GetOpenedAtUnix(), 0)).Seconds(), 0)
	cycle := max(retry.attemptCycle, 1)
	maxWrong, maxRuntime := effectiveBudgets(cfg, cycle)
	return &pb.ActiveIssueStatus{
		HasActive:             true,
		IssueId:               st.GetIssueId(),
		Puzzle:                clonePuzzleKey(st.GetPuzzle()),
		Phase:                 st.GetPhase(),
		OpenedAtUnix:          st.GetOpenedAtUnix(),
		LastTestedVersion:     st.GetLastTestedVersion(),
		LastDryRunVersion:     st.GetLastDryRunVersion(),
		AgeSeconds:            age,
		WrongAnswerRetries:    retry.wrongAnswerRetries,
		MaxWrongAnswerRetries: maxWrong,
		RuntimeRetries:        retry.runtimeRetries,
		MaxRuntimeRetries:     maxRuntime,
		AttemptCycle:          cycle,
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

func latestTestedBuildVersion(attempts *pb.StoredPuzzleAttempts) string {
	records := attempts.GetAttempts()
	for i := len(records) - 1; i >= 0; i-- {
		if records[i] == nil {
			continue
		}
		v := strings.TrimSpace(records[i].GetBuildVersion())
		if v == "" || strings.EqualFold(v, "unknown") {
			continue
		}
		return v
	}
	return ""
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
