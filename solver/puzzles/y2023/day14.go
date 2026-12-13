package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 14, 1, solveDay14Part1)
}

func solveDay14Part1(ctx context.Context, input string) (string, error) {
	grid, err := parseDay14Grid(ctx, input)
	if err != nil {
		return "", err
	}

	if err := tiltDay14North(ctx, grid); err != nil {
		return "", err
	}

	return strconv.FormatInt(northLoadDay14(grid), 10), nil
}

func parseDay14Grid(ctx context.Context, input string) ([][]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	grid := make([][]byte, 0, len(rawLines))
	width := -1

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if width < 0 {
			width = len(line)
		} else if len(line) != width {
			return nil, fmt.Errorf("y2023 day14: ragged grid row %d (got %d, want %d)",
				len(grid)+1, len(line), width)
		}

		row := make([]byte, width)
		for c := 0; c < width; c++ {
			ch := line[c]
			if ch != 'O' && ch != '#' && ch != '.' {
				return nil, fmt.Errorf("y2023 day14: invalid tile %q at (%d,%d)",
					ch, len(grid), c)
			}
			row[c] = ch
		}
		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2023 day14: empty input")
	}

	return grid, nil
}

func tiltDay14North(ctx context.Context, grid [][]byte) error {
	rows := len(grid)
	cols := len(grid[0])

	for c := 0; c < cols; c++ {
		if c&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		writeRow := 0
		for r := 0; r < rows; r++ {
			switch grid[r][c] {
			case '#':
				writeRow = r + 1
			case 'O':
				if writeRow != r {
					grid[writeRow][c] = 'O'
					grid[r][c] = '.'
				}
				writeRow++
			}
		}
	}

	return nil
}

func northLoadDay14(grid [][]byte) int64 {
	rows := len(grid)
	var total int64
	for r, row := range grid {
		weight := int64(rows - r)
		for _, ch := range row {
			if ch == 'O' {
				total += weight
			}
		}
	}
	return total
}
