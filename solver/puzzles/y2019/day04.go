package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 4, 1, solveDay04Part1)
	registry.Register(2019, 4, 2, solveDay04Part2)
}

func parseDay04Range(input string) (int, int, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, 0, fmt.Errorf("y2019 day04: empty input")
	}

	parts := strings.Split(trimmed, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("y2019 day04: expected min-max range, got %q", trimmed)
	}

	lo, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("y2019 day04: invalid lower bound %q: %w", parts[0], err)
	}
	hi, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("y2019 day04: invalid upper bound %q: %w", parts[1], err)
	}

	if lo < 0 || hi < 0 {
		return 0, 0, fmt.Errorf("y2019 day04: bounds must be non-negative (%d-%d)", lo, hi)
	}
	if lo > hi {
		return 0, 0, fmt.Errorf("y2019 day04: lower bound %d exceeds upper bound %d", lo, hi)
	}

	return lo, hi, nil
}

func isValidDay04Part1Password(n int) bool {
	if n < 100000 || n > 999999 {
		return false
	}

	prev := 10
	hasDouble := false
	for v := n; v > 0; v /= 10 {
		d := v % 10
		if d > prev {
			return false
		}
		if d == prev {
			hasDouble = true
		}
		prev = d
	}

	return hasDouble
}

func isValidDay04Part2Password(n int) bool {
	if n < 100000 || n > 999999 {
		return false
	}

	prev := 10
	runLen := 0
	hasExactDouble := false
	for v := n; v > 0; v /= 10 {
		d := v % 10
		if d > prev {
			return false
		}
		if d == prev {
			runLen++
		} else {
			if runLen == 2 {
				hasExactDouble = true
			}
			runLen = 1
		}
		prev = d
	}
	if runLen == 2 {
		hasExactDouble = true
	}

	return hasExactDouble
}

func solveDay04(ctx context.Context, input string, valid func(int) bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lo, hi, err := parseDay04Range(input)
	if err != nil {
		return "", err
	}

	if lo < 100000 {
		lo = 100000
	}
	if hi > 999999 {
		hi = 999999
	}

	count := 0
	for n := lo; n <= hi; n++ {
		if (n-lo)&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if valid(n) {
			count++
		}
	}

	return strconv.Itoa(count), nil
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	return solveDay04(ctx, input, isValidDay04Part1Password)
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	return solveDay04(ctx, input, isValidDay04Part2Password)
}
