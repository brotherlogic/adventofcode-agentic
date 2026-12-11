package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day18MaxKeys        = 26
	day18StartNode      = 26
	day18NodeCount      = 27
	day18AllKeysMask    = (1 << day18MaxKeys) - 1
	day18Part2Robots    = 4
	day18Part2StartBase = 26
	day18Part2NodeCount = 30
)

func init() {
	registry.Register(2019, 18, 1, solveDay18Part1)
	registry.Register(2019, 18, 2, solveDay18Part2)
}

type day18Vault struct {
	grid        []string
	startR      int
	startC      int
	keyPos      [day18MaxKeys][2]int
	presentKeys []uint8
	allKeysMask uint32
}

type day18Edge struct {
	to         uint8
	dist       int
	reqDoors   uint32
	keysOnPath uint32
}

type day18BFSNode struct {
	r          int
	c          int
	dist       int
	reqDoors   uint32
	keysOnPath uint32
}

type day18HeapItem struct {
	state uint32
	dist  int
}

type day18MinHeap []day18HeapItem

func (h *day18MinHeap) push(item day18HeapItem) {
	*h = append(*h, item)
	i := len(*h) - 1
	for i > 0 {
		p := (i - 1) >> 1
		if (*h)[p].dist <= (*h)[i].dist {
			break
		}
		(*h)[p], (*h)[i] = (*h)[i], (*h)[p]
		i = p
	}
}

func (h *day18MinHeap) pop() day18HeapItem {
	n := len(*h) - 1
	top := (*h)[0]
	(*h)[0] = (*h)[n]
	*h = (*h)[:n]
	i := 0
	for {
		l := (i << 1) + 1
		if l >= n {
			break
		}
		smallest := l
		r := l + 1
		if r < n && (*h)[r].dist < (*h)[l].dist {
			smallest = r
		}
		if (*h)[i].dist <= (*h)[smallest].dist {
			break
		}
		(*h)[i], (*h)[smallest] = (*h)[smallest], (*h)[i]
		i = smallest
	}
	return top
}

func parseDay18Grid(input string) (day18Vault, error) {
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
		return day18Vault{}, fmt.Errorf("y2019 day18: empty input")
	}

	vault := day18Vault{
		grid:   grid,
		startR: -1,
		startC: -1,
	}
	var seenKey [day18MaxKeys]bool

	for r, row := range grid {
		if len(row) == 0 {
			return day18Vault{}, fmt.Errorf("y2019 day18: empty row %d", r)
		}
		for c := 0; c < len(row); c++ {
			ch := row[c]
			switch {
			case ch == '#' || ch == '.':
			case ch == '@':
				if vault.startR != -1 {
					return day18Vault{}, fmt.Errorf("y2019 day18: multiple entrances")
				}
				vault.startR = r
				vault.startC = c
			case ch >= 'a' && ch <= 'z':
				k := int(ch - 'a')
				if seenKey[k] {
					return day18Vault{}, fmt.Errorf("y2019 day18: duplicate key %q", ch)
				}
				seenKey[k] = true
				vault.keyPos[k] = [2]int{r, c}
				vault.allKeysMask |= uint32(1) << k
			case ch >= 'A' && ch <= 'Z':
			default:
				return day18Vault{}, fmt.Errorf("y2019 day18: invalid character %q at (%d,%d)", ch, r, c)
			}
		}
	}

	if vault.startR == -1 {
		return day18Vault{}, fmt.Errorf("y2019 day18: missing entrance '@'")
	}

	for k := 0; k < day18MaxKeys; k++ {
		if seenKey[k] {
			vault.presentKeys = append(vault.presentKeys, uint8(k))
		}
	}
	return vault, nil
}

func day18HasDominantMask(existing []uint32, candidate uint32) bool {
	for _, m := range existing {
		if (m & candidate) == m {
			return true
		}
	}
	return false
}

