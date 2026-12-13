package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 8, 1, solveDay08Part1)
	registry.Register(2022, 8, 2, solveDay08Part2)
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	grid, err := parseDay08Grid(ctx, input)
	if err != nil {
		return "", err
	}

	rows := len(grid)
	cols := len(grid[0])
	visible := make([]bool, rows*cols)

	for r := 0; r < rows; r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		markVisibleLine(grid, visible, cols, r, 0, 0, 1, cols)
		markVisibleLine(grid, visible, cols, r, cols-1, 0, -1, cols)
	}

	for c := 0; c < cols; c++ {
		if c&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		markVisibleLine(grid, visible, cols, 0, c, 1, 0, rows)
		markVisibleLine(grid, visible, cols, rows-1, c, -1, 0, rows)
	}

	count := 0
	for _, v := range visible {
		if v {
			count++
		}
	}

	return strconv.Itoa(count), nil
}

func solveDay08Part2(ctx context.Context, input string) (string, error) {
	grid, err := parseDay08Grid(ctx, input)
	if err != nil {
		return "", err
	}

	rows := len(grid)
	cols := len(grid[0])
	var best int64

	for r := 1; r < rows-1; r++ {
		if r&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		for c := 1; c < cols-1; c++ {
			if score := scenicScore(grid, rows, cols, r, c); score > best {
				best = score
			}
		}
	}

	return strconv.FormatInt(best, 10), nil
}

// scenicScore computes the product of viewing distances in all four cardinal directions.
func scenicScore(grid [][]int, rows, cols, r, c int) int64 {
	if r == 0 || r == rows-1 || c == 0 || c == cols-1 {
		return 0
	}
	return viewingDistance(grid, rows, cols, r, c, -1, 0) *
		viewingDistance(grid, rows, cols, r, c, 1, 0) *
		viewingDistance(grid, rows, cols, r, c, 0, -1) *
		viewingDistance(grid, rows, cols, r, c, 0, 1)
}

// viewingDistance counts trees visible from (r, c) along (dr, dc) until an edge or blocking tree.
func viewingDistance(grid [][]int, rows, cols, r, c, dr, dc int) int64 {
	height := grid[r][c]
	var dist int64
	for nr, nc := r+dr, c+dc; nr >= 0 && nr < rows && nc >= 0 && nc < cols; nr, nc = nr+dr, nc+dc {
		dist++
		if grid[nr][nc] >= height {
			break
		}
	}
	return dist
}

// markVisibleLine sweeps along a single row or column direction and marks trees taller than all predecessors.
func markVisibleLine(grid [][]int, visible []bool, cols, r, c, dr, dc, steps int) {
	maxH := -1
	for i := 0; i < steps; i++ {
		if grid[r][c] > maxH {
			visible[r*cols+c] = true
			maxH = grid[r][c]
		}
		r += dr
		c += dc
	}
}

// parseDay08Grid parses a rectangular grid of single-digit tree heights.
func parseDay08Grid(ctx context.Context, input string) ([][]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var grid [][]int
	width := -1

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if width == -1 {
			width = len(line)
		} else if len(line) != width {
			return nil, fmt.Errorf("y2022 day08: line %d: inconsistent row width %d (expected %d)", i+1, len(line), width)
		}

		row := make([]int, width)
		for c := 0; c < width; c++ {
			b := line[c]
			if b < '0' || b > '9' {
				return nil, fmt.Errorf("y2022 day08: line %d: invalid tree height %q at column %d", i+1, b, c+1)
			}
			row[c] = int(b - '0')
		}
		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2022 day08: empty input")
	}

	return grid, nil
}
