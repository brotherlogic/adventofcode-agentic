package reconciler

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	"github.com/brotherlogic/adventofcode-agentic/controller/github"
	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

func seedHydratedVaultForOrphanTests(t *testing.T, env *testEnv, starsByYear map[int32]map[int32]int32) {
	t.Helper()
	ctx := context.Background()
	yearStars := make(map[int32]int32, len(starsByYear))
	for year, dayStars := range starsByYear {
		var total int32
		for _, s := range dayStars {
			total += s
		}
		yearStars[year] = total
		env.aoc.SetStars(year, &aoc.StarCalendar{Year: year, Stars: dayStars})
	}
	env.aoc.SetEvents(&aoc.EventSummary{YearStars: yearStars})
	env.seedValidCookie(t)
	if err := env.vault.Hydrate(ctx); err != nil {
		t.Fatalf("vault.Hydrate() error = %v", err)
	}
	if _, _, _, err := env.vault.NextEligiblePuzzle(ctx); err != nil {
		t.Fatalf("vault.NextEligiblePuzzle() error = %v", err)
	}
	if !env.vault.HasHydratedCalendars() {
		t.Fatalf("expected vault.HasHydratedCalendars() == true")
	}
}

func TestOrphanSweep_SolvedOrphanAutoClose(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
		2015: {1: 2},
	})

	withSolverID, err := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
		Title:  puzzle.FormatIssueTitle(2015, 1, 1),
		Labels: []string{DefaultSolverLabel},
	})
	if err != nil {
		t.Fatalf("CreateIssue(withSolver) error = %v", err)
	}
	noSolverID, err := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
		Title: puzzle.FormatIssueTitle(2015, 1, 2),
	})
	if err != nil {
		t.Fatalf("CreateIssue(noSolver) error = %v", err)
	}

	var removeCalls []int64
	env.gh.removeLabelFn = func(ctx context.Context, issueNumber int64, label string) error {
		removeCalls = append(removeCalls, issueNumber)
		return env.gh.FakeClient.RemoveLabel(ctx, issueNumber, label)
	}

	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce() error = %v", err)
	}

	if !slices.Equal(removeCalls, []int64{withSolverID}) {
		t.Fatalf("RemoveLabel calls = %v, want [%d] (skipping %d without solver label)", removeCalls, withSolverID, noSolverID)
	}

	for _, tc := range []struct {
		id   int64
		part int32
	}{
		{id: withSolverID, part: 1},
		{id: noSolverID, part: 2},
	} {
		iss, err := env.gh.GetIssue(ctx, tc.id)
		if err != nil {
			t.Fatalf("GetIssue(%d) error = %v", tc.id, err)
		}
		if iss.State != github.IssueStateClosed {
			t.Fatalf("issue #%d state = %q, want closed", tc.id, iss.State)
		}
		if slices.Contains(iss.Labels, DefaultSolverLabel) {
			t.Fatalf("issue #%d still has %q label", tc.id, DefaultSolverLabel)
		}
		if len(iss.Comments) != 1 {
			t.Fatalf("issue #%d comments len = %d, want 1", tc.id, len(iss.Comments))
		}
		wantComment := formatSolvedOrphanCloseComment(2015, 1, tc.part)
		if iss.Comments[0].Body != wantComment {
			t.Fatalf("issue #%d comment = %q, want %q", tc.id, iss.Comments[0].Body, wantComment)
		}
	}

	snap := env.rec.MetricsSnapshot()
	if len(snap.OrphanedByReason) != 0 {
		t.Fatalf("OrphanedByReason = %v, want empty after successful close", snap.OrphanedByReason)
	}
}

