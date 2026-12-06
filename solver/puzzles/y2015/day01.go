// Package y2015 implements Year 2015 Advent of Code puzzles for the Super Solver.
package y2015

import (
	"context"
	"errors"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 1, 1, solveDay01Part1)
	registry.Register(2015, 1, 2, solveDay01Part2)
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

func solveDay01Part2(ctx context.Context, input string) (string, error) {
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
		if floor == -1 {
			return strconv.Itoa(i + 1), nil
		}
	}
	return "", errors.New("y2015 day01 part2: basement never reached")
}
