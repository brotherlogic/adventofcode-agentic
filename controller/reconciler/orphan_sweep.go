package reconciler

import (
	"context"
	"errors"
	"slices"
	"sort"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/controller/github"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
)

const (
	// OrphanReasonSolved identifies open issues whose puzzle is already solved in the vault.
	OrphanReasonSolved = "solved_orphan"
	// OrphanReasonDuplicate identifies non-canonical duplicate open issues for an unsolved puzzle.
	OrphanReasonDuplicate = "duplicate"
	// OrphanReasonUntracked identifies open unsolved puzzle issues not tracked as active or stuck.
	OrphanReasonUntracked = "untracked"
	// OrphanReasonHeld identifies orphaned or untracked puzzle issues protected by a hold label.
	OrphanReasonHeld = "held"
)

type orphanCleanupState struct {
	commented bool
	closedAt  time.Time
}

type orphanPuzzleGroup struct {
	key    string
	year   int32
	day    int32
	part   int32
	issues []*github.Issue
}

func (r *Reconciler) maybeSweepOrphansLocked(ctx context.Context, force bool) {
	if ctx.Err() != nil || r.deps.GitHub == nil || r.deps.Vault == nil {
		return
	}

	now := r.cfg.Now()
	if !force && !r.lastSweepAt.IsZero() && now.Sub(r.lastSweepAt) < r.cfg.OrphanSweepInterval {
		return
	}

	if !r.deps.Vault.HasHydratedCalendars() {
		r.cfg.Logger.Info("skipping orphan issue sweep; star calendars not yet hydrated")
		return
	}

	openIssues, err := r.deps.GitHub.ListOpenIssues(ctx)
	if err != nil {
		r.cfg.Logger.Warn("orphan issue sweep failed to list open issues", "err", err)
		return
	}

	r.lastSweepAt = now
	if r.orphanState == nil {
		r.orphanState = make(map[int64]orphanCleanupState)
	}

	openIDs := make(map[int64]struct{}, len(openIssues))
	for _, iss := range openIssues {
		if iss != nil {
			openIDs[iss.Number] = struct{}{}
		}
	}
	for id := range r.orphanState {
		if _, ok := openIDs[id]; !ok {
			delete(r.orphanState, id)
		}
	}

	groupsByKey := make(map[string]*orphanPuzzleGroup)
	for _, iss := range openIssues {
		if iss == nil {
			continue
		}
		parsed, ok := puzzle.ParseIssueTitle(iss.Title)
		if !ok {
			continue
		}
		if st, exists := r.orphanState[iss.Number]; exists && !st.closedAt.IsZero() && now.Sub(st.closedAt) < r.cfg.OrphanCloseCooldown {
			continue
		}
		y, d, p := parsed.GetYear(), parsed.GetDay(), parsed.GetPart()
		key := puzzle.KeyString(y, d, p)
		grp, exists := groupsByKey[key]
		if !exists {
			grp = &orphanPuzzleGroup{
				key:  key,
				year: y,
				day:  d,
				part: p,
			}
			groupsByKey[key] = grp
		}
		grp.issues = append(grp.issues, iss)
	}

	groupKeys := make([]string, 0, len(groupsByKey))
	for key := range groupsByKey {
		groupKeys = append(groupKeys, key)
	}
	sort.Strings(groupKeys)

	var activeID int64
	if active := r.activeIssueSnapshot(); active != nil {
		activeID = active.GetIssueId()
	}

	stuckEntries := r.deps.Vault.StuckEntries()
	stuckByPuzzle := make(map[string]int64, len(stuckEntries))
	for _, entry := range stuckEntries {
		if p := entry.GetPuzzle(); p != nil {
			stuckByPuzzle[puzzle.KeyString(p.GetYear(), p.GetDay(), p.GetPart())] = entry.GetIssueId()
		}
	}

	counts := make(map[string]int32)
	for _, key := range groupKeys {
		if ctx.Err() != nil {
			return
		}
		grp := groupsByKey[key]
		if r.deps.Vault.IsPuzzleSolved(grp.year, grp.day, grp.part) {
			for _, iss := range grp.issues {
				if iss.Number == activeID {
					continue
				}
				if r.hasHoldLabel(iss.Labels) {
					counts[OrphanReasonHeld]++
					r.cfg.Logger.Info("retaining solved orphan issue with hold label",
						"issue_id", iss.Number,
						"year", grp.year,
						"day", grp.day,
						"part", grp.part,
					)
					continue
				}
				if err := r.closeOrphanIssueLocked(ctx, now, iss, OrphanReasonSolved, grp.year, grp.day, grp.part, 0); err != nil {
					counts[OrphanReasonSolved]++
				}
			}
			continue
		}

		stuckID := stuckByPuzzle[key]
		if len(grp.issues) == 1 {
			iss := grp.issues[0]
			if iss.Number == activeID || iss.Number == stuckID {
				continue
			}
			r.recordUntrackedOrHeld(iss, grp, counts)
			continue
		}

		canonicalID := r.selectCanonicalIssueIDLocked(ctx, grp.year, grp.day, grp.part, grp.issues, activeID, stuckID)
		for _, iss := range grp.issues {
			if iss.Number == canonicalID {
				if iss.Number != activeID && iss.Number != stuckID {
					r.recordUntrackedOrHeld(iss, grp, counts)
				}
				continue
			}
			if r.hasHoldLabel(iss.Labels) {
				counts[OrphanReasonHeld]++
				r.cfg.Logger.Info("retaining duplicate puzzle issue with hold label",
					"issue_id", iss.Number,
					"canonical_issue_id", canonicalID,
					"year", grp.year,
					"day", grp.day,
					"part", grp.part,
				)
				continue
			}
			if err := r.closeOrphanIssueLocked(ctx, now, iss, OrphanReasonDuplicate, grp.year, grp.day, grp.part, canonicalID); err != nil {
				counts[OrphanReasonDuplicate]++
			}
		}
	}

	if ctx.Err() != nil {
		return
	}

	r.snapMu.Lock()
	r.orphanedSnap = counts
	r.snapMu.Unlock()
}