func TestOrphanSweep_DuplicateCanonicalPriority(t *testing.T) {
	ctx := context.Background()

	t.Run("tier1_active_issue_wins", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
			2015: {1: 0},
		})
		// Create lower-numbered duplicate first, then higher-numbered active issue.
		dupLow, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
			Title:  puzzle.FormatIssueTitle(2015, 1, 1),
			Labels: []string{DefaultSolverLabel},
		})
		activeHigh, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
			Title:  puzzle.FormatIssueTitle(2015, 1, 1),
			Labels: []string{DefaultSolverLabel},
		})
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		active := &pb.StoredActiveIssue{
			IssueId:      activeHigh,
			Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			OpenedAtUnix: env.clock.Now().Unix(),
			Phase:        pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
		}
		raw, _ := proto.Marshal(active)
		_ = env.st.Write(ctx, vault.KeyActiveIssue, raw)
		if err := env.rec.hydrateLocked(ctx); err != nil {
			t.Fatalf("hydrateLocked() error = %v", err)
		}

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}

		actIss, _ := env.gh.GetIssue(ctx, activeHigh)
		if actIss.State != github.IssueStateOpen {
			t.Fatalf("active issue #%d state = %q, want open", activeHigh, actIss.State)
		}
		dupIss, _ := env.gh.GetIssue(ctx, dupLow)
		if dupIss.State != github.IssueStateClosed {
			t.Fatalf("duplicate issue #%d state = %q, want closed", dupLow, dupIss.State)
		}
		if len(dupIss.Comments) != 1 || dupIss.Comments[0].Body != formatDuplicateOrphanCloseComment(2015, 1, 1, activeHigh) {
			t.Fatalf("duplicate issue #%d comments = %+v, want canonical #%d reference", dupLow, dupIss.Comments, activeHigh)
		}
		if snap := env.rec.MetricsSnapshot(); len(snap.OrphanedByReason) != 0 {
			t.Fatalf("OrphanedByReason = %v, want empty", snap.OrphanedByReason)
		}
	})

	t.Run("tier2_stuck_issue_wins", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
			2015: {1: 0},
		})
		// Create active issue for Day 2 Part 1 so reconciler doesn't adopt Day 1 Part 1.
		day2Active, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
			Title:  puzzle.FormatIssueTitle(2015, 2, 1),
			Labels: []string{DefaultSolverLabel},
		})
		// Day 1 Part 1 duplicates: lowest #2, attempts points to #3, stuck points to #4.
		dupLow, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{Title: puzzle.FormatIssueTitle(2015, 1, 1)})
		dupAttempt, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{Title: puzzle.FormatIssueTitle(2015, 1, 1)})
		stuckHigh, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
			Title:  puzzle.FormatIssueTitle(2015, 1, 1),
			Labels: []string{DefaultStuckLabel},
		})
		if err := env.vault.ParkPuzzle(ctx, &pb.StuckEntry{
			Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			IssueId: stuckHigh,
			Reason:  "wrong_answer",
		}); err != nil {
			t.Fatalf("ParkPuzzle() error = %v", err)
		}
		attemptsRaw, _ := proto.Marshal(&pb.StoredPuzzleAttempts{
			Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			IssueId: dupAttempt,
			Cycle:   1,
		})
		_ = env.st.Write(ctx, vault.KeyAttempts(2015, 1, 1), attemptsRaw)

		activeRaw, _ := proto.Marshal(&pb.StoredActiveIssue{
			IssueId:      day2Active,
			Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1},
			OpenedAtUnix: env.clock.Now().Unix(),
			Phase:        pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
		})
		_ = env.st.Write(ctx, vault.KeyActiveIssue, activeRaw)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}

		if stIss, _ := env.gh.GetIssue(ctx, stuckHigh); stIss.State != github.IssueStateOpen {
			t.Fatalf("stuck canonical #%d closed unexpectedly", stuckHigh)
		}
		for _, id := range []int64{dupLow, dupAttempt} {
			iss, _ := env.gh.GetIssue(ctx, id)
			if iss.State != github.IssueStateClosed {
				t.Fatalf("duplicate #%d state = %q, want closed", id, iss.State)
			}
			if len(iss.Comments) != 1 || !strings.Contains(iss.Comments[0].Body, "#4") {
				t.Fatalf("duplicate #%d comments = %+v, want reference to stuck canonical #%d", id, iss.Comments, stuckHigh)
			}
		}
	})

	t.Run("tier3_persisted_attempts_wins", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
			2015: {1: 0},
		})
		activeID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
			Title:  puzzle.FormatIssueTitle(2015, 1, 1),
			Labels: []string{DefaultSolverLabel},
		})
		// Day 2 Part 1 duplicates: lowest #2, persisted attempts #3 (no active/stuck for Day 2).
		dupLow, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{Title: puzzle.FormatIssueTitle(2015, 2, 1)})
		attemptsHigh, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{Title: puzzle.FormatIssueTitle(2015, 2, 1)})

		attemptsRaw, _ := proto.Marshal(&pb.StoredPuzzleAttempts{
			Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1},
			IssueId: attemptsHigh,
			Cycle:   2,
		})
		_ = env.st.Write(ctx, vault.KeyAttempts(2015, 2, 1), attemptsRaw)
		activeRaw, _ := proto.Marshal(&pb.StoredActiveIssue{
			IssueId:      activeID,
			Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			OpenedAtUnix: env.clock.Now().Unix(),
			Phase:        pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
		})
		_ = env.st.Write(ctx, vault.KeyActiveIssue, activeRaw)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}

		canonIss, _ := env.gh.GetIssue(ctx, attemptsHigh)
		if canonIss.State != github.IssueStateOpen {
			t.Fatalf("persisted-attempts canonical #%d closed unexpectedly", attemptsHigh)
		}
		dupIss, _ := env.gh.GetIssue(ctx, dupLow)
		if dupIss.State != github.IssueStateClosed {
			t.Fatalf("duplicate #%d state = %q, want closed", dupLow, dupIss.State)
		}
		if len(dupIss.Comments) != 1 || dupIss.Comments[0].Body != formatDuplicateOrphanCloseComment(2015, 2, 1, attemptsHigh) {
			t.Fatalf("duplicate #%d comment = %+v, want canonical #%d", dupLow, dupIss.Comments, attemptsHigh)
		}
		// Canonical is neither active nor stuck, so it is classified as untracked without closing.
		snap := env.rec.MetricsSnapshot()
		if snap.OrphanedByReason[OrphanReasonUntracked] != 1 {
			t.Fatalf("OrphanedByReason[untracked] = %d, want 1 (%v)", snap.OrphanedByReason[OrphanReasonUntracked], snap.OrphanedByReason)
		}
	})

	t.Run("tier4_lowest_number_wins_even_if_unsorted", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
			2015: {1: 0},
		})
		activeID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
			Title:  puzzle.FormatIssueTitle(2015, 1, 1),
			Labels: []string{DefaultSolverLabel},
		})
		lowID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{Title: puzzle.FormatIssueTitle(2015, 2, 1)})
		highID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{Title: puzzle.FormatIssueTitle(2015, 2, 1)})

		// Return ListOpenIssues in reverse order to ensure lowest number selection is order-independent.
		env.gh.listOpenFn = func(ctx context.Context) ([]*github.Issue, error) {
			issues, err := env.gh.FakeClient.ListOpenIssues(ctx)
			if err != nil {
				return nil, err
			}
			slices.Reverse(issues)
			return issues, nil
		}

		activeRaw, _ := proto.Marshal(&pb.StoredActiveIssue{
			IssueId:      activeID,
			Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			OpenedAtUnix: env.clock.Now().Unix(),
			Phase:        pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
		})
		_ = env.st.Write(ctx, vault.KeyActiveIssue, activeRaw)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}

		if lowIss, _ := env.gh.GetIssue(ctx, lowID); lowIss.State != github.IssueStateOpen {
			t.Fatalf("lowest-number canonical #%d closed unexpectedly", lowID)
		}
		highIss, _ := env.gh.GetIssue(ctx, highID)
		if highIss.State != github.IssueStateClosed {
			t.Fatalf("higher-number duplicate #%d state = %q, want closed", highID, highIss.State)
		}
		if len(highIss.Comments) != 1 || highIss.Comments[0].Body != formatDuplicateOrphanCloseComment(2015, 2, 1, lowID) {
			t.Fatalf("duplicate #%d comment = %+v, want canonical #%d", highID, highIss.Comments, lowID)
		}
		if snap := env.rec.MetricsSnapshot(); snap.OrphanedByReason[OrphanReasonUntracked] != 1 {
			t.Fatalf("OrphanedByReason = %v, want untracked=1", snap.OrphanedByReason)
		}
	})
}

