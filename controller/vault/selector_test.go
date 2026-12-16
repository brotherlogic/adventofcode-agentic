package vault

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

func est(t *testing.T, year, month, day, hour, min, sec int) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("LoadLocation(America/New_York): %v", err)
	}
	return time.Date(year, time.Month(month), day, hour, min, sec, 0, loc)
}

func makeSolvedYear(year int32, maxDay int32) *pb.StoredStarCalendar {
	days := make(map[int32]int32, maxDay)
	for d := int32(1); d <= maxDay; d++ {
		days[d] = 2
	}
	return &pb.StoredStarCalendar{
		Year:       year,
		DayStars:   days,
		TotalStars: maxDay * 2,
	}
}

func assertSelected(t *testing.T, got *pb.PuzzleKey, ok bool, wantYear, wantDay, wantPart int32) {
	t.Helper()
	if !ok || got == nil {
		t.Fatalf("SelectNextPuzzle() = (%v, %v), want (%d-%d-%d, true)", got, ok, wantYear, wantDay, wantPart)
	}
	if got.GetYear() != wantYear || got.GetDay() != wantDay || got.GetPart() != wantPart {
		t.Fatalf("SelectNextPuzzle() = %d-%d-%d, want %d-%d-%d",
			got.GetYear(), got.GetDay(), got.GetPart(), wantYear, wantDay, wantPart)
	}
}

func TestSelectNextPuzzleOldestFirstProgression(t *testing.T) {
	now := est(t, 2015, 12, 10, 12, 0, 0)

	// Nil calendars and nil stuck selects 2015 Day 1 Part 1.
	got, ok := SelectNextPuzzle(now, nil, nil)
	assertSelected(t, got, ok, 2015, 1, 1)

	// Day 1 with 1 star selects 2015 Day 1 Part 2.
	cals := map[int32]*pb.StoredStarCalendar{
		2015: {
			Year:     2015,
			DayStars: map[int32]int32{1: 1},
		},
	}
	got, ok = SelectNextPuzzle(now, cals, nil)
	assertSelected(t, got, ok, 2015, 1, 2)

	// Day 1 with 2 stars advances to 2015 Day 2 Part 1.
	cals[2015].DayStars[1] = 2
	got, ok = SelectNextPuzzle(now, cals, nil)
	assertSelected(t, got, ok, 2015, 2, 1)
}

func TestSelectNextPuzzleStuckHandling(t *testing.T) {
	now := est(t, 2015, 12, 10, 12, 0, 0)

	// Parked Part 1 skips both Part 1 and Part 2 for Day 1 and moves to Day 2 Part 1.
	cals := map[int32]*pb.StoredStarCalendar{
		2015: {
			Year:     2015,
			DayStars: map[int32]int32{1: 0},
		},
	}
	stuck := &pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			puzzle.KeyString(2015, 1, 1): {
				Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			},
		},
	}
	got, ok := SelectNextPuzzle(now, cals, stuck)
	assertSelected(t, got, ok, 2015, 2, 1)

	// Parked Part 2 on Day 1 (with 1 star earned) skips to Day 2 Part 1.
	cals[2015].DayStars[1] = 1
	stuck = &pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			puzzle.KeyString(2015, 1, 2): {
				Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
			},
		},
	}
	got, ok = SelectNextPuzzle(now, cals, stuck)
	assertSelected(t, got, ok, 2015, 2, 1)
}

func TestSelectNextPuzzleYearDayBoundaries(t *testing.T) {
	cals := make(map[int32]*pb.StoredStarCalendar)
	for y := int32(2015); y <= 2024; y++ {
		cals[y] = makeSolvedYear(y, 25)
	}

	// Leave 2024 Day 25 unsolved to confirm 25-day boundary on 2015-2024.
	cals[2024].DayStars[25] = 0
	got, ok := SelectNextPuzzle(est(t, 2025, 12, 20, 12, 0, 0), cals, nil)
	assertSelected(t, got, ok, 2024, 25, 1)

	// Solve 2024 Day 25 and 2025 Days 1..11; leave 2025 Day 12 unsolved.
	cals[2024].DayStars[25] = 2
	cals[2025] = makeSolvedYear(2025, 11)
	got, ok = SelectNextPuzzle(est(t, 2025, 12, 13, 0, 0, 0), cals, nil)
	assertSelected(t, got, ok, 2025, 12, 1)

	// Solve 2025 Day 12: must NOT look past Day 12 for 2025+.
	cals[2025].DayStars[12] = 2
	got, ok = SelectNextPuzzle(est(t, 2025, 12, 20, 12, 0, 0), cals, nil)
	if ok || got != nil {
		t.Fatalf("SelectNextPuzzle() = (%v, %v), want (nil, false) after 2025 Day 12", got, ok)
	}
}

