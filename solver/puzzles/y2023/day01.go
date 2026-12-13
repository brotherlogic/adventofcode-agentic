// Package y2023 implements Year 2023 Advent of Code puzzles for the Super Solver.
package y2023

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 1, 1, solveDay01Part1)
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lines := strings.Split(input, "\n")
	var sum int64
	lineCount := 0

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		var first, last byte
		found := false
		for j := 0; j < len(trimmed); j++ {
			b := trimmed[j]
			if b >= '0' && b <= '9' {
				if !found {
					first = b
					found = true
				}
				last = b
			}
		}

		if !found {
			return "", fmt.Errorf("y2023 day01: line %d has no digits", i+1)
		}

		val := int64((first-'0')*10 + (last - '0'))
		if sum > math.MaxInt64-val {
			return "", fmt.Errorf("y2023 day01: calibration sum overflow")
		}
		sum += val
		lineCount++
	}

	if lineCount == 0 {
		return "", fmt.Errorf("y2023 day01: empty input")
	}

	return strconv.FormatInt(sum, 10), nil
}
