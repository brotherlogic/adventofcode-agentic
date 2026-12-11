// Package y2020 implements Year 2020 Advent of Code puzzles for the Super Solver.
package y2020

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 1, 1, solveDay01Part1)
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
