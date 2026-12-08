package y2016

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 22, 1, solveDay22Part1)
	registry.Register(2016, 22, 2, solveDay22Part2)
}

type gridNode struct {
	x      int
	y      int
	size   int
	used   int
	avail  int
	usePct int
}

const day22NodePrefix = "/dev/grid/node-x"

// parseDay22NonNegInt parses a base-10 non-negative integer.
func parseDay22NonNegInt(s string) (int, error) {
	if s == "" {
		return 0, errors.New("empty integer")
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if v < 0 {
		return 0, fmt.Errorf("negative integer %d", v)
	}
	return v, nil
}

// parseDay22SuffixedInt parses a non-negative integer followed by a required suffix.
func parseDay22SuffixedInt(s, suffix string) (int, error) {
	numStr, ok := strings.CutSuffix(s, suffix)
	if !ok {
		return 0, fmt.Errorf("missing %q suffix in %q", suffix, s)
	}
	return parseDay22NonNegInt(numStr)
}

// parseDay22NodeName parses "/dev/grid/node-x<X>-y<Y>" into non-negative (x, y) coordinates.
func parseDay22NodeName(name string) (int, int, error) {
	coords, ok := strings.CutPrefix(name, day22NodePrefix)
	if !ok {
		return 0, 0, fmt.Errorf("invalid node path %q", name)
	}
	xStr, yStr, ok := strings.Cut(coords, "-y")
	if !ok {
		return 0, 0, fmt.Errorf("missing -y coordinate in %q", name)
	}
	x, err := parseDay22NonNegInt(xStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid x coordinate in %q: %w", name, err)
	}
	y, err := parseDay22NonNegInt(yStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid y coordinate in %q: %w", name, err)
	}
	return x, y, nil
}

// parseDay22Nodes parses df output lines into a slice of storage grid nodes.
func parseDay22Nodes(input string) ([]gridNode, error) {
	lines := strings.Split(input, "\n")
	nodes := make([]gridNode, 0, len(lines))
	seen := make(map[[2]int]struct{}, len(lines))

	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.Contains(line, "# df") || strings.HasPrefix(line, "root@") || strings.HasPrefix(line, "Filesystem") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 5 {
			return nil, fmt.Errorf("y2016 day22: expected 5 fields on line %d, got %d (%q)", i+1, len(fields), line)
		}

		x, y, err := parseDay22NodeName(fields[0])
		if err != nil {
			return nil, fmt.Errorf("y2016 day22: line %d: %w", i+1, err)
		}
		coord := [2]int{x, y}
		if _, dup := seen[coord]; dup {
			return nil, fmt.Errorf("y2016 day22: duplicate coordinates (%d, %d) on line %d", x, y, i+1)
		}
		seen[coord] = struct{}{}

		size, err := parseDay22SuffixedInt(fields[1], "T")
		if err != nil {
			return nil, fmt.Errorf("y2016 day22: invalid size on line %d: %w", i+1, err)
		}
		used, err := parseDay22SuffixedInt(fields[2], "T")
		if err != nil {
			return nil, fmt.Errorf("y2016 day22: invalid used on line %d: %w", i+1, err)
		}
		avail, err := parseDay22SuffixedInt(fields[3], "T")
		if err != nil {
			return nil, fmt.Errorf("y2016 day22: invalid avail on line %d: %w", i+1, err)
		}
		usePct, err := parseDay22SuffixedInt(fields[4], "%")
		if err != nil {
			return nil, fmt.Errorf("y2016 day22: invalid use%% on line %d: %w", i+1, err)
		}

		nodes = append(nodes, gridNode{
			x:      x,
			y:      y,
			size:   size,
			used:   used,
			avail:  avail,
			usePct: usePct,
		})
	}

	if len(nodes) == 0 {
		return nil, errors.New("y2016 day22: empty input")
	}

	return nodes, nil
}

// countViablePairs counts ordered pairs (A, B) with A != B, A.used > 0, and A.used <= B.avail.
func countViablePairs(nodes []gridNode) int64 {
	avails := make([]int, len(nodes))
	for i, n := range nodes {
		avails[i] = n.avail
	}
	slices.Sort(avails)

	var count int64
	for _, n := range nodes {
		if n.used == 0 {
			continue
		}
		idx := sort.SearchInts(avails, n.used)
		matches := len(avails) - idx
		if n.used <= n.avail {
			matches--
		}
		count += int64(matches)
	}
	return count
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	nodes, err := parseDay22Nodes(input)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(countViablePairs(nodes), 10), nil
}

type day22SearchItem struct {
	goalIdx  int
	emptyIdx int
	g        int
	f        int
}

type day22PriorityQueue []day22SearchItem

func (pq day22PriorityQueue) Len() int { return len(pq) }

func (pq day22PriorityQueue) Less(i, j int) bool {
	if pq[i].f != pq[j].f {
		return pq[i].f < pq[j].f
	}
	return pq[i].g > pq[j].g
}

func (pq day22PriorityQueue) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }

func (pq *day22PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(day22SearchItem))
}

