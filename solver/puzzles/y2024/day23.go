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
