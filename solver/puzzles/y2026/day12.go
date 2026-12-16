package y2026

import (
	"container/heap"
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 12, 1, solveDay12Part1)
}

type day12Side uint8

const (
	day12North day12Side = iota
	day12East
	day12South
	day12West
)

type day12RoomDef struct {
	name      rune
	recursive [][]rune
	mundane   []string
}

type day12Port struct {
	side   day12Side
	offset int64
}

type day12Edge struct {
	to     int
	weight int64
}

type day12RoomSummary struct {
	ports   []day12Port
	bySide  [4][]int
	adj     [][]day12Edge
	sideLen int64
}

type day12HeapItem struct {
	node int
	dist int64
}

type day12MinHeap []day12HeapItem

func (h day12MinHeap) Len() int           { return len(h) }
func (h day12MinHeap) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h day12MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *day12MinHeap) Push(x any) {
	*h = append(*h, x.(day12HeapItem))
}

func (h *day12MinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func addInt64Checked(a, b int64) (int64, bool) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, false
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, false
	}
	return a + b, true
}

func mulInt64Checked(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	if a > 0 && b > 0 && a > math.MaxInt64/b {
		return 0, false
	}
	return a * b, true
}

func parseDay12Header(line string) (rune, bool) {
	if !strings.HasPrefix(line, `Room "`) || !strings.HasSuffix(line, `":`) {
		return 0, false
	}
	inner := line[len(`Room "`):]
	inner = inner[:len(inner)-len(`":`)]
	r, size := utf8.DecodeRuneInString(inner)
	if r == utf8.RuneError && size <= 1 {
		return 0, false
	}
	if size != len(inner) {
		return 0, false
	}
	return r, true
}

func parseDay12Schematic(ctx context.Context, input string) (map[rune]day12RoomDef, []rune, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	rooms := make(map[rune]day12RoomDef)
	recSize := -1
	munSize := -1

	i := 0
	n := len(lines)
	skipBlanks := func() {
		for i < n && strings.TrimSpace(lines[i]) == "" {
			i++
		}
	}

	for {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		skipBlanks()
		if i >= n {
			break
		}

		header := strings.TrimSpace(lines[i])
		name, ok := parseDay12Header(header)
		if !ok {
			return nil, nil, fmt.Errorf("y2026 day12: line %d: invalid room header %q", i+1, header)
		}
		if _, exists := rooms[name]; exists {
			return nil, nil, fmt.Errorf("y2026 day12: line %d: duplicate room %q", i+1, string(name))
		}
		i++

		skipBlanks()
		if i >= n {
			return nil, nil, fmt.Errorf("y2026 day12: room %q missing recursive diagram", string(name))
		}
		recStart := i
		for i < n && strings.TrimSpace(lines[i]) != "" {
			i++
		}
		recLines := lines[recStart:i]
		k := len(recLines)
		if k == 0 {
			return nil, nil, fmt.Errorf("y2026 day12: room %q empty recursive diagram", string(name))
		}
		if recSize == -1 {
			recSize = k
		} else if k != recSize {
			return nil, nil, fmt.Errorf("y2026 day12: room %q recursive height %d != %d", string(name), k, recSize)
		}
		recGrid := make([][]rune, k)
		for rIdx, raw := range recLines {
			rowStr := strings.TrimSpace(raw)
			rowRunes := []rune(rowStr)
			if len(rowRunes) != k {
				return nil, nil, fmt.Errorf("y2026 day12: room %q recursive row %d width %d != %d", string(name), rIdx+1, len(rowRunes), k)
			}
			recGrid[rIdx] = rowRunes
		}

		skipBlanks()
		if i >= n {
			return nil, nil, fmt.Errorf("y2026 day12: room %q missing mundane diagram", string(name))
		}
		munStart := i
		for i < n && strings.TrimSpace(lines[i]) != "" {
			i++
		}
		munLines := lines[munStart:i]
		m := len(munLines)
		if m == 0 {
			return nil, nil, fmt.Errorf("y2026 day12: room %q empty mundane diagram", string(name))
		}
		if munSize == -1 {
			munSize = m
		} else if m != munSize {
			return nil, nil, fmt.Errorf("y2026 day12: room %q mundane height %d != %d", string(name), m, munSize)
		}
		munGrid := make([]string, m)
		for rIdx, raw := range munLines {
			rowStr := strings.TrimSpace(raw)
			if len(rowStr) != m {
				return nil, nil, fmt.Errorf("y2026 day12: room %q mundane row %d width %d != %d", string(name), rIdx+1, len(rowStr), m)
			}
			for cIdx := 0; cIdx < m; cIdx++ {
				if rowStr[cIdx] != '#' && rowStr[cIdx] != '.' {
					return nil, nil, fmt.Errorf("y2026 day12: room %q invalid mundane char %q", string(name), rowStr[cIdx])
				}
			}
			munGrid[rIdx] = rowStr
		}

		rooms[name] = day12RoomDef{
			name:      name,
			recursive: recGrid,
			mundane:   munGrid,
		}
	}

	if len(rooms) == 0 {
		return nil, nil, fmt.Errorf("y2026 day12: empty input")
	}
	if _, hasT := rooms['T']; !hasT {
		return nil, nil, fmt.Errorf("y2026 day12: missing root room 'T'")
	}

	for name, def := range rooms {
		for rIdx, row := range def.recursive {
			for cIdx, ch := range row {
				if _, ok := rooms[ch]; !ok {
					return nil, nil, fmt.Errorf("y2026 day12: room %q (%d,%d) references undefined room %q", string(name), rIdx, cIdx, string(ch))
				}
			}
		}
	}

	// Find all rooms reachable from 'T'.
	seen := map[rune]bool{'T': true}
	reachable := []rune{'T'}
	for head := 0; head < len(reachable); head++ {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		cur := rooms[reachable[head]]
		for _, row := range cur.recursive {
			for _, ch := range row {
				if !seen[ch] {
					seen[ch] = true
					reachable = append(reachable, ch)
				}
			}
		}
	}

	return rooms, reachable, nil
}