func TestOrphanSweep_HoldLabelGuardrail(t *testing.T) {
	ctx := context.Background()
	allHoldLabels := append(DefaultHoldLabels(), DefaultStuckLabel)

	for _, lbl := range allHoldLabels {
		t.Run(lbl, func(t *testing.T) {
			env := newTestEnv(t, false)
			seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
				2015: {1: 2},
			})

			// Solved orphan carrying mixed-case + padded hold label and SolverLabel.
			heldVariant := "  " + strings.ToUpper(lbl) + " "
			solvedHeldID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
				Title:  puzzle.FormatIssueTitle(2015, 1, 1),
				Labels: []string{DefaultSolverLabel, heldVariant},
			})
			// Unsolved single untracked issue carrying hold label.
			unsolvedHeldID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
				Title:  puzzle.FormatIssueTitle(2015, 2, 1),
				Labels: []string{heldVariant},
			})
			// Active issue on 2015-03-01 so reconciler doesn't adopt 2015-02-01.
			activeID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
				Title:  puzzle.FormatIssueTitle(2015, 3, 1),
				Labels: []string{DefaultSolverLabel},
			})
			activeRaw, _ := proto.Marshal(&pb.StoredActiveIssue{
				IssueId:      activeID,
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 3, Part: 1},
				OpenedAtUnix: env.clock.Now().Unix(),
				Phase:        pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
			})
			_ = env.st.Write(ctx, vault.KeyActiveIssue, activeRaw)
			if err := env.rec.Hydrate(ctx); err != nil {
				t.Fatalf("Hydrate() error = %v", err)
			}

			var mutations int
			env.gh.removeLabelFn = func(ctx context.Context, issueNumber int64, label string) error {
				mutations++
				return env.gh.FakeClient.RemoveLabel(ctx, issueNumber, label)
			}
			env.gh.commentFn = func(ctx context.Context, issueNumber int64, body string) error {
				mutations++
				return env.gh.FakeClient.CommentOnIssue(ctx, issueNumber, body)
			}
			env.gh.closeFn = func(ctx context.Context, issueNumber int64) error {
				mutations++
				return env.gh.FakeClient.CloseIssue(ctx, issueNumber)
			}

			if err := env.rec.ReconcileOnce(ctx); err != nil {
				t.Fatalf("ReconcileOnce() error = %v", err)
			}
			if mutations != 0 {
				t.Fatalf("mutations = %d, want 0 for held issues", mutations)
			}

			for _, id := range []int64{solvedHeldID, unsolvedHeldID} {
				iss, _ := env.gh.GetIssue(ctx, id)
				if iss.State != github.IssueStateOpen {
					t.Fatalf("held issue #%d was closed", id)
				}
				if len(iss.Comments) != 0 {
					t.Fatalf("held issue #%d received unexpected comment", id)
				}
			}
			if iss, _ := env.gh.GetIssue(ctx, solvedHeldID); !slices.Contains(iss.Labels, DefaultSolverLabel) {
				t.Fatalf("held issue #%d lost solver label", solvedHeldID)
			}

			snap := env.rec.MetricsSnapshot()
			if snap.OrphanedByReason[OrphanReasonHeld] != 2 {
				t.Fatalf("OrphanedByReason[held] = %d, want 2 (%v)", snap.OrphanedByReason[OrphanReasonHeld], snap.OrphanedByReason)
			}
		})
	}
}