func TestSelectNextPuzzleReleaseBufferCutoff(t *testing.T) {
	// Before Dec 2 00:00:00 EST in 2015, no AoC puzzle is eligible yet.
	got, ok := SelectNextPuzzle(est(t, 2015, 12, 1, 23, 59, 59), nil, nil)
	if ok || got != nil {
		t.Fatalf("at 2015-12-01 23:59:59 EST: SelectNextPuzzle() = (%v, %v), want (nil, false)", got, ok)
	}

	// At exact 24h cutoff for Day 1, Day 1 Part 1 becomes eligible.
	got, ok = SelectNextPuzzle(est(t, 2015, 12, 2, 0, 0, 0), nil, nil)
	assertSelected(t, got, ok, 2015, 1, 1)

	cals := map[int32]*pb.StoredStarCalendar{
		2015: {
			Year:     2015,
			DayStars: map[int32]int32{1: 2},
		},
	}

	// Day 1 solved, 1 second before Day 2's 24h cutoff: nothing eligible.
	got, ok = SelectNextPuzzle(est(t, 2015, 12, 2, 23, 59, 59), cals, nil)
	if ok || got != nil {
		t.Fatalf("at 2015-12-02 23:59:59 EST: SelectNextPuzzle() = (%v, %v), want (nil, false)", got, ok)
	}

	// At exact 24h cutoff for Day 2, Day 2 Part 1 becomes eligible.
	got, ok = SelectNextPuzzle(est(t, 2015, 12, 3, 0, 0, 0), cals, nil)
	assertSelected(t, got, ok, 2015, 2, 1)
}

func TestSelectNextPuzzleAllSolvedOrParked(t *testing.T) {
	// Days 1, 2, 3 are eligible at 2015-12-04 00:00:00 EST.
	now := est(t, 2015, 12, 4, 0, 0, 0)
	cals := map[int32]*pb.StoredStarCalendar{
		2015: {
			Year: 2015,
			DayStars: map[int32]int32{
				1: 2, // solved
				2: 0, // part 1 parked
				3: 1, // part 2 parked
			},
		},
	}
	stuck := &pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			puzzle.KeyString(2015, 2, 1): {},
			puzzle.KeyString(2015, 3, 2): {},
		},
	}

	got, ok := SelectNextPuzzle(now, cals, stuck)
	if ok || got != nil {
		t.Fatalf("SelectNextPuzzle() = (%v, %v), want (nil, false)", got, ok)
	}
}

