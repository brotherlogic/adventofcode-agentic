package reconciler

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

type seedSolution struct {
	year, day, part int32
	attempts        int32
	buildVersion    string
}

// seedBackfillSolutions persists solutions to the store and hydrates a fresh reconciler.
func seedBackfillSolutions(t *testing.T, env *testEnv, seeds ...seedSolution) {
	t.Helper()
	m := &pb.StoredSolutionsMap{Entries: map[string]*pb.VerifiedSolution{}}
	for _, s := range seeds {
		bv := s.buildVersion
		if bv == "" {
			bv = "v1"
		}
		m.Entries[puzzle.KeyString(s.year, s.day, s.part)] = &pb.VerifiedSolution{
			Puzzle:       &pb.PuzzleKey{Year: s.year, Day: s.day, Part: s.part},
			Answer:       "42",
			SolvedAtUnix: 1000,
			BuildVersion: bv,
			Attempts:     s.attempts,
		}
	}
	raw, err := proto.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := env.st.MemoryStore.Write(context.Background(), vault.KeySolutions, raw); err != nil {
		t.Fatalf("seed write: %v", err)
	}
	if err := env.rec.Hydrate(context.Background()); err != nil {
		t.Fatalf("Hydrate: %v", err)
	}
}

func countSolutionWrites(env *testEnv) *int {
	n := 0
	env.st.writeFn = func(ctx context.Context, key string, val []byte) error {
		if key == vault.KeySolutions {
			n++
		}
		return env.st.MemoryStore.Write(ctx, key, val)
	}
	return &n
}

func storedAttempts(t *testing.T, env *testEnv, y, d, p int32) int32 {
	t.Helper()
	sol := readSolutionsFromStore(t, env.st).GetEntries()[puzzle.KeyString(y, d, p)]
	if sol == nil {
		t.Fatalf("no stored solution for %d/%d/%d", y, d, p)
	}
	return sol.GetAttempts()
}

func TestBackfillAttempts_ValidationFailures(t *testing.T) {
	env := newTestEnv(t, true)
	seedBackfillSolutions(t, env,
		seedSolution{year: 2015, day: 1, part: 1},
		seedSolution{year: 2015, day: 25, part: 2, buildVersion: AutoClaimBuildVersion},
	)

	tests := []struct {
		name       string
		entry      BackfillEntry
		wantReason string
	}{
		{"zero_attempts", BackfillEntry{2015, 1, 1, 0}, "attempts"},
		{"negative_attempts", BackfillEntry{2015, 1, 1, -3}, "attempts"},
		{"missing_entry", BackfillEntry{2015, 2, 1, 2}, "not found"},
		{"auto_claim", BackfillEntry{2015, 25, 2, 2}, "auto-claim"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sum, err := env.rec.BackfillAttempts(context.Background(), []BackfillEntry{tc.entry}, false, false)
			if err != nil {
				t.Fatalf("BackfillAttempts() error = %v", err)
			}
			if len(sum.Results) != 1 {
				t.Fatalf("len(Results) = %d, want 1", len(sum.Results))
			}
			res := sum.Results[0]
			if res.Status != BackfillStatusInvalid {
				t.Fatalf("Status = %v, want Invalid", res.Status)
			}
			if !strings.Contains(strings.ToLower(res.Reason), tc.wantReason) {
				t.Fatalf("Reason = %q, want it to contain %q", res.Reason, tc.wantReason)
			}
			if sum.Invalid != 1 || sum.Updated != 0 || sum.Skipped != 0 || sum.Unchanged != 0 {
				t.Fatalf("counts = %+v, want only Invalid=1", sum)
			}
		})
	}
}

func TestBackfillAttempts_InvalidPuzzleKeyIsInvalid(t *testing.T) {
	env := newTestEnv(t, true)
	seedBackfillSolutions(t, env)
	sum, err := env.rec.BackfillAttempts(context.Background(), []BackfillEntry{{Year: 1, Day: 99, Part: 7, Attempts: 2}}, false, false)
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if sum.Invalid != 1 || sum.Results[0].Status != BackfillStatusInvalid {
		t.Fatalf("summary = %+v, want one invalid", sum)
	}
}

