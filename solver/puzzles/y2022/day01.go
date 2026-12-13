// Package y2022 implements Year 2022 Advent of Code puzzles for the Super Solver.
package y2022

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 1, 1, solveDay01Part1)
}

func parseDay01ElfTotals(ctx context.Context, input string) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	var totals []int64
	var currentSum int64
	hasItems := false

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if hasItems {
				totals = append(totals, currentSum)
				currentSum = 0
				hasItems = false
			}
			continue
		}

		v, err := strconv.ParseInt(trimmed, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2022 day01: invalid calorie value %q: %w", trimmed, err)
		}
		if (v > 0 && currentSum > math.MaxInt64-v) || (v < 0 && currentSum < math.MinInt64-v) {
			return nil, fmt.Errorf("y2022 day01: calorie sum overflow")
		}
		currentSum += v
		hasItems = true
	}

	if hasItems {
		totals = append(totals, currentSum)
	}

	if len(totals) == 0 {
		return nil, fmt.Errorf("y2022 day01: empty input")
	}

	return totals, nil
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	totals, err := parseDay01ElfTotals(ctx, input)
	if err != nil {
		return "", err
	}

	maxTotal := totals[0]
	for _, total := range totals[1:] {
		if total > maxTotal {
			maxTotal = total
		}
	}

	return strconv.FormatInt(maxTotal, 10), nil
}
