// Package puzzle provides shared validation and canonical ordering helpers
// for protobuf PuzzleKey coordinates.
package puzzle

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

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
	if day < 1 || day > 25 {
		return fmt.Errorf("invalid puzzle day %d: must be between 1 and 25", day)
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
