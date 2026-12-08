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

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	digits, err := parseDay01Digits(input)
	if err != nil {
		return "", err
	}

	var sum int64
	n := len(digits)
	for i := 0; i < n; i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if digits[i] == digits[(i+1)%n] {
			sum += int64(digits[i] - '0')
		}
	}

	return strconv.FormatInt(sum, 10), nil
}