func day18RunSourceBFS(
	ctx context.Context,
	grid []string,
	maxCols int,
	allKeysMask uint32,
	sr, sc, selfKey int,
	seenMasks [][]uint32,
	queue []day18BFSNode,
	out *[day18MaxKeys][]day18Edge,
) ([]day18BFSNode, error) {
	rows := len(grid)
	dr := [4]int{-1, 1, 0, 0}
	dc := [4]int{0, 0, -1, 1}

	for i := range seenMasks {
		if len(seenMasks[i]) > 0 {
			seenMasks[i] = seenMasks[i][:0]
		}
	}
	queue = queue[:0]

	startCell := sr*maxCols + sc
	seenMasks[startCell] = append(seenMasks[startCell], 0)
	queue = append(queue, day18BFSNode{r: sr, c: sc})

	for head := 0; head < len(queue); head++ {
		if ctx != nil && (head&1023) == 0 {
			if err := ctx.Err(); err != nil {
				return queue, err
			}
		}

		cur := queue[head]
		for dir := 0; dir < 4; dir++ {
			nr := cur.r + dr[dir]
			nc := cur.c + dc[dir]
			if nr < 0 || nr >= rows || nc < 0 || nc >= len(grid[nr]) {
				continue
			}
			ch := grid[nr][nc]
			if ch == '#' {
				continue
			}

			nReq := cur.reqDoors
			if ch >= 'A' && ch <= 'Z' {
				doorBit := uint32(1) << (ch - 'A')
				if (allKeysMask & doorBit) == 0 {
					continue
				}
				nReq |= doorBit
			}

			cell := nr*maxCols + nc
			if day18HasDominantMask(seenMasks[cell], nReq) {
				continue
			}
			seenMasks[cell] = append(seenMasks[cell], nReq)

			nDist := cur.dist + 1
			nKeys := cur.keysOnPath
			if ch >= 'a' && ch <= 'z' {
				v := int(ch - 'a')
				if v != selfKey {
					out[v] = append(out[v], day18Edge{
						to:         uint8(v),
						dist:       nDist,
						reqDoors:   nReq,
						keysOnPath: nKeys,
					})
				}
				nKeys |= uint32(1) << v
			}

			queue = append(queue, day18BFSNode{
				r:          nr,
				c:          nc,
				dist:       nDist,
				reqDoors:   nReq,
				keysOnPath: nKeys,
			})
		}
	}

	return queue, nil
}

func buildDay18Adjacency(ctx context.Context, vault day18Vault) ([day18NodeCount][day18MaxKeys][]day18Edge, error) {
	var adj [day18NodeCount][day18MaxKeys][]day18Edge

	rows := len(vault.grid)
	maxCols := 0
	for _, row := range vault.grid {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	sources := make([]int, 0, 1+len(vault.presentKeys))
	sources = append(sources, day18StartNode)
	for _, k := range vault.presentKeys {
		sources = append(sources, int(k))
	}

	seenMasks := make([][]uint32, rows*maxCols)
	queue := make([]day18BFSNode, 0, 256)

	for _, u := range sources {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return adj, err
			}
		}

		sr, sc, selfKey := vault.startR, vault.startC, -1
		if u < day18MaxKeys {
			sr, sc, selfKey = vault.keyPos[u][0], vault.keyPos[u][1], u
		}

		var err error
		queue, err = day18RunSourceBFS(ctx, vault.grid, maxCols, vault.allKeysMask, sr, sc, selfKey, seenMasks, queue, &adj[u])
		if err != nil {
			return adj, err
		}
	}

	return adj, nil
}