func TestSelectNextPuzzleFinalDayPart2Gate(t *testing.T) {
	t.Run("2015_48_stars_skips_day25_part2", func(t *testing.T) {
		cals := map[int32]*pb.StoredStarCalendar{
			2015: makeSolvedYear(2015, 23),
		}
		cals[2015].DayStars[24] = 1
		cals[2015].DayStars[25] = 1
		cals[2015].TotalStars = 48

		stuck := &pb.StoredStuckMap{
			Entries: map[string]*pb.StuckEntry{
				puzzle.KeyString(2015, 24, 2): {},
			},
		}

		// When 2016 is not yet eligible, nothing should be selected (Day 25 Part 2 skipped).
		got, ok := SelectNextPuzzle(est(t, 2015, 12, 26, 0, 0, 0), cals, stuck)
		if ok || got != nil {
			t.Fatalf("48 stars in 2015 (2016 ineligible): SelectNextPuzzle() = (%v, %v), want (nil, false)", got, ok)
		}

		// When 2016 Day 1 is eligible, skip 2015 Day 25 Part 2 and advance to 2016 Day 1 Part 1.
		got, ok = SelectNextPuzzle(est(t, 2016, 12, 2, 0, 0, 0), cals, stuck)
		assertSelected(t, got, ok, 2016, 1, 1)
	})

	t.Run("2015_49_stars_selects_day25_part2_respecting_release_buffer_and_stuck", func(t *testing.T) {
		cals := map[int32]*pb.StoredStarCalendar{
			2015: makeSolvedYear(2015, 24),
		}
		cals[2015].DayStars[25] = 1
		// Intentionally leave TotalStars=0 to prove DayStars summation across 1..days.
		cals[2015].TotalStars = 0

		// 1 second before 24h EST release buffer: not eligible.
		got, ok := SelectNextPuzzle(est(t, 2015, 12, 25, 23, 59, 59), cals, nil)
		if ok || got != nil {
			t.Fatalf("at 2015-12-25 23:59:59 EST: SelectNextPuzzle() = (%v, %v), want (nil, false)", got, ok)
		}

		// At exact 24h EST boundary with 49 stars: Day 25 Part 2 is selected.
		got, ok = SelectNextPuzzle(est(t, 2015, 12, 26, 0, 0, 0), cals, nil)
		assertSelected(t, got, ok, 2015, 25, 2)

		// If (2015, 25, 2) is parked in stuck, skip it even at 49 stars.
		stuck := &pb.StoredStuckMap{
			Entries: map[string]*pb.StuckEntry{
				puzzle.KeyString(2015, 25, 2): {},
			},
		}
		got, ok = SelectNextPuzzle(est(t, 2015, 12, 26, 0, 0, 0), cals, stuck)
		if ok || got != nil {
			t.Fatalf("49 stars with Day 25 Part 2 stuck: SelectNextPuzzle() = (%v, %v), want (nil, false)", got, ok)
		}
	})

	t.Run("2025_22_vs_23_stars_and_release_buffer", func(t *testing.T) {
		cals := make(map[int32]*pb.StoredStarCalendar)
		for y := int32(2015); y <= 2024; y++ {
			cals[y] = makeSolvedYear(y, 25)
		}

		// 2025 with 22 stars (Day 11 Part 2 parked, Day 12 has 1 star): skip (2025, 12, 2).
		cals[2025] = makeSolvedYear(2025, 10)
		cals[2025].DayStars[11] = 1
		cals[2025].DayStars[12] = 1
		cals[2025].TotalStars = 22
		stuck := &pb.StoredStuckMap{
			Entries: map[string]*pb.StuckEntry{
				puzzle.KeyString(2025, 11, 2): {},
			},
		}
		got, ok := SelectNextPuzzle(est(t, 2025, 12, 13, 0, 0, 0), cals, stuck)
		if ok || got != nil {
			t.Fatalf("22 stars in 2025: SelectNextPuzzle() = (%v, %v), want (nil, false)", got, ok)
		}

		// 2025 with 23 stars (Days 1..11 = 22, Day 12 = 1; TotalStars=0 to verify summation).
		cals[2025] = makeSolvedYear(2025, 11)
		cals[2025].DayStars[12] = 1
		cals[2025].TotalStars = 0

		got, ok = SelectNextPuzzle(est(t, 2025, 12, 12, 23, 59, 59), cals, nil)
		if ok || got != nil {
			t.Fatalf("at 2025-12-12 23:59:59 EST: SelectNextPuzzle() = (%v, %v), want (nil, false)", got, ok)
		}

		got, ok = SelectNextPuzzle(est(t, 2025, 12, 13, 0, 0, 0), cals, nil)
		assertSelected(t, got, ok, 2025, 12, 2)
	})
}

