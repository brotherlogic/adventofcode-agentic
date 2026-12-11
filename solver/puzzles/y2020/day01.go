// Package y2020 implements Year 2020 Advent of Code puzzles for the Super Solver.
package y2020

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 1, 1, solveDay01Part1)
	registry.Register(2020, 1, 2, solveDay01Part2)
}

func parseDay01Entries(ctx context.Context, input string) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tokens := strings.Fields(input)
	if len(tokens) == 0 {
		return nil, fmt.Errorf("y2020 day01: empty input")
	}

	entries := make([]int64, 0, len(tokens))
	for i, tok := range tokens {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		v, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2020 day01: invalid entry %q: %w", tok, err)
		}
		entries = append(entries, v)
	}

	return entries, nil
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	entries, err := parseDay01Entries(ctx, input)
	if err != nil {
		return "", err
	}
	if len(entries) < 2 {
		return "", fmt.Errorf("y2020 day01: need at least 2 entries, got %d", len(entries))
	}

	const target int64 = 2020
	seen := make(map[int64]struct{}, len(entries))
	for i, v := range entries {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		// Guard against int64 overflow when computing target - v for large negative entries.
		if v >= target-math.MaxInt64 {
			need := target - v
			if _, ok := seen[need]; ok {
				return strconv.FormatInt(v*need, 10), nil
			}
		}
		seen[v] = struct{}{}
	}

	return "", fmt.Errorf("y2020 day01: no two entries sum to %d", target)
}

func solveDay01Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	entries, err := parseDay01Entries(ctx, input)
	if err != nil {
		return "", err
	}
	if len(entries) < 3 {
		return "", fmt.Errorf("y2020 day01: need at least 3 entries, got %d", len(entries))
	}

	sorted := slices.Clone(entries)
	slices.Sort(sorted)

	const target int64 = 2020
	for i := 0; i < len(sorted)-2; i++ {
		if i&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if i > 0 && sorted[i] == sorted[i-1] {
			continue
		}

		a := sorted[i]
		// Since sorted is non-decreasing, a <= b <= c implies a + b + c >= 3*a.
		if a > target/3 {
			break
		}
		// Guard against int64 overflow when computing target - a for large negative entries.
		if a < target-math.MaxInt64 {
			continue
		}

		rem := target - a
		lo, hi := i+1, len(sorted)-1
		for lo < hi {
			b, c := sorted[lo], sorted[hi]
			if c > 0 && b > math.MaxInt64-c {
				hi--
				continue
			}
			if c < 0 && b < math.MinInt64-c {
				lo++
				continue
			}

			sum := b + c
			if sum == rem {
				return strconv.FormatInt(a*b*c, 10), nil
			}
			if sum < rem {
				lo++
			} else {
				hi--
			}
		}
	}

	return "", fmt.Errorf("y2020 day01: no three entries sum to %d", target)
}
