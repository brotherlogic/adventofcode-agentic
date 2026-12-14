package y2023

import (
	"context"
	"fmt"
	"math/bits"
	"sort"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 23, 1, solveDay23Part1)
	registry.Register(2023, 23, 2, solveDay23Part2)
}

type day23Grid struct {
	rows     int
	cols     int
	cells    []byte
	startIdx int
	endIdx   int
}

type day23Edge struct {
	to     int
	weight int
}

// solveDay23Part1 parses the trail map and returns the length (in steps) of the
// longest simple hike from the top-row path tile to the bottom-row path tile
// while obeying one-way downhill slopes.
func solveDay23Part1(ctx context.Context, input string) (string, error) {
	g, err := parseDay23Input(ctx, input)
	if err != nil {
		return "", err
	}

	adj, startNode, endNode, err := buildDay23Graph(ctx, g, false)
	if err != nil {
		return "", err
	}

	longest, err := findDay23LongestPath(ctx, adj, startNode, endNode)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(longest), nil
}

// solveDay23Part2 parses the trail map and returns the length (in steps) of the
// longest simple hike from the top-row path tile to the bottom-row path tile
// when all slopes are treated as normal bidirectional paths.
func solveDay23Part2(ctx context.Context, input string) (string, error) {
	g, err := parseDay23Input(ctx, input)
	if err != nil {
		return "", err
	}

	adj, startNode, endNode, err := buildDay23Graph(ctx, g, true)
	if err != nil {
		return "", err
	}

	longest, err := findDay23UndirectedLongestPath(ctx, adj, startNode, endNode)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(longest), nil
}

func parseDay23Input(ctx context.Context, input string) (day23Grid, error) {
	if err := ctx.Err(); err != nil {
		return day23Grid{}, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	var rows int
	var cols int
	var cells []byte

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day23Grid{}, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if rows == 0 {
			cols = len(line)
			if cols == 0 {
				return day23Grid{}, fmt.Errorf("y2023 day23: line %d: empty row", i+1)
			}
		} else if len(line) != cols {
			return day23Grid{}, fmt.Errorf("y2023 day23: line %d: expected width %d, got %d", i+1, cols, len(line))
		}

		for c := 0; c < cols; c++ {
			ch := line[c]
			switch ch {
			case '.', '#', '^', '>', 'v', '<':
				cells = append(cells, ch)
			default:
				return day23Grid{}, fmt.Errorf("y2023 day23: line %d col %d: invalid tile %q", i+1, c+1, ch)
			}
		}
		rows++
	}

	if rows == 0 {
		return day23Grid{}, fmt.Errorf("y2023 day23: empty input")
	}

	startIdx := -1
	for c := 0; c < cols; c++ {
		if cells[c] == '.' {
			if startIdx != -1 {
				return day23Grid{}, fmt.Errorf("y2023 day23: multiple start tiles in top row")
			}
			startIdx = c
		}
	}
	if startIdx == -1 {
		return day23Grid{}, fmt.Errorf("y2023 day23: missing start tile in top row")
	}

	endIdx := -1
	bottomOffset := (rows - 1) * cols
	for c := 0; c < cols; c++ {
		idx := bottomOffset + c
		if cells[idx] == '.' {
			if endIdx != -1 {
				return day23Grid{}, fmt.Errorf("y2023 day23: multiple end tiles in bottom row")
			}
			endIdx = idx
		}
	}
	if endIdx == -1 {
		return day23Grid{}, fmt.Errorf("y2023 day23: missing end tile in bottom row")
	}

	return day23Grid{
		rows:     rows,
		cols:     cols,
		cells:    cells,
		startIdx: startIdx,
		endIdx:   endIdx,
	}, nil
}