func assertAutoRetrySelected(t *testing.T, got *pb.StuckEntry, ok bool, err error, wantYear, wantDay, wantPart int32) {
	t.Helper()
	if err != nil {
		t.Fatalf("SelectNextAutoRetryPuzzle() unexpected error: %v", err)
	}
	if !ok || got == nil || got.GetPuzzle() == nil {
		t.Fatalf("SelectNextAutoRetryPuzzle() = (%v, %v, %v), want (%d-%d-%d, true, nil)",
			got, ok, err, wantYear, wantDay, wantPart)
	}
	p := got.GetPuzzle()
	if p.GetYear() != wantYear || p.GetDay() != wantDay || p.GetPart() != wantPart {
		t.Fatalf("SelectNextAutoRetryPuzzle() = %d-%d-%d, want %d-%d-%d",
			p.GetYear(), p.GetDay(), p.GetPart(), wantYear, wantDay, wantPart)
	}
}

func TestSelectNextAutoRetryPuzzleAllFailureReasons(t *testing.T) {
	now := est(t, 2015, 12, 10, 12, 0, 0)
	parked := now.Add(-2 * time.Hour).Unix()

	reasons := []string{"wrong_answer", "timeout", "runtime_error", "duplicate_answer", "", "custom_reason"}
	for _, reason := range reasons {
		t.Run("reason_"+reason, func(t *testing.T) {
			cals := map[int32]*pb.StoredStarCalendar{
				2015: {Year: 2015, DayStars: map[int32]int32{1: 0}},
			}
			orig := &pb.StuckEntry{
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
				IssueId:      42,
				Reason:       reason,
				ParkedAtUnix: parked,
			}
			stuck := &pb.StoredStuckMap{
				Entries: map[string]*pb.StuckEntry{
					puzzle.KeyString(2015, 1, 1): orig,
				},
			}

			got, ok, err := SelectNextAutoRetryPuzzle(now, cals, stuck, func(*pb.PuzzleKey) (int32, error) {
				return 1, nil
			}, 3, time.Hour)
			assertAutoRetrySelected(t, got, ok, err, 2015, 1, 1)
			if got.GetIssueId() != 42 || got.GetReason() != reason || got.GetParkedAtUnix() != parked {
				t.Fatalf("got entry metadata %+v, want IssueId=42 Reason=%q ParkedAtUnix=%d", got, reason, parked)
			}

			// Mutate returned clone and confirm original stuck map entry is untouched.
			got.Reason = "mutated"
			got.Puzzle.Day = 99
			if orig.GetReason() != reason || orig.GetPuzzle().GetDay() != 1 {
				t.Fatalf("mutating returned StuckEntry mutated source entry: %+v", orig)
			}
		})
	}
}

