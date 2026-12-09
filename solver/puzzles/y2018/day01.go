// Package y2018 implements Year 2018 Advent of Code puzzles for the Super Solver.
package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 1, 1, solveDay01Part1)
}

func parseDay01Changes(ctx context.Context, input string) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tokens := strings.FieldsFunc(input, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
	if len(tokens) == 0 {
		return nil, fmt.Errorf("y2018 day01: empty input")
	}

	changes := make([]int64, 0, len(tokens))
	for i, tok := range tokens {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		v, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2018 day01: invalid frequency change %q: %w", tok, err)
		}
		changes = append(changes, v)
	}

	return changes, nil
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	changes, err := parseDay01Changes(ctx, input)
	if err != nil {
		return "", err
	}

	var freq int64
	for i, delta := range changes {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		freq += delta
	}

	return strconv.FormatInt(freq, 10), nil
}