func TestOrphanSweep_UntrackedAndNonPuzzleIssues(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
		2015: {1: 0},
	})

	activeID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
		Title:  puzzle.FormatIssueTitle(2015, 1, 1),
		Labels: []string{DefaultSolverLabel},
	})
	untrackedID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
		Title: puzzle.FormatIssueTitle(2015, 2, 1),
	})
	nonPuzzleID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
		Title: "[Sub-Issue] Unrelated infra work",
	})

	activeRaw, _ := proto.Marshal(&pb.StoredActiveIssue{
		IssueId:      activeID,
		Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		OpenedAtUnix: env.clock.Now().Unix(),
		Phase:        pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
	})
	_ = env.st.Write(ctx, vault.KeyActiveIssue, activeRaw)
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce() error = %v", err)
	}

	for _, id := range []int64{untrackedID, nonPuzzleID} {
		iss, _ := env.gh.GetIssue(ctx, id)
		if iss.State != github.IssueStateOpen || len(iss.Comments) != 0 {
			t.Fatalf("issue #%d was unexpectedly modified: %+v", id, iss)
		}
	}

	snap := env.rec.MetricsSnapshot()
	if snap.OrphanedByReason[OrphanReasonUntracked] != 1 || len(snap.OrphanedByReason) != 1 {
		t.Fatalf("OrphanedByReason = %v, want only untracked=1", snap.OrphanedByReason)
	}
}

