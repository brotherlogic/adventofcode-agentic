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
	registry.Register(2023, 1, 2, solveDay01Part2)
}

type spelledDigit struct {
	word  string
	value int64
}

var spelledDigits = []spelledDigit{
	{word: "one", value: 1},
	{word: "two", value: 2},
	{word: "three", value: 3},
	{word: "four", value: 4},
	{word: "five", value: 5},
	{word: "six", value: 6},
	{word: "seven", value: 7},
	{word: "eight", value: 8},
	{word: "nine", value: 9},
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	return solveDay01Calibration(ctx, input, extractNumericDigits)
}

func solveDay01Part2(ctx context.Context, input string) (string, error) {
	return solveDay01Calibration(ctx, input, extractNumericAndSpelledDigits)
}

func solveDay01Calibration(ctx context.Context, input string, extractLine func(string) (int64, bool)) (string, error) {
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

		val, ok := extractLine(trimmed)
		if !ok {
			return "", fmt.Errorf("y2023 day01: line %d has no digits", i+1)
		}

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

func extractNumericDigits(trimmed string) (int64, bool) {
	var first, last int64
	found := false
	for j := 0; j < len(trimmed); j++ {
		b := trimmed[j]
		if b >= '0' && b <= '9' {
			d := int64(b - '0')
			if !found {
				first = d
				found = true
			}
			last = d
		}
	}
	if !found {
		return 0, false
	}
	return first*10 + last, true
}

func extractNumericAndSpelledDigits(trimmed string) (int64, bool) {
	var first, last int64
	found := false
	// Advance by 1 byte per step so overlapping words (e.g., "twone", "oneight") both match.
	for j := 0; j < len(trimmed); j++ {
		b := trimmed[j]
		var d int64
		matched := false
		if b >= '0' && b <= '9' {
			d = int64(b - '0')
			matched = true
		} else {
			rest := trimmed[j:]
			for _, sd := range spelledDigits {
				if strings.HasPrefix(rest, sd.word) {
					d = sd.value
					matched = true
					break
				}
			}
		}
		if matched {
			if !found {
				first = d
				found = true
			}
			last = d
		}
	}
	if !found {
		return 0, false
	}
	return first*10 + last, true
}
