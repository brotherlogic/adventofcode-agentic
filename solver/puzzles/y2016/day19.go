package y2016

import (
	"context"
	"errors"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 19, 1, solveDay19Part1)
	registry.Register(2016, 19, 2, solveDay19Part2)
}

// parseDay19ElfCount parses the positive number of elves from the puzzle input.
func parseDay19ElfCount(input string) (int64, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, errors.New("y2016 day19: empty input")
	}

	n, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("y2016 day19: invalid elf count %q: %w", trimmed, err)
	}
	if n <= 0 {
		return 0, fmt.Errorf("y2016 day19: elf count must be positive, got %d", n)
	}
	return n, nil
}

// josephusPart1 computes the 1-indexed winning position for the k=2 Josephus problem.
func josephusPart1(n int64) int64 {
	highestPow2 := int64(1) << (bits.Len64(uint64(n)) - 1)
	return 2*(n-highestPow2) + 1
}

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	n, err := parseDay19ElfCount(input)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(josephusPart1(n), 10), nil
}

// josephusPart2 computes the 1-indexed winning position when each elf steals
// from the elf directly across the circle (breaking ties to the stealer's left).
func josephusPart2(n int64) int64 {
	if n == 1 {
		return 1
	}
	p := int64(1)
	for p <= (n-1)/3 {
		p *= 3
	}
	if n-p <= p {
		return n - p
	}
	return p + 2*(n-2*p)
}

func solveDay19Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	n, err := parseDay19ElfCount(input)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(josephusPart2(n), 10), nil
}