func day23OutNeighbors(g day23Grid, idx int, buf *[4]int) int {
	r := idx / g.cols
	c := idx % g.cols
	switch g.cells[idx] {
	case '^':
		if r > 0 && g.cells[idx-g.cols] != '#' {
			buf[0] = idx - g.cols
			return 1
		}
		return 0
	case 'v':
		if r+1 < g.rows && g.cells[idx+g.cols] != '#' {
			buf[0] = idx + g.cols
			return 1
		}
		return 0
	case '<':
		if c > 0 && g.cells[idx-1] != '#' {
			buf[0] = idx - 1
			return 1
		}
		return 0
	case '>':
		if c+1 < g.cols && g.cells[idx+1] != '#' {
			buf[0] = idx + 1
			return 1
		}
		return 0
	case '.':
		return day23UndirNeighbors(g, idx, buf)
	default:
		return 0
	}
}

func day23UndirNeighbors(g day23Grid, idx int, buf *[4]int) int {
	r := idx / g.cols
	c := idx % g.cols
	n := 0
	if r > 0 && g.cells[idx-g.cols] != '#' {
		buf[n] = idx - g.cols
		n++
	}
	if r+1 < g.rows && g.cells[idx+g.cols] != '#' {
		buf[n] = idx + g.cols
		n++
	}
	if c > 0 && g.cells[idx-1] != '#' {
		buf[n] = idx - 1
		n++
	}
	if c+1 < g.cols && g.cells[idx+1] != '#' {
		buf[n] = idx + 1
		n++
	}
	return n
}

func buildDay23Graph(ctx context.Context, g day23Grid, ignoreSlopes bool) ([][]day23Edge, int, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, 0, err
	}

	if g.startIdx == g.endIdx {
		return make([][]day23Edge, 1), 0, 0, nil
	}

	keyID := make([]int, len(g.cells))
	for i := range keyID {
		keyID[i] = -1
	}

	var keyCells []int
	addKey := func(idx int) int {
		if keyID[idx] >= 0 {
			return keyID[idx]
		}
		id := len(keyCells)
		keyID[idx] = id
		keyCells = append(keyCells, idx)
		return id
	}

	startNode := addKey(g.startIdx)
	endNode := addKey(g.endIdx)

	var buf [4]int
	for idx, ch := range g.cells {
		if idx&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, 0, err
			}
		}
		if ch == '#' {
			continue
		}
		if day23UndirNeighbors(g, idx, &buf) >= 3 {
			addKey(idx)
		}
	}

	adj := make([][]day23Edge, len(keyCells))
	for u, uCell := range keyCells {
		if u&63 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, 0, err
			}
		}

		var bestWeight map[int]int
		var nOut int
		if ignoreSlopes {
			nOut = day23UndirNeighbors(g, uCell, &buf)
		} else {
			nOut = day23OutNeighbors(g, uCell, &buf)
		}
		for i := 0; i < nOut; i++ {
			prev := uCell
			cur := buf[i]
			steps := 1

			for keyID[cur] < 0 {
				var nextBuf [4]int
				var m int
				if ignoreSlopes {
					m = day23UndirNeighbors(g, cur, &nextBuf)
				} else {
					m = day23OutNeighbors(g, cur, &nextBuf)
				}
				next := -1
				for j := 0; j < m; j++ {
					if nextBuf[j] != prev {
						next = nextBuf[j]
						break
					}
				}
				if next < 0 {
					cur = -1
					break
				}
				prev = cur
				cur = next
				steps++
			}

			if cur < 0 {
				continue
			}
			v := keyID[cur]
			if v == u {
				continue
			}
			if bestWeight == nil {
				bestWeight = make(map[int]int)
			}
			if steps > bestWeight[v] {
				bestWeight[v] = steps
			}
		}

		if len(bestWeight) == 0 {
			continue
		}
		edges := make([]day23Edge, 0, len(bestWeight))
		for v, w := range bestWeight {
			edges = append(edges, day23Edge{to: v, weight: w})
		}
		sort.Slice(edges, func(i, j int) bool {
			return edges[i].to < edges[j].to
		})
		adj[u] = edges
	}

	return adj, startNode, endNode, nil
}

