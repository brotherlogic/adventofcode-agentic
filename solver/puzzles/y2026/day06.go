package y2026

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 6, 1, solveDay06Part1)
	registry.Register(2026, 6, 2, solveDay06Part2)
}

type day06Graph struct {
	names     []string
	idToIdx   map[string]int
	neighbors [][4]int
	deg       []uint8
}

func (g *day06Graph) intern(name string) int {
	if idx, ok := g.idToIdx[name]; ok {
		return idx
	}
	idx := len(g.names)
	g.idToIdx[name] = idx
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

	g := &day06Graph{
		idToIdx: make(map[string]int),
	}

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

		u := g.intern(uName)
		parts := strings.Split(right, ",")
		for _, part := range parts {
			vName := strings.TrimSpace(part)
			if vName == "" {
				return nil, fmt.Errorf("y2026 day06: line %d: empty neighbor ID", i+1)
			}
			v := g.intern(vName)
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

type day06Grid struct {
	cells []int
	rows  []int
	cols  []int
	n     int
}

func reconstructDay06Grid(ctx context.Context, g *day06Graph) (*day06Grid, error) {
	vCount := len(g.names)
	n := int(math.Round(math.Sqrt(float64(vCount))))
	if n*n != vCount {
		return nil, fmt.Errorf("y2026 day06: vertex count %d is not a square", vCount)
	}
	if n == 1 {
		return &day06Grid{
			cells: []int{0},
			rows:  []int{0},
			cols:  []int{0},
			n:     1,
		}, nil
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
			return nil, fmt.Errorf("y2026 day06: vertex %q has unexpected degree %d", g.names[i], d)
		}
	}

	wantDeg3 := 4 * (n - 2)
	wantDeg4 := (n - 2) * (n - 2)
	if deg2 != 4 || deg3 != wantDeg3 || deg4 != wantDeg4 {
		return nil, fmt.Errorf(
			"y2026 day06: degree histogram (%d, %d, %d) does not match %dx%d grid",
			deg2, deg3, deg4, n, n,
		)
	}

	c0 := corners[0]
	d0, visited, err := day06BFS(ctx, g, c0)
	if err != nil {
		return nil, err
	}
	if visited != vCount {
		return nil, fmt.Errorf("y2026 day06: graph is disconnected (%d of %d reachable)", visited, vCount)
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
			return nil, fmt.Errorf("y2026 day06: corner %q has unexpected distance %d from corner %q", g.names[corner], d0[corner], g.names[c0])
		}
	}
	if adjCornerCount != 2 || oppCornerCount != 1 || c1 == -1 {
		return nil, fmt.Errorf("y2026 day06: invalid corner distances from %q", g.names[c0])
	}

	d1, visited, err := day06BFS(ctx, g, c1)
	if err != nil {
		return nil, err
	}
	if visited != vCount {
		return nil, fmt.Errorf("y2026 day06: graph is disconnected (%d of %d reachable)", visited, vCount)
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
			return nil, fmt.Errorf("y2026 day06: invalid grid coordinates for vertex %q", g.names[v])
		}
		r, c := numR/2, numC/2
		if r < 0 || r >= n || c < 0 || c >= n {
			return nil, fmt.Errorf("y2026 day06: coordinate (%d, %d) out of bounds for %dx%d grid", r, c, n, n)
		}
		pos := r*n + c
		if grid[pos] != -1 {
			return nil, fmt.Errorf("y2026 day06: duplicate vertex at grid coordinate (%d, %d)", r, c)
		}
		grid[pos] = v
		rows[v] = r
		cols[v] = c
	}

	for u := 0; u < vCount; u++ {
		if u&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for k := uint8(0); k < g.deg[u]; k++ {
			w := g.neighbors[u][k]
			if day06AbsDiff(rows[u], rows[w])+day06AbsDiff(cols[u], cols[w]) != 1 {
				return nil, fmt.Errorf("y2026 day06: non-orthogonal edge between %q and %q", g.names[u], g.names[w])
			}
		}
	}

	return &day06Grid{
		cells: grid,
		rows:  rows,
		cols:  cols,
		n:     n,
	}, nil
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	g, err := parseDay06Graph(ctx, input)
	if err != nil {
		return "", err
	}

	grid, err := reconstructDay06Grid(ctx, g)
	if err != nil {
		return "", err
	}
	if grid.n%2 == 0 {
		return "", fmt.Errorf("y2026 day06: grid dimension %d is even; no unique middle light", grid.n)
	}

	mid := grid.n / 2
	return g.names[grid.cells[mid*grid.n+mid]], nil
}

