package y2024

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
	registry.Register(2024, 16, 1, solveDay16Part1)
	registry.Register(2024, 16, 2, solveDay16Part2)
}

const (
	day16North = 0
	day16East  = 1
	day16South = 2
	day16West  = 3

	day16StepCost = 1
	day16TurnCost = 1000
)

var (
	day16DR = [4]int{-1, 0, 1, 0}
	day16DC = [4]int{0, 1, 0, -1}
)

type day16Maze struct {
	grid   [][]byte
	rows   int
	cols   int
	startR int
	startC int
	endR   int
	endC   int
}

type day16State struct {
	cost int64
	r    int
	c    int
	dir  int
}

type day16MinHeap []day16State

func (h day16MinHeap) Len() int           { return len(h) }
func (h day16MinHeap) Less(i, j int) bool { return h[i].cost < h[j].cost }
func (h day16MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *day16MinHeap) Push(x any)        { *h = append(*h, x.(day16State)) }
func (h *day16MinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// parseDay16Input parses and validates the maze grid, start tile, and end tile.
func parseDay16Input(ctx context.Context, input string) (*day16Maze, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	startIdx := 0
	for startIdx < len(lines) && strings.TrimSpace(lines[startIdx]) == "" {
		startIdx++
	}
	endIdx := len(lines)
	for endIdx > startIdx && strings.TrimSpace(lines[endIdx-1]) == "" {
		endIdx--
	}
	if startIdx >= endIdx {
		return nil, fmt.Errorf("y2024 day16: empty input")
	}

	grid := make([][]byte, 0, endIdx-startIdx)
	cols := -1
	startCount, endCount := 0, 0
	startR, startC := -1, -1
	endR, endC := -1, -1

	for i := startIdx; i < endIdx; i++ {
		if (i-startIdx)&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			return nil, fmt.Errorf("y2024 day16: unexpected blank line at row %d", len(grid)+1)
		}

		if cols == -1 {
			cols = len(trimmed)
		} else if len(trimmed) != cols {
			return nil, fmt.Errorf("y2024 day16: row %d has width %d, expected %d", len(grid)+1, len(trimmed), cols)
		}

		row := []byte(trimmed)
		r := len(grid)
		for c, ch := range row {
			switch ch {
			case '#', '.':
			case 'S':
				startCount++
				startR, startC = r, c
			case 'E':
				endCount++
				endR, endC = r, c
			default:
				return nil, fmt.Errorf("y2024 day16: invalid grid character %q at (%d, %d)", ch, r, c)
			}
		}
		grid = append(grid, row)
	}

	if startCount != 1 {
		return nil, fmt.Errorf("y2024 day16: expected 1 start tile 'S', got %d", startCount)
	}
	if endCount != 1 {
		return nil, fmt.Errorf("y2024 day16: expected 1 end tile 'E', got %d", endCount)
	}

	return &day16Maze{
		grid:   grid,
		rows:   len(grid),
		cols:   cols,
		startR: startR,
		startC: startC,
		endR:   endR,
		endC:   endC,
	}, nil
}

func (m *day16Maze) stateIdx(r, c, dir int) int {
	return ((r*m.cols + c) << 2) | dir
}