func TestOrphanSweep_StaleCacheIdempotencyAndPruning(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
		2015: {1: 2},
	})

	orphanID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
		Title: puzzle.FormatIssueTitle(2015, 1, 1),
	})

	var commentCalls, closeCalls int
	staleVisible := true
	env.gh.listOpenFn = func(ctx context.Context) ([]*github.Issue, error) {
		if staleVisible {
			iss, err := env.gh.FakeClient.GetIssue(ctx, orphanID)
			if err != nil {
				return nil, err
			}
			// Simulate githubridge stale cache still returning issue as open after CloseIssue.
			iss.State = github.IssueStateOpen
			return []*github.Issue{iss}, nil
		}
		return env.gh.FakeClient.ListOpenIssues(ctx)
	}
	env.gh.commentFn = func(ctx context.Context, issueNumber int64, body string) error {
		commentCalls++
		return env.gh.FakeClient.CommentOnIssue(ctx, issueNumber, body)
	}
	env.gh.closeFn = func(ctx context.Context, issueNumber int64) error {
		closeCalls++
		return env.gh.FakeClient.CloseIssue(ctx, issueNumber)
	}

	// Sweep 1: closes orphanID.
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(1) error = %v", err)
	}
	if commentCalls != 1 || closeCalls != 1 {
		t.Fatalf("after sweep 1: commentCalls=%d closeCalls=%d, want 1/1", commentCalls, closeCalls)
	}

	// Sweep 2 after OrphanSweepInterval (6m < 15m cooldown): stale cache still lists orphanID, must skip.
	env.clock.Advance(6 * time.Minute)
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(2) error = %v", err)
	}
	if commentCalls != 1 || closeCalls != 1 {
		t.Fatalf("within cooldown: commentCalls=%d closeCalls=%d, want 1/1", commentCalls, closeCalls)
	}

	// Sweep 3: cache catches up and no longer returns orphanID -> orphanState must be pruned.
	staleVisible = false
	env.clock.Advance(6 * time.Minute)
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(3) error = %v", err)
	}
	env.rec.reconcileMu.Lock()
	_, stillTracked := env.rec.orphanState[orphanID]
	env.rec.reconcileMu.Unlock()
	if stillTracked {
		t.Fatalf("expected orphanState[%d] to be pruned once issue disappeared from ListOpenIssues", orphanID)
	}
}

