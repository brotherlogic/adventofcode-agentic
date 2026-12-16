package vault

import (
	"cmp"
	"slices"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"google.golang.org/protobuf/proto"
)

// SelectNextPuzzle deterministically selects the oldest eligible Advent of Code
// puzzle part that has not yet been solved or parked in stuck.
// It scans years ascending from puzzle.FirstAoCYear through puzzle.LatestEligibleYear(now),
// enforces the 24-hour America/New_York release buffer, and strictly requires Part 1
// to be solved (and not parked) before Part 2 becomes eligible.
func SelectNextPuzzle(now time.Time, calendars map[int32]*pb.StoredStarCalendar, stuck *pb.StoredStuckMap) (*pb.PuzzleKey, bool) {
	latestYear := puzzle.LatestEligibleYear(now)
	stuckEntries := stuck.GetEntries()

	for year := puzzle.FirstAoCYear; year <= latestYear; year++ {
		dayStars := calendars[year].GetDayStars()
		days := puzzle.DaysInYear(year)

		for day := int32(1); day <= days; day++ {
			if !puzzle.IsEligibleAt(year, day, now) {
				continue
			}

			stars := dayStars[day]
			switch {
			case stars <= 0:
				if _, parked := stuckEntries[puzzle.KeyString(year, day, 1)]; !parked {
					return &pb.PuzzleKey{Year: year, Day: day, Part: 1}, true
				}
				// Part 1 is parked, so Part 2 is not eligible; skip to the next day.
			case stars == 1:
				if puzzle.IsFinalDayPart2(year, day, 2) && !hasRequiredStarsForFinalDayPart2(year, dayStars) {
					continue
				}
				if _, parked := stuckEntries[puzzle.KeyString(year, day, 2)]; !parked {
					return &pb.PuzzleKey{Year: year, Day: day, Part: 2}, true
				}
			default:
				// stars >= 2: both parts solved.
			}
		}
	}

	return nil, false
}

// SelectNextAutoRetryPuzzle deterministically selects the highest-priority eligible
// parked puzzle for an automatic clean-slate retry cycle when the normal queue is drained.
func SelectNextAutoRetryPuzzle(
	now time.Time,
	calendars map[int32]*pb.StoredStarCalendar,
	stuck *pb.StoredStuckMap,
	cycleOf func(*pb.PuzzleKey) (int32, error),
	maxAutoCycles int32,
	cooldown time.Duration,
) (*pb.StuckEntry, bool, error) {
	entries := stuck.GetEntries()
	if maxAutoCycles <= 1 || len(entries) == 0 {
		return nil, false, nil
	}

	type stuckCandidate struct {
		key   string
		entry *pb.StuckEntry
	}
	candidates := make([]stuckCandidate, 0, len(entries))
	for k, entry := range entries {
		if entry == nil || entry.GetPuzzle() == nil {
			continue
		}
		candidates = append(candidates, stuckCandidate{key: k, entry: entry})
	}
	slices.SortFunc(candidates, func(a, b stuckCandidate) int {
		return cmp.Or(
			puzzle.CompareKeys(a.entry.GetPuzzle(), b.entry.GetPuzzle()),
			cmp.Compare(a.key, b.key),
		)
	})

	var best *pb.StuckEntry
	var bestCycle int32
	for _, cand := range candidates {
		p := cand.entry.GetPuzzle()
		y, d, part := p.GetYear(), p.GetDay(), p.GetPart()
		if err := puzzle.ValidateAoCKey(y, d, part); err != nil || !puzzle.IsEligibleAt(y, d, now) {
			continue
		}

		dayStars := calendars[y].GetDayStars()
		stars := dayStars[d]
		switch part {
		case 1:
			if stars > 0 {
				continue
			}
		case 2:
			if stars != 1 {
				continue
			}
			if puzzle.IsFinalDayPart2(y, d, 2) && !hasRequiredStarsForFinalDayPart2(y, dayStars) {
				continue
			}
		default:
			continue
		}

		if cooldown > 0 {
			parkedAt := cand.entry.GetParkedAtUnix()
			if parkedAt <= 0 || now.Sub(time.Unix(parkedAt, 0)) < cooldown {
				continue
			}
		}

		cycle := int32(1)
		if cycleOf != nil {
			var err error
			cycle, err = cycleOf(&pb.PuzzleKey{Year: y, Day: d, Part: part})
			if err != nil {
				return nil, false, err
			}
		}
		if cycle <= 0 {
			cycle = 1
		}
		if cycle >= maxAutoCycles {
			continue
		}

		if best == nil || cycle < bestCycle {
			best = cand.entry
			bestCycle = cycle
		}
	}

	if best == nil {
		return nil, false, nil
	}
	return proto.Clone(best).(*pb.StuckEntry), true, nil
}

func hasRequiredStarsForFinalDayPart2(year int32, dayStars map[int32]int32) bool {
	days := puzzle.DaysInYear(year)
	var yearStars int32
	for d := int32(1); d <= days; d++ {
		yearStars += dayStars[d]
	}
	return yearStars == puzzle.MaxStarsInYear(year)-1
}