// shortestDistances computes the minimum score to reach 'E' from 'S' facing East
// along with the shortest distance table for all settled (row, col, dir) states up to bestCost.
func (m *day16Maze) shortestDistances(ctx context.Context) (int64, []int64, error) {
	totalStates := m.rows * m.cols * 4
	dist := make([]int64, totalStates)
	for i := range dist {
		dist[i] = math.MaxInt64
	}

	startIdx := m.stateIdx(m.startR, m.startC, day16East)
	dist[startIdx] = 0

	pq := &day16MinHeap{{cost: 0, r: m.startR, c: m.startC, dir: day16East}}
	heap.Init(pq)

	bestCost := int64(math.MaxInt64)
	pops := 0
	for pq.Len() > 0 {
		if pops&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, nil, err
			}
		}
		pops++

		cur := heap.Pop(pq).(day16State)
		if cur.cost > bestCost {
			break
		}
		curIdx := m.stateIdx(cur.r, cur.c, cur.dir)
		if cur.cost > dist[curIdx] {
			continue
		}
		if cur.r == m.endR && cur.c == m.endC {
			if cur.cost < bestCost {
				bestCost = cur.cost
			}
			continue
		}

		// Step forward in current direction.
		nr := cur.r + day16DR[cur.dir]
		nc := cur.c + day16DC[cur.dir]
		if nr >= 0 && nr < m.rows && nc >= 0 && nc < m.cols && m.grid[nr][nc] != '#' {
			nextCost := cur.cost + day16StepCost
			nextIdx := m.stateIdx(nr, nc, cur.dir)
			if nextCost < dist[nextIdx] {
				dist[nextIdx] = nextCost
				heap.Push(pq, day16State{cost: nextCost, r: nr, c: nc, dir: cur.dir})
			}
		}

		// Rotate 90 degrees clockwise or counterclockwise.
		for _, nextDir := range [2]int{(cur.dir + 1) & 3, (cur.dir + 3) & 3} {
			nextCost := cur.cost + day16TurnCost
			nextIdx := m.stateIdx(cur.r, cur.c, nextDir)
			if nextCost < dist[nextIdx] {
				dist[nextIdx] = nextCost
				heap.Push(pq, day16State{cost: nextCost, r: cur.r, c: cur.c, dir: nextDir})
			}
		}
	}

	if bestCost == math.MaxInt64 {
		return 0, nil, fmt.Errorf("y2024 day16: no path from S to E")
	}

	return bestCost, dist, nil
}

// minScorePart1 computes the lowest score to reach 'E' from 'S' facing East.
func (m *day16Maze) minScorePart1(ctx context.Context) (int64, error) {
	bestCost, _, err := m.shortestDistances(ctx)
	return bestCost, err
}

// bestPathTilesPart2 counts unique tiles belonging to at least one minimum-score path from 'S' to 'E'.
func (m *day16Maze) bestPathTilesPart2(ctx context.Context) (int, error) {
	bestCost, dist, err := m.shortestDistances(ctx)
	if err != nil {
		return 0, err
	}

	type posDir struct {
		r, c, dir int
	}

	visited := make([]bool, m.rows*m.cols*4)
	onBestTile := make([]bool, m.rows*m.cols)
	queue := make([]posDir, 0, 16)

	for dir := 0; dir < 4; dir++ {
		endIdx := m.stateIdx(m.endR, m.endC, dir)
		if dist[endIdx] == bestCost {
			visited[endIdx] = true
			queue = append(queue, posDir{r: m.endR, c: m.endC, dir: dir})
		}
	}

	iters := 0
	for head := 0; head < len(queue); head++ {
		if iters&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		iters++

		cur := queue[head]
		curIdx := m.stateIdx(cur.r, cur.c, cur.dir)
		curCost := dist[curIdx]
		onBestTile[cur.r*m.cols+cur.c] = true

		// Predecessor via forward step.
		pr := cur.r - day16DR[cur.dir]
		pc := cur.c - day16DC[cur.dir]
		if pr >= 0 && pr < m.rows && pc >= 0 && pc < m.cols && m.grid[pr][pc] != '#' && curCost >= day16StepCost {
			prevIdx := m.stateIdx(pr, pc, cur.dir)
			if dist[prevIdx] == curCost-day16StepCost && !visited[prevIdx] {
				visited[prevIdx] = true
				queue = append(queue, posDir{r: pr, c: pc, dir: cur.dir})
			}
		}

		// Predecessors via 90-degree rotation.
		for _, prevDir := range [2]int{(cur.dir + 1) & 3, (cur.dir + 3) & 3} {
			if curCost >= day16TurnCost {
				prevIdx := m.stateIdx(cur.r, cur.c, prevDir)
				if dist[prevIdx] == curCost-day16TurnCost && !visited[prevIdx] {
					visited[prevIdx] = true
					queue = append(queue, posDir{r: cur.r, c: cur.c, dir: prevDir})
				}
			}
		}
	}

	count := 0
	for _, ok := range onBestTile {
		if ok {
			count++
		}
	}
	return count, nil
}

func solveDay16Part1(ctx context.Context, input string) (string, error) {
	maze, err := parseDay16Input(ctx, input)
	if err != nil {
		return "", err
	}
	score, err := maze.minScorePart1(ctx)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(score, 10), nil
}

func solveDay16Part2(ctx context.Context, input string) (string, error) {
	maze, err := parseDay16Input(ctx, input)
	if err != nil {
		return "", err
	}
	count, err := maze.bestPathTilesPart2(ctx)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(count), nil
}