func buildDay12MundaneSummary(ctx context.Context, grid []string) (day12RoomSummary, error) {
	if err := ctx.Err(); err != nil {
		return day12RoomSummary{}, err
	}

	m := len(grid)
	type boundaryCell struct {
		port day12Port
		r, c int
	}

	var candidates []boundaryCell
	for c := 0; c < m; c++ {
		if grid[0][c] == '.' {
			candidates = append(candidates, boundaryCell{day12Port{day12North, int64(c)}, 0, c})
		}
	}
	for r := 0; r < m; r++ {
		if grid[r][m-1] == '.' {
			candidates = append(candidates, boundaryCell{day12Port{day12East, int64(r)}, r, m - 1})
		}
	}
	for c := 0; c < m; c++ {
		if grid[m-1][c] == '.' {
			candidates = append(candidates, boundaryCell{day12Port{day12South, int64(c)}, m - 1, c})
		}
	}
	for r := 0; r < m; r++ {
		if grid[r][0] == '.' {
			candidates = append(candidates, boundaryCell{day12Port{day12West, int64(r)}, r, 0})
		}
	}

	cellToPorts := make([][]int, m*m)
	for idx, bc := range candidates {
		cellIdx := bc.r*m + bc.c
		cellToPorts[cellIdx] = append(cellToPorts[cellIdx], idx)
	}

	type rawEdge struct {
		to     int
		weight int64
	}
	rawAdj := make([][]rawEdge, len(candidates))
	dist := make([]int, m*m)
	queue := make([]int, 0, m*m)
	dr := [4]int{-1, 1, 0, 0}
	dc := [4]int{0, 0, -1, 1}

	for srcIdx, src := range candidates {
		if err := ctx.Err(); err != nil {
			return day12RoomSummary{}, err
		}
		for i := range dist {
			dist[i] = -1
		}
		queue = queue[:0]
		startCell := src.r*m + src.c
		dist[startCell] = 0
		queue = append(queue, startCell)

		for head := 0; head < len(queue); head++ {
			cur := queue[head]
			d := dist[cur]
			for _, dstIdx := range cellToPorts[cur] {
				if dstIdx != srcIdx {
					rawAdj[srcIdx] = append(rawAdj[srcIdx], rawEdge{to: dstIdx, weight: int64(d)})
				}
			}
			r, c := cur/m, cur%m
			for dir := 0; dir < 4; dir++ {
				nr, nc := r+dr[dir], c+dc[dir]
				if nr < 0 || nr >= m || nc < 0 || nc >= m || grid[nr][nc] != '.' {
					continue
				}
				nxt := nr*m + nc
				if dist[nxt] == -1 {
					dist[nxt] = d + 1
					queue = append(queue, nxt)
				}
			}
		}
	}

	// Keep only active ports (those connected to at least one other boundary port).
	remap := make([]int, len(candidates))
	for i := range remap {
		remap[i] = -1
	}

	var summary day12RoomSummary
	summary.sideLen = int64(m)
	for i, bc := range candidates {
		if len(rawAdj[i]) > 0 {
			newID := len(summary.ports)
			remap[i] = newID
			summary.ports = append(summary.ports, bc.port)
			summary.bySide[bc.port.side] = append(summary.bySide[bc.port.side], newID)
		}
	}
	summary.adj = make([][]day12Edge, len(summary.ports))
	for i, edges := range rawAdj {
		u := remap[i]
		if u < 0 {
			continue
		}
		for _, e := range edges {
			v := remap[e.to]
			if v >= 0 {
				summary.adj[u] = append(summary.adj[u], day12Edge{to: v, weight: e.weight})
			}
		}
	}

	return summary, nil
}