func solveDay18Part1(ctx context.Context, input string) (string, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return "", err
		}
	}

	vault, err := parseDay18Grid(input)
	if err != nil {
		return "", err
	}
	if vault.allKeysMask == 0 {
		return "0", nil
	}

	adj, err := buildDay18Adjacency(ctx, vault)
	if err != nil {
		return "", err
	}

	startState := uint32(day18StartNode) << day18MaxKeys
	best := make(map[uint32]int, 16384)
	best[startState] = 0

	var pq day18MinHeap
	pq.push(day18HeapItem{state: startState, dist: 0})

	pops := 0
	for len(pq) > 0 {
		if ctx != nil && (pops&4095) == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		pops++

		cur := pq.pop()
		if prev, ok := best[cur.state]; ok && cur.dist > prev {
			continue
		}

		pos := cur.state >> day18MaxKeys
		mask := cur.state & day18AllKeysMask
		if mask == vault.allKeysMask {
			return strconv.Itoa(cur.dist), nil
		}

		for _, v := range vault.presentKeys {
			vBit := uint32(1) << v
			if (mask & vBit) != 0 {
				continue
			}

			for _, e := range adj[pos][v] {
				if (e.reqDoors & mask) != e.reqDoors {
					continue
				}
				if (e.keysOnPath & ^mask) != 0 {
					// A valid shorter or equal path to v passes through an uncollected key,
					// so decomposing via that intermediate key dominates any longer edge to v.
					break
				}

				nextDist := cur.dist + e.dist
				nextState := (uint32(v) << day18MaxKeys) | (mask | vBit)
				if prev, ok := best[nextState]; !ok || nextDist < prev {
					best[nextState] = nextDist
					pq.push(day18HeapItem{state: nextState, dist: nextDist})
				}
				break
			}
		}
	}

	return "", fmt.Errorf("y2019 day18: not all keys are reachable")
}

type day18Part2Vault struct {
	grid        []string
	starts      [day18Part2Robots][2]int
	keyPos      [day18MaxKeys][2]int
	presentKeys []uint8
	allKeysMask uint32
}

type day18Part2TargetEdges struct {
	to    uint8
	edges []day18Edge
}

type day18Part2HeapItem struct {
	state uint64
	g     int
	f     int
}

type day18Part2MinHeap []day18Part2HeapItem

func (h day18Part2MinHeap) less(i, j int) bool {
	if h[i].f != h[j].f {
		return h[i].f < h[j].f
	}
	return h[i].g > h[j].g
}

func (h *day18Part2MinHeap) push(item day18Part2HeapItem) {
	*h = append(*h, item)
	i := len(*h) - 1
	for i > 0 {
		p := (i - 1) >> 1
		if !h.less(i, p) {
			break
		}
		(*h)[p], (*h)[i] = (*h)[i], (*h)[p]
		i = p
	}
}

func (h *day18Part2MinHeap) pop() day18Part2HeapItem {
	n := len(*h) - 1
	top := (*h)[0]
	(*h)[0] = (*h)[n]
	*h = (*h)[:n]
	i := 0
	for {
		l := (i << 1) + 1
		if l >= n {
			break
		}
		smallest := l
		r := l + 1
		if r < n && h.less(r, l) {
			smallest = r
		}
		if !h.less(smallest, i) {
			break
		}
		(*h)[i], (*h)[smallest] = (*h)[smallest], (*h)[i]
		i = smallest
	}
	return top
}