func TestOrphanSweep_PartialFailureRecovery(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
		2015: {1: 2},
	})

	orphanID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
		Title:  puzzle.FormatIssueTitle(2015, 1, 1),
		Labels: []string{DefaultSolverLabel},
	})

	var commentCalls, closeCalls int
	failClose := true
	env.gh.commentFn = func(ctx context.Context, issueNumber int64, body string) error {
		commentCalls++
		return env.gh.FakeClient.CommentOnIssue(ctx, issueNumber, body)
	}
	env.gh.closeFn = func(ctx context.Context, issueNumber int64) error {
		closeCalls++
		if failClose {
			return errors.New("transient github error")
		}
		return env.gh.FakeClient.CloseIssue(ctx, issueNumber)
	}

	// Sweep 1: RemoveLabel + CommentOnIssue succeed, CloseIssue fails.
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(1) error = %v", err)
	}
	if commentCalls != 1 || closeCalls != 1 {
		t.Fatalf("after sweep 1: commentCalls=%d closeCalls=%d, want 1/1", commentCalls, closeCalls)
	}
	if snap := env.rec.MetricsSnapshot(); snap.OrphanedByReason[OrphanReasonSolved] != 1 {
		t.Fatalf("OrphanedByReason[solved_orphan] = %d, want 1 while close failed", snap.OrphanedByReason[OrphanReasonSolved])
	}

	// Sweep 2 after sweep interval: CommentOnIssue must NOT be called again, only CloseIssue retried.
	failClose = false
	env.clock.Advance(DefaultOrphanSweepInterval)
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(2) error = %v", err)
	}
	if commentCalls != 1 || closeCalls != 2 {
		t.Fatalf("after sweep 2: commentCalls=%d closeCalls=%d, want 1/2", commentCalls, closeCalls)
	}
	if iss, _ := env.gh.GetIssue(ctx, orphanID); iss.State != github.IssueStateClosed {
		t.Fatalf("issue #%d state = %q, want closed after retry", orphanID, iss.State)
	}
	if snap := env.rec.MetricsSnapshot(); len(snap.OrphanedByReason) != 0 {
		t.Fatalf("OrphanedByReason = %v, want empty after recovery", snap.OrphanedByReason)
	}

	t.Run("remove_label_transient_failure", func(t *testing.T) {
		env2 := newTestEnv(t, false)
		seedHydratedVaultForOrphanTests(t, env2, map[int32]map[int32]int32{
			2015: {1: 2},
		})
		id, _ := env2.gh.CreateIssue(ctx, github.CreateIssueRequest{
			Title:  puzzle.FormatIssueTitle(2015, 1, 1),
			Labels: []string{DefaultSolverLabel},
		})
		failRemove := true
		var cCalls, clCalls int
		env2.gh.removeLabelFn = func(ctx context.Context, issueNumber int64, label string) error {
			if failRemove {
				return errors.New("transient remove label error")
			}
			return env2.gh.FakeClient.RemoveLabel(ctx, issueNumber, label)
		}
		env2.gh.commentFn = func(ctx context.Context, issueNumber int64, body string) error {
			cCalls++
			return env2.gh.FakeClient.CommentOnIssue(ctx, issueNumber, body)
		}
		env2.gh.closeFn = func(ctx context.Context, issueNumber int64) error {
			clCalls++
			return env2.gh.FakeClient.CloseIssue(ctx, issueNumber)
		}

		if err := env2.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(1) error = %v", err)
		}
		if cCalls != 0 || clCalls != 0 {
			t.Fatalf("expected 0 comment/close calls when RemoveLabel fails, got %d/%d", cCalls, clCalls)
		}
		if snap := env2.rec.MetricsSnapshot(); snap.OrphanedByReason[OrphanReasonSolved] != 1 {
			t.Fatalf("OrphanedByReason[solved_orphan] = %d, want 1", snap.OrphanedByReason[OrphanReasonSolved])
		}

		failRemove = false
		env2.clock.Advance(DefaultOrphanSweepInterval)
		if err := env2.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(2) error = %v", err)
		}
		if cCalls != 1 || clCalls != 1 {
			t.Fatalf("after recovery: comment/close calls = %d/%d, want 1/1", cCalls, clCalls)
		}
		if iss, _ := env2.gh.GetIssue(ctx, id); iss.State != github.IssueStateClosed {
			t.Fatalf("issue #%d state = %q, want closed", id, iss.State)
		}
		if snap := env2.rec.MetricsSnapshot(); len(snap.OrphanedByReason) != 0 {
			t.Fatalf("OrphanedByReason = %v, want empty after recovery", snap.OrphanedByReason)
		}
	})
}

func TestOrphanSweep_ErrIssueNotFoundIdempotentSuccess(t *testing.T) {
	ctx := context.Background()

	for _, step := range []string{"remove_label", "comment", "close"} {
		t.Run(step, func(t *testing.T) {
			env := newTestEnv(t, false)
			seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
				2015: {1: 2},
			})
			orphanID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
				Title:  puzzle.FormatIssueTitle(2015, 1, 1),
				Labels: []string{DefaultSolverLabel},
			})

			switch step {
			case "remove_label":
				env.gh.removeLabelFn = func(context.Context, int64, string) error {
					return github.ErrIssueNotFound
				}
			case "comment":
				env.gh.commentFn = func(context.Context, int64, string) error {
					return github.ErrIssueNotFound
				}
			case "close":
				env.gh.closeFn = func(context.Context, int64) error {
					return github.ErrIssueNotFound
				}
			}

			if err := env.rec.ReconcileOnce(ctx); err != nil {
				t.Fatalf("ReconcileOnce() error = %v", err)
			}
			if snap := env.rec.MetricsSnapshot(); len(snap.OrphanedByReason) != 0 {
				t.Fatalf("OrphanedByReason = %v, want empty on ErrIssueNotFound", snap.OrphanedByReason)
			}
			env.rec.reconcileMu.Lock()
			st, ok := env.rec.orphanState[orphanID]
			env.rec.reconcileMu.Unlock()
			if !ok || st.closedAt.IsZero() {
				t.Fatalf("expected closedAt recorded for #%d on ErrIssueNotFound, got %+v (ok=%v)", orphanID, st, ok)
			}
		})
	}
}

