package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 11, 1, solveDay11Part1)
	registry.Register(2021, 11, 2, solveDay11Part2)
}

func parseDay11Grid(ctx context.Context, input string) ([][]uint8, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	grid := make([][]uint8, 0, len(lines))
	cols := -1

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

		if cols < 0 {
			cols = len(line)
		} else if len(line) != cols {
			return nil, fmt.Errorf("y2021 day11: line %d expected width %d, got %d", i+1, cols, len(line))
		}

		row := make([]uint8, cols)
		for c := 0; c < cols; c++ {
			ch := line[c]
			if ch < '0' || ch > '9' {
				return nil, fmt.Errorf("y2021 day11: line %d col %d invalid energy %q", i+1, c+1, ch)
			}
			row[c] = ch - '0'
		}

		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2021 day11: empty input")
	}

	return grid, nil
}

func day11Step(grid [][]uint8, flashed []bool, queue []int) int {
	rows := len(grid)
	cols := len(grid[0])

	clear(flashed)
	queue = queue[:0]

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			grid[r][c]++
			if grid[r][c] > 9 {
				idx := r*cols + c
				flashed[idx] = true
				queue = append(queue, idx)
			}
		}
	}

	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		cr, cc := cur/cols, cur%cols

		for dr := -1; dr <= 1; dr++ {
			nr := cr + dr
			if nr < 0 || nr >= rows {
				continue
			}
			for dc := -1; dc <= 1; dc++ {
				if dr == 0 && dc == 0 {
					continue
				}
				nc := cc + dc
				if nc < 0 || nc >= cols {
					continue
				}
				grid[nr][nc]++
				nidx := nr*cols + nc
				if grid[nr][nc] > 9 && !flashed[nidx] {
					flashed[nidx] = true
					queue = append(queue, nidx)
				}
			}
		}
	}

	for _, idx := range queue {
		grid[idx/cols][idx%cols] = 0
	}

	return len(queue)
}

func day11SimulateSteps(ctx context.Context, grid [][]uint8, steps int) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	rows := len(grid)
	cols := len(grid[0])
	flashed := make([]bool, rows*cols)
	queue := make([]int, 0, rows*cols)

	var totalFlashes int64
	for step := 0; step < steps; step++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		totalFlashes += int64(day11Step(grid, flashed, queue))
	}

	return totalFlashes, nil
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay11Grid(ctx, input)
	if err != nil {
		return "", err
	}

	totalFlashes, err := day11SimulateSteps(ctx, grid, 100)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(totalFlashes, 10), nil
}

func day11FirstSynchronizedStep(ctx context.Context, grid [][]uint8) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	rows := len(grid)
	cols := len(grid[0])
	total := rows * cols
	flashed := make([]bool, total)
	queue := make([]int, 0, total)

	for step := int64(1); ; step++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if day11Step(grid, flashed, queue) == total {
			return step, nil
		}
	}
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay11Grid(ctx, input)
	if err != nil {
		return "", err
	}

	step, err := day11FirstSynchronizedStep(ctx, grid)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(step, 10), nil
}