func TestSelectNextAutoRetryPuzzleEligibilityGuards(t *testing.T) {
	now := est(t, 2015, 12, 10, 12, 0, 0)
	parked := now.Add(-2 * time.Hour).Unix()
	cycleOne := func(*pb.PuzzleKey) (int32, error) { return 1, nil }

	t.Run("skips_already_solved_parts", func(t *testing.T) {
		cals := map[int32]*pb.StoredStarCalendar{
			2015: {
				Year: 2015,
				DayStars: map[int32]int32{
					1: 1, // Part 1 solved
					2: 2, // Both parts solved
				},
			},
		}
		stuck := &pb.StoredStuckMap{
			Entries: map[string]*pb.StuckEntry{
				puzzle.KeyString(2015, 1, 1): {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}, ParkedAtUnix: parked},
				puzzle.KeyString(2015, 2, 2): {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 2}, ParkedAtUnix: parked},
			},
		}
		got, ok, err := SelectNextAutoRetryPuzzle(now, cals, stuck, cycleOne, 3, time.Hour)
		if err != nil || ok || got != nil {
			t.Fatalf("SelectNextAutoRetryPuzzle() = (%v, %v, %v), want (nil, false, nil)", got, ok, err)
		}
	})

	t.Run("part1_before_part2_ordering", func(t *testing.T) {
		cals := map[int32]*pb.StoredStarCalendar{
			2015: {Year: 2015, DayStars: map[int32]int32{1: 0}},
		}
		// Only Part 2 is stuck while Part 1 has 0 stars -> ineligible.
		stuckOnlyPart2 := &pb.StoredStuckMap{
			Entries: map[string]*pb.StuckEntry{
				puzzle.KeyString(2015, 1, 2): {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2}, ParkedAtUnix: parked},
			},
		}
		got, ok, err := SelectNextAutoRetryPuzzle(now, cals, stuckOnlyPart2, cycleOne, 3, time.Hour)
		if err != nil || ok || got != nil {
			t.Fatalf("Part 2 with 0 stars = (%v, %v, %v), want (nil, false, nil)", got, ok, err)
		}

		// Both Part 1 and Part 2 stuck with 0 stars -> only Part 1 is eligible.
		stuckBoth := &pb.StoredStuckMap{
			Entries: map[string]*pb.StuckEntry{
				puzzle.KeyString(2015, 1, 1): {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}, ParkedAtUnix: parked},
				puzzle.KeyString(2015, 1, 2): {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2}, ParkedAtUnix: parked},
			},
		}
		got, ok, err = SelectNextAutoRetryPuzzle(now, cals, stuckBoth, cycleOne, 3, time.Hour)
		assertAutoRetrySelected(t, got, ok, err, 2015, 1, 1)

		// Once Part 1 is solved (dayStars == 1), Part 2 becomes eligible.
		cals[2015].DayStars[1] = 1
		got, ok, err = SelectNextAutoRetryPuzzle(now, cals, stuckOnlyPart2, cycleOne, 3, time.Hour)
		assertAutoRetrySelected(t, got, ok, err, 2015, 1, 2)
	})

	t.Run("final_day_part2_star_gate_2015_and_2025", func(t *testing.T) {
		cals2015 := map[int32]*pb.StoredStarCalendar{
			2015: makeSolvedYear(2015, 23),
		}
		cals2015[2015].DayStars[24] = 1
		cals2015[2015].DayStars[25] = 1
		cals2015[2015].TotalStars = 48

		stuck2015 := &pb.StoredStuckMap{
			Entries: map[string]*pb.StuckEntry{
				puzzle.KeyString(2015, 25, 2): {
					Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 25, Part: 2},
					ParkedAtUnix: est(t, 2015, 12, 26, 0, 0, 0).Unix(),
				},
			},
		}
		checkNow2015 := est(t, 2015, 12, 26, 2, 0, 0)
		got, ok, err := SelectNextAutoRetryPuzzle(checkNow2015, cals2015, stuck2015, cycleOne, 3, time.Hour)
		if err != nil || ok || got != nil {
			t.Fatalf("2015 48 stars Day 25 Part 2 = (%v, %v, %v), want (nil, false, nil)", got, ok, err)
		}

		// With 49 stars (leaving TotalStars=0 to prove DayStars summation), Day 25 Part 2 qualifies.
		cals2015[2015] = makeSolvedYear(2015, 24)
		cals2015[2015].DayStars[25] = 1
		cals2015[2015].TotalStars = 0
		got, ok, err = SelectNextAutoRetryPuzzle(checkNow2015, cals2015, stuck2015, cycleOne, 3, time.Hour)
		assertAutoRetrySelected(t, got, ok, err, 2015, 25, 2)

		// 2025 Day 12 Part 2 requires 23 stars.
		cals2025 := map[int32]*pb.StoredStarCalendar{
			2025: makeSolvedYear(2025, 10),
		}
		cals2025[2025].DayStars[11] = 1
		cals2025[2025].DayStars[12] = 1
		cals2025[2025].TotalStars = 22
		stuck2025 := &pb.StoredStuckMap{
			Entries: map[string]*pb.StuckEntry{
				puzzle.KeyString(2025, 12, 2): {
					Puzzle:       &pb.PuzzleKey{Year: 2025, Day: 12, Part: 2},
					ParkedAtUnix: est(t, 2025, 12, 13, 0, 0, 0).Unix(),
				},
			},
		}
		checkNow2025 := est(t, 2025, 12, 13, 2, 0, 0)
		got, ok, err = SelectNextAutoRetryPuzzle(checkNow2025, cals2025, stuck2025, cycleOne, 3, time.Hour)
		if err != nil || ok || got != nil {
			t.Fatalf("2025 22 stars Day 12 Part 2 = (%v, %v, %v), want (nil, false, nil)", got, ok, err)
		}

		cals2025[2025] = makeSolvedYear(2025, 11)
		cals2025[2025].DayStars[12] = 1
		cals2025[2025].TotalStars = 0
		got, ok, err = SelectNextAutoRetryPuzzle(checkNow2025, cals2025, stuck2025, cycleOne, 3, time.Hour)
		assertAutoRetrySelected(t, got, ok, err, 2025, 12, 2)
	})

	t.Run("release_buffer_cutoff_and_invalid_entries", func(t *testing.T) {
		stuck := &pb.StoredStuckMap{
			Entries: map[string]*pb.StuckEntry{
				"nil-entry":                   nil,
				"nil-puzzle":                  {ParkedAtUnix: est(t, 2015, 12, 1, 0, 0, 0).Unix()},
				"invalid-coords":              {Puzzle: &pb.PuzzleKey{Year: 2014, Day: 1, Part: 1}, ParkedAtUnix: est(t, 2015, 12, 1, 0, 0, 0).Unix()},
				puzzle.KeyString(2015, 1, 1):  {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}, ParkedAtUnix: est(t, 2015, 12, 1, 12, 0, 0).Unix()},
			},
		}
		cycleCalls := 0
		trackingCycleOf := func(k *pb.PuzzleKey) (int32, error) {
			cycleCalls++
			return 1, nil
		}

		// 1 second before 2015-12-02 00:00:00 EST release buffer: ineligible and cycleOf not called.
		got, ok, err := SelectNextAutoRetryPuzzle(est(t, 2015, 12, 1, 23, 59, 59), nil, stuck, trackingCycleOf, 3, time.Hour)
		if err != nil || ok || got != nil {
			t.Fatalf("before release buffer = (%v, %v, %v), want (nil, false, nil)", got, ok, err)
		}
		if cycleCalls != 0 {
			t.Fatalf("cycleOf called %d times for ineligible entries, want 0", cycleCalls)
		}

		// Exact 24h release buffer boundary: eligible.
		got, ok, err = SelectNextAutoRetryPuzzle(est(t, 2015, 12, 2, 0, 0, 0), nil, stuck, trackingCycleOf, 3, time.Hour)
		assertAutoRetrySelected(t, got, ok, err, 2015, 1, 1)
		if cycleCalls != 1 {
			t.Fatalf("cycleOf called %d times, want 1", cycleCalls)
		}
	})
}