func TestOrphanSweep_SessionUnconfiguredAndUnhydratedCalendars(t *testing.T) {
	ctx := context.Background()

	t.Run("unconfigured_with_hydrated_calendars_sweeps_without_aoc_calls", func(t *testing.T) {
		clk := newFakeClock(time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC))
		st := &hookStore{MemoryStore: store.NewMemoryStore()}
		// Persist a calendar in pstore without configuring any session cookie.
		calRaw, _ := proto.Marshal(&pb.StoredStarCalendar{
			Year:     2015,
			DayStars: map[int32]int32{1: 2},
		})
		_ = st.Write(ctx, vault.KeyCalendar(2015), calRaw)

		aocFake := aoc.NewFakeClient()
		gh := &hookGitHubClient{FakeClient: github.NewFakeClient()}
		v := vault.NewManager(st, aocFake, gh, clk.Now)
		if err := v.Hydrate(ctx); err != nil {
			t.Fatalf("vault.Hydrate() error = %v", err)
		}
		rec := New(Deps{
			Store:  st,
			Vault:  v,
			GitHub: gh,
		}, Config{Now: clk.Now})

		orphanID, _ := gh.CreateIssue(ctx, github.CreateIssueRequest{
			Title: puzzle.FormatIssueTitle(2015, 1, 1),
		})

		if err := rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}
		if iss, _ := gh.GetIssue(ctx, orphanID); iss.State != github.IssueStateClosed {
			t.Fatalf("solved orphan #%d state = %q, want closed", orphanID, iss.State)
		}
		if aocFake.EventsCalls() != 0 || aocFake.StarsCalls() != 0 || aocFake.InputCalls() != 0 || aocFake.SpecCalls() != 0 {
			t.Fatalf("expected zero AoC HTTP calls, got events=%d stars=%d input=%d spec=%d",
				aocFake.EventsCalls(), aocFake.StarsCalls(), aocFake.InputCalls(), aocFake.SpecCalls())
		}
	})

	t.Run("expired_session_with_unhydrated_calendars_skips_sweep", func(t *testing.T) {
		clk := newFakeClock(time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC))
		st := &hookStore{MemoryStore: store.NewMemoryStore()}
		aocFake := aoc.NewFakeClient()
		gh := &hookGitHubClient{FakeClient: github.NewFakeClient()}
		v := vault.NewManager(st, aocFake, gh, clk.Now)
		if err := v.Hydrate(ctx); err != nil {
			t.Fatalf("vault.Hydrate() error = %v", err)
		}

		var listCalls int
		gh.listOpenFn = func(ctx context.Context) ([]*github.Issue, error) {
			listCalls++
			return gh.FakeClient.ListOpenIssues(ctx)
		}
		rec := New(Deps{
			Store:  st,
			Vault:  v,
			GitHub: gh,
		}, Config{Now: clk.Now})

		orphanID, _ := gh.CreateIssue(ctx, github.CreateIssueRequest{
			Title: puzzle.FormatIssueTitle(2015, 1, 1),
		})

		if err := rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}
		if listCalls != 0 {
			t.Fatalf("ListOpenIssues calls = %d, want 0 when calendars unhydrated", listCalls)
		}
		if iss, _ := gh.GetIssue(ctx, orphanID); iss.State != github.IssueStateOpen {
			t.Fatalf("issue #%d mutated when calendars unhydrated", orphanID)
		}
	})
}

func TestOrphanSweep_ForcedSweepAfterVerificationAndCrashRecovery(t *testing.T) {
	ctx := context.Background()

	for _, mode := range []string{"outcome_correct", "outcome_already_solved", "crash_recovery"} {
		t.Run(mode, func(t *testing.T) {
			env := newTestEnv(t, false)
			seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
				2015: {1: 0},
			})

			// Run initial tick to set lastSweepAt = now.
			if err := env.rec.ReconcileOnce(ctx); err != nil {
				t.Fatalf("initial ReconcileOnce() error = %v", err)
			}
			active, ok := readActiveIssueFromStore(t, env.st)
			if !ok {
				t.Fatalf("expected active issue in store")
			}
			if err := env.gh.RemoveLabel(ctx, active.GetIssueId(), DefaultSolverLabel); err != nil {
				t.Fatalf("RemoveLabel() error = %v", err)
			}

			// Create a sibling duplicate for 2015 Day 1 Part 1 right before verification.
			siblingID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
				Title: puzzle.FormatIssueTitle(2015, 1, 1),
			})

			// Advance less than OrphanSweepInterval (10s < 5m) so only forced sweep can clean siblingID.
			env.clock.Advance(10 * time.Second)

			switch mode {
			case "outcome_correct":
				env.tracker.Register("v1.2.3", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
				env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 5, BuildVersion: "v1.2.3"})
				env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
			case "outcome_already_solved":
				env.tracker.Register("v1.2.3", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
				env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 5, BuildVersion: "v1.2.3"})
				env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeAlreadySolved})
				env.aoc.SetStars(2015, &aoc.StarCalendar{Year: 2015, Stars: map[int32]int32{1: 1}})
			case "crash_recovery":
				if err := env.vault.RecordSolvedStar(ctx, 2015, 1, 1); err != nil {
					t.Fatalf("RecordSolvedStar() error = %v", err)
				}
			}

			if err := env.rec.ReconcileOnce(ctx); err != nil {
				t.Fatalf("ReconcileOnce(verify) error = %v", err)
			}

			sibIss, _ := env.gh.GetIssue(ctx, siblingID)
			if sibIss.State != github.IssueStateClosed {
				t.Fatalf("sibling #%d state = %q, want closed immediately via forced sweep", siblingID, sibIss.State)
			}
			if len(sibIss.Comments) != 1 || sibIss.Comments[0].Body != formatSolvedOrphanCloseComment(2015, 1, 1) {
				t.Fatalf("sibling #%d comments = %+v, want solved_orphan comment", siblingID, sibIss.Comments)
			}
		})
	}
}

