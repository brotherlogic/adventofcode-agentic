// Package y2024 implements Year 2024 Advent of Code puzzles for the Super Solver.
package y2024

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
	registry.Register(2024, 1, 1, solveDay01Part1)
}

func parseDay01Lists(ctx context.Context, input string) ([]int64, []int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	lines := strings.Split(input, "\n")
	left := make([]int64, 0, len(lines))
	right := make([]int64, 0, len(lines))

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		fields := strings.Fields(trimmed)
		if len(fields) != 2 {
			return nil, nil, fmt.Errorf("y2024 day01: line %d: expected 2 integers, got %d", i+1, len(fields))
		}

		lval, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			return nil, nil, fmt.Errorf("y2024 day01: line %d: invalid left integer %q: %w", i+1, fields[0], err)
		}

		rval, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return nil, nil, fmt.Errorf("y2024 day01: line %d: invalid right integer %q: %w", i+1, fields[1], err)
		}

		left = append(left, lval)
		right = append(right, rval)
	}

	if len(left) == 0 {
		return nil, nil, fmt.Errorf("y2024 day01: empty input")
	}

	return left, right, nil
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	left, right, err := parseDay01Lists(ctx, input)
	if err != nil {
		return "", err
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	slices.Sort(left)
	slices.Sort(right)

	var total uint64
	for i := range left {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		var diff uint64
		if left[i] >= right[i] {
			diff = uint64(left[i] - right[i])
		} else {
			diff = uint64(right[i] - left[i])
		}

		if total > math.MaxUint64-diff {
			return "", fmt.Errorf("y2024 day01: distance sum overflow")
		}
		total += diff
	}

	return strconv.FormatUint(total, 10), nil
}