func TestSelectNextAutoRetryPuzzleCooldownBoundary(t *testing.T) {
	now := est(t, 2015, 12, 10, 12, 0, 0)
	cooldown := time.Hour
	cycleCalls := 0
	cycleOne := func(*pb.PuzzleKey) (int32, error) {
		cycleCalls++
		return 1, nil
	}

	// < cooldown (59m59s ago) -> skipped without calling cycleOf.
	stuckTooRecent := &pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			puzzle.KeyString(2015, 1, 1): {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
				ParkedAtUnix: now.Add(-(cooldown - time.Second)).Unix(),
			},
		},
	}
	got, ok, err := SelectNextAutoRetryPuzzle(now, nil, stuckTooRecent, cycleOne, 3, cooldown)
	if err != nil || ok || got != nil {
		t.Fatalf("< cooldown = (%v, %v, %v), want (nil, false, nil)", got, ok, err)
	}
	if cycleCalls != 0 {
		t.Fatalf("cycleOf called %d times before cooldown elapsed, want 0", cycleCalls)
	}

	// == cooldown (exact 1h ago) -> eligible.
	stuckExact := &pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			puzzle.KeyString(2015, 1, 1): {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
				ParkedAtUnix: now.Add(-cooldown).Unix(),
			},
		},
	}
	got, ok, err = SelectNextAutoRetryPuzzle(now, nil, stuckExact, cycleOne, 3, cooldown)
	assertAutoRetrySelected(t, got, ok, err, 2015, 1, 1)

	// ParkedAtUnix <= 0 skipped when cooldown > 0, eligible when cooldown == 0.
	for _, ts := range []int64{0, -100} {
		stuckNoTS := &pb.StoredStuckMap{
			Entries: map[string]*pb.StuckEntry{
				puzzle.KeyString(2015, 1, 1): {
					Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
					ParkedAtUnix: ts,
				},
			},
		}
		got, ok, err = SelectNextAutoRetryPuzzle(now, nil, stuckNoTS, cycleOne, 3, cooldown)
		if err != nil || ok || got != nil {
			t.Fatalf("ParkedAtUnix=%d with cooldown>0 = (%v, %v, %v), want (nil, false, nil)", ts, got, ok, err)
		}
		got, ok, err = SelectNextAutoRetryPuzzle(now, nil, stuckNoTS, cycleOne, 3, 0)
		assertAutoRetrySelected(t, got, ok, err, 2015, 1, 1)
	}
}

