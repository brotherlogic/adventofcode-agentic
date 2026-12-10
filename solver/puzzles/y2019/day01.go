// Package y2019 implements Year 2019 Advent of Code puzzles for the Super Solver.
package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 1, 1, solveDay01Part1)
}

func parseDay01Masses(ctx context.Context, input string) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tokens := strings.Fields(input)
	if len(tokens) == 0 {
		return nil, fmt.Errorf("y2019 day01: empty input")
	}

	masses := make([]int64, 0, len(tokens))
	for i, tok := range tokens {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		v, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2019 day01: invalid mass %q: %w", tok, err)
		}
		if v < 0 {
			return nil, fmt.Errorf("y2019 day01: negative mass %d", v)
		}
		masses = append(masses, v)
	}

	return masses, nil
}

func fuelForMass(mass int64) int64 {
	return mass/3 - 2
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	masses, err := parseDay01Masses(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for i, m := range masses {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		total += fuelForMass(m)
	}

	return strconv.FormatInt(total, 10), nil
}
