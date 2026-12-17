package reconciler

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

// BackfillStatus is the per-entry outcome of Reconciler.BackfillAttempts.
type BackfillStatus int

const (
	// BackfillStatusUnspecified is the zero value and is never returned for a processed entry.
	BackfillStatusUnspecified BackfillStatus = iota
	// BackfillStatusUpdated means the stored attempts value was (or, in dry-run, would be) changed.
	BackfillStatusUpdated
	// BackfillStatusUnchanged means the stored attempts value already equals the requested value.
	BackfillStatusUnchanged
	// BackfillStatusSkippedExisting means a different non-zero value is stored and overwrite was not set.
	BackfillStatusSkippedExisting
	// BackfillStatusInvalid means the entry failed validation; Reason explains why.
	BackfillStatusInvalid
)

// BackfillEntry is one requested attempts value for a solved puzzle.
type BackfillEntry struct {
	Year     int32
	Day      int32
	Part     int32
	Attempts int32
}

// BackfillResult is the outcome for a single BackfillEntry.
type BackfillResult struct {
	Year             int32
	Day              int32
	Part             int32
	Status           BackfillStatus
	PreviousAttempts int32
	NewAttempts      int32
	Reason           string
}

// BackfillSummary aggregates per-entry results and status counts.
type BackfillSummary struct {
	Results   []BackfillResult
	Updated   int32
	Skipped   int32
	Unchanged int32
	Invalid   int32
}

// BackfillAttempts records per-puzzle AoC submission-attempt counts on stored
// VerifiedSolution entries.
//
// Each entry is validated independently (attempts >= 1, the solution exists,
// and it is not an auto-claim); invalid entries never block valid ones. A
// stored value equal to the request is UNCHANGED; a different non-zero stored
// value is SKIPPED_EXISTING unless overwrite is set; a stored zero is always
// UPDATED. With dryRun set, results are computed but nothing is written and the
// dashboard snapshot is untouched. Otherwise all changes are persisted with a
// single atomic Store.Write(vault.KeySolutions) and the snapshot is refreshed.
//
// It runs under the reconciler mutex so the controller remains the single
// pstore writer.
func (r *Reconciler) BackfillAttempts(ctx context.Context, entries []BackfillEntry, overwrite, dryRun bool) (*BackfillSummary, error) {
	r.reconcileMu.Lock()
	defer r.reconcileMu.Unlock()

	if err := r.ensureHydratedLocked(ctx); err != nil {
		return nil, err
	}

	// Work on a clone so in-memory state is only replaced after a successful write.
	next, _ := proto.Clone(r.solutions).(*pb.StoredSolutionsMap)
	if next == nil {
		next = &pb.StoredSolutionsMap{}
	}
	if next.Entries == nil {
		next.Entries = make(map[string]*pb.VerifiedSolution)
	}

	summary := &BackfillSummary{Results: make([]BackfillResult, 0, len(entries))}
	changed := false
	for _, e := range entries {
		res := BackfillResult{Year: e.Year, Day: e.Day, Part: e.Part, NewAttempts: e.Attempts}
		invalid := func(reason string) {
			res.Status = BackfillStatusInvalid
			res.Reason = reason
			summary.Invalid++
		}

		switch {
		case e.Attempts < 1:
			invalid(fmt.Sprintf("attempts must be >= 1, got %d", e.Attempts))
		case puzzle.ValidateAoCKey(e.Year, e.Day, e.Part) != nil:
			invalid(fmt.Sprintf("invalid puzzle key %d/%d/%d", e.Year, e.Day, e.Part))
		default:
			sol := next.Entries[puzzle.KeyString(e.Year, e.Day, e.Part)]
			switch {
			case sol == nil:
				invalid("stored solution not found")
			case sol.GetBuildVersion() == AutoClaimBuildVersion:
				invalid("auto-claimed solution has no tracked attempts")
			default:
				res.PreviousAttempts = sol.GetAttempts()
				switch {
				case sol.GetAttempts() == e.Attempts:
					res.Status = BackfillStatusUnchanged
					summary.Unchanged++
				case sol.GetAttempts() > 0 && !overwrite:
					res.Status = BackfillStatusSkippedExisting
					summary.Skipped++
				default:
					res.Status = BackfillStatusUpdated
					summary.Updated++
					sol.Attempts = e.Attempts
					changed = true
				}
			}
		}
		summary.Results = append(summary.Results, res)
	}

	if dryRun || !changed {
		return summary, nil
	}

	if r.deps.Store == nil {
		return nil, vault.ErrStorageUnavailable
	}
	raw, err := proto.Marshal(next)
	if err != nil {
		return nil, fmt.Errorf("%w: marshal solutions: %v", vault.ErrStorageUnavailable, err)
	}
	if err := r.deps.Store.Write(ctx, vault.KeySolutions, raw); err != nil {
		return nil, fmt.Errorf("%w: write solutions: %v", vault.ErrStorageUnavailable, err)
	}
	r.solutions = next
	snap := buildSolutionsSnapshot(next)
	r.snapMu.Lock()
	r.solutionsSnap = snap
	r.snapMu.Unlock()
	return summary, nil
}
