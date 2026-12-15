package y2025

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day08Part1DefaultConnections = 1000

func init() {
	registry.Register(2025, 8, 1, solveDay08Part1)
	registry.Register(2025, 8, 2, solveDay08Part2)
}

type day08Point struct {
	x int64
	y int64
	z int64
}

type day08Pair struct {
	dist2 uint64
	i     int
	j     int
}

func parseDay08Points(ctx context.Context, input string) ([]day08Point, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	pts := make([]day08Point, 0, len(lines))
	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		parts := strings.Split(trimmed, ",")
		if len(parts) != 3 {
			return nil, fmt.Errorf("y2025 day08: line %d: expected X,Y,Z coordinates, got %q", i+1, trimmed)
		}

		x, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2025 day08: line %d: invalid x coordinate: %w", i+1, err)
		}
		y, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2025 day08: line %d: invalid y coordinate: %w", i+1, err)
		}
		z, err := strconv.ParseInt(strings.TrimSpace(parts[2]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2025 day08: line %d: invalid z coordinate: %w", i+1, err)
		}

		pts = append(pts, day08Point{x: x, y: y, z: z})
	}

	if len(pts) == 0 {
		return nil, fmt.Errorf("y2025 day08: empty input")
	}

	return pts, nil
}

func absDiffU64(a, b int64) uint64 {
	if a >= b {
		return uint64(a) - uint64(b)
	}
	return uint64(b) - uint64(a)
}

func day08Dist2(a, b day08Point) uint64 {
	dx := absDiffU64(a.x, b.x)
	dy := absDiffU64(a.y, b.y)
	dz := absDiffU64(a.z, b.z)
	return dx*dx + dy*dy + dz*dz
}

func day08PairLess(a, b day08Pair) bool {
	if a.dist2 != b.dist2 {
		return a.dist2 < b.dist2
	}
	if a.i != b.i {
		return a.i < b.i
	}
	return a.j < b.j
}

func day08MaxHeapPush(h []day08Pair, p day08Pair) []day08Pair {
	h = append(h, p)
	idx := len(h) - 1
	for idx > 0 {
		parent := (idx - 1) / 2
		if !day08PairLess(h[parent], h[idx]) {
			break
		}
		h[parent], h[idx] = h[idx], h[parent]
		idx = parent
	}
	return h
}

func day08MaxHeapSiftDown(h []day08Pair, idx int) {
	n := len(h)
	for {
		left := 2*idx + 1
		if left >= n {
			break
		}
		largest := left
		right := left + 1
		if right < n && day08PairLess(h[largest], h[right]) {
			largest = right
		}
		if !day08PairLess(h[idx], h[largest]) {
			break
		}
		h[idx], h[largest] = h[largest], h[idx]
		idx = largest
	}
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	return solveDay08Part1WithConnections(ctx, input, day08Part1DefaultConnections)
}

func solveDay08Part1WithConnections(ctx context.Context, input string, connections int) (string, error) {
	if connections < 0 {
		return "", fmt.Errorf("y2025 day08: invalid connections count %d", connections)
	}

	pts, err := parseDay08Points(ctx, input)
	if err != nil {
		return "", err
	}

	n := len(pts)
	if n < 3 {
		return "", fmt.Errorf("y2025 day08: expected at least 3 junction boxes, got %d", n)
	}

	var closest []day08Pair
	if connections > 0 {
		maxPairs := n * (n - 1) / 2
		capHint := min(connections, maxPairs)
		closest = make([]day08Pair, 0, capHint)

		for i := 0; i < n; i++ {
			if i&31 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			pi := pts[i]
			for j := i + 1; j < n; j++ {
				d2 := day08Dist2(pi, pts[j])
				if len(closest) < connections {
					closest = day08MaxHeapPush(closest, day08Pair{dist2: d2, i: i, j: j})
				} else if d2 <= closest[0].dist2 {
					p := day08Pair{dist2: d2, i: i, j: j}
					if day08PairLess(p, closest[0]) {
						closest[0] = p
						day08MaxHeapSiftDown(closest, 0)
					}
				}
			}
		}
	}

	parent := make([]int, n)
	size := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
		size[i] = 1
	}

	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}

	for _, p := range closest {
		ri := find(p.i)
		rj := find(p.j)
		if ri == rj {
			continue
		}
		if size[ri] < size[rj] {
			ri, rj = rj, ri
		}
		parent[rj] = ri
		size[ri] += size[rj]
	}

	sizes := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if parent[i] == i {
			sizes = append(sizes, size[i])
		}
	}

	if len(sizes) < 3 {
		return "", fmt.Errorf("y2025 day08: expected at least 3 circuits after %d connections, got %d", connections, len(sizes))
	}

	slices.Sort(sizes)
	m := len(sizes)
	product := int64(sizes[m-1]) * int64(sizes[m-2]) * int64(sizes[m-3])
	return strconv.FormatInt(product, 10), nil
}

func makeDay08Pair(pts []day08Point, a, b int) day08Pair {
	if a > b {
		a, b = b, a
	}
	return day08Pair{
		dist2: day08Dist2(pts[a], pts[b]),
		i:     a,
		j:     b,
	}
}

func solveDay08Part2(ctx context.Context, input string) (string, error) {
	pts, err := parseDay08Points(ctx, input)
	if err != nil {
		return "", err
	}

	n := len(pts)
	if n < 2 {
		return "", fmt.Errorf("y2025 day08: expected at least 2 junction boxes, got %d", n)
	}

	inTree := make([]bool, n)
	bestPair := make([]day08Pair, n)
	inTree[0] = true
	for v := 1; v < n; v++ {
		bestPair[v] = makeDay08Pair(pts, 0, v)
	}

	var lastPair day08Pair
	for step := 1; step < n; step++ {
		if step&31 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		u := -1
		for v := 1; v < n; v++ {
			if inTree[v] {
				continue
			}
			if u == -1 || day08PairLess(bestPair[v], bestPair[u]) {
				u = v
			}
		}

		inTree[u] = true
		if step == 1 || day08PairLess(lastPair, bestPair[u]) {
			lastPair = bestPair[u]
		}

		for v := 1; v < n; v++ {
			if inTree[v] {
				continue
			}
			cand := makeDay08Pair(pts, u, v)
			if day08PairLess(cand, bestPair[v]) {
				bestPair[v] = cand
			}
		}
	}

	product := pts[lastPair.i].x * pts[lastPair.j].x
	return strconv.FormatInt(product, 10), nil
}
