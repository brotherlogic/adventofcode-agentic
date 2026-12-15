package y2026

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 6, 1, solveDay06Part1)
}

type day06Graph struct {
	names     []string
	neighbors [][4]int
	deg       []uint8
}

func (g *day06Graph) intern(name string, idToIdx map[string]int) int {
	if idx, ok := idToIdx[name]; ok {
		return idx
	}
	idx := len(g.names)
	idToIdx[name] = idx
	g.names = append(g.names, name)
	g.neighbors = append(g.neighbors, [4]int{})
	g.deg = append(g.deg, 0)
	return idx
}

func (g *day06Graph) addEdge(u, v int) error {
	for i := uint8(0); i < g.deg[u]; i++ {
		if g.neighbors[u][i] == v {
			return nil
		}
	}
	if g.deg[u] == 4 {
		return fmt.Errorf("y2026 day06: vertex %q degree exceeds 4", g.names[u])
	}
	if g.deg[v] == 4 {
		return fmt.Errorf("y2026 day06: vertex %q degree exceeds 4", g.names[v])
	}
	g.neighbors[u][g.deg[u]] = v
	g.deg[u]++
	g.neighbors[v][g.deg[v]] = u
	g.deg[v]++
	return nil
}

func parseDay06Graph(ctx context.Context, input string) (*day06Graph, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	g := &day06Graph{}
	idToIdx := make(map[string]int)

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

		left, right, ok := strings.Cut(trimmed, "-")
		if !ok {
			return nil, fmt.Errorf("y2026 day06: line %d: missing '-' separator", i+1)
		}

		uName := strings.TrimSpace(left)
		right = strings.TrimSpace(right)
		if uName == "" {
			return nil, fmt.Errorf("y2026 day06: line %d: empty light ID", i+1)
		}
		if right == "" {
			return nil, fmt.Errorf("y2026 day06: line %d: empty neighbor list", i+1)
		}

		u := g.intern(uName, idToIdx)
		parts := strings.Split(right, ",")
		for _, part := range parts {
			vName := strings.TrimSpace(part)
			if vName == "" {
				return nil, fmt.Errorf("y2026 day06: line %d: empty neighbor ID", i+1)
			}
			v := g.intern(vName, idToIdx)
			if u == v {
				return nil, fmt.Errorf("y2026 day06: line %d: self-loop on %q", i+1, uName)
			}
			if err := g.addEdge(u, v); err != nil {
				return nil, fmt.Errorf("y2026 day06: line %d: %w", i+1, err)
			}
		}
	}

	if len(g.names) == 0 {
		return nil, fmt.Errorf("y2026 day06: empty input")
	}

	return g, nil
}

func day06BFS(ctx context.Context, g *day06Graph, start int) ([]int, int, error) {
	vCount := len(g.names)
	dist := make([]int, vCount)
	for i := range dist {
		dist[i] = -1
	}

	queue := make([]int, 0, vCount)
	dist[start] = 0
	queue = append(queue, start)

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
		}
		u := queue[head]
		du := dist[u]
		for k := uint8(0); k < g.deg[u]; k++ {
			v := g.neighbors[u][k]
			if dist[v] == -1 {
				dist[v] = du + 1
				queue = append(queue, v)
			}
		}
	}

	return dist, len(queue), nil
}

