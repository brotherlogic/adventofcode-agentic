package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 13, 1, solveDay13Part1)
	registry.Register(2023, 13, 2, solveDay13Part2)
}

func solveDay13Part1(ctx context.Context, input string) (string, error) {
	return solveDay13(ctx, input, 0)
}

func solveDay13Part2(ctx context.Context, input string) (string, error) {
	return solveDay13(ctx, input, 1)
}

func solveDay13(ctx context.Context, input string, targetDiffs int) (string, error) {
	patterns, err := parseDay13Patterns(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for i, grid := range patterns {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		score, err := summarizeDay13Pattern(grid, targetDiffs)
		if err != nil {
			return "", fmt.Errorf("y2023 day13: pattern %d: %w", i+1, err)
		}
		total += score
	}

	return strconv.FormatInt(total, 10), nil
}

func parseDay13Patterns(ctx context.Context, input string) ([][]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	var patterns [][]string
	var current []string

	flush := func() {
		if len(current) > 0 {
			patterns = append(patterns, current)
			current = nil
		}
	}

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			flush()
			continue
		}

		if len(current) > 0 && len(line) != len(current[0]) {
			return nil, fmt.Errorf("y2023 day13: ragged pattern %d row %d (got %d, want %d)",
				len(patterns)+1, len(current)+1, len(line), len(current[0]))
		}

		for col := 0; col < len(line); col++ {
			if line[col] != '.' && line[col] != '#' {
				return nil, fmt.Errorf("y2023 day13: invalid tile %q in pattern %d at (%d,%d)",
					line[col], len(patterns)+1, len(current), col)
			}
		}

		current = append(current, line)
	}
	flush()

	if len(patterns) == 0 {
		return nil, fmt.Errorf("y2023 day13: empty input")
	}

	return patterns, nil
}

func summarizeDay13Pattern(grid []string, targetDiffs int) (int64, error) {
	rows := len(grid)
	cols := len(grid[0])

	var matchedScore int64
	matches := 0

	for r := 1; r < rows; r++ {
		if countHorizontalDiffs(grid, r, targetDiffs) == targetDiffs {
			matchedScore = int64(r) * 100
			matches++
		}
	}

	for c := 1; c < cols; c++ {
		if countVerticalDiffs(grid, c, targetDiffs) == targetDiffs {
			matchedScore = int64(c)
			matches++
		}
	}

	if matches == 0 {
		return 0, fmt.Errorf("no reflection line found")
	}
	if matches > 1 {
		return 0, fmt.Errorf("multiple reflection lines found (%d)", matches)
	}

	return matchedScore, nil
}

func countHorizontalDiffs(grid []string, splitRow, maxDiffs int) int {
	rows := len(grid)
	cols := len(grid[0])
	diffs := 0

	for offset := 0; splitRow-1-offset >= 0 && splitRow+offset < rows; offset++ {
		top := grid[splitRow-1-offset]
		bottom := grid[splitRow+offset]
		for c := 0; c < cols; c++ {
			if top[c] != bottom[c] {
				diffs++
				if diffs > maxDiffs {
					return diffs
				}
			}
		}
	}

	return diffs
}

func countVerticalDiffs(grid []string, splitCol, maxDiffs int) int {
	cols := len(grid[0])
	diffs := 0

	for offset := 0; splitCol-1-offset >= 0 && splitCol+offset < cols; offset++ {
		leftCol := splitCol - 1 - offset
		rightCol := splitCol + offset
		for _, row := range grid {
			if row[leftCol] != row[rightCol] {
				diffs++
				if diffs > maxDiffs {
					return diffs
				}
			}
		}
	}

	return diffs
}
