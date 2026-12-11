// Package y2021 implements Year 2021 Advent of Code puzzles for the Super Solver.
package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 1, 1, solveDay01Part1)
	registry.Register(2021, 1, 2, solveDay01Part2)
}

func parseDay01Depths(ctx context.Context, input string) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tokens := strings.Fields(input)
	if len(tokens) == 0 {
		return nil, fmt.Errorf("y2021 day01: empty input")
	}

	depths := make([]int64, 0, len(tokens))
	for i, tok := range tokens {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		v, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2021 day01: invalid depth %q: %w", tok, err)
		}
		depths = append(depths, v)
	}

	return depths, nil
}

func countDay01Increases(ctx context.Context, input string, offset int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	depths, err := parseDay01Depths(ctx, input)
	if err != nil {
		return "", err
	}

	increases := 0
	for i := offset; i < len(depths); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if depths[i] > depths[i-offset] {
			increases++
		}
	}

	return strconv.Itoa(increases), nil
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	return countDay01Increases(ctx, input, 1)
}

func solveDay01Part2(ctx context.Context, input string) (string, error) {
	// Comparing consecutive 3-measurement window sums reduces to depths[i] > depths[i-3],
	// which also avoids int64 overflow on large measurements.
	return countDay01Increases(ctx, input, 3)
}
