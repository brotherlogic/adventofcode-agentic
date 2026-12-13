// Package y2022 implements Year 2022 Advent of Code puzzles for the Super Solver.
package y2022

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
	registry.Register(2022, 1, 1, solveDay01Part1)
	registry.Register(2022, 1, 2, solveDay01Part2)
}

func addInt64Checked(a, b int64) (int64, bool) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, false
	}
	return a + b, true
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
		next, ok := addInt64Checked(currentSum, v)
		if !ok {
			return nil, fmt.Errorf("y2022 day01: calorie sum overflow")
		}
		currentSum = next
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

func solveDay01Part2(ctx context.Context, input string) (string, error) {
	totals, err := parseDay01ElfTotals(ctx, input)
	if err != nil {
		return "", err
	}
	if len(totals) < 3 {
		return "", fmt.Errorf("y2022 day01: need at least 3 elves, got %d", len(totals))
	}

	slices.Sort(totals)
	var sum int64
	for _, v := range totals[len(totals)-3:] {
		next, ok := addInt64Checked(sum, v)
		if !ok {
			return "", fmt.Errorf("y2022 day01: top three calorie sum overflow")
		}
		sum = next
	}

	return strconv.FormatInt(sum, 10), nil
}