func TestBackfillAttempts_OverwriteSkipUnchanged(t *testing.T) {
	setup := func(t *testing.T) *testEnv {
		env := newTestEnv(t, true)
		seedBackfillSolutions(t, env,
			seedSolution{year: 2015, day: 1, part: 1, attempts: 0},
			seedSolution{year: 2015, day: 1, part: 2, attempts: 3},
			seedSolution{year: 2015, day: 2, part: 1, attempts: 4},
		)
		return env
	}
	entries := []BackfillEntry{
		{2015, 1, 1, 2}, // stored 0 -> UPDATED
		{2015, 1, 2, 5}, // stored 3, differs -> SKIPPED / UPDATED w/ overwrite
		{2015, 2, 1, 4}, // stored 4, same -> UNCHANGED
	}

	t.Run("skip_existing", func(t *testing.T) {
		env := setup(t)
		sum, err := env.rec.BackfillAttempts(context.Background(), entries, false, false)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		wantStatus := []BackfillStatus{BackfillStatusUpdated, BackfillStatusSkippedExisting, BackfillStatusUnchanged}
		for i, w := range wantStatus {
			if sum.Results[i].Status != w {
				t.Fatalf("Results[%d].Status = %v, want %v", i, sum.Results[i].Status, w)
			}
		}
		if sum.Results[1].PreviousAttempts != 3 || sum.Results[1].NewAttempts != 5 {
			t.Fatalf("Results[1] prev/new = %d/%d, want 3/5", sum.Results[1].PreviousAttempts, sum.Results[1].NewAttempts)
		}
		if sum.Updated != 1 || sum.Skipped != 1 || sum.Unchanged != 1 || sum.Invalid != 0 {
			t.Fatalf("counts = %+v", sum)
		}
		if got := storedAttempts(t, env, 2015, 1, 1); got != 2 {
			t.Fatalf("stored 1/1 = %d, want 2", got)
		}
		if got := storedAttempts(t, env, 2015, 1, 2); got != 3 {
			t.Fatalf("stored 1/2 = %d, want 3 (skipped)", got)
		}
	})

	t.Run("overwrite", func(t *testing.T) {
		env := setup(t)
		sum, err := env.rec.BackfillAttempts(context.Background(), entries, true, false)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if sum.Updated != 2 || sum.Skipped != 0 || sum.Unchanged != 1 {
			t.Fatalf("counts = %+v, want updated=2 unchanged=1", sum)
		}
		if got := storedAttempts(t, env, 2015, 1, 2); got != 5 {
			t.Fatalf("stored 1/2 = %d, want 5", got)
		}
		if got := storedAttempts(t, env, 2015, 2, 1); got != 4 {
			t.Fatalf("stored 2/1 = %d, want 4", got)
		}
	})
}

func TestBackfillAttempts_DryRunNoWriteNoSnapshotChange(t *testing.T) {
	env := newTestEnv(t, true)
	seedBackfillSolutions(t, env, seedSolution{year: 2015, day: 1, part: 1})
	writes := countSolutionWrites(env)

	sum, err := env.rec.BackfillAttempts(context.Background(), []BackfillEntry{{2015, 1, 1, 3}}, false, true)
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if sum.Updated != 1 || sum.Results[0].Status != BackfillStatusUpdated {
		t.Fatalf("summary = %+v, want would-update", sum)
	}
	if *writes != 0 {
		t.Fatalf("solution writes = %d, want 0", *writes)
	}
	if got := storedAttempts(t, env, 2015, 1, 1); got != 0 {
		t.Fatalf("stored attempts = %d, want 0", got)
	}
	key := puzzle.KeyString(2015, 1, 1)
	if got := env.rec.DashboardSnapshot().Solutions[key].Attempts; got != 0 {
		t.Fatalf("snapshot attempts = %d, want 0", got)
	}
	// A real run afterwards must still see the entry as updatable (in-memory state untouched).
	sum, err = env.rec.BackfillAttempts(context.Background(), []BackfillEntry{{2015, 1, 1, 3}}, false, false)
	if err != nil || sum.Updated != 1 {
		t.Fatalf("follow-up summary = %+v err=%v, want Updated=1", sum, err)
	}
}

