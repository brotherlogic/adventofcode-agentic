package y2016

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 24, 1, solveDay24Part1)
	registry.Register(2016, 24, 2, solveDay24Part2)
}

func parseDay24Grid(input string) ([][]byte, [][2]int, error) {
	rawLines := strings.Split(input, "\n")
	grid := make([][]byte, 0, len(rawLines))
	var width int

	var digitCoords [10][2]int
	var digitSeen [10]bool

	for _, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		if width == 0 {
			width = len(line)
		} else if len(line) != width {
			return nil, nil, fmt.Errorf("y2016 day24: ragged grid row %d has width %d, expected %d", len(grid), len(line), width)
		}

		rowIdx := len(grid)
		row := []byte(line)
		for colIdx, ch := range row {
			switch {
			case ch == '#', ch == '.':
			case ch >= '0' && ch <= '9':
				d := int(ch - '0')
				if digitSeen[d] {
					return nil, nil, fmt.Errorf("y2016 day24: duplicate location %q", ch)
				}
				digitSeen[d] = true
				digitCoords[d] = [2]int{rowIdx, colIdx}
			default:
				return nil, nil, fmt.Errorf("y2016 day24: invalid grid character %q at (%d,%d)", ch, rowIdx, colIdx)
			}
		}
		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, nil, fmt.Errorf("y2016 day24: empty grid")
	}
	if !digitSeen[0] {
		return nil, nil, fmt.Errorf("y2016 day24: missing start location '0'")
	}

	points := make([][2]int, 0, 10)
	for d := range 10 {
		if digitSeen[d] {
			points = append(points, digitCoords[d])
		}
	}

	return grid, points, nil
}

func day24PairwiseDistances(ctx context.Context, grid [][]byte, points [][2]int) ([][]int, error) {
	n := len(points)
	dist := make([][]int, n)
	for i := range n {
		dist[i] = make([]int, n)
		for j := range n {
			if i != j {
				dist[i][j] = -1
			}
		}
	}

	if n <= 1 {
		return dist, nil
	}

	var digitToIdx [10]int
	for i := range digitToIdx {
		digitToIdx[i] = -1
	}
	for idx, pt := range points {
		d := grid[pt[0]][pt[1]] - '0'
		digitToIdx[d] = idx
	}

	rows := len(grid)
	cols := len(grid[0])
	visited := make([]bool, rows*cols)

	type bfsNode struct {
		r, c, d int
	}
	queue := make([]bfsNode, 0, rows*cols)
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for i := 0; i < n-1; i++ {
		clear(visited)
		queue = queue[:0]

		start := points[i]
		visited[start[0]*cols+start[1]] = true
		queue = append(queue, bfsNode{r: start[0], c: start[1], d: 0})

		remaining := n - 1 - i
		pops := 0
		for head := 0; head < len(queue) && remaining > 0; head++ {
			if pops&0xFFF == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			pops++

			cur := queue[head]
			for _, dir := range dirs {
				nr, nc := cur.r+dir[0], cur.c+dir[1]
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
					continue
				}
				if grid[nr][nc] == '#' {
					continue
				}
				flat := nr*cols + nc
				if visited[flat] {
					continue
				}
				visited[flat] = true
				nd := cur.d + 1

				if ch := grid[nr][nc]; ch >= '0' && ch <= '9' {
					j := digitToIdx[ch-'0']
					if j > i && dist[i][j] < 0 {
						dist[i][j] = nd
						dist[j][i] = nd
						remaining--
						if remaining == 0 {
							break
						}
					}
				}
				queue = append(queue, bfsNode{r: nr, c: nc, d: nd})
			}
		}

		if i == 0 {
			for j := 1; j < n; j++ {
				if dist[0][j] < 0 {
					return nil, fmt.Errorf("y2016 day24: point index %d is unreachable from '0'", j)
				}
			}
		}
	}

	return dist, nil
}

func day24ShortestTour(ctx context.Context, dist [][]int, returnToStart bool) (int, error) {
	n := len(dist)
	if n <= 1 {
		return 0, nil
	}

	const inf = math.MaxInt / 4
	totalMasks := 1 << n
	dp := make([]int, totalMasks*n)
	for i := range dp {
		dp[i] = inf
	}
	dp[(1<<0)*n+0] = 0

	for mask := 1; mask < totalMasks; mask++ {
		if mask&1 == 0 {
			continue
		}
		if mask&0x3FF == 1 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		base := mask * n
		for u := 0; u < n; u++ {
			cur := dp[base+u]
			if cur >= inf {
				continue
			}
			for v := 1; v < n; v++ {
				if mask&(1<<v) != 0 || dist[u][v] < 0 {
					continue
				}
				nextMask := mask | (1 << v)
				cand := cur + dist[u][v]
				if cand < dp[nextMask*n+v] {
					dp[nextMask*n+v] = cand
				}
			}
		}
	}

	fullMask := totalMasks - 1
	best := inf
	for u := 1; u < n; u++ {
		cost := dp[fullMask*n+u]
		if cost >= inf {
			continue
		}
		if returnToStart {
			if dist[u][0] < 0 {
				continue
			}
			cost += dist[u][0]
		}
		if cost < best {
			best = cost
		}
	}

	if best >= inf {
		return 0, fmt.Errorf("y2016 day24: no valid tour found")
	}

	return best, nil
}

func solveDay24(ctx context.Context, input string, returnToStart bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, points, err := parseDay24Grid(input)
	if err != nil {
		return "", err
	}

	dist, err := day24PairwiseDistances(ctx, grid, points)
	if err != nil {
		return "", err
	}

	ans, err := day24ShortestTour(ctx, dist, returnToStart)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(ans), nil
}

func solveDay24Part1(ctx context.Context, input string) (string, error) {
	return solveDay24(ctx, input, false)
}

func solveDay24Part2(ctx context.Context, input string) (string, error) {
	return solveDay24(ctx, input, true)
}