func parseDay18Part2Grid(input string) (day18Part2Vault, error) {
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

	grid := append([]string(nil), lines[startIdx:endIdx]...)
	if len(grid) == 0 {
		return day18Part2Vault{}, fmt.Errorf("y2019 day18: empty input")
	}

	var vault day18Part2Vault
	var seenKey [day18MaxKeys]bool
	var starts [][2]int

	for r, row := range grid {
		if len(row) == 0 {
			return day18Part2Vault{}, fmt.Errorf("y2019 day18: empty row %d", r)
		}
		for c := 0; c < len(row); c++ {
			ch := row[c]
			switch {
			case ch == '#' || ch == '.':
			case ch == '@':
				starts = append(starts, [2]int{r, c})
			case ch >= 'a' && ch <= 'z':
				k := int(ch - 'a')
				if seenKey[k] {
					return day18Part2Vault{}, fmt.Errorf("y2019 day18: duplicate key %q", ch)
				}
				seenKey[k] = true
				vault.keyPos[k] = [2]int{r, c}
				vault.allKeysMask |= uint32(1) << k
			case ch >= 'A' && ch <= 'Z':
			default:
				return day18Part2Vault{}, fmt.Errorf("y2019 day18: invalid character %q at (%d,%d)", ch, r, c)
			}
		}
	}

	switch len(starts) {
	case 1:
		r, c := starts[0][0], starts[0][1]
		if r < 1 || r+1 >= len(grid) {
			return day18Part2Vault{}, fmt.Errorf("y2019 day18: entrance at (%d,%d) too close to vertical border", r, c)
		}
		for dr := -1; dr <= 1; dr++ {
			if c < 1 || c+1 >= len(grid[r+dr]) {
				return day18Part2Vault{}, fmt.Errorf("y2019 day18: entrance at (%d,%d) too close to horizontal border", r, c)
			}
			for dc := -1; dc <= 1; dc++ {
				if dr == 0 && dc == 0 {
					continue
				}
				if grid[r+dr][c+dc] != '.' {
					return day18Part2Vault{}, fmt.Errorf("y2019 day18: expected '.' around single entrance at (%d,%d)", r+dr, c+dc)
				}
			}
		}

		top := []byte(grid[r-1])
		mid := []byte(grid[r])
		bot := []byte(grid[r+1])
		top[c-1], top[c], top[c+1] = '@', '#', '@'
		mid[c-1], mid[c], mid[c+1] = '#', '#', '#'
		bot[c-1], bot[c], bot[c+1] = '@', '#', '@'
		grid[r-1] = string(top)
		grid[r] = string(mid)
		grid[r+1] = string(bot)

		vault.starts = [day18Part2Robots][2]int{
			{r - 1, c - 1},
			{r - 1, c + 1},
			{r + 1, c - 1},
			{r + 1, c + 1},
		}
	case day18Part2Robots:
		copy(vault.starts[:], starts)
	default:
		return day18Part2Vault{}, fmt.Errorf("y2019 day18: expected 1 or 4 entrances, got %d", len(starts))
	}

	vault.grid = grid
	for k := 0; k < day18MaxKeys; k++ {
		if seenKey[k] {
			vault.presentKeys = append(vault.presentKeys, uint8(k))
		}
	}
	return vault, nil
}

func buildDay18Part2Adjacency(
	ctx context.Context,
	vault day18Part2Vault,
) ([day18Part2NodeCount][]day18Part2TargetEdges, [day18Part2NodeCount][day18MaxKeys]int, error) {
	var adjList [day18Part2NodeCount][]day18Part2TargetEdges
	var minDist [day18Part2NodeCount][day18MaxKeys]int

	rows := len(vault.grid)
	maxCols := 0
	for _, row := range vault.grid {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	sources := make([]int, 0, day18Part2Robots+len(vault.presentKeys))
	for i := 0; i < day18Part2Robots; i++ {
		sources = append(sources, day18Part2StartBase+i)
	}
	for _, k := range vault.presentKeys {
		sources = append(sources, int(k))
	}

	seenMasks := make([][]uint32, rows*maxCols)
	queue := make([]day18BFSNode, 0, 256)
	var perTarget [day18MaxKeys][]day18Edge

	for _, u := range sources {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return adjList, minDist, err
			}
		}

		for k := range perTarget {
			perTarget[k] = nil
		}

		var sr, sc, selfKey int
		if u >= day18Part2StartBase {
			idx := u - day18Part2StartBase
			sr, sc, selfKey = vault.starts[idx][0], vault.starts[idx][1], -1
		} else {
			sr, sc, selfKey = vault.keyPos[u][0], vault.keyPos[u][1], u
		}

		var err error
		queue, err = day18RunSourceBFS(ctx, vault.grid, maxCols, vault.allKeysMask, sr, sc, selfKey, seenMasks, queue, &perTarget)
		if err != nil {
			return adjList, minDist, err
		}

		for _, v := range vault.presentKeys {
			edges := perTarget[v]
			if len(edges) == 0 {
				continue
			}
			adjList[u] = append(adjList[u], day18Part2TargetEdges{
				to:    v,
				edges: edges,
			})
			minDist[u][v] = edges[0].dist
		}
	}

	return adjList, minDist, nil
}