func day06AbsDiff(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

func reconstructDay06Grid(ctx context.Context, g *day06Graph) ([]int, int, error) {
	vCount := len(g.names)
	n := int(math.Round(math.Sqrt(float64(vCount))))
	if n*n != vCount {
		return nil, 0, fmt.Errorf("y2026 day06: vertex count %d is not a square", vCount)
	}
	if n == 1 {
		return []int{0}, 1, nil
	}

	corners := make([]int, 0, 4)
	var deg2, deg3, deg4 int
	for i, d := range g.deg {
		switch d {
		case 2:
			deg2++
			corners = append(corners, i)
		case 3:
			deg3++
		case 4:
			deg4++
		default:
			return nil, 0, fmt.Errorf("y2026 day06: vertex %q has unexpected degree %d", g.names[i], d)
		}
	}

	wantDeg3 := 4 * (n - 2)
	wantDeg4 := (n - 2) * (n - 2)
	if deg2 != 4 || deg3 != wantDeg3 || deg4 != wantDeg4 {
		return nil, 0, fmt.Errorf(
			"y2026 day06: degree histogram (%d, %d, %d) does not match %dx%d grid",
			deg2, deg3, deg4, n, n,
		)
	}

	c0 := corners[0]
	d0, visited, err := day06BFS(ctx, g, c0)
	if err != nil {
		return nil, 0, err
	}
	if visited != vCount {
		return nil, 0, fmt.Errorf("y2026 day06: graph is disconnected (%d of %d reachable)", visited, vCount)
	}

	c1 := -1
	adjCornerCount := 0
	oppCornerCount := 0
	for _, corner := range corners[1:] {
		switch d0[corner] {
		case n - 1:
			adjCornerCount++
			if c1 == -1 {
				c1 = corner
			}
		case 2 * (n - 1):
			oppCornerCount++
		default:
			return nil, 0, fmt.Errorf("y2026 day06: corner %q has unexpected distance %d from corner %q", g.names[corner], d0[corner], g.names[c0])
		}
	}
	if adjCornerCount != 2 || oppCornerCount != 1 || c1 == -1 {
		return nil, 0, fmt.Errorf("y2026 day06: invalid corner distances from %q", g.names[c0])
	}

	d1, visited, err := day06BFS(ctx, g, c1)
	if err != nil {
		return nil, 0, err
	}
	if visited != vCount {
		return nil, 0, fmt.Errorf("y2026 day06: graph is disconnected (%d of %d reachable)", visited, vCount)
	}

	grid := make([]int, vCount)
	for i := range grid {
		grid[i] = -1
	}
	rows := make([]int, vCount)
	cols := make([]int, vCount)

	for v := 0; v < vCount; v++ {
		numR := d0[v] + d1[v] - (n - 1)
		numC := d0[v] - d1[v] + (n - 1)
		if numR < 0 || numR%2 != 0 || numC < 0 || numC%2 != 0 {
			return nil, 0, fmt.Errorf("y2026 day06: invalid grid coordinates for vertex %q", g.names[v])
		}
		r, c := numR/2, numC/2
		if r < 0 || r >= n || c < 0 || c >= n {
			return nil, 0, fmt.Errorf("y2026 day06: coordinate (%d, %d) out of bounds for %dx%d grid", r, c, n, n)
		}
		pos := r*n + c
		if grid[pos] != -1 {
			return nil, 0, fmt.Errorf("y2026 day06: duplicate vertex at grid coordinate (%d, %d)", r, c)
		}
		grid[pos] = v
		rows[v] = r
		cols[v] = c
	}

	for u := 0; u < vCount; u++ {
		if u&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
		}
		for k := uint8(0); k < g.deg[u]; k++ {
			w := g.neighbors[u][k]
			if day06AbsDiff(rows[u], rows[w])+day06AbsDiff(cols[u], cols[w]) != 1 {
				return nil, 0, fmt.Errorf("y2026 day06: non-orthogonal edge between %q and %q", g.names[u], g.names[w])
			}
		}
	}

	return grid, n, nil
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	g, err := parseDay06Graph(ctx, input)
	if err != nil {
		return "", err
	}

	grid, n, err := reconstructDay06Grid(ctx, g)
	if err != nil {
		return "", err
	}
	if n%2 == 0 {
		return "", fmt.Errorf("y2026 day06: grid dimension %d is even; no unique middle light", n)
	}

	mid := n / 2
	return g.names[grid[mid*n+mid]], nil
}
