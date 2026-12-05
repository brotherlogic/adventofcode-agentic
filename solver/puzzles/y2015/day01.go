// Package y2015 implements Year 2015 Advent of Code puzzles for the Super Solver.
package y2015

import (
	"context"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 1, 1, solveDay01Part1)
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	floor := 0
	for i := 0; i < len(input); i++ {
		switch input[i] {
		case '(':
			floor++
		case ')':
			floor--
		}
	}
	return strconv.Itoa(floor), nil
}