type day12DijkstraWorkspace struct {
	dist    []int64
	seen    []uint32
	stamp   uint32
	target  []int
	compID  []int
	queue   []int
	heapBuf day12MinHeap
}

func (ws *day12DijkstraWorkspace) ensureSize(n int) {
	if cap(ws.dist) < n {
		ws.dist = make([]int64, n)
		ws.seen = make([]uint32, n)
		ws.target = make([]int, n)
		ws.compID = make([]int, n)
	} else {
		ws.dist = ws.dist[:n]
		ws.seen = ws.seen[:n]
		ws.target = ws.target[:n]
		ws.compID = ws.compID[:n]
	}
	ws.stamp++
	if ws.stamp == 0 {
		clear(ws.seen)
		ws.stamp = 1
	}
}

func (ws *day12DijkstraWorkspace) nextStamp(n int) uint32 {
	ws.stamp++
	if ws.stamp == 0 {
		clear(ws.seen[:n])
		ws.stamp = 1
	}
	return ws.stamp
}

func composeDay12Room(
	ctx context.Context,
	recGrid [][]int,
	prev []day12RoomSummary,
	finalLeftToRightOnly bool,
	ws *day12DijkstraWorkspace,
) (day12RoomSummary, int64, error) {
	if err := ctx.Err(); err != nil {
		return day12RoomSummary{}, 0, err
	}

	k := len(recGrid)
	prevSideLen := prev[0].sideLen
	newSideLen, ok := mulInt64Checked(int64(k), prevSideLen)
	if !ok {
		return day12RoomSummary{}, 0, fmt.Errorf("y2026 day12: coordinate overflow")
	}

	totalNodes := 0
	baseID := make([]int, k*k)
	for r := 0; r < k; r++ {
		for c := 0; c < k; c++ {
			baseID[r*k+c] = totalNodes
			totalNodes += len(prev[recGrid[r][c]].ports)
		}
	}

	adj := make([][]day12Edge, totalNodes)
	for r := 0; r < k; r++ {
		for c := 0; c < k; c++ {
			sub := prev[recGrid[r][c]]
			base := baseID[r*k+c]
			for u, edges := range sub.adj {
				if len(edges) == 0 {
					continue
				}
				dst := make([]day12Edge, len(edges))
				for idx, e := range edges {
					dst[idx] = day12Edge{to: base + e.to, weight: e.weight}
				}
				adj[base+u] = dst
			}
		}
	}

	// Add crossing edges between horizontally and vertically adjacent subrooms.
	for r := 0; r < k; r++ {
		for c := 0; c < k; c++ {
			subA := prev[recGrid[r][c]]
			baseA := baseID[r*k+c]

			if c+1 < k {
				subB := prev[recGrid[r][c+1]]
				baseB := baseID[r*k+c+1]
				eastList := subA.bySide[day12East]
				westList := subB.bySide[day12West]
				i, j := 0, 0
				for i < len(eastList) && j < len(westList) {
					offA := subA.ports[eastList[i]].offset
					offB := subB.ports[westList[j]].offset
					if offA == offB {
						u := baseA + eastList[i]
						v := baseB + westList[j]
						adj[u] = append(adj[u], day12Edge{to: v, weight: 1})
						adj[v] = append(adj[v], day12Edge{to: u, weight: 1})
						i++
						j++
					} else if offA < offB {
						i++
					} else {
						j++
					}
				}
			}

			if r+1 < k {
				subB := prev[recGrid[r+1][c]]
				baseB := baseID[(r+1)*k+c]
				southList := subA.bySide[day12South]
				northList := subB.bySide[day12North]
				i, j := 0, 0
				for i < len(southList) && j < len(northList) {
					offA := subA.ports[southList[i]].offset
					offB := subB.ports[northList[j]].offset
					if offA == offB {
						u := baseA + southList[i]
						v := baseB + northList[j]
						adj[u] = append(adj[u], day12Edge{to: v, weight: 1})
						adj[v] = append(adj[v], day12Edge{to: u, weight: 1})
						i++
						j++
					} else if offA < offB {
						i++
					} else {
						j++
					}
				}
			}
		}
	}

	type outerPortEntry struct {
		node int
		port day12Port
	}
	var outer []outerPortEntry

	addOuterSide := func(side day12Side) error {
		for idx := 0; idx < k; idx++ {
			var r, c int
			switch side {
			case day12North:
				r, c = 0, idx
			case day12East:
				r, c = idx, k-1
			case day12South:
				r, c = k-1, idx
			case day12West:
				r, c = idx, 0
			}
			sub := prev[recGrid[r][c]]
			base := baseID[r*k+c]
			shift, ok := mulInt64Checked(int64(idx), prevSideLen)
			if !ok {
				return fmt.Errorf("y2026 day12: coordinate overflow")
			}
			for _, localID := range sub.bySide[side] {
				off, ok := addInt64Checked(shift, sub.ports[localID].offset)
				if !ok {
					return fmt.Errorf("y2026 day12: coordinate overflow")
				}
				outer = append(outer, outerPortEntry{
					node: base + localID,
					port: day12Port{side: side, offset: off},
				})
			}
		}
		return nil
	}

	for side := day12North; side <= day12West; side++ {
		if err := addOuterSide(side); err != nil {
			return day12RoomSummary{}, 0, err
		}
	}

	ws.ensureSize(totalNodes)

	if finalLeftToRightOnly {
		stamp := ws.nextStamp(totalNodes)
		isEast := ws.target
		for i := range isEast {
			isEast[i] = 0
		}
		hasWest := false
		hasEast := false
		ws.heapBuf = ws.heapBuf[:0]
		for _, op := range outer {
			switch op.port.side {
			case day12West:
				hasWest = true
				if ws.seen[op.node] != stamp {
					ws.seen[op.node] = stamp
					ws.dist[op.node] = 0
					ws.heapBuf = append(ws.heapBuf, day12HeapItem{node: op.node, dist: 0})
				}
			case day12East:
				hasEast = true
				isEast[op.node] = 1
			}
		}
		if !hasWest || !hasEast {
			return day12RoomSummary{}, 0, fmt.Errorf("y2026 day12: no path from leftmost column to rightmost column")
		}
		heap.Init(&ws.heapBuf)
		pops := 0
		for ws.heapBuf.Len() > 0 {
			pops++
			if pops&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return day12RoomSummary{}, 0, err
				}
			}
			item := heap.Pop(&ws.heapBuf).(day12HeapItem)
			if item.dist != ws.dist[item.node] {
				continue
			}
			if isEast[item.node] == 1 {
				return day12RoomSummary{}, item.dist, nil
			}
			for _, e := range adj[item.node] {
				nd, ok := addInt64Checked(item.dist, e.weight)
				if !ok {
					return day12RoomSummary{}, 0, fmt.Errorf("y2026 day12: distance overflow")
				}
				if ws.seen[e.to] != stamp || nd < ws.dist[e.to] {
					ws.seen[e.to] = stamp
					ws.dist[e.to] = nd
					heap.Push(&ws.heapBuf, day12HeapItem{node: e.to, dist: nd})
				}
			}
		}
		return day12RoomSummary{}, 0, fmt.Errorf("y2026 day12: no path from leftmost column to rightmost column")
	}

	// Intermediate level: find connected components in O(V + E), group outer ports by component.
	for i := range ws.compID {
		ws.compID[i] = -1
	}
	numComps := 0
	for _, op := range outer {
		start := op.node
		if ws.compID[start] != -1 {
			continue
		}
		cid := numComps
		numComps++
		ws.compID[start] = cid
		ws.queue = ws.queue[:0]
		ws.queue = append(ws.queue, start)
		for head := 0; head < len(ws.queue); head++ {
			if head&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return day12RoomSummary{}, 0, err
				}
			}
			u := ws.queue[head]
			for _, e := range adj[u] {
				if ws.compID[e.to] == -1 {
					ws.compID[e.to] = cid
					ws.queue = append(ws.queue, e.to)
				}
			}
		}
	}

	compOuter := make([][]int, numComps)
	for outerIdx, op := range outer {
		cid := ws.compID[op.node]
		compOuter[cid] = append(compOuter[cid], outerIdx)
	}

	surviving := make([]bool, len(outer))
	for _, group := range compOuter {
		if len(group) >= 2 {
			for _, outerIdx := range group {
				surviving[outerIdx] = true
			}
		}
	}

	outerToSummary := make([]int, len(outer))
	for i := range outerToSummary {
		outerToSummary[i] = -1
	}

	var summary day12RoomSummary
	summary.sideLen = newSideLen
	for outerIdx, op := range outer {
		if !surviving[outerIdx] {
			continue
		}
		sid := len(summary.ports)
		outerToSummary[outerIdx] = sid
		summary.ports = append(summary.ports, op.port)
		summary.bySide[op.port.side] = append(summary.bySide[op.port.side], sid)
	}
	summary.adj = make([][]day12Edge, len(summary.ports))

	// Note: outer ports map 1-to-1 to distinct nodes in the composed graph because
	// each outer port sits on a distinct (subroom, side, offset) perimeter slot.
	// Still, we track nodeToSummary in case a corner cell ever shares a node.
	targetMark := ws.target
	for i := range targetMark {
		targetMark[i] = -1
	}

	for _, group := range compOuter {
		m := len(group)
		if m < 2 {
			continue
		}
		for i := 0; i < m-1; i++ {
			if err := ctx.Err(); err != nil {
				return day12RoomSummary{}, 0, err
			}
			srcOuterIdx := group[i]
			srcNode := outer[srcOuterIdx].node
			srcSid := outerToSummary[srcOuterIdx]

			stamp := ws.nextStamp(totalNodes)
			remaining := 0
			for j := i + 1; j < m; j++ {
				dstOuterIdx := group[j]
				dstNode := outer[dstOuterIdx].node
				if dstNode == srcNode {
					dstSid := outerToSummary[dstOuterIdx]
					summary.adj[srcSid] = append(summary.adj[srcSid], day12Edge{to: dstSid, weight: 0})
					summary.adj[dstSid] = append(summary.adj[dstSid], day12Edge{to: srcSid, weight: 0})
					continue
				}
				if targetMark[dstNode] != i {
					targetMark[dstNode] = i
					remaining++
				}
			}

			if remaining == 0 {
				continue
			}

			ws.seen[srcNode] = stamp
			ws.dist[srcNode] = 0
			ws.heapBuf = ws.heapBuf[:0]
			ws.heapBuf = append(ws.heapBuf, day12HeapItem{node: srcNode, dist: 0})
			heap.Init(&ws.heapBuf)

			pops := 0
			for ws.heapBuf.Len() > 0 && remaining > 0 {
				pops++
				if pops&1023 == 0 {
					if err := ctx.Err(); err != nil {
						return day12RoomSummary{}, 0, err
					}
				}
				item := heap.Pop(&ws.heapBuf).(day12HeapItem)
				if item.dist != ws.dist[item.node] {
					continue
				}
				if targetMark[item.node] == i {
					targetMark[item.node] = -1
					remaining--
					if remaining == 0 {
						break
					}
				}
				for _, e := range adj[item.node] {
					nd, ok := addInt64Checked(item.dist, e.weight)
					if !ok {
						return day12RoomSummary{}, 0, fmt.Errorf("y2026 day12: distance overflow")
					}
					if ws.seen[e.to] != stamp || nd < ws.dist[e.to] {
						ws.seen[e.to] = stamp
						ws.dist[e.to] = nd
						heap.Push(&ws.heapBuf, day12HeapItem{node: e.to, dist: nd})
					}
				}
			}

			for j := i + 1; j < m; j++ {
				dstOuterIdx := group[j]
				dstNode := outer[dstOuterIdx].node
				if dstNode == srcNode {
					continue
				}
				if ws.seen[dstNode] == stamp {
					d := ws.dist[dstNode]
					dstSid := outerToSummary[dstOuterIdx]
					summary.adj[srcSid] = append(summary.adj[srcSid], day12Edge{to: dstSid, weight: d})
					summary.adj[dstSid] = append(summary.adj[dstSid], day12Edge{to: srcSid, weight: d})
				}
			}
			// Reset any unreached target marks in case graph had disconnected outer nodes (impossible within component).
			for j := i + 1; j < m; j++ {
				targetMark[outer[group[j]].node] = -1
			}
		}
	}

	return summary, 0, nil
}

