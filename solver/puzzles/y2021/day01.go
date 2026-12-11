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

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	depths, err := parseDay01Depths(ctx, input)
	if err != nil {
		return "", err
	}

	increases := 0
	for i := 1; i < len(depths); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if depths[i] > depths[i-1] {
			increases++
		}
	}

	return strconv.Itoa(increases), nil
}
