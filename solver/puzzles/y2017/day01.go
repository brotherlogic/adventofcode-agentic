// Package y2017 implements Year 2017 Advent of Code puzzles for the Super Solver.
package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 1, 1, solveDay01Part1)
	registry.Register(2017, 1, 2, solveDay01Part2)
}

func parseDay01Digits(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", fmt.Errorf("y2017 day01: empty input")
	}

	for i := 0; i < len(trimmed); i++ {
		b := trimmed[i]
		if b < '0' || b > '9' {
			return "", fmt.Errorf("y2017 day01: invalid character %q at position %d", b, i)
		}
	}

	return trimmed, nil
}

func solveDay01WithStep(ctx context.Context, digits string, step int) (string, error) {
	var sum int64
	n := len(digits)
	for i := 0; i < n; i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if digits[i] == digits[(i+step)%n] {
			sum += int64(digits[i] - '0')
		}
	}

	return strconv.FormatInt(sum, 10), nil
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	digits, err := parseDay01Digits(input)
	if err != nil {
		return "", err
	}

	return solveDay01WithStep(ctx, digits, 1)
}

func solveDay01Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	digits, err := parseDay01Digits(input)
	if err != nil {
		return "", err
	}

	n := len(digits)
	if n%2 != 0 {
		return "", fmt.Errorf("y2017 day01 part2: input length %d must be even", n)
	}

	return solveDay01WithStep(ctx, digits, n/2)
}
