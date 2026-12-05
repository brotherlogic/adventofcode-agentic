package vault

import (
	"time"

	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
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
				if puzzle.IsFinalDayPart2(year, day, 2) {
					var yearStars int32
					for d := int32(1); d <= days; d++ {
						yearStars += dayStars[d]
					}
					if yearStars != puzzle.MaxStarsInYear(year)-1 {
						continue
					}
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
