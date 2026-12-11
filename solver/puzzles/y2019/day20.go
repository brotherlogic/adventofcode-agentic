package y2019

import (
	"container/heap"
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 20, 1, solveDay20Part1)
	registry.Register(2019, 20, 2, solveDay20Part2)
}

type day20Point struct {
	r int
	c int
}

type day20Warp struct {
	dest  day20Point
	delta int // -1 for outer portal, +1 for inner portal
}

type day20Maze struct {
	grid  []string
	rows  int
	cols  int
	start day20Point
	goal  day20Point
	warps map[day20Point]day20Warp
}

func day20Cell(grid []string, r, c int) byte {
	if r < 0 || r >= len(grid) || c < 0 || c >= len(grid[r]) {
		return ' '
	}
	return grid[r][c]
}

func isDay20Upper(b byte) bool {
	return b >= 'A' && b <= 'Z'
}

func parseDay20Maze(input string) (day20Maze, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	startIdx := 0
	for startIdx < len(lines) && strings.TrimSpace(lines[startIdx]) == "" {
		startIdx++
	}
	endIdx := len(lines)
	for endIdx > startIdx && strings.TrimSpace(lines[endIdx-1]) == "" {
		endIdx--
	}

	grid := lines[startIdx:endIdx]
	if len(grid) == 0 {
		return day20Maze{}, fmt.Errorf("y2019 day20: empty input")
	}

	cols := 0
	for _, row := range grid {
		if len(row) > cols {
			cols = len(row)
		}
	}

	portals := make(map[string][]day20Point)
	addPortal := func(label string, p day20Point) {
		portals[label] = append(portals[label], p)
	}

	rows := len(grid)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			ch := day20Cell(grid, r, c)
			if !isDay20Upper(ch) {
				continue
			}

			if next := day20Cell(grid, r, c+1); isDay20Upper(next) {
				label := string([]byte{ch, next})
				if day20Cell(grid, r, c-1) == '.' {
					addPortal(label, day20Point{r: r, c: c - 1})
				}
				if day20Cell(grid, r, c+2) == '.' {
					addPortal(label, day20Point{r: r, c: c + 2})
				}
			}

			if below := day20Cell(grid, r+1, c); isDay20Upper(below) {
				label := string([]byte{ch, below})
				if day20Cell(grid, r-1, c) == '.' {
					addPortal(label, day20Point{r: r - 1, c: c})
				}
				if day20Cell(grid, r+2, c) == '.' {
					addPortal(label, day20Point{r: r + 2, c: c})
				}
			}
		}
	}

	aa, ok := portals["AA"]
	if !ok || len(aa) != 1 {
		return day20Maze{}, fmt.Errorf("y2019 day20: expected exactly 1 AA portal, got %d", len(aa))
	}
	zz, ok := portals["ZZ"]
	if !ok || len(zz) != 1 {
		return day20Maze{}, fmt.Errorf("y2019 day20: expected exactly 1 ZZ portal, got %d", len(zz))
	}

	warps := make(map[day20Point]day20Warp, len(portals)*2)
	minR, maxR := rows, -1
	minC, maxC := cols, -1
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			ch := day20Cell(grid, r, c)
			if ch != '#' && ch != '.' {
				continue
			}
			if r < minR {
				minR = r
			}
			if r > maxR {
				maxR = r
			}
			if c < minC {
				minC = c
			}
			if c > maxC {
				maxC = c
			}
		}
	}
	isOuter := func(p day20Point) bool {
		return p.r == minR || p.r == maxR || p.c == minC || p.c == maxC
	}
	warpDelta := func(p day20Point) int {
		if isOuter(p) {
			return -1
		}
		return 1
	}

	for label, pts := range portals {
		if label == "AA" || label == "ZZ" {
			continue
		}
		if len(pts) != 2 {
			return day20Maze{}, fmt.Errorf("y2019 day20: portal %q expected 2 endpoints, got %d", label, len(pts))
		}
		if _, exists := warps[pts[0]]; exists {
			return day20Maze{}, fmt.Errorf("y2019 day20: duplicate warp at %+v", pts[0])
		}
		if _, exists := warps[pts[1]]; exists {
			return day20Maze{}, fmt.Errorf("y2019 day20: duplicate warp at %+v", pts[1])
		}
		warps[pts[0]] = day20Warp{dest: pts[1], delta: warpDelta(pts[0])}
		warps[pts[1]] = day20Warp{dest: pts[0], delta: warpDelta(pts[1])}
	}

	return day20Maze{
		grid:  grid,
		rows:  rows,
		cols:  cols,
		start: aa[0],
		goal:  zz[0],
		warps: warps,
	}, nil
}

func solveDay20Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	maze, err := parseDay20Maze(input)
	if err != nil {
		return "", err
	}
	if maze.start == maze.goal {
		return "0", nil
	}

	type bfsNode struct {
		p    day20Point
		dist int
	}

	visited := make([]bool, maze.rows*maze.cols)
	visited[maze.start.r*maze.cols+maze.start.c] = true
	queue := []bfsNode{{p: maze.start, dist: 0}}

	dirs := [4]day20Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		cur := queue[head]
		nextDist := cur.dist + 1

		for _, d := range dirs {
			nr, nc := cur.p.r+d.r, cur.p.c+d.c
			if day20Cell(maze.grid, nr, nc) != '.' {
				continue
			}
			idx := nr*maze.cols + nc
			if visited[idx] {
				continue
			}
			np := day20Point{r: nr, c: nc}
			if np == maze.goal {
				return strconv.Itoa(nextDist), nil
			}
			visited[idx] = true
			queue = append(queue, bfsNode{p: np, dist: nextDist})
		}

		if warp, ok := maze.warps[cur.p]; ok {
			dest := warp.dest
			idx := dest.r*maze.cols + dest.c
			if !visited[idx] {
				if dest == maze.goal {
					return strconv.Itoa(nextDist), nil
				}
				visited[idx] = true
				queue = append(queue, bfsNode{p: dest, dist: nextDist})
			}
		}
	}

	return "", fmt.Errorf("y2019 day20: no path from AA to ZZ")
}

