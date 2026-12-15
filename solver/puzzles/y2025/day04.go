package y2025

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 4, 1, solveDay04Part1)
	registry.Register(2025, 4, 2, solveDay04Part2)
}

func parseDay04Grid(ctx context.Context, input string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	grid := make([]string, 0, len(lines))
	width := -1
	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if width == -1 {
			width = len(trimmed)
		} else if len(trimmed) != width {
			return nil, fmt.Errorf("y2025 day04: line %d: ragged row width %d (expected %d)", i+1, len(trimmed), width)
		}

		for j := 0; j < len(trimmed); j++ {
			b := trimmed[j]
			if b != '.' && b != '@' {
				return nil, fmt.Errorf("y2025 day04: line %d: invalid grid character %q", i+1, b)
			}
		}

		grid = append(grid, trimmed)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2025 day04: empty input")
	}

	return grid, nil
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	grid, err := parseDay04Grid(ctx, input)
	if err != nil {
		return "", err
	}

	rows := len(grid)
	cols := len(grid[0])
	accessible := 0

	for r := 0; r < rows; r++ {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		for c := 0; c < cols; c++ {
			if grid[r][c] != '@' {
				continue
			}

			adjacent := 0
			for dr := -1; dr <= 1; dr++ {
				nr := r + dr
				if nr < 0 || nr >= rows {
					continue
				}
				for dc := -1; dc <= 1; dc++ {
					if dr == 0 && dc == 0 {
						continue
					}
					nc := c + dc
					if nc >= 0 && nc < cols && grid[nr][nc] == '@' {
						adjacent++
					}
				}
			}

			if adjacent < 4 {
				accessible++
			}
		}
	}

	return strconv.Itoa(accessible), nil
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	grid, err := parseDay04Grid(ctx, input)
	if err != nil {
		return "", err
	}

	rows := len(grid)
	cols := len(grid[0])
	n := rows * cols

	isRoll := make([]bool, n)
	removed := make([]bool, n)
	deg := make([]int8, n)

	for r := 0; r < rows; r++ {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		rowOffset := r * cols
		for c := 0; c < cols; c++ {
			if grid[r][c] == '@' {
				isRoll[rowOffset+c] = true
			}
		}
	}

	queue := make([]int, 0, n)
	for r := 0; r < rows; r++ {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		for c := 0; c < cols; c++ {
			idx := r*cols + c
			if !isRoll[idx] {
				continue
			}

			var adjacent int8
			for dr := -1; dr <= 1; dr++ {
				nr := r + dr
				if nr < 0 || nr >= rows {
					continue
				}
				for dc := -1; dc <= 1; dc++ {
					if dr == 0 && dc == 0 {
						continue
					}
					nc := c + dc
					if nc >= 0 && nc < cols && isRoll[nr*cols+nc] {
						adjacent++
					}
				}
			}

			deg[idx] = adjacent
			if adjacent < 4 {
				removed[idx] = true
				queue = append(queue, idx)
			}
		}
	}

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		idx := queue[head]
		r := idx / cols
		c := idx % cols

		for dr := -1; dr <= 1; dr++ {
			nr := r + dr
			if nr < 0 || nr >= rows {
				continue
			}
			for dc := -1; dc <= 1; dc++ {
				if dr == 0 && dc == 0 {
					continue
				}
				nc := c + dc
				if nc < 0 || nc >= cols {
					continue
				}
				nIdx := nr*cols + nc
				if !isRoll[nIdx] || removed[nIdx] {
					continue
				}
				deg[nIdx]--
				if deg[nIdx] < 4 {
					removed[nIdx] = true
					queue = append(queue, nIdx)
				}
			}
		}
	}

	return strconv.Itoa(len(queue)), nil
}