func findDay23LongestPath(ctx context.Context, adj [][]day23Edge, startNode, endNode int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if startNode == endNode {
		return 0, nil
	}

	n := len(adj)
	rev := make([][]int, n)
	for u := range adj {
		for _, e := range adj[u] {
			rev[e.to] = append(rev[e.to], u)
		}
	}

	fwdReach := make([]bool, n)
	fwdReach[startNode] = true
	queue := make([]int, 0, n)
	queue = append(queue, startNode)
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for _, e := range adj[u] {
			if !fwdReach[e.to] {
				fwdReach[e.to] = true
				queue = append(queue, e.to)
			}
		}
	}

	if !fwdReach[endNode] {
		return 0, fmt.Errorf("y2023 day23: no valid hike from start to end")
	}

	revReach := make([]bool, n)
	revReach[endNode] = true
	queue = append(queue[:0], endNode)
	for head := 0; head < len(queue); head++ {
		v := queue[head]
		for _, u := range rev[v] {
			if !revReach[u] {
				revReach[u] = true
				queue = append(queue, u)
			}
		}
	}

	remap := make([]int, n)
	for i := range remap {
		remap[i] = -1
	}
	var m int
	for i := 0; i < n; i++ {
		if fwdReach[i] && revReach[i] {
			remap[i] = m
			m++
		}
	}

	subAdj := make([][]day23Edge, m)
	inDeg := make([]int, m)
	for u := 0; u < n; u++ {
		su := remap[u]
		if su < 0 {
			continue
		}
		for _, e := range adj[u] {
			sv := remap[e.to]
			if sv < 0 {
				continue
			}
			subAdj[su] = append(subAdj[su], day23Edge{to: sv, weight: e.weight})
			inDeg[sv]++
		}
	}

	newStart := remap[startNode]
	newEnd := remap[endNode]

	// Try Kahn's topological sort; slope-constrained Day 23 Part 1 graphs are DAGs.
	topo := make([]int, 0, m)
	for i := 0; i < m; i++ {
		if inDeg[i] == 0 {
			topo = append(topo, i)
		}
	}
	for head := 0; head < len(topo); head++ {
		u := topo[head]
		for _, e := range subAdj[u] {
			inDeg[e.to]--
			if inDeg[e.to] == 0 {
				topo = append(topo, e.to)
			}
		}
	}

	if len(topo) == m {
		dist := make([]int, m)
		for i := range dist {
			dist[i] = -1
		}
		dist[newStart] = 0
		for _, u := range topo {
			if dist[u] < 0 {
				continue
			}
			for _, e := range subAdj[u] {
				if cand := dist[u] + e.weight; cand > dist[e.to] {
					dist[e.to] = cand
				}
			}
		}
		if dist[newEnd] < 0 {
			return 0, fmt.Errorf("y2023 day23: no valid hike from start to end")
		}
		return dist[newEnd], nil
	}

	// Fallback backtracking DFS for cyclic pruned subgraphs.
	preEnd := -1
	preEndWeight := 0
	endPredCount := 0
	for u := 0; u < m; u++ {
		for _, e := range subAdj[u] {
			if e.to == newEnd {
				preEnd = u
				preEndWeight = e.weight
				endPredCount++
			}
		}
	}

	visited := make([]bool, m)
	visited[newStart] = true
	best := -1
	calls := 0
	var aborted error

	var dfs func(u, steps int)
	dfs = func(u, steps int) {
		if aborted != nil {
			return
		}
		calls++
		if calls&4095 == 0 {
			if err := ctx.Err(); err != nil {
				aborted = err
				return
			}
		}
		if u == newEnd {
			if steps > best {
				best = steps
			}
			return
		}
		if endPredCount == 1 && u == preEnd {
			if cand := steps + preEndWeight; cand > best {
				best = cand
			}
			return
		}
		for _, e := range subAdj[u] {
			if visited[e.to] {
				continue
			}
			visited[e.to] = true
			dfs(e.to, steps+e.weight)
			visited[e.to] = false
		}
	}

	dfs(newStart, 0)
	if aborted != nil {
		return 0, aborted
	}
	if best < 0 {
		return 0, fmt.Errorf("y2023 day23: no valid hike from start to end")
	}
	return best, nil
}

