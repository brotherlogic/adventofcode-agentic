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
	registry.Register(2021, 9, 2, solveDay09Part2)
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

func solveDay09Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay09Grid(ctx, input)
	if err != nil {
		return "", err
	}

	rows := len(grid)
	cols := len(grid[0])
	visited := make([]bool, rows*cols)
	queue := make([]int, 0, 64)

	var top1, top2, top3 int64
	basinCount := 0

	for r := 0; r < rows; r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		for c := 0; c < cols; c++ {
			idx := r*cols + c
			if visited[idx] || grid[r][c] == 9 {
				continue
			}

			visited[idx] = true
			queue = append(queue[:0], idx)
			var size int64

			for head := 0; head < len(queue); head++ {
				if head&1023 == 0 {
					if err := ctx.Err(); err != nil {
						return "", err
					}
				}

				cur := queue[head]
				size++
				cr, cc := cur/cols, cur%cols

				if cr > 0 {
					nidx := (cr-1)*cols + cc
					if !visited[nidx] && grid[cr-1][cc] < 9 {
						visited[nidx] = true
						queue = append(queue, nidx)
					}
				}
				if cr+1 < rows {
					nidx := (cr+1)*cols + cc
					if !visited[nidx] && grid[cr+1][cc] < 9 {
						visited[nidx] = true
						queue = append(queue, nidx)
					}
				}
				if cc > 0 {
					nidx := cr*cols + (cc - 1)
					if !visited[nidx] && grid[cr][cc-1] < 9 {
						visited[nidx] = true
						queue = append(queue, nidx)
					}
				}
				if cc+1 < cols {
					nidx := cr*cols + (cc + 1)
					if !visited[nidx] && grid[cr][cc+1] < 9 {
						visited[nidx] = true
						queue = append(queue, nidx)
					}
				}
			}

			basinCount++
			if size >= top1 {
				top1, top2, top3 = size, top1, top2
			} else if size >= top2 {
				top2, top3 = size, top2
			} else if size > top3 {
				top3 = size
			}
		}
	}

	if basinCount < 3 {
		return "", fmt.Errorf("y2021 day09: expected at least 3 basins, got %d", basinCount)
	}

	return strconv.FormatInt(top1*top2*top3, 10), nil
}