func solveDay12Part1WithExpansions(ctx context.Context, input string, expansions int) (string, error) {
	if expansions < 0 {
		return "", fmt.Errorf("y2026 day12: invalid expansion count %d", expansions)
	}
	rooms, reachable, err := parseDay12Schematic(ctx, input)
	if err != nil {
		return "", err
	}

	idxOf := make(map[rune]int, len(reachable))
	for idx, ch := range reachable {
		idxOf[ch] = idx
	}

	recGrids := make([][][]int, len(reachable))
	for idx, ch := range reachable {
		raw := rooms[ch].recursive
		grid := make([][]int, len(raw))
		for r, row := range raw {
			gridRow := make([]int, len(row))
			for c, sub := range row {
				gridRow[c] = idxOf[sub]
			}
			grid[r] = gridRow
		}
		recGrids[idx] = grid
	}

	cur := make([]day12RoomSummary, len(reachable))
	for idx, ch := range reachable {
		sum, err := buildDay12MundaneSummary(ctx, rooms[ch].mundane)
		if err != nil {
			return "", err
		}
		cur[idx] = sum
	}

	var ws day12DijkstraWorkspace
	// Total recursive composition steps = expansions + 1 (since expansions=0 still expands T's recursive grid once into mundane rooms).
	for lvl := 1; lvl <= expansions; lvl++ {
		next := make([]day12RoomSummary, len(reachable))
		for idx := range reachable {
			sum, _, err := composeDay12Room(ctx, recGrids[idx], cur, false, &ws)
			if err != nil {
				return "", err
			}
			next[idx] = sum
		}
		cur = next
	}

	// Final level: compose only root 'T' (index 0) and solve left-to-right shortest path directly.
	_, ans, err := composeDay12Room(ctx, recGrids[0], cur, true, &ws)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(ans, 10), nil
}

func solveDay12Part1(ctx context.Context, input string) (string, error) {
	return solveDay12Part1WithExpansions(ctx, input, 8)
}
