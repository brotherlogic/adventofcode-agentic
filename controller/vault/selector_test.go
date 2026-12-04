package vault

import (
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
