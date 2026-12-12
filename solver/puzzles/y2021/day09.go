package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 9, 1, solveDay09Part1)
}

func parseDay09Grid(ctx context.Context, input string) ([][]uint8, error) {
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
			return nil, fmt.Errorf("y2021 day09: line %d expected width %d, got %d", i+1, cols, len(line))
		}

		row := make([]uint8, cols)
		for c := 0; c < cols; c++ {
			ch := line[c]
			if ch < '0' || ch > '9' {
				return nil, fmt.Errorf("y2021 day09: line %d col %d invalid height %q", i+1, c+1, ch)
			}
			row[c] = ch - '0'
		}

		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2021 day09: empty input")
	}

	return grid, nil
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay09Grid(ctx, input)
	if err != nil {
		return "", err
	}

	rows := len(grid)
	cols := len(grid[0])
	var riskSum int64

	for r := 0; r < rows; r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		for c := 0; c < cols; c++ {
			h := grid[r][c]
			if (r > 0 && grid[r-1][c] <= h) ||
				(r+1 < rows && grid[r+1][c] <= h) ||
				(c > 0 && grid[r][c-1] <= h) ||
				(c+1 < cols && grid[r][c+1] <= h) {
				continue
			}
			riskSum += int64(h) + 1
		}
	}

	return strconv.FormatInt(riskSum, 10), nil
}
