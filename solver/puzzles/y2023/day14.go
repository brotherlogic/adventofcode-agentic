package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day14Part2Cycles int64 = 1_000_000_000

func init() {
	registry.Register(2023, 14, 1, solveDay14Part1)
	registry.Register(2023, 14, 2, solveDay14Part2)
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

func solveDay14Part2(ctx context.Context, input string) (string, error) {
	grid, err := parseDay14Grid(ctx, input)
	if err != nil {
		return "", err
	}

	load, err := northLoadAfterDay14Cycles(ctx, grid, day14Part2Cycles)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(load, 10), nil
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
	return tiltDay14Cols(ctx, grid, false)
}

func tiltDay14South(ctx context.Context, grid [][]byte) error {
	return tiltDay14Cols(ctx, grid, true)
}

func tiltDay14West(ctx context.Context, grid [][]byte) error {
	return tiltDay14Rows(ctx, grid, false)
}

func tiltDay14East(ctx context.Context, grid [][]byte) error {
	return tiltDay14Rows(ctx, grid, true)
}

func tiltDay14Cols(ctx context.Context, grid [][]byte, south bool) error {
	rows := len(grid)
	cols := len(grid[0])
	start, end, step := 0, rows, 1
	if south {
		start, end, step = rows-1, -1, -1
	}

	for c := 0; c < cols; c++ {
		if c&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		writeRow := start
		for r := start; r != end; r += step {
			switch grid[r][c] {
			case '#':
				writeRow = r + step
			case 'O':
				if writeRow != r {
					grid[writeRow][c] = 'O'
					grid[r][c] = '.'
				}
				writeRow += step
			}
		}
	}

	return nil
}

func tiltDay14Rows(ctx context.Context, grid [][]byte, east bool) error {
	cols := len(grid[0])
	start, end, step := 0, cols, 1
	if east {
		start, end, step = cols-1, -1, -1
	}

	for r, row := range grid {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		writeCol := start
		for c := start; c != end; c += step {
			switch row[c] {
			case '#':
				writeCol = c + step
			case 'O':
				if writeCol != c {
					row[writeCol] = 'O'
					row[c] = '.'
				}
				writeCol += step
			}
		}
	}

	return nil
}

func spinCycleDay14(ctx context.Context, grid [][]byte) error {
	if err := tiltDay14North(ctx, grid); err != nil {
		return err
	}
	if err := tiltDay14West(ctx, grid); err != nil {
		return err
	}
	if err := tiltDay14South(ctx, grid); err != nil {
		return err
	}
	return tiltDay14East(ctx, grid)
}

func encodeDay14Grid(grid [][]byte, buf []byte) string {
	offset := 0
	for _, row := range grid {
		copy(buf[offset:], row)
		offset += len(row)
	}
	return string(buf)
}

func northLoadAfterDay14Cycles(ctx context.Context, grid [][]byte, cycles int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if cycles < 0 {
		return 0, fmt.Errorf("y2023 day14: negative cycle count %d", cycles)
	}

	buf := make([]byte, len(grid)*len(grid[0]))
	seen := map[string]int64{
		encodeDay14Grid(grid, buf): 0,
	}
	loads := []int64{northLoadDay14(grid)}

	for step := int64(1); step <= cycles; step++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if err := spinCycleDay14(ctx, grid); err != nil {
			return 0, err
		}

		key := encodeDay14Grid(grid, buf)
		if first, ok := seen[key]; ok {
			period := step - first
			targetIdx := first + (cycles-first)%period
			return loads[targetIdx], nil
		}

		seen[key] = step
		loads = append(loads, northLoadDay14(grid))
	}

	return loads[cycles], nil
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
