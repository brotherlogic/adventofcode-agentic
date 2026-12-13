package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 12, 1, solveDay12Part1)
	registry.Register(2022, 12, 2, solveDay12Part2)
}

type day12Grid struct {
	rows  int
	cols  int
	elev  []byte
	start int
	end   int
}

func solveDay12Part1(ctx context.Context, input string) (string, error) {
	grid, err := parseDay12Grid(ctx, input)
	if err != nil {
		return "", err
	}

	steps, err := day12ShortestPath(ctx, grid)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(steps), nil
}

func solveDay12Part2(ctx context.Context, input string) (string, error) {
	grid, err := parseDay12Grid(ctx, input)
	if err != nil {
		return "", err
	}

	starts := make([]int, 0, len(grid.elev))
	for i, e := range grid.elev {
		if e == 0 {
			starts = append(starts, i)
		}
	}

	steps, err := day12ShortestPathFrom(ctx, grid, starts)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(steps), nil
}

// parseDay12Grid parses a heightmap grid where 'S' has elevation 'a' (0) and 'E' has elevation 'z' (25).
func parseDay12Grid(ctx context.Context, input string) (day12Grid, error) {
	if err := ctx.Err(); err != nil {
		return day12Grid{}, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	trimmed := strings.Trim(normalized, "\n")
	if strings.TrimSpace(trimmed) == "" {
		return day12Grid{}, fmt.Errorf("y2022 day12: empty input")
	}

	lines := strings.Split(trimmed, "\n")
	rows := len(lines)
	cols := len(lines[0])
	if cols == 0 {
		return day12Grid{}, fmt.Errorf("y2022 day12: empty row at line 1")
	}

	elev := make([]byte, rows*cols)
	start := -1
	end := -1

	for r, line := range lines {
		if err := ctx.Err(); err != nil {
			return day12Grid{}, err
		}
		if len(line) != cols {
			return day12Grid{}, fmt.Errorf("y2022 day12: ragged row %d (got len %d, want %d)", r+1, len(line), cols)
		}

		rowOffset := r * cols
		for c := 0; c < cols; c++ {
			idx := rowOffset + c
			ch := line[c]
			switch {
			case ch >= 'a' && ch <= 'z':
				elev[idx] = ch - 'a'
			case ch == 'S':
				if start != -1 {
					return day12Grid{}, fmt.Errorf("y2022 day12: duplicate start 'S'")
				}
				start = idx
				elev[idx] = 0
			case ch == 'E':
				if end != -1 {
					return day12Grid{}, fmt.Errorf("y2022 day12: duplicate end 'E'")
				}
				end = idx
				elev[idx] = 25
			default:
				return day12Grid{}, fmt.Errorf("y2022 day12: invalid elevation character %q at (%d,%d)", ch, r, c)
			}
		}
	}

	if start == -1 {
		return day12Grid{}, fmt.Errorf("y2022 day12: missing start 'S'")
	}
	if end == -1 {
		return day12Grid{}, fmt.Errorf("y2022 day12: missing end 'E'")
	}

	return day12Grid{
		rows:  rows,
		cols:  cols,
		elev:  elev,
		start: start,
		end:   end,
	}, nil
}

// day12ShortestPath finds the minimum number of 4-directional steps from start to end
// where each step increases elevation by at most 1.
func day12ShortestPath(ctx context.Context, g day12Grid) (int, error) {
	return day12ShortestPathFrom(ctx, g, []int{g.start})
}

// day12ShortestPathFrom finds the minimum number of 4-directional steps from any start cell
// in starts to g.end where each step increases elevation by at most 1.
func day12ShortestPathFrom(ctx context.Context, g day12Grid, starts []int) (int, error) {
	total := g.rows * g.cols
	dist := make([]int, total)
	for i := range dist {
		dist[i] = -1
	}

	q := make([]int, 0, total)
	for _, s := range starts {
		if s == g.end {
			return 0, nil
		}
		if dist[s] == -1 {
			dist[s] = 0
			q = append(q, s)
		}
	}

	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for head := 0; head < len(q); head++ {
		if head&255 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		cur := q[head]
		r, c := cur/g.cols, cur%g.cols
		maxElev := g.elev[cur] + 1
		nextDist := dist[cur] + 1

		for _, d := range dirs {
			nr, nc := r+d[0], c+d[1]
			if nr < 0 || nr >= g.rows || nc < 0 || nc >= g.cols {
				continue
			}
			nIdx := nr*g.cols + nc
			if dist[nIdx] != -1 || g.elev[nIdx] > maxElev {
				continue
			}
			if nIdx == g.end {
				return nextDist, nil
			}
			dist[nIdx] = nextDist
			q = append(q, nIdx)
		}
	}

	return 0, fmt.Errorf("y2022 day12: no path to E")
}