func findDay23UndirectedLongestPath(ctx context.Context, adj [][]day23Edge, startNode, endNode int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if startNode == endNode {
		return 0, nil
	}

	n := len(adj)
	reachInit := make([]bool, n)
	reachInit[startNode] = true
	queue := make([]int, 0, n)
	queue = append(queue, startNode)
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for _, e := range adj[u] {
			if !reachInit[e.to] {
				reachInit[e.to] = true
				queue = append(queue, e.to)
			}
		}
	}
	if !reachInit[endNode] {
		return 0, fmt.Errorf("y2023 day23: no valid hike from start to end")
	}

	edges := make([]map[int]int, n)
	for u := 0; u < n; u++ {
		if !reachInit[u] {
			continue
		}
		edges[u] = make(map[int]int, len(adj[u]))
	}
	for u := 0; u < n; u++ {
		if !reachInit[u] {
			continue
		}
		for _, e := range adj[u] {
			if e.to == u || !reachInit[e.to] {
				continue
			}
			if e.weight > edges[u][e.to] {
				edges[u][e.to] = e.weight
				edges[e.to][u] = e.weight
			}
		}
	}

	s, t := startNode, endNode
	changed := true
	for changed {
		changed = false
		for v := 0; v < n; v++ {
			if v == s || v == t || edges[v] == nil {
				continue
			}
			deg := len(edges[v])
			if deg <= 1 {
				for nb := range edges[v] {
					delete(edges[nb], v)
				}
				edges[v] = nil
				changed = true
			} else if deg == 2 {
				var a, b, wa, wb int
				idx := 0
				for nb, w := range edges[v] {
					if idx == 0 {
						a, wa = nb, w
					} else {
						b, wb = nb, w
					}
					idx++
				}
				delete(edges[a], v)
				delete(edges[b], v)
				edges[v] = nil
				if a != b {
					wSum := wa + wb
					if wSum > edges[a][b] {
						edges[a][b] = wSum
						edges[b][a] = wSum
					}
				}
				changed = true
			}
		}
	}

	baseSteps := 0
	for s != t {
		if len(edges[s]) == 0 || len(edges[t]) == 0 {
			return 0, fmt.Errorf("y2023 day23: no valid hike from start to end")
		}
		if len(edges[s]) == 1 {
			var ns, ws int
			for nb, w := range edges[s] {
				ns, ws = nb, w
			}
			delete(edges[ns], s)
			edges[s] = nil
			baseSteps += ws
			s = ns
			continue
		}
		if len(edges[t]) == 1 {
			var nt, wt int
			for nb, w := range edges[t] {
				nt, wt = nb, w
			}
			delete(edges[nt], t)
			edges[t] = nil
			baseSteps += wt
			t = nt
			continue
		}
		break
	}
	if s == t {
		return baseSteps, nil
	}

	remap := make([]int, n)
	for i := range remap {
		remap[i] = -1
	}
	remap[s] = 0
	order := make([]int, 1, n)
	order[0] = s
	for head := 0; head < len(order); head++ {
		u := order[head]
		for v := range edges[u] {
			if remap[v] < 0 {
				remap[v] = len(order)
				order = append(order, v)
			}
		}
	}
	if remap[t] < 0 {
		return 0, fmt.Errorf("y2023 day23: no valid hike from start to end")
	}

	m := len(order)
	newStart := remap[s]
	newEnd := remap[t]

	subAdj := make([][]day23Edge, m)
	max1 := make([]int, m)
	top2 := make([]int, m)
	for su, origU := range order {
		es := make([]day23Edge, 0, len(edges[origU]))
		var m1, m2 int
		for origV, w := range edges[origU] {
			sv := remap[origV]
			if sv < 0 {
				continue
			}
			es = append(es, day23Edge{to: sv, weight: w})
			if w >= m1 {
				m2 = m1
				m1 = w
			} else if w > m2 {
				m2 = w
			}
		}
		sort.Slice(es, func(i, j int) bool {
			if es[i].weight != es[j].weight {
				return es[i].weight > es[j].weight
			}
			return es[i].to < es[j].to
		})
		subAdj[su] = es
		max1[su] = m1
		top2[su] = m1 + m2
	}

	initRemSum := 0
	for v := 0; v < m; v++ {
		if v != newStart && v != newEnd {
			initRemSum += top2[v]
		}
	}

	best := -1
	calls := 0
	var aborted error

	if m <= 64 {
		adjMask := make([]uint64, m)
		for u := 0; u < m; u++ {
			var mask uint64
			for _, e := range subAdj[u] {
				mask |= uint64(1) << e.to
			}
			adjMask[u] = mask
		}
		var fullMask uint64
		if m == 64 {
			fullMask = ^uint64(0)
		} else {
			fullMask = (uint64(1) << m) - 1
		}
		targetBit := uint64(1) << newEnd

		var dfs func(u int, visited uint64, steps, remSum int)
		dfs = func(u int, visited uint64, steps, remSum int) {
			if aborted != nil {
				return
			}
			calls++
			if calls&65535 == 0 {
				if err := ctx.Err(); err != nil {
					aborted = err
					return
				}
			}
			if steps+(max1[u]+max1[newEnd]+remSum)/2 <= best {
				return
			}

			allowedNoTarget := fullMask &^ visited &^ targetBit
			reach := adjMask[newEnd] & allowedNoTarget
			frontier := reach
			for frontier != 0 {
				v := bits.TrailingZeros64(frontier)
				frontier &= frontier - 1
				next := adjMask[v] & allowedNoTarget &^ reach
				reach |= next
				frontier |= next
			}
			if (adjMask[u] & (reach | targetBit)) == 0 {
				return
			}

			bound := max1[u] + max1[newEnd]
			rem := reach
			for rem != 0 {
				v := bits.TrailingZeros64(rem)
				rem &= rem - 1
				bound += top2[v]
			}
			if steps+bound/2 <= best {
				return
			}

			for _, e := range subAdj[u] {
				if e.to == newEnd {
					if cand := steps + e.weight; cand > best {
						best = cand
					}
					continue
				}
				bit := uint64(1) << e.to
				if reach&bit == 0 {
					continue
				}
				dfs(e.to, visited|bit, steps+e.weight, remSum-top2[e.to])
			}
		}

		dfs(newStart, uint64(1)<<newStart, 0, initRemSum)
	} else {
		visited := make([]bool, m)
		visited[newStart] = true

		var dfs func(u, steps, remSum int)
		dfs = func(u, steps, remSum int) {
			if aborted != nil {
				return
			}
			calls++
			if calls&4095 == 0 {
				if err := ctx.Err(); err != nil {
					aborted = err
					return
				}
			}
			if steps+(max1[u]+max1[newEnd]+remSum)/2 <= best {
				return
			}

			for _, e := range subAdj[u] {
				if e.to == newEnd {
					if cand := steps + e.weight; cand > best {
						best = cand
					}
					continue
				}
				if visited[e.to] {
					continue
				}
				visited[e.to] = true
				dfs(e.to, steps+e.weight, remSum-top2[e.to])
				visited[e.to] = false
			}
		}

		dfs(newStart, 0, initRemSum)
	}

	if aborted != nil {
		return 0, aborted
	}
	if best < 0 {
		return 0, fmt.Errorf("y2023 day23: no valid hike from start to end")
	}
	return baseSteps + best, nil
}
