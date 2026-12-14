package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 10, 1, solveDay10Part1)
}

type day10Grid struct {
	rows       int
	cols       int
	heights    []int8
	trailheads []int
}

func parseDay10Grid(ctx context.Context, input string) (*day10Grid, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	rows := 0
	cols := 0
	heights := make([]int8, 0, len(input))
	var trailheads []int

	for i, raw := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		if rows == 0 {
			cols = len(line)
		} else if len(line) != cols {
			return nil, fmt.Errorf("y2024 day10: line %d: ragged row length %d, expected %d", i+1, len(line), cols)
		}

		for colIdx := 0; colIdx < len(line); colIdx++ {
			ch := line[colIdx]
			switch {
			case ch >= '0' && ch <= '9':
				h := int8(ch - '0')
				if h == 0 {
					trailheads = append(trailheads, len(heights))
				}
				heights = append(heights, h)
			case ch == '.':
				heights = append(heights, -1)
			default:
				return nil, fmt.Errorf("y2024 day10: line %d col %d: invalid map character %q", i+1, colIdx+1, ch)
			}
		}

		rows++
	}

	return &day10Grid{
		rows:       rows,
		cols:       cols,
		heights:    heights,
		trailheads: trailheads,
	}, nil
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	grid, err := parseDay10Grid(ctx, input)
	if err != nil {
		return "", err
	}
	if grid.rows == 0 || len(grid.trailheads) == 0 {
		return "0", nil
	}

	visited := make([]int, grid.rows*grid.cols)
	queue := make([]int, 0, 64)
	var total int64

	for tIdx, start := range grid.trailheads {
		if tIdx&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		gen := tIdx + 1
		visited[start] = gen
		queue = append(queue[:0], start)

		for head := 0; head < len(queue); head++ {
			idx := queue[head]
			curHeight := grid.heights[idx]
			if curHeight == 9 {
				total++
				continue
			}

			nextHeight := curHeight + 1
			r := idx / grid.cols
			c := idx % grid.cols

			if r > 0 {
				up := idx - grid.cols
				if grid.heights[up] == nextHeight && visited[up] != gen {
					visited[up] = gen
					queue = append(queue, up)
				}
			}
			if r+1 < grid.rows {
				down := idx + grid.cols
				if grid.heights[down] == nextHeight && visited[down] != gen {
					visited[down] = gen
					queue = append(queue, down)
				}
			}
			if c > 0 {
				left := idx - 1
				if grid.heights[left] == nextHeight && visited[left] != gen {
					visited[left] = gen
					queue = append(queue, left)
				}
			}
			if c+1 < grid.cols {
				right := idx + 1
				if grid.heights[right] == nextHeight && visited[right] != gen {
					visited[right] = gen
					queue = append(queue, right)
				}
			}
		}
	}

	return strconv.FormatInt(total, 10), nil
}