func (r *Reconciler) recordUntrackedOrHeld(iss *github.Issue, grp *orphanPuzzleGroup, counts map[string]int32) {
	if r.hasHoldLabel(iss.Labels) {
		counts[OrphanReasonHeld]++
		r.cfg.Logger.Info("retaining untracked puzzle issue with hold label",
			"issue_id", iss.Number,
			"year", grp.year,
			"day", grp.day,
			"part", grp.part,
		)
		return
	}
	counts[OrphanReasonUntracked]++
	r.cfg.Logger.Warn("detected untracked open puzzle issue",
		"issue_id", iss.Number,
		"year", grp.year,
		"day", grp.day,
		"part", grp.part,
	)
}

func (r *Reconciler) selectCanonicalIssueIDLocked(ctx context.Context, year, day, part int32, issues []*github.Issue, activeID, stuckID int64) int64 {
	containsID := func(target int64) bool {
		if target <= 0 {
			return false
		}
		for _, iss := range issues {
			if iss.Number == target {
				return true
			}
		}
		return false
	}

	if containsID(activeID) {
		return activeID
	}
	if containsID(stuckID) {
		return stuckID
	}

	if r.deps.Store != nil {
		attempts, err := r.loadAttemptsLocked(ctx, year, day, part)
		if err != nil {
			r.cfg.Logger.Warn("failed to load attempts during duplicate canonical selection",
				"year", year,
				"day", day,
				"part", part,
				"err", err,
			)
		} else if containsID(attempts.GetIssueId()) {
			return attempts.GetIssueId()
		}
	}

	var lowest int64
	for _, iss := range issues {
		if lowest == 0 || iss.Number < lowest {
			lowest = iss.Number
		}
	}
	return lowest
}

func (r *Reconciler) closeOrphanIssueLocked(ctx context.Context, now time.Time, iss *github.Issue, reason string, year, day, part int32, canonicalIssueID int64) error {
	st := r.orphanState[iss.Number]

	markClosed := func() {
		st.closedAt = now
		r.orphanState[iss.Number] = st
	}

	if slices.Contains(iss.Labels, r.cfg.SolverLabel) {
		if err := r.deps.GitHub.RemoveLabel(ctx, iss.Number, r.cfg.SolverLabel); err != nil {
			if errors.Is(err, github.ErrIssueNotFound) {
				markClosed()
				return nil
			}
			r.cfg.Logger.Warn("failed to remove solver label from orphan issue",
				"issue_id", iss.Number,
				"reason", reason,
				"err", err,
			)
			return err
		}
	}

	if !st.commented {
		comment := formatSolvedOrphanCloseComment(year, day, part)
		if reason == OrphanReasonDuplicate {
			comment = formatDuplicateOrphanCloseComment(year, day, part, canonicalIssueID)
		}
		if err := r.deps.GitHub.CommentOnIssue(ctx, iss.Number, comment); err != nil {
			if errors.Is(err, github.ErrIssueNotFound) {
				markClosed()
				return nil
			}
			r.cfg.Logger.Warn("failed to comment on orphan issue before closing",
				"issue_id", iss.Number,
				"reason", reason,
				"err", err,
			)
			return err
		}
		st.commented = true
		r.orphanState[iss.Number] = st
	}

	if err := r.deps.GitHub.CloseIssue(ctx, iss.Number); err != nil && !errors.Is(err, github.ErrIssueNotFound) {
		r.cfg.Logger.Warn("failed to close orphan issue",
			"issue_id", iss.Number,
			"reason", reason,
			"err", err,
		)
		return err
	}

	markClosed()
	r.cfg.Logger.Info("closed orphan puzzle issue",
		"issue_id", iss.Number,
		"reason", reason,
		"year", year,
		"day", day,
		"part", part,
		"canonical_issue_id", canonicalIssueID,
	)
	return nil
}