type day20Edge struct {
	to   int
	dist int
}

type day20State struct {
	node  int
	level int
	dist  int
}

type day20MinHeap []day20State

func (h day20MinHeap) Len() int           { return len(h) }
func (h day20MinHeap) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h day20MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *day20MinHeap) Push(x any)        { *h = append(*h, x.(day20State)) }
func (h *day20MinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func solveDay20Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	maze, err := parseDay20Maze(input)
	if err != nil {
		return "", err
	}
	if maze.start == maze.goal {
		return "0", nil
	}

	const (
		startID = 0
		goalID  = 1
	)

	nodes := []day20Point{maze.start, maze.goal}
	pointToID := map[day20Point]int{
		maze.start: startID,
		maze.goal:  goalID,
	}

	warpPoints := make([]day20Point, 0, len(maze.warps))
	for p := range maze.warps {
		warpPoints = append(warpPoints, p)
	}
	sort.Slice(warpPoints, func(i, j int) bool {
		if warpPoints[i].r != warpPoints[j].r {
			return warpPoints[i].r < warpPoints[j].r
		}
		return warpPoints[i].c < warpPoints[j].c
	})
	for _, p := range warpPoints {
		if _, exists := pointToID[p]; !exists {
			pointToID[p] = len(nodes)
			nodes = append(nodes, p)
		}
	}

	numNodes := len(nodes)
	warpTo := make([]int, numNodes)
	warpDelta := make([]int, numNodes)
	for i := range warpTo {
		warpTo[i] = -1
	}

	innerCount, outerCount := 0, 0
	for p, w := range maze.warps {
		id := pointToID[p]
		warpTo[id] = pointToID[w.dest]
		warpDelta[id] = w.delta
		if w.delta > 0 {
			innerCount++
		} else if w.delta < 0 {
			outerCount++
		}
	}

	// Any shortest path from (AA, 0) to (ZZ, 0) cannot exceed innerCount*outerCount
	// depth without creating nested excursions with identical (entry, exit) portal pairs.
	maxLevel := innerCount * outerCount

	type bfsNode struct {
		p    day20Point
		dist int
	}
	dirs := [4]day20Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	adj := make([][]day20Edge, numNodes)
	visited := make([]bool, maze.rows*maze.cols)

	for u, startPt := range nodes {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		clear(visited)
		visited[startPt.r*maze.cols+startPt.c] = true
		queue := []bfsNode{{p: startPt, dist: 0}}

		for head := 0; head < len(queue); head++ {
			if head&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			cur := queue[head]
			nextDist := cur.dist + 1

			for _, d := range dirs {
				nr, nc := cur.p.r+d.r, cur.p.c+d.c
				if day20Cell(maze.grid, nr, nc) != '.' {
					continue
				}
				idx := nr*maze.cols + nc
				if visited[idx] {
					continue
				}
				visited[idx] = true
				np := day20Point{r: nr, c: nc}
				if v, ok := pointToID[np]; ok && v != u {
					adj[u] = append(adj[u], day20Edge{to: v, dist: nextDist})
				}
				queue = append(queue, bfsNode{p: np, dist: nextDist})
			}
		}
	}

	var distByLevel [][]int
	ensureLevel := func(lvl int) {
		for len(distByLevel) <= lvl {
			row := make([]int, numNodes)
			for i := range row {
				row[i] = math.MaxInt
			}
			distByLevel = append(distByLevel, row)
		}
	}

	ensureLevel(0)
	distByLevel[0][startID] = 0

	pq := &day20MinHeap{{node: startID, level: 0, dist: 0}}
	heap.Init(pq)

	for pops := 0; pq.Len() > 0; pops++ {
		if pops&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		cur := heap.Pop(pq).(day20State)
		if cur.dist != distByLevel[cur.level][cur.node] {
			continue
		}
		if cur.node == goalID && cur.level == 0 {
			return strconv.Itoa(cur.dist), nil
		}

		for _, e := range adj[cur.node] {
			if e.to == goalID && cur.level == 0 {
				nd := cur.dist + e.dist
				if nd < distByLevel[0][goalID] {
					distByLevel[0][goalID] = nd
					heap.Push(pq, day20State{node: goalID, level: 0, dist: nd})
				}
			}
			if warpTo[e.to] != -1 {
				nextLevel := cur.level + warpDelta[e.to]
				if nextLevel < 0 || nextLevel > maxLevel {
					continue
				}
				nextNode := warpTo[e.to]
				nd := cur.dist + e.dist + 1
				ensureLevel(nextLevel)
				if nd < distByLevel[nextLevel][nextNode] {
					distByLevel[nextLevel][nextNode] = nd
					heap.Push(pq, day20State{node: nextNode, level: nextLevel, dist: nd})
				}
			}
		}
	}

	return "", fmt.Errorf("y2019 day20: no recursive path from AA to ZZ")
}