func TestOrphanSweep_EmptyRepoAndListErrorHandling(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
		2015: {1: 0},
	})

	activeID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
		Title:  puzzle.FormatIssueTitle(2015, 1, 1),
		Labels: []string{DefaultSolverLabel},
	})
	untrackedID, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
		Title: puzzle.FormatIssueTitle(2015, 2, 1),
	})
	activeRaw, _ := proto.Marshal(&pb.StoredActiveIssue{
		IssueId:      activeID,
		Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		OpenedAtUnix: env.clock.Now().Unix(),
		Phase:        pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
	})
	_ = env.st.Write(ctx, vault.KeyActiveIssue, activeRaw)
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	// Sweep 1 records untracked=1.
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(1) error = %v", err)
	}
	if snap := env.rec.MetricsSnapshot(); snap.OrphanedByReason[OrphanReasonUntracked] != 1 {
		t.Fatalf("OrphanedByReason = %v, want untracked=1", snap.OrphanedByReason)
	}

	// Sweep 2: ListOpenIssues fails -> ReconcileOnce still succeeds, preserves snapshot, and does NOT advance lastSweepAt.
	env.clock.Advance(DefaultOrphanSweepInterval)
	failList := true
	env.gh.listOpenFn = func(ctx context.Context) ([]*github.Issue, error) {
		if failList {
			return nil, errors.New("temporary list failure")
		}
		return env.gh.FakeClient.ListOpenIssues(ctx)
	}
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(list error) error = %v", err)
	}
	if snap := env.rec.MetricsSnapshot(); snap.OrphanedByReason[OrphanReasonUntracked] != 1 {
		t.Fatalf("expected preserved OrphanedByReason after ListOpenIssues error, got %v", snap.OrphanedByReason)
	}

	// Sweep 3 immediately (without advancing OrphanSweepInterval again) retries because lastSweepAt wasn't updated on error.
	// Close all issues -> empty repo clears prior non-zero OrphanedByReason counts.
	failList = false
	_ = env.gh.CloseIssue(ctx, activeID)
	_ = env.gh.CloseIssue(ctx, untrackedID)
	env.gh.listOpenFn = func(context.Context) ([]*github.Issue, error) {
		return nil, nil
	}
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(empty) error = %v", err)
	}
	if snap := env.rec.MetricsSnapshot(); len(snap.OrphanedByReason) != 0 {
		t.Fatalf("OrphanedByReason = %v, want empty after zero open issues", snap.OrphanedByReason)
	}
}

func TestOrphanSweep_ConcurrentMetricsSnapshotRace(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	seedHydratedVaultForOrphanTests(t, env, map[int32]map[int32]int32{
		2015: {1: 2},
	})

	for i := 0; i < 5; i++ {
		_, _ = env.gh.CreateIssue(ctx, github.CreateIssueRequest{
			Title: puzzle.FormatIssueTitle(2015, 1, 1),
		})
	}

	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				_ = env.rec.MetricsSnapshot()
			}
		}
	}()

	for i := 0; i < 10; i++ {
		env.clock.Advance(DefaultOrphanSweepInterval)
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(%d) error = %v", i, err)
		}
	}

	close(stop)
	wg.Wait()
}