func TestBackfillAttempts_SingleWriteAndSnapshotRefresh(t *testing.T) {
	env := newTestEnv(t, true)
	seedBackfillSolutions(t, env,
		seedSolution{year: 2015, day: 1, part: 1},
		seedSolution{year: 2015, day: 1, part: 2},
		seedSolution{year: 2015, day: 2, part: 1},
	)
	writes := countSolutionWrites(env)

	sum, err := env.rec.BackfillAttempts(context.Background(),
		[]BackfillEntry{{2015, 1, 1, 2}, {2015, 1, 2, 7}, {2015, 2, 1, 1}}, false, false)
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if sum.Updated != 3 {
		t.Fatalf("Updated = %d, want 3", sum.Updated)
	}
	if *writes != 1 {
		t.Fatalf("solution writes = %d, want exactly 1", *writes)
	}
	snap := env.rec.DashboardSnapshot().Solutions
	for key, want := range map[string]int32{
		puzzle.KeyString(2015, 1, 1): 2,
		puzzle.KeyString(2015, 1, 2): 7,
		puzzle.KeyString(2015, 2, 1): 1,
	} {
		if got := snap[key].Attempts; got != want {
			t.Fatalf("snapshot[%s].Attempts = %d, want %d", key, got, want)
		}
	}
}

func TestBackfillAttempts_NoWriteWhenNothingChanges(t *testing.T) {
	env := newTestEnv(t, true)
	seedBackfillSolutions(t, env, seedSolution{year: 2015, day: 1, part: 1, attempts: 2})
	writes := countSolutionWrites(env)
	sum, err := env.rec.BackfillAttempts(context.Background(), []BackfillEntry{{2015, 1, 1, 2}, {2015, 9, 9, 1}}, false, false)
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if sum.Unchanged != 1 || sum.Invalid != 1 {
		t.Fatalf("counts = %+v", sum)
	}
	if *writes != 0 {
		t.Fatalf("solution writes = %d, want 0", *writes)
	}
}

func TestBackfillAttempts_MixedBatchAppliesOnlyValid(t *testing.T) {
	env := newTestEnv(t, true)
	seedBackfillSolutions(t, env,
		seedSolution{year: 2015, day: 1, part: 1},
		seedSolution{year: 2015, day: 25, part: 2, buildVersion: AutoClaimBuildVersion},
	)
	writes := countSolutionWrites(env)
	sum, err := env.rec.BackfillAttempts(context.Background(), []BackfillEntry{
		{2015, 3, 1, 2},  // missing
		{2015, 1, 1, 4},  // valid
		{2015, 1, 1, 0},  // invalid attempts
		{2015, 25, 2, 2}, // auto-claim
	}, false, false)
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if sum.Updated != 1 || sum.Invalid != 3 || len(sum.Results) != 4 {
		t.Fatalf("summary = %+v", sum)
	}
	if sum.Results[1].Status != BackfillStatusUpdated {
		t.Fatalf("Results[1].Status = %v, want Updated", sum.Results[1].Status)
	}
	if *writes != 1 {
		t.Fatalf("writes = %d, want 1", *writes)
	}
	if got := storedAttempts(t, env, 2015, 1, 1); got != 4 {
		t.Fatalf("stored attempts = %d, want 4", got)
	}
	if got := storedAttempts(t, env, 2015, 25, 2); got != 0 {
		t.Fatalf("auto-claim attempts = %d, want 0", got)
	}
}

func TestBackfillAttempts_WriteFailureLeavesStateUntouched(t *testing.T) {
	env := newTestEnv(t, true)
	seedBackfillSolutions(t, env, seedSolution{year: 2015, day: 1, part: 1})
	env.st.writeFn = func(ctx context.Context, key string, val []byte) error {
		return errors.New("boom")
	}
	_, err := env.rec.BackfillAttempts(context.Background(), []BackfillEntry{{2015, 1, 1, 2}}, false, false)
	if !errors.Is(err, vault.ErrStorageUnavailable) {
		t.Fatalf("error = %v, want ErrStorageUnavailable", err)
	}
	if got := env.rec.DashboardSnapshot().Solutions[puzzle.KeyString(2015, 1, 1)].Attempts; got != 0 {
		t.Fatalf("snapshot attempts = %d, want 0 after failed write", got)
	}
}

func TestBackfillAttempts_ConcurrentRace(t *testing.T) {
	env := newTestEnv(t, true)
	seedBackfillSolutions(t, env, seedSolution{year: 2015, day: 1, part: 1})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func(n int32) {
			defer wg.Done()
			_, _ = env.rec.BackfillAttempts(context.Background(), []BackfillEntry{{2015, 1, 1, n + 1}}, true, false)
		}(int32(i))
		go func() {
			defer wg.Done()
			_ = env.rec.DashboardSnapshot()
		}()
	}
	wg.Wait()
}