func TestSelectNextAutoRetryPuzzleMaxAutoCyclesAndNormalization(t *testing.T) {
	now := est(t, 2015, 12, 10, 12, 0, 0)
	parked := now.Add(-2 * time.Hour).Unix()

	stuck := &pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			puzzle.KeyString(2015, 1, 1): {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
				ParkedAtUnix: parked,
			},
		},
	}

	// maxAutoCycles <= 1 returns (nil, false, nil) immediately without calling cycleOf.
	for _, maxCycles := range []int32{1, 0, -2} {
		called := false
		got, ok, err := SelectNextAutoRetryPuzzle(now, nil, stuck, func(*pb.PuzzleKey) (int32, error) {
			called = true
			return 1, nil
		}, maxCycles, time.Hour)
		if err != nil || ok || got != nil || called {
			t.Fatalf("maxAutoCycles=%d got (%v, %v, %v, called=%v), want (nil, false, nil, called=false)",
				maxCycles, got, ok, err, called)
		}
	}

	// Empty or nil stuck returns (nil, false, nil) without calling cycleOf.
	for _, emptyStuck := range []*pb.StoredStuckMap{nil, {}, {Entries: map[string]*pb.StuckEntry{}}} {
		called := false
		got, ok, err := SelectNextAutoRetryPuzzle(now, nil, emptyStuck, func(*pb.PuzzleKey) (int32, error) {
			called = true
			return 1, nil
		}, 3, time.Hour)
		if err != nil || ok || got != nil || called {
			t.Fatalf("empty stuck got (%v, %v, %v, called=%v), want (nil, false, nil, called=false)",
				got, ok, err, called)
		}
	}

	// cycle <= 0 is normalized to 1 -> eligible when maxAutoCycles == 2.
	for _, rawCycle := range []int32{0, -3, 1} {
		got, ok, err := SelectNextAutoRetryPuzzle(now, nil, stuck, func(*pb.PuzzleKey) (int32, error) {
			return rawCycle, nil
		}, 2, time.Hour)
		assertAutoRetrySelected(t, got, ok, err, 2015, 1, 1)
	}

	// cycle < maxAutoCycles required; cycle == maxAutoCycles and > maxAutoCycles are skipped.
	for _, cycle := range []int32{3, 4} {
		got, ok, err := SelectNextAutoRetryPuzzle(now, nil, stuck, func(*pb.PuzzleKey) (int32, error) {
			return cycle, nil
		}, 3, time.Hour)
		if err != nil || ok || got != nil {
			t.Fatalf("cycle=%d with maxAutoCycles=3 got (%v, %v, %v), want (nil, false, nil)", cycle, got, ok, err)
		}
	}
	got, ok, err := SelectNextAutoRetryPuzzle(now, nil, stuck, func(*pb.PuzzleKey) (int32, error) {
		return 2, nil
	}, 3, time.Hour)
	assertAutoRetrySelected(t, got, ok, err, 2015, 1, 1)
}