func packDay18Part2State(pos [day18Part2Robots]uint8, mask uint32) uint64 {
	return uint64(mask) |
		(uint64(pos[0]) << 26) |
		(uint64(pos[1]) << 31) |
		(uint64(pos[2]) << 36) |
		(uint64(pos[3]) << 41)
}

func solveDay18Part2(ctx context.Context, input string) (string, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return "", err
		}
	}

	vault, err := parseDay18Part2Grid(input)
	if err != nil {
		return "", err
	}
	if vault.allKeysMask == 0 {
		return "0", nil
	}

	adjList, minDist, err := buildDay18Part2Adjacency(ctx, vault)
	if err != nil {
		return "", err
	}

	var reachableMask uint32
	var owner [day18MaxKeys]int8
	for i := range owner {
		owner[i] = -1
	}
	var compKeys [day18Part2Robots][]uint8
	disjoint := true

	for i := 0; i < day18Part2Robots; i++ {
		for _, t := range adjList[day18Part2StartBase+i] {
			reachableMask |= uint32(1) << t.to
			if owner[t.to] != -1 {
				disjoint = false
			} else {
				owner[t.to] = int8(i)
				compKeys[i] = append(compKeys[i], t.to)
			}
		}
	}
	if reachableMask != vault.allKeysMask {
		return "", fmt.Errorf("y2019 day18: not all keys are reachable")
	}

	heuristic := func(pos [day18Part2Robots]uint8, mask uint32) int {
		if !disjoint {
			return 0
		}
		total := 0
		for i := 0; i < day18Part2Robots; i++ {
			maxD := 0
			p := pos[i]
			for _, k := range compKeys[i] {
				if (mask & (uint32(1) << k)) != 0 {
					continue
				}
				if d := minDist[p][k]; d > maxD {
					maxD = d
				}
			}
			total += maxD
		}
		return total
	}

	startPos := [day18Part2Robots]uint8{
		day18Part2StartBase,
		day18Part2StartBase + 1,
		day18Part2StartBase + 2,
		day18Part2StartBase + 3,
	}
	startState := packDay18Part2State(startPos, 0)
	best := make(map[uint64]int, 32768)
	best[startState] = 0

	var pq day18Part2MinHeap
	pq.push(day18Part2HeapItem{
		state: startState,
		g:     0,
		f:     heuristic(startPos, 0),
	})

	pops := 0
	for len(pq) > 0 {
		if ctx != nil && (pops&4095) == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		pops++

		cur := pq.pop()
		if prev, ok := best[cur.state]; ok && cur.g > prev {
			continue
		}

		mask := uint32(cur.state & day18AllKeysMask)
		if mask == vault.allKeysMask {
			return strconv.Itoa(cur.g), nil
		}

		pos := [day18Part2Robots]uint8{
			uint8((cur.state >> 26) & 31),
			uint8((cur.state >> 31) & 31),
			uint8((cur.state >> 36) & 31),
			uint8((cur.state >> 41) & 31),
		}

		for i := 0; i < day18Part2Robots; i++ {
			for _, target := range adjList[pos[i]] {
				v := target.to
				vBit := uint32(1) << v
				if (mask & vBit) != 0 {
					continue
				}

				for _, e := range target.edges {
					if (e.reqDoors & mask) != e.reqDoors {
						continue
					}
					if (e.keysOnPath & ^mask) != 0 {
						break
					}

					nextPos := pos
					nextPos[i] = v
					nextMask := mask | vBit
					nextG := cur.g + e.dist
					nextState := packDay18Part2State(nextPos, nextMask)
					if prev, ok := best[nextState]; !ok || nextG < prev {
						best[nextState] = nextG
						pq.push(day18Part2HeapItem{
							state: nextState,
							g:     nextG,
							f:     nextG + heuristic(nextPos, nextMask),
						})
					}
					break
				}
			}
		}
	}

	return "", fmt.Errorf("y2019 day18: not all keys are reachable")
}
