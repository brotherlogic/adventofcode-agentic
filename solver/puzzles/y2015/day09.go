package y2015

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const maxDay09Locations = 20

func init() {
	registry.Register(2015, 9, 1, solveDay09Part1)
	registry.Register(2015, 9, 2, solveDay09Part2)
}

type day09Graph struct {
	n       int
	dist    [][]int
	hasEdge [][]bool
}

type day09Edge struct {
	u, v int
	dist int
}

func parseDay09Graph(ctx context.Context, input string) (*day09Graph, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	locIndex := make(map[string]int)
	getIndex := func(name string) (int, error) {
		if idx, ok := locIndex[name]; ok {
			return idx, nil
		}
		if len(locIndex) >= maxDay09Locations {
			return 0, fmt.Errorf("too many locations (max %d)", maxDay09Locations)
		}
		idx := len(locIndex)
		locIndex[name] = idx
		return idx, nil
	}

	var edges []day09Edge
	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		eqParts := strings.Split(line, " = ")
		if len(eqParts) != 2 {
			return nil, fmt.Errorf("y2015 day09: line %d: expected '<locA> to <locB> = <distance>'", i+1)
		}

		locParts := strings.Split(eqParts[0], " to ")
		if len(locParts) != 2 {
			return nil, fmt.Errorf("y2015 day09: line %d: expected '<locA> to <locB>'", i+1)
		}

		locA := strings.TrimSpace(locParts[0])
		locB := strings.TrimSpace(locParts[1])
		if locA == "" || locB == "" {
			return nil, fmt.Errorf("y2015 day09: line %d: empty location name", i+1)
		}
		if locA == locB {
			return nil, fmt.Errorf("y2015 day09: line %d: self-loop on %q", i+1, locA)
		}

		distVal, err := strconv.Atoi(strings.TrimSpace(eqParts[1]))
		if err != nil || distVal < 0 {
			return nil, fmt.Errorf("y2015 day09: line %d: invalid non-negative distance %q", i+1, eqParts[1])
		}

		u, err := getIndex(locA)
		if err != nil {
			return nil, fmt.Errorf("y2015 day09: line %d: %w", i+1, err)
		}
		v, err := getIndex(locB)
		if err != nil {
			return nil, fmt.Errorf("y2015 day09: line %d: %w", i+1, err)
		}

		edges = append(edges, day09Edge{u: u, v: v, dist: distVal})
	}

	if len(edges) == 0 {
		return nil, fmt.Errorf("y2015 day09: empty input")
	}

	n := len(locIndex)
	dist := make([][]int, n)
	hasEdge := make([][]bool, n)
	for i := range n {
		dist[i] = make([]int, n)
		hasEdge[i] = make([]bool, n)
	}

	for _, e := range edges {
		if hasEdge[e.u][e.v] {
			if dist[e.u][e.v] != e.dist {
				return nil, fmt.Errorf("y2015 day09: conflicting distance for edge (%d, %d): %d vs %d", e.u, e.v, dist[e.u][e.v], e.dist)
			}
			continue
		}
		hasEdge[e.u][e.v] = true
		hasEdge[e.v][e.u] = true
		dist[e.u][e.v] = e.dist
		dist[e.v][e.u] = e.dist
	}

	return &day09Graph{
		n:       n,
		dist:    dist,
		hasEdge: hasEdge,
	}, nil
}

// day09ShortestPath computes the minimum Hamiltonian path cost using Held-Karp bitmask DP.
func day09ShortestPath(ctx context.Context, g *day09Graph) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	const inf = math.MaxInt / 4
	n := g.n
	totalMasks := 1 << n

	dp := make([]int, totalMasks*n)
	for i := range dp {
		dp[i] = inf
	}
	for u := range n {
		dp[(1<<u)*n+u] = 0
	}

	for mask := 1; mask < totalMasks; mask++ {
		if mask&255 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		base := mask * n
		for u := range n {
			if mask&(1<<u) == 0 {
				continue
			}
			cur := dp[base+u]
			if cur >= inf {
				continue
			}
			for v := range n {
				if mask&(1<<v) != 0 || !g.hasEdge[u][v] {
					continue
				}
				nextIdx := (mask|(1<<v))*n + v
				if cand := cur + g.dist[u][v]; cand < dp[nextIdx] {
					dp[nextIdx] = cand
				}
			}
		}
	}

	fullMaskBase := (totalMasks - 1) * n
	best := inf
	for u := range n {
		if dp[fullMaskBase+u] < best {
			best = dp[fullMaskBase+u]
		}
	}
	if best == inf {
		return 0, fmt.Errorf("y2015 day09: no Hamiltonian path visits all locations")
	}

	return best, nil
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	g, err := parseDay09Graph(ctx, input)
	if err != nil {
		return "", err
	}

	best, err := day09ShortestPath(ctx, g)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(best), nil
}

// day09LongestPath computes the maximum Hamiltonian path cost using Held-Karp bitmask DP.
func day09LongestPath(ctx context.Context, g *day09Graph) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	n := g.n
	totalMasks := 1 << n

	dp := make([]int, totalMasks*n)
	for i := range dp {
		dp[i] = -1
	}
	for u := range n {
		dp[(1<<u)*n+u] = 0
	}

	for mask := 1; mask < totalMasks; mask++ {
		if mask&255 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		base := mask * n
		for u := range n {
			if mask&(1<<u) == 0 {
				continue
			}
			cur := dp[base+u]
			if cur < 0 {
				continue
			}
			for v := range n {
				if mask&(1<<v) != 0 || !g.hasEdge[u][v] {
					continue
				}
				nextIdx := (mask|(1<<v))*n + v
				if cand := cur + g.dist[u][v]; cand > dp[nextIdx] {
					dp[nextIdx] = cand
				}
			}
		}
	}

	fullMaskBase := (totalMasks - 1) * n
	best := -1
	for u := range n {
		if dp[fullMaskBase+u] > best {
			best = dp[fullMaskBase+u]
		}
	}
	if best < 0 {
		return 0, fmt.Errorf("y2015 day09: no Hamiltonian path visits all locations")
	}

	return best, nil
}

func solveDay09Part2(ctx context.Context, input string) (string, error) {
	g, err := parseDay09Graph(ctx, input)
	if err != nil {
		return "", err
	}

	best, err := day09LongestPath(ctx, g)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(best), nil
}