func TestSelectNextAutoRetryPuzzleDeterministicTieBreaking(t *testing.T) {
	now := est(t, 2025, 12, 20, 12, 0, 0)
	parked := now.Add(-2 * time.Hour).Unix()

	cals := map[int32]*pb.StoredStarCalendar{
		2015: {Year: 2015, DayStars: map[int32]int32{1: 0, 2: 1}},
		2024: {Year: 2024, DayStars: map[int32]int32{5: 0, 6: 1}},
	}
	stuck := &pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			puzzle.KeyString(2015, 1, 1): {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}, ParkedAtUnix: parked},
			puzzle.KeyString(2015, 2, 2): {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 2}, ParkedAtUnix: parked},
			puzzle.KeyString(2024, 5, 1): {Puzzle: &pb.PuzzleKey{Year: 2024, Day: 5, Part: 1}, ParkedAtUnix: parked},
			puzzle.KeyString(2024, 6, 2): {Puzzle: &pb.PuzzleKey{Year: 2024, Day: 6, Part: 2}, ParkedAtUnix: parked},
		},
	}

	cycles := map[string]int32{
		puzzle.KeyString(2015, 1, 1): 2,
		puzzle.KeyString(2015, 2, 2): 2,
		puzzle.KeyString(2024, 5, 1): 1, // Lowest cycle wins over older 2015 coordinates.
		puzzle.KeyString(2024, 6, 2): 1, // Same cycle 1, newer coordinate.
	}

	wantOrder := []string{"2015-1-1", "2015-2-2", "2024-5-1", "2024-6-2"}
	for iter := range 25 {
		var seenOrder []string
		got, ok, err := SelectNextAutoRetryPuzzle(now, cals, stuck, func(k *pb.PuzzleKey) (int32, error) {
			ks := puzzle.KeyString(k.GetYear(), k.GetDay(), k.GetPart())
			seenOrder = append(seenOrder, ks)
			return cycles[ks], nil
		}, 3, time.Hour)
		assertAutoRetrySelected(t, got, ok, err, 2024, 5, 1)
		if !slices.Equal(seenOrder, wantOrder) {
			t.Fatalf("iter %d: cycleOf call order = %v, want %v", iter, seenOrder, wantOrder)
		}
	}

	// Normalized cycle <= 0 ties with explicit cycle 1 and breaks by oldest coordinate.
	cycles[puzzle.KeyString(2015, 2, 2)] = 0
	got, ok, err := SelectNextAutoRetryPuzzle(now, cals, stuck, func(k *pb.PuzzleKey) (int32, error) {
		return cycles[puzzle.KeyString(k.GetYear(), k.GetDay(), k.GetPart())], nil
	}, 3, time.Hour)
	assertAutoRetrySelected(t, got, ok, err, 2015, 2, 2)
}

func TestSelectNextAutoRetryPuzzleCycleOfErrorPropagation(t *testing.T) {
	now := est(t, 2015, 12, 10, 12, 0, 0)
	parked := now.Add(-2 * time.Hour).Unix()

	cals := map[int32]*pb.StoredStarCalendar{
		2015: {Year: 2015, DayStars: map[int32]int32{1: 0, 2: 0, 3: 0}},
	}
	stuck := &pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			puzzle.KeyString(2015, 1, 1): {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}, ParkedAtUnix: parked},
			puzzle.KeyString(2015, 2, 1): {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1}, ParkedAtUnix: parked},
			puzzle.KeyString(2015, 3, 1): {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 3, Part: 1}, ParkedAtUnix: parked},
		},
	}

	errDay2 := errors.New("pstore read failure day 2")
	errDay3 := errors.New("pstore read failure day 3")
	for iter := range 20 {
		var calls []string
		got, ok, err := SelectNextAutoRetryPuzzle(now, cals, stuck, func(k *pb.PuzzleKey) (int32, error) {
			ks := puzzle.KeyString(k.GetYear(), k.GetDay(), k.GetPart())
			calls = append(calls, ks)
			switch k.GetDay() {
			case 2:
				return 0, errDay2
			case 3:
				return 0, errDay3
			default:
				return 1, nil
			}
		}, 3, time.Hour)
		if !errors.Is(err, errDay2) || ok || got != nil {
			t.Fatalf("iter %d: got (%v, %v, %v), want (nil, false, errDay2)", iter, got, ok, err)
		}
		if !slices.Equal(calls, []string{"2015-1-1", "2015-2-1"}) {
			t.Fatalf("iter %d: expected short-circuit on 2015-2-1 error, got calls %v", iter, calls)
		}
	}
}
