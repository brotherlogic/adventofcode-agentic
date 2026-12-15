package y2024

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 23, 1, solveDay23Part1)
	registry.Register(2024, 23, 2, solveDay23Part2)
}

type day23Graph struct {
	names       []string
	upper       [][]int
	upperSet    []map[int]struct{}
	startsWithT []bool
}

func parseDay23Graph(ctx context.Context, input string) (*day23Graph, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	type rawEdge struct {
		a string
		b string
	}

	nameSet := make(map[string]struct{})
	edges := make([]rawEdge, 0, len(lines))
	nonEmptyLines := 0

	for i, raw := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		nonEmptyLines++

		parts := strings.Split(trimmed, "-")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2024 day23: invalid connection %q on line %d", trimmed, i+1)
		}

		a := strings.TrimSpace(parts[0])
		b := strings.TrimSpace(parts[1])
		if a == "" || b == "" {
			return nil, fmt.Errorf("y2024 day23: invalid connection %q on line %d", trimmed, i+1)
		}

		nameSet[a] = struct{}{}
		nameSet[b] = struct{}{}
		if a != b {
			edges = append(edges, rawEdge{a: a, b: b})
		}
	}

	if nonEmptyLines == 0 {
		return nil, fmt.Errorf("y2024 day23: empty input")
	}

	names := make([]string, 0, len(nameSet))
	for name := range nameSet {
		names = append(names, name)
	}
	slices.Sort(names)

	n := len(names)
	nameToID := make(map[string]int, n)
	startsWithT := make([]bool, n)
	upperSet := make([]map[int]struct{}, n)
	for i, name := range names {
		nameToID[name] = i
		startsWithT[i] = strings.HasPrefix(name, "t")
		upperSet[i] = make(map[int]struct{})
	}

	for _, e := range edges {
		u := nameToID[e.a]
		v := nameToID[e.b]
		if u > v {
			u, v = v, u
		}
		upperSet[u][v] = struct{}{}
	}

	upper := make([][]int, n)
	for u := 0; u < n; u++ {
		if len(upperSet[u]) == 0 {
			continue
		}
		nbrs := make([]int, 0, len(upperSet[u]))
		for v := range upperSet[u] {
			nbrs = append(nbrs, v)
		}
		slices.Sort(nbrs)
		upper[u] = nbrs
	}

	return &day23Graph{
		names:       names,
		upper:       upper,
		upperSet:    upperSet,
		startsWithT: startsWithT,
	}, nil
}

func countDay23Triangles(ctx context.Context, g *day23Graph) (total int, withT int, err error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}

	for u, nbrs := range g.upper {
		if u&31 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, 0, err
			}
		}

		uHasT := g.startsWithT[u]
		for i := 0; i < len(nbrs); i++ {
			v := nbrs[i]
			uvHasT := uHasT || g.startsWithT[v]
			vUpper := g.upperSet[v]
			for j := i + 1; j < len(nbrs); j++ {
				w := nbrs[j]
				if _, ok := vUpper[w]; ok {
					total++
					if uvHasT || g.startsWithT[w] {
						withT++
					}
				}
			}
		}
	}

	return total, withT, nil
}

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	g, err := parseDay23Graph(ctx, input)
	if err != nil {
		return "", err
	}

	_, withT, err := countDay23Triangles(ctx, g)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(withT), nil
}

func (g *day23Graph) hasEdge(u, v int) bool {
	if u == v {
		return false
	}
	if u > v {
		u, v = v, u
	}
	_, ok := g.upperSet[u][v]
	return ok
}

func (g *day23Graph) countNeighbors(v int, nodes []int) int {
	count := 0
	for _, x := range nodes {
		if g.hasEdge(v, x) {
			count++
		}
	}
	return count
}

func (g *day23Graph) filterNeighbors(v int, nodes []int) []int {
	var out []int
	for _, x := range nodes {
		if g.hasEdge(v, x) {
			out = append(out, x)
		}
	}
	return out
}

func findDay23MaxClique(ctx context.Context, g *day23Graph) ([]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	n := len(g.names)
	lower := make([][]int, n)
	for u := 0; u < n; u++ {
		for _, v := range g.upper[u] {
			lower[v] = append(lower[v], u)
		}
	}

	var best []int
	steps := 0

	var bk func(r, p, x []int) error
	bk = func(r, p, x []int) error {
		steps++
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		if len(p) == 0 {
			if len(x) == 0 && len(r) > len(best) {
				best = append(best[:0], r...)
			}
			return nil
		}

		if len(r)+len(p) <= len(best) {
			return nil
		}

		pivot := p[0]
		pivotDeg := -1
		for _, cand := range p {
			deg := g.countNeighbors(cand, p)
			if deg > pivotDeg {
				pivotDeg = deg
				pivot = cand
			}
		}
		for _, cand := range x {
			deg := g.countNeighbors(cand, p)
			if deg > pivotDeg {
				pivotDeg = deg
				pivot = cand
			}
		}

		var candidates []int
		for _, v := range p {
			if !g.hasEdge(pivot, v) {
				candidates = append(candidates, v)
			}
		}

		curP := slices.Clone(p)
		curX := slices.Clone(x)
		for _, v := range candidates {
			if len(r)+len(curP) <= len(best) {
				break
			}

			nextR := append(slices.Clone(r), v)
			if err := bk(nextR, g.filterNeighbors(v, curP), g.filterNeighbors(v, curX)); err != nil {
				return err
			}

			if idx := slices.Index(curP, v); idx >= 0 {
				curP = slices.Delete(curP, idx, idx+1)
			}
			curX = append(curX, v)
		}

		return nil
	}

	for u := 0; u < n; u++ {
		if u&31 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if 1+len(g.upper[u]) <= len(best) {
			continue
		}
		if err := bk([]int{u}, g.upper[u], lower[u]); err != nil {
			return nil, err
		}
	}

	slices.Sort(best)
	return best, nil
}

func solveDay23Part2(ctx context.Context, input string) (string, error) {
	g, err := parseDay23Graph(ctx, input)
	if err != nil {
		return "", err
	}

	clique, err := findDay23MaxClique(ctx, g)
	if err != nil {
		return "", err
	}

	names := make([]string, len(clique))
	for i, id := range clique {
		names[i] = g.names[id]
	}

	return strings.Join(names, ","), nil
}
