package y2025

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 7, 1, solveDay07Part1)
	registry.Register(2025, 7, 2, solveDay07Part2)
}

func parseDay07Manifold(ctx context.Context, input string) ([]string, int, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, 0, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	grid := make([]string, 0, len(lines))
	width := -1
	startRow, startCol := -1, -1
	startCount := 0

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, 0, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if width == -1 {
			width = len(trimmed)
		} else if len(trimmed) != width {
			return nil, 0, 0, fmt.Errorf("y2025 day07: line %d: ragged row width %d (expected %d)", i+1, len(trimmed), width)
		}

		rowIdx := len(grid)
		for j := 0; j < len(trimmed); j++ {
			b := trimmed[j]
			switch b {
			case '.', '^':
			case 'S':
				startRow = rowIdx
				startCol = j
				startCount++
			default:
				return nil, 0, 0, fmt.Errorf("y2025 day07: line %d: invalid grid character %q", i+1, b)
			}
		}

		grid = append(grid, trimmed)
	}

	if len(grid) == 0 {
		return nil, 0, 0, fmt.Errorf("y2025 day07: empty input")
	}
	if startCount == 0 {
		return nil, 0, 0, fmt.Errorf("y2025 day07: missing start position 'S'")
	}
	if startCount > 1 {
		return nil, 0, 0, fmt.Errorf("y2025 day07: expected 1 start position 'S', got %d", startCount)
	}

	return grid, startRow, startCol, nil
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	grid, startRow, startCol, err := parseDay07Manifold(ctx, input)
	if err != nil {
		return "", err
	}

	rows := len(grid)
	cols := len(grid[0])

	active := make([]bool, cols)
	nextActive := make([]bool, cols)
	split := make([]bool, cols)
	queue := make([]int, 0, cols)

	active[startCol] = true
	splits := 0

	for r := startRow + 1; r < rows; r++ {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		clear(nextActive)
		clear(split)
		queue = queue[:0]

		for c := 0; c < cols; c++ {
			if active[c] {
				queue = append(queue, c)
			}
		}
		if len(queue) == 0 {
			break
		}

		for head := 0; head < len(queue); head++ {
			c := queue[head]
			if grid[r][c] == '^' {
				if split[c] {
					continue
				}
				split[c] = true
				splits++

				for _, nc := range [2]int{c - 1, c + 1} {
					if nc < 0 || nc >= cols {
						continue
					}
					if grid[r][nc] == '^' {
						if !split[nc] {
							queue = append(queue, nc)
						}
					} else {
						nextActive[nc] = true
					}
				}
			} else {
				nextActive[c] = true
			}
		}

		active, nextActive = nextActive, active
	}

	return strconv.Itoa(splits), nil
}

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	grid, startRow, startCol, err := parseDay07Manifold(ctx, input)
	if err != nil {
		return "", err
	}

	rows := len(grid)
	cols := len(grid[0])

	counts := make([]big.Int, cols)
	nextCounts := make([]big.Int, cols)
	var exited big.Int

	counts[startCol].SetUint64(1)

	for r := startRow + 1; r < rows; r++ {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		for c := 0; c < cols; c++ {
			nextCounts[c].SetUint64(0)
		}

		for c := 0; c < cols; c++ {
			if counts[c].Sign() == 0 {
				continue
			}

			if grid[r][c] == '^' {
				if c-1 >= 0 {
					nextCounts[c-1].Add(&nextCounts[c-1], &counts[c])
				} else {
					exited.Add(&exited, &counts[c])
				}
				if c+1 < cols {
					nextCounts[c+1].Add(&nextCounts[c+1], &counts[c])
				} else {
					exited.Add(&exited, &counts[c])
				}
			} else {
				nextCounts[c].Add(&nextCounts[c], &counts[c])
			}
		}

		counts, nextCounts = nextCounts, counts
	}

	total := new(big.Int).Set(&exited)
	for c := 0; c < cols; c++ {
		if counts[c].Sign() != 0 {
			total.Add(total, &counts[c])
		}
	}

	return total.String(), nil
}
