package y2023

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 17, 1, solveDay17Part1)
	registry.Register(2023, 17, 2, solveDay17Part2)
}

type day17State struct {
	dist int
	r, c int
	axis int
}

type day17MinHeap []day17State

func (h *day17MinHeap) push(s day17State) {
	*h = append(*h, s)
	i := len(*h) - 1
	for i > 0 {
		p := (i - 1) / 2
		if (*h)[p].dist <= (*h)[i].dist {
			break
		}
		(*h)[p], (*h)[i] = (*h)[i], (*h)[p]
		i = p
	}
}

func (h *day17MinHeap) pop() day17State {
	top := (*h)[0]
	last := len(*h) - 1
	(*h)[0] = (*h)[last]
	*h = (*h)[:last]

	n := len(*h)
	i := 0
	for {
		left := 2*i + 1
		if left >= n {
			break
		}
		smallest := left
		right := left + 1
		if right < n && (*h)[right].dist < (*h)[smallest].dist {
			smallest = right
		}
		if (*h)[i].dist <= (*h)[smallest].dist {
			break
		}
		(*h)[i], (*h)[smallest] = (*h)[smallest], (*h)[i]
		i = smallest
	}

	return top
}

func solveDay17Part1(ctx context.Context, input string) (string, error) {
	grid, err := parseDay17Grid(ctx, input)
	if err != nil {
		return "", err
	}

	loss, err := minHeatLossDay17(ctx, grid, 1, 3)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(loss), nil
}

func solveDay17Part2(ctx context.Context, input string) (string, error) {
	grid, err := parseDay17Grid(ctx, input)
	if err != nil {
		return "", err
	}

	loss, err := minHeatLossDay17(ctx, grid, 4, 10)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(loss), nil
}

func parseDay17Grid(ctx context.Context, input string) ([][]uint8, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	grid := make([][]uint8, 0, len(rawLines))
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
			return nil, fmt.Errorf("y2023 day17: ragged grid row %d (got %d, want %d)",
				len(grid)+1, len(line), width)
		}

		row := make([]uint8, width)
		for c := 0; c < width; c++ {
			ch := line[c]
			if ch < '0' || ch > '9' {
				return nil, fmt.Errorf("y2023 day17: invalid heat loss digit %q at (%d,%d)",
					ch, len(grid), c)
			}
			row[c] = ch - '0'
		}
		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2023 day17: empty input")
	}

	return grid, nil
}

// minHeatLossDay17 finds the minimum heat loss from (0,0) to (rows-1,cols-1)
// moving [minStep, maxStep] blocks in one direction before turning 90 degrees.
// State axis 0 indicates arrival along a horizontal move (next move is vertical);
// axis 1 indicates arrival along a vertical move (next move is horizontal).
func minHeatLossDay17(ctx context.Context, grid [][]uint8, minStep, maxStep int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	rows := len(grid)
	cols := len(grid[0])
	if rows == 1 && cols == 1 {
		return 0, nil
	}

	dist := make([]int, rows*cols*2)
	for i := range dist {
		dist[i] = math.MaxInt
	}
	dist[0] = 0
	dist[1] = 0

	pq := make(day17MinHeap, 0, rows+cols)
	pq.push(day17State{dist: 0, r: 0, c: 0, axis: 0})
	pq.push(day17State{dist: 0, r: 0, c: 0, axis: 1})

	pops := 0
	for len(pq) > 0 {
		if pops&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		pops++

		cur := pq.pop()
		curIdx := (cur.r*cols+cur.c)*2 + cur.axis
		if cur.dist > dist[curIdx] {
			continue
		}
		if cur.r == rows-1 && cur.c == cols-1 {
			return cur.dist, nil
		}

		nextAxis := 1 - cur.axis
		for _, sign := range [2]int{-1, 1} {
			dr, dc := 0, 0
			if nextAxis == 0 {
				dc = sign
			} else {
				dr = sign
			}

			cost := cur.dist
			nr, nc := cur.r, cur.c
			for k := 1; k <= maxStep; k++ {
				nr += dr
				nc += dc
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
					break
				}
				cost += int(grid[nr][nc])
				if k < minStep {
					continue
				}
				nextIdx := (nr*cols+nc)*2 + nextAxis
				if cost < dist[nextIdx] {
					dist[nextIdx] = cost
					pq.push(day17State{dist: cost, r: nr, c: nc, axis: nextAxis})
				}
			}
		}
	}

	return 0, fmt.Errorf("y2023 day17: no valid path from (0,0) to (%d,%d)", rows-1, cols-1)
}
