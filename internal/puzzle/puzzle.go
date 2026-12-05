// Package puzzle provides shared validation and canonical ordering helpers
// for protobuf PuzzleKey coordinates.
package puzzle

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

// FirstAoCYear is the inaugural year of Advent of Code.
const FirstAoCYear int32 = 2015

// DaysInYear returns the number of puzzle days in an Advent of Code event year:
// 25 for 2015-2024, 12 for 2025+, and 0 for years before 2015.
func DaysInYear(year int32) int32 {
	if year < FirstAoCYear {
		return 0
	}
	if year <= 2024 {
		return 25
	}
	return 12
}

// MaxStarsInYear returns the maximum earnable stars in an Advent of Code year.
func MaxStarsInYear(year int32) int32 {
	return DaysInYear(year) * 2
}

// ValidateAoCKey validates a real Advent of Code puzzle coordinate (2015+,
// year-aware day bounds, and part 1 or 2).
func ValidateAoCKey(year, day, part int32) error {
	if part != 1 && part != 2 {
		return fmt.Errorf("invalid puzzle part %d: must be 1 or 2", part)
	}
	if year < FirstAoCYear {
		return fmt.Errorf("invalid AoC year %d: must be >= %d", year, FirstAoCYear)
	}
	maxDay := DaysInYear(year)
	if day < 1 || day > maxDay {
		return fmt.Errorf("invalid puzzle day %d for year %d: must be between 1 and %d", day, year, maxDay)
	}
	return nil
}

// KeyString formats a puzzle coordinate as "{year}-{day}-{part}".
func KeyString(year, day, part int32) string {
	return fmt.Sprintf("%d-%d-%d", year, day, part)
}

// IsFinalDayPart2 reports whether (year, day, part) is the final-day Part 2
// puzzle for a valid AoC year (Day 25 Part 2 for 2015-2024, Day 12 Part 2 for 2025+).
func IsFinalDayPart2(year, day, part int32) bool {
	days := DaysInYear(year)
	return days > 0 && day == days && part == 2
}

// FormatIssueTitle formats the canonical GitHub issue title for a puzzle.
func FormatIssueTitle(year, day, part int32) string {
	return fmt.Sprintf("Solve %d Day %d Part %d", year, day, part)
}

// ParseIssueTitle strictly parses a canonical "Solve <Year> Day <Day> Part <Part>"
// issue title (no trailing text or non-canonical tokens) and validates it via ValidateAoCKey.
func ParseIssueTitle(title string) (*pb.PuzzleKey, bool) {
	parts := strings.Split(title, " ")
	if len(parts) != 6 || parts[0] != "Solve" || parts[2] != "Day" || parts[4] != "Part" {
		return nil, false
	}
	year, err := strconv.ParseInt(parts[1], 10, 32)
	if err != nil {
		return nil, false
	}
	day, err := strconv.ParseInt(parts[3], 10, 32)
	if err != nil {
		return nil, false
	}
	part, err := strconv.ParseInt(parts[5], 10, 32)
	if err != nil {
		return nil, false
	}
	y, d, p := int32(year), int32(day), int32(part)
	if err := ValidateAoCKey(y, d, p); err != nil {
		return nil, false
	}
	if FormatIssueTitle(y, d, p) != title {
		return nil, false
	}
	return &pb.PuzzleKey{Year: y, Day: d, Part: p}, true
}

// ValidateKey checks whether key represents a valid Advent of Code puzzle
// coordinate or the Day 0 Part 1 smoke puzzle (0, 0, 1).
func ValidateKey(key *pb.PuzzleKey) error {
	if key == nil {
		return errors.New("puzzle key is nil")
	}

	year, day, part := key.GetYear(), key.GetDay(), key.GetPart()
	if part != 1 && part != 2 {
		return fmt.Errorf("invalid puzzle part %d: must be 1 or 2", part)
	}
	if year == 0 && day == 0 && part == 1 {
		return nil
	}
	if year <= 0 {
		return fmt.Errorf("invalid puzzle year %d: must be > 0 (except smoke puzzle 0/0/1)", year)
	}
	maxDay := int32(25)
	if year >= 2025 {
		maxDay = DaysInYear(year)
	}
	if day < 1 || day > maxDay {
		return fmt.Errorf("invalid puzzle day %d: must be between 1 and %d", day, maxDay)
	}
	return nil
}

// CompareKeys compares two PuzzleKey coordinates lexicographically by (year, day, part).
func CompareKeys(a, b *pb.PuzzleKey) int {
	return cmp.Or(
		cmp.Compare(a.GetYear(), b.GetYear()),
		cmp.Compare(a.GetDay(), b.GetDay()),
		cmp.Compare(a.GetPart(), b.GetPart()),
	)
}

// NormalizeKeys validates every key, defensively clones them, and returns a
// deterministically sorted and deduplicated slice ordered by (year, day, part).
func NormalizeKeys(keys []*pb.PuzzleKey) ([]*pb.PuzzleKey, error) {
	if len(keys) == 0 {
		return []*pb.PuzzleKey{}, nil
	}

	out := make([]*pb.PuzzleKey, 0, len(keys))
	for i, k := range keys {
		if err := ValidateKey(k); err != nil {
			return nil, fmt.Errorf("keys[%d]: %w", i, err)
		}
		out = append(out, &pb.PuzzleKey{
			Year: k.GetYear(),
			Day:  k.GetDay(),
			Part: k.GetPart(),
		})
	}

	slices.SortFunc(out, CompareKeys)
	out = slices.CompactFunc(out, func(a, b *pb.PuzzleKey) bool {
		return CompareKeys(a, b) == 0
	})
	return out, nil
}