type day06Point struct {
	x int64
	y int64
}

type day06Anchor struct {
	id  string
	pos day06Point
}

func bigMulSub(a, b, c, d *big.Int) *big.Int {
	ab := new(big.Int).Mul(a, b)
	cd := new(big.Int).Mul(c, d)
	return ab.Sub(ab, cd)
}

func bigMulAdd(a, b, c, d *big.Int) *big.Int {
	ab := new(big.Int).Mul(a, b)
	cd := new(big.Int).Mul(c, d)
	return ab.Add(ab, cd)
}

func solveDay06Part2WithConfig(ctx context.Context, input string, anchors [3]day06Anchor, targetID string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	g, err := parseDay06Graph(ctx, input)
	if err != nil {
		return "", err
	}

	grid, err := reconstructDay06Grid(ctx, g)
	if err != nil {
		return "", err
	}

	var aIdx [3]int
	for i, a := range anchors {
		idx, ok := g.idToIdx[a.id]
		if !ok {
			return "", fmt.Errorf("y2026 day06: anchor light %q not found in grid", a.id)
		}
		aIdx[i] = idx
	}

	tIdx, ok := g.idToIdx[targetID]
	if !ok {
		return "", fmt.Errorf("y2026 day06: target light %q not found in grid", targetID)
	}

	r1, c1 := grid.rows[aIdx[0]], grid.cols[aIdx[0]]
	dr2 := big.NewInt(int64(grid.rows[aIdx[1]] - r1))
	dc2 := big.NewInt(int64(grid.cols[aIdx[1]] - c1))
	dr3 := big.NewInt(int64(grid.rows[aIdx[2]] - r1))
	dc3 := big.NewInt(int64(grid.cols[aIdx[2]] - c1))

	det := bigMulSub(dr2, dc3, dc2, dr3)
	if det.Sign() == 0 {
		return "", fmt.Errorf("y2026 day06: anchor lights %q, %q, %q are collinear", anchors[0].id, anchors[1].id, anchors[2].id)
	}

	x1 := big.NewInt(anchors[0].pos.x)
	y1 := big.NewInt(anchors[0].pos.y)
	dx2 := big.NewInt(anchors[1].pos.x - anchors[0].pos.x)
	dy2 := big.NewInt(anchors[1].pos.y - anchors[0].pos.y)
	dx3 := big.NewInt(anchors[2].pos.x - anchors[0].pos.x)
	dy3 := big.NewInt(anchors[2].pos.y - anchors[0].pos.y)

	erxNum := bigMulSub(dc3, dx2, dc2, dx3)
	eryNum := bigMulSub(dc3, dy2, dc2, dy3)
	ecxNum := bigMulSub(dr2, dx3, dr3, dx2)
	ecyNum := bigMulSub(dr2, dy3, dr3, dy2)

	lenR2 := bigMulAdd(erxNum, erxNum, eryNum, eryNum)
	lenC2 := bigMulAdd(ecxNum, ecxNum, ecyNum, ecyNum)
	dot := bigMulAdd(erxNum, ecxNum, eryNum, ecyNum)
	if lenR2.Sign() <= 0 || lenR2.Cmp(lenC2) != 0 || dot.Sign() != 0 {
		return "", fmt.Errorf("y2026 day06: anchor positions do not form a valid orthogonal square-grid transform")
	}

	drt := big.NewInt(int64(grid.rows[tIdx] - r1))
	dct := big.NewInt(int64(grid.cols[tIdx] - c1))
	dxNum := bigMulAdd(drt, erxNum, dct, ecxNum)
	dyNum := bigMulAdd(drt, eryNum, dct, ecyNum)

	qx, remX := new(big.Int).QuoRem(dxNum, det, new(big.Int))
	qy, remY := new(big.Int).QuoRem(dyNum, det, new(big.Int))
	if remX.Sign() != 0 || remY.Sign() != 0 {
		return "", fmt.Errorf("y2026 day06: target light %q has non-integer coordinates", targetID)
	}

	xt := new(big.Int).Add(x1, qx)
	yt := new(big.Int).Add(y1, qy)
	return fmt.Sprintf("%s,%s", xt.String(), yt.String()), nil
}

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	anchors := [3]day06Anchor{
		{id: "1", pos: day06Point{x: 47, y: 30}},
		{id: "2", pos: day06Point{x: 29, y: 59}},
		{id: "3", pos: day06Point{x: 56, y: 35}},
	}
	return solveDay06Part2WithConfig(ctx, input, anchors, "2026")
}
