package y2021

import (
	"container/heap"
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 15, 1, solveDay15Part1)
	registry.Register(2021, 15, 2, solveDay15Part2)
}

func parseDay15Grid(ctx context.Context, input string) ([][]uint8, error) {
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
			return nil, fmt.Errorf("y2021 day15: line %d expected width %d, got %d", i+1, cols, len(line))
		}

		row := make([]uint8, cols)
		for c := 0; c < cols; c++ {
			ch := line[c]
			if ch < '0' || ch > '9' {
				return nil, fmt.Errorf("y2021 day15: line %d col %d invalid risk %q", i+1, c+1, ch)
			}
			row[c] = ch - '0'
		}

		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2021 day15: empty input")
	}

	return grid, nil
}

type day15Node struct {
	risk int64
	idx  int
}

type day15Heap []day15Node

func (h day15Heap) Len() int           { return len(h) }
func (h day15Heap) Less(i, j int) bool { return h[i].risk < h[j].risk }
func (h day15Heap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *day15Heap) Push(x any) {
	*h = append(*h, x.(day15Node))
}

func (h *day15Heap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func day15LowestRisk(ctx context.Context, grid [][]uint8) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	rows := len(grid)
	cols := len(grid[0])
	total := rows * cols
	target := total - 1
	if target == 0 {
		return 0, nil
	}

	dist := make([]int64, total)
	for i := range dist {
		dist[i] = math.MaxInt64
	}
	dist[0] = 0

	h := day15Heap{{risk: 0, idx: 0}}
	heap.Init(&h)

	pops := 0
	for h.Len() > 0 {
		if pops&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		pops++

		cur := heap.Pop(&h).(day15Node)
		if cur.risk > dist[cur.idx] {
			continue
		}
		if cur.idx == target {
			return cur.risk, nil
		}

		r, c := cur.idx/cols, cur.idx%cols
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			nr, nc := r+d[0], c+d[1]
			if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
				continue
			}
			nidx := nr*cols + nc
			nrisk := cur.risk + int64(grid[nr][nc])
			if nrisk < dist[nidx] {
				dist[nidx] = nrisk
				heap.Push(&h, day15Node{risk: nrisk, idx: nidx})
			}
		}
	}

	return 0, fmt.Errorf("y2021 day15: target unreachable")
}

func solveDay15Part1(ctx context.Context, input string) (string, error) {
	grid, err := parseDay15Grid(ctx, input)
	if err != nil {
		return "", err
	}

	risk, err := day15LowestRisk(ctx, grid)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(risk, 10), nil
}

func expandDay15Grid(ctx context.Context, base [][]uint8, scale int) ([][]uint8, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(base) == 0 || len(base[0]) == 0 || scale <= 0 {
		return nil, fmt.Errorf("y2021 day15: invalid grid expansion parameters")
	}

	baseRows := len(base)
	baseCols := len(base[0])
	expanded := make([][]uint8, baseRows*scale)

	for tr := 0; tr < scale; tr++ {
		for r := 0; r < baseRows; r++ {
			outR := tr*baseRows + r
			if outR&63 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}

			row := make([]uint8, baseCols*scale)
			for tc := 0; tc < scale; tc++ {
				inc := tr + tc
				offset := tc * baseCols
				for c := 0; c < baseCols; c++ {
					val := int(base[r][c]) + inc
					if val > 9 {
						val = ((val - 1) % 9) + 1
					}
					row[offset+c] = uint8(val)
				}
			}
			expanded[outR] = row
		}
	}

	return expanded, nil
}

func solveDay15Part2(ctx context.Context, input string) (string, error) {
	grid, err := parseDay15Grid(ctx, input)
	if err != nil {
		return "", err
	}

	expanded, err := expandDay15Grid(ctx, grid, 5)
	if err != nil {
		return "", err
	}

	risk, err := day15LowestRisk(ctx, expanded)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(risk, 10), nil
}
