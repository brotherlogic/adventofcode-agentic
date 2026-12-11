package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 11, 1, solveDay11Part1)
}

func parseDay11Grid(ctx context.Context, input string) ([][]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	grid := make([][]byte, 0, len(lines))
	width := 0

	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		if width == 0 {
			width = len(line)
		} else if len(line) != width {
			return nil, fmt.Errorf("y2020 day11: line %d width %d does not match expected width %d", i+1, len(line), width)
		}

		row := make([]byte, width)
		for j := 0; j < width; j++ {
			ch := line[j]
			if ch != '.' && ch != 'L' && ch != '#' {
				return nil, fmt.Errorf("y2020 day11: line %d col %d invalid character %q", i+1, j+1, ch)
			}
			row[j] = ch
		}
		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2020 day11: empty input")
	}

	return grid, nil
}

func stepDay11Adjacent(ctx context.Context, cur, next [][]byte) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	rows := len(cur)
	if rows == 0 {
		return false, fmt.Errorf("y2020 day11: empty grid")
	}
	cols := len(cur[0])
	if cols == 0 {
		return false, fmt.Errorf("y2020 day11: empty row")
	}

	changed := false
	for r := 0; r < rows; r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}
		for c := 0; c < cols; c++ {
			cell := cur[r][c]
			if cell == '.' {
				next[r][c] = '.'
				continue
			}

			occupied := 0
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
					if cur[nr][nc] == '#' {
						occupied++
					}
				}
			}

			switch {
			case cell == 'L' && occupied == 0:
				next[r][c] = '#'
				changed = true
			case cell == '#' && occupied >= 4:
				next[r][c] = 'L'
				changed = true
			default:
				next[r][c] = cell
			}
		}
	}

	return changed, nil
}

func simulateDay11Part1(ctx context.Context, grid [][]byte) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0, fmt.Errorf("y2020 day11: empty grid")
	}

	rows := len(grid)
	cols := len(grid[0])
	cur := make([][]byte, rows)
	next := make([][]byte, rows)
	for r := 0; r < rows; r++ {
		cur[r] = make([]byte, cols)
		copy(cur[r], grid[r])
		next[r] = make([]byte, cols)
	}

	for round := 0; ; round++ {
		if round&63 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		changed, err := stepDay11Adjacent(ctx, cur, next)
		if err != nil {
			return 0, err
		}
		if !changed {
			break
		}
		cur, next = next, cur
	}

	occupied := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if cur[r][c] == '#' {
				occupied++
			}
		}
	}

	return occupied, nil
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay11Grid(ctx, input)
	if err != nil {
		return "", err
	}

	occupied, err := simulateDay11Part1(ctx, grid)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(occupied), nil
}
