package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 3, 1, solveDay03Part1)
	registry.Register(2020, 3, 2, solveDay03Part2)
}

func parseDay03Grid(ctx context.Context, input string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	grid := make([]string, 0, len(lines))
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
			return nil, fmt.Errorf("y2020 day03: line %d width %d does not match expected width %d", i+1, len(line), width)
		}

		for j := 0; j < len(line); j++ {
			if line[j] != '.' && line[j] != '#' {
				return nil, fmt.Errorf("y2020 day03: line %d col %d invalid character %q", i+1, j+1, line[j])
			}
		}

		grid = append(grid, line)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2020 day03: empty input")
	}

	return grid, nil
}

func countDay03Trees(ctx context.Context, grid []string, right, down int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0, fmt.Errorf("y2020 day03: empty grid")
	}
	if right < 0 || down <= 0 {
		return 0, fmt.Errorf("y2020 day03: invalid slope right=%d down=%d", right, down)
	}

	width := len(grid[0])
	col := 0
	trees := 0

	for step, row := 0, down; row < len(grid); step, row = step+1, row+down {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		col = (col + right) % width
		if grid[row][col] == '#' {
			trees++
		}
	}

	return trees, nil
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay03Grid(ctx, input)
	if err != nil {
		return "", err
	}

	trees, err := countDay03Trees(ctx, grid, 3, 1)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(trees), nil
}

func solveDay03Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay03Grid(ctx, input)
	if err != nil {
		return "", err
	}

	slopes := [][2]int{
		{1, 1},
		{3, 1},
		{5, 1},
		{7, 1},
		{1, 2},
	}

	product := int64(1)
	for _, slope := range slopes {
		trees, err := countDay03Trees(ctx, grid, slope[0], slope[1])
		if err != nil {
			return "", err
		}
		product *= int64(trees)
	}

	return strconv.FormatInt(product, 10), nil
}