func (pq *day22PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func day22Heuristic(goalIdx, emptyIdx, width int) int {
	gx, gy := goalIdx%width, goalIdx/width
	if gx == 0 && gy == 0 {
		return 0
	}
	ex, ey := emptyIdx%width, emptyIdx/width
	dx := ex - gx
	if dx < 0 {
		dx = -dx
	}
	dy := ey - gy
	if dy < 0 {
		dy = -dy
	}
	emptyDist := dx + dy - 1
	if emptyDist < 0 {
		emptyDist = 0
	}
	hi, lo := gx, gy
	if lo > hi {
		hi, lo = lo, hi
	}
	var rest int
	if hi == lo {
		rest = 6*hi - 3
	} else {
		rest = 5*hi + lo - 5
	}
	return emptyDist + 1 + rest
}

func solveDay22Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	nodes, err := parseDay22Nodes(input)
	if err != nil {
		return "", err
	}

	var maxX, maxY int
	var hasTarget bool
	var goalNode gridNode
	var hasGoal bool
	var emptyNodes []gridNode

	for _, n := range nodes {
		if n.x > maxX {
			maxX = n.x
		}
		if n.y > maxY {
			maxY = n.y
		}
		if n.x == 0 && n.y == 0 {
			hasTarget = true
		}
		if n.y == 0 && (!hasGoal || n.x > goalNode.x) {
			goalNode = n
			hasGoal = true
		}
		if n.used == 0 {
			emptyNodes = append(emptyNodes, n)
		}
	}

	if !hasTarget || !hasGoal {
		return "", errors.New("y2016 day22: missing target node at (0, 0)")
	}
	if goalNode.x == 0 {
		return "0", nil
	}
	if len(emptyNodes) != 1 {
		return "", fmt.Errorf("y2016 day22: expected exactly 1 empty node, got %d", len(emptyNodes))
	}

	emptyNode := emptyNodes[0]
	maxEmptyCap := emptyNode.size
	for changed := true; changed; {
		changed = false
		for _, n := range nodes {
			if n.used <= maxEmptyCap && n.size > maxEmptyCap {
				maxEmptyCap = n.size
				changed = true
			}
		}
	}

	width := maxX + 1
	height := maxY + 1
	total := width * height
	present := make([]bool, total)
	wall := make([]bool, total)
	size := make([]int, total)

	for _, n := range nodes {
		idx := n.y*width + n.x
		present[idx] = true
		size[idx] = n.size
		if n.used > maxEmptyCap {
			wall[idx] = true
		}
	}

	const targetIdx = 0
	goalIdx := goalNode.y*width + goalNode.x
	emptyIdx := emptyNode.y*width + emptyNode.x
	goalUsed := goalNode.used

	if wall[goalIdx] {
		return "", errors.New("y2016 day22: goal node data is too large to move")
	}
	if size[targetIdx] < goalUsed {
		return "", fmt.Errorf("y2016 day22: target (0, 0) capacity %dT cannot hold goal data %dT", size[targetIdx], goalUsed)
	}
	if wall[targetIdx] {
		return "", errors.New("y2016 day22: target node at (0, 0) is immovable")
	}

	encode := func(g, e int) uint64 {
		return (uint64(g) << 32) | uint64(e)
	}

	dist := make(map[uint64]int, 4096)
	startKey := encode(goalIdx, emptyIdx)
	dist[startKey] = 0

	pq := day22PriorityQueue{
		{
			goalIdx:  goalIdx,
			emptyIdx: emptyIdx,
			g:        0,
			f:        day22Heuristic(goalIdx, emptyIdx, width),
		},
	}
	heap.Init(&pq)

	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	pops := 0

	for pq.Len() > 0 {
		pops++
		if pops&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		item := heap.Pop(&pq).(day22SearchItem)
		key := encode(item.goalIdx, item.emptyIdx)
		if bestG, ok := dist[key]; ok && item.g > bestG {
			continue
		}

		if item.goalIdx == targetIdx {
			return strconv.Itoa(item.g), nil
		}

		ex, ey := item.emptyIdx%width, item.emptyIdx/width
		for _, d := range dirs {
			nx, ny := ex+d[0], ey+d[1]
			if nx < 0 || nx >= width || ny < 0 || ny >= height {
				continue
			}
			nIdx := ny*width + nx
			if !present[nIdx] || wall[nIdx] {
				continue
			}

			nextGoal := item.goalIdx
			if nIdx == item.goalIdx {
				if size[item.emptyIdx] < goalUsed {
					continue
				}
				nextGoal = item.emptyIdx
			}

			nextEmpty := nIdx
			nextG := item.g + 1
			nextKey := encode(nextGoal, nextEmpty)
			if prevG, ok := dist[nextKey]; !ok || nextG < prevG {
				dist[nextKey] = nextG
				heap.Push(&pq, day22SearchItem{
					goalIdx:  nextGoal,
					emptyIdx: nextEmpty,
					g:        nextG,
					f:        nextG + day22Heuristic(nextGoal, nextEmpty, width),
				})
			}
		}
	}

	return "", errors.New("y2016 day22: no valid move sequence to reach (0, 0)")
}
