package y2026

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day06SampleInput = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

func TestSolveDay06Part1Sample(t *testing.T) {
	got, err := solveDay06Part1(context.Background(), day06SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestSolveDay06Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "duplicated undirected edges",
			input: `4-9,1
9-2,4,6
2-5,9
1-4,6,4
6-9,8,1,5
5-7,6,2
3-1,8
8-3,6,7
7-8,5
`,
			want: "6",
		},
		{
			name: "same light on LHS of multiple lines",
			input: `7-8
6-9
6-8
1-4
1-6
5-7
5-6,2
9-2,4
3-1
8-3
`,
			want: "6",
		},
		{
			name:  "crlf cr blank lines and extra whitespace",
			input: "\r\n  7 - 8 \r\n\r\n\t6 - 9 , 8 \t\r1-4,6\r\n\n5 - 7, 6, 2\n9-2,4\r3-1\n  8-3  \n\n",
			want:  "6",
		},
		{
			name: "arbitrary string and large numeric IDs",
			input: `alpha-beta,gamma
beta-99999999999999999999,center
99999999999999999999-delta
gamma-center,epsilon
center-delta,eta
delta-theta
epsilon-eta
eta-theta
`,
			want: "center",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay06Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func generateDay06GridInput(n int, seed int64, duplicateEdges bool) (input string, wantCenter string) {
	rng := rand.New(rand.NewSource(seed))
	total := n * n
	ids := make([]int, total)
	for i := 0; i < total; i++ {
		ids[i] = i + 1
	}
	rng.Shuffle(total, func(i, j int) {
		ids[i], ids[j] = ids[j], ids[i]
	})

	mid := n / 2
	wantCenter = fmt.Sprintf("%d", ids[mid*n+mid])

	adj := make(map[int][]int, total)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			u := ids[r*n+c]
			if r+1 < n {
				v := ids[(r+1)*n+c]
				if rng.Intn(2) == 0 {
					adj[u] = append(adj[u], v)
				} else {
					adj[v] = append(adj[v], u)
				}
				if duplicateEdges && rng.Intn(4) == 0 {
					adj[u] = append(adj[u], v)
					adj[v] = append(adj[v], u)
				}
			}
			if c+1 < n {
				v := ids[r*n+(c+1)]
				if rng.Intn(2) == 0 {
					adj[u] = append(adj[u], v)
				} else {
					adj[v] = append(adj[v], u)
				}
				if duplicateEdges && rng.Intn(4) == 0 {
					adj[u] = append(adj[u], v)
					adj[v] = append(adj[v], u)
				}
			}
		}
	}

	lines := make([]string, 0, len(adj))
	for u, nbrs := range adj {
		if len(nbrs) == 0 {
			continue
		}
		rng.Shuffle(len(nbrs), func(i, j int) {
			nbrs[i], nbrs[j] = nbrs[j], nbrs[i]
		})
		parts := make([]string, len(nbrs))
		for i, v := range nbrs {
			parts[i] = fmt.Sprintf("%d", v)
		}
		lines = append(lines, fmt.Sprintf("%d-%s", u, strings.Join(parts, ",")))
	}
	rng.Shuffle(len(lines), func(i, j int) {
		lines[i], lines[j] = lines[j], lines[i]
	})

	return strings.Join(lines, "\n") + "\n", wantCenter
}

func boundaryPeelingCenter(t *testing.T, input string) string {
	t.Helper()
	g, err := parseDay06Graph(context.Background(), input)
	if err != nil {
		t.Fatalf("parseDay06Graph failed: %v", err)
	}
	vCount := len(g.names)
	dist := make([]int, vCount)
	queue := make([]int, 0, vCount)
	for i := 0; i < vCount; i++ {
		if g.deg[i] <= 3 {
			dist[i] = 0
			queue = append(queue, i)
		} else {
			dist[i] = -1
		}
	}
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for k := uint8(0); k < g.deg[u]; k++ {
			v := g.neighbors[u][k]
			if dist[v] == -1 {
				dist[v] = dist[u] + 1
				queue = append(queue, v)
			}
		}
	}
	maxDist := -1
	bestIdx := -1
	countMax := 0
	for i, d := range dist {
		if d > maxDist {
			maxDist = d
			bestIdx = i
			countMax = 1
		} else if d == maxDist {
			countMax++
		}
	}
	if countMax != 1 || bestIdx < 0 {
		t.Fatalf("expected unique max-distance vertex in boundary peeling, got count=%d", countMax)
	}
	return g.names[bestIdx]
}

func TestSolveDay06Part1GeneratedGridsAndCrossCheck(t *testing.T) {
	sizes := []int{3, 5, 7, 15, 101}
	for idx, n := range sizes {
		t.Run(fmt.Sprintf("%dx%d", n, n), func(t *testing.T) {
			input, want := generateDay06GridInput(n, int64(20260601+idx), n <= 15)
			got, err := solveDay06Part1(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
			peeled := boundaryPeelingCenter(t, input)
			if got != peeled {
				t.Fatalf("solver %q != boundary peeling %q", got, peeled)
			}
		})
	}
}

func TestSolveDay06Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "   \n\t\r\n  ",
		},
		{
			name:  "missing dash",
			input: "1 2,3\n",
		},
		{
			name:  "empty LHS",
			input: "-2,3\n",
		},
		{
			name:  "empty RHS",
			input: "1-\n",
		},
		{
			name:  "empty comma-separated neighbor",
			input: "1-2,,3\n",
		},
		{
			name:  "trailing comma",
			input: "1-2,\n",
		},
		{
			name:  "self-loop",
			input: "1-1\n",
		},
		{
			name: "even 2x2 grid",
			input: `1-2,3
2-4
3-4
`,
		},
		{
			name: "even 4x4 grid",
			input: func() string {
				in, _ := generateDay06GridInput(4, 99, false)
				return in
			}(),
		},
		{
			name: "non-square 2x3 rectangle",
			input: `1-2,4
2-3,5
3-6
4-5
5-6
`,
		},
		{
			name: "disconnected graph with 9 vertices",
			input: `1-2,3
2-3
4-5,6
5-6
7-8,9
8-9
`,
		},
		{
			name: "disconnected two 3x3 grids (18 vertices)",
			input: `1-2,4
2-3,5
3-6
4-5,7
5-6,8
6-9
7-8
8-9
11-12,14
12-13,15
13-16
14-15,17
15-16,18
16-19
17-18
18-19
`,
		},
		{
			name: "degree exceeds 4",
			input: `1-2,3,4,5,6
`,
		},
		{
			name: "3x3 missing one edge",
			input: `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
`,
		},
		{
			name: "3x3 with extra diagonal edge",
			input: `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
4-6
`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay06Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay06Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay06Part1(ctx, day06SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay06Registry(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 6, 1) to be registered")
	}

	got, err := fn(context.Background(), day06SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestSolveDay06Part2Sample(t *testing.T) {
	anchors := [3]day06Anchor{
		{id: "1", pos: day06Point{x: 11, y: 20}},
		{id: "2", pos: day06Point{x: 10, y: 22}},
		{id: "3", pos: day06Point{x: 12, y: 20}},
	}
	got, err := solveDay06Part2WithConfig(context.Background(), day06SampleInput, anchors, "7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12,22" {
		t.Fatalf("got %q, want %q", got, "12,22")
	}
}

func generateDay06Part2GridInput(
	n int,
	seed int64,
	special map[[2]int]string,
	duplicateEdges bool,
) string {
	rng := rand.New(rand.NewSource(seed))
	total := n * n

	used := make(map[string]bool, len(special))
	for _, id := range special {
		used[id] = true
	}

	gridIDs := make([]string, total)
	nextNum := 10000
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if id, ok := special[[2]int{r, c}]; ok {
				gridIDs[r*n+c] = id
				continue
			}
			for {
				cand := fmt.Sprintf("L%d", nextNum)
				nextNum++
				if !used[cand] {
					used[cand] = true
					gridIDs[r*n+c] = cand
					break
				}
			}
		}
	}

	adj := make(map[string][]string, total)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			u := gridIDs[r*n+c]
			if r+1 < n {
				v := gridIDs[(r+1)*n+c]
				if rng.Intn(2) == 0 {
					adj[u] = append(adj[u], v)
				} else {
					adj[v] = append(adj[v], u)
				}
				if duplicateEdges && rng.Intn(4) == 0 {
					adj[u] = append(adj[u], v)
					adj[v] = append(adj[v], u)
				}
			}
			if c+1 < n {
				v := gridIDs[r*n+(c+1)]
				if rng.Intn(2) == 0 {
					adj[u] = append(adj[u], v)
				} else {
					adj[v] = append(adj[v], u)
				}
				if duplicateEdges && rng.Intn(4) == 0 {
					adj[u] = append(adj[u], v)
					adj[v] = append(adj[v], u)
				}
			}
		}
	}

	lines := make([]string, 0, len(adj))
	for u, nbrs := range adj {
		if len(nbrs) == 0 {
			continue
		}
		rng.Shuffle(len(nbrs), func(i, j int) {
			nbrs[i], nbrs[j] = nbrs[j], nbrs[i]
		})
		lines = append(lines, fmt.Sprintf("%s-%s", u, strings.Join(nbrs, ",")))
	}
	rng.Shuffle(len(lines), func(i, j int) {
		lines[i], lines[j] = lines[j], lines[i]
	})
	return strings.Join(lines, "\n") + "\n"
}

func applyD4Cell(r, c, n, op int) (int, int) {
	switch op {
	case 0:
		return r, c
	case 1:
		return c, n - 1 - r
	case 2:
		return n - 1 - r, n - 1 - c
	case 3:
		return n - 1 - c, r
	case 4:
		return r, n - 1 - c
	case 5:
		return n - 1 - c, n - 1 - r
	case 6:
		return n - 1 - r, c
	default:
		return c, r
	}
}

func bruteForceD4Solve(t *testing.T, input string, anchors [3]day06Anchor, targetID string) string {
	t.Helper()
	g, err := parseDay06Graph(context.Background(), input)
	if err != nil {
		t.Fatalf("parseDay06Graph failed: %v", err)
	}
	grid, err := reconstructDay06Grid(context.Background(), g)
	if err != nil {
		t.Fatalf("reconstructDay06Grid failed: %v", err)
	}

	var ar, ac [3]int64
	for i, a := range anchors {
		idx, ok := g.idToIdx[a.id]
		if !ok {
			t.Fatalf("missing anchor %q", a.id)
		}
		ar[i] = int64(grid.rows[idx])
		ac[i] = int64(grid.cols[idx])
	}
	tIdx, ok := g.idToIdx[targetID]
	if !ok {
		t.Fatalf("missing target %q", targetID)
	}
	tr, tc := int64(grid.rows[tIdx]), int64(grid.cols[tIdx])

	d4Basis := [8][4]int64{
		{1, 0, 0, 1},
		{0, -1, 1, 0},
		{-1, 0, 0, -1},
		{0, 1, -1, 0},
		{1, 0, 0, -1},
		{0, -1, -1, 0},
		{-1, 0, 0, 1},
		{0, 1, 1, 0},
	}

	for _, b := range d4Basis {
		erx, ery, ecx, ecy := b[0], b[1], b[2], b[3]
		ox := anchors[0].pos.x - (ar[0]*erx + ac[0]*ecx)
		oy := anchors[0].pos.y - (ar[0]*ery + ac[0]*ecy)
		okMatch := true
		for i := 1; i < 3; i++ {
			px := ox + ar[i]*erx + ac[i]*ecx
			py := oy + ar[i]*ery + ac[i]*ecy
			if px != anchors[i].pos.x || py != anchors[i].pos.y {
				okMatch = false
				break
			}
		}
		if okMatch {
			tx := ox + tr*erx + tc*ecx
			ty := oy + tr*ery + tc*ecy
			return fmt.Sprintf("%d,%d", tx, ty)
		}
	}
	t.Fatalf("no D4 isometry matched anchors")
	return ""
}

func TestSolveDay06Part2AllD4Orientations(t *testing.T) {
	sizes := []int{3, 4, 5, 10, 31}
	for sIdx, n := range sizes {
		for op := 0; op < 8; op++ {
			t.Run(fmt.Sprintf("n=%d/d4=%d", n, op), func(t *testing.T) {
				ox := int64(-15 + sIdx*7)
				oy := int64(40 - op*11)
				a1 := [2]int{0, 0}
				a2 := [2]int{0, n - 1}
				a3 := [2]int{n - 1, 1}
				tgt := [2]int{n - 1, n - 1}

				p1r, p1c := applyD4Cell(a1[0], a1[1], n, op)
				p2r, p2c := applyD4Cell(a2[0], a2[1], n, op)
				p3r, p3c := applyD4Cell(a3[0], a3[1], n, op)
				ptr, ptc := applyD4Cell(tgt[0], tgt[1], n, op)

				special := map[[2]int]string{
					{p1r, p1c}: "1",
					{p2r, p2c}: "2",
					{p3r, p3c}: "3",
					{ptr, ptc}: "2026",
				}
				input := generateDay06Part2GridInput(n, int64(20260602+sIdx*10+op), special, n <= 10)

				anchors := [3]day06Anchor{
					{id: "1", pos: day06Point{x: ox + int64(a1[0]), y: oy + int64(a1[1])}},
					{id: "2", pos: day06Point{x: ox + int64(a2[0]), y: oy + int64(a2[1])}},
					{id: "3", pos: day06Point{x: ox + int64(a3[0]), y: oy + int64(a3[1])}},
				}
				want := fmt.Sprintf("%d,%d", ox+int64(tgt[0]), oy+int64(tgt[1]))

				got, err := solveDay06Part2WithConfig(context.Background(), input, anchors, "2026")
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != want {
					t.Fatalf("got %q, want %q", got, want)
				}
				cross := bruteForceD4Solve(t, input, anchors, "2026")
				if got != cross {
					t.Fatalf("solver %q != bruteForceD4Solve %q", got, cross)
				}
			})
		}
	}
}

func TestSolveDay06Part2RealAnchorsGeneratedGrids(t *testing.T) {
	sizes := []int{31, 50, 61}
	realAnchors := [3]day06Anchor{
		{id: "1", pos: day06Point{x: 47, y: 30}},
		{id: "2", pos: day06Point{x: 29, y: 59}},
		{id: "3", pos: day06Point{x: 56, y: 35}},
	}

	for sIdx, n := range sizes {
		for op := 0; op < 8; op++ {
			t.Run(fmt.Sprintf("n=%d/d4=%d", n, op), func(t *testing.T) {
				// Base world coordinates: x = 29 + r, y = 30 + c.
				// 1 -> (18, 0) = (47, 30)
				// 2 -> (0, 29) = (29, 59)
				// 3 -> (27, 5) = (56, 35)
				// 2026 -> (12, 17) = (41, 47)
				r1, c1 := applyD4Cell(18, 0, n, op)
				r2, c2 := applyD4Cell(0, 29, n, op)
				r3, c3 := applyD4Cell(27, 5, n, op)
				rt, ct := applyD4Cell(12, 17, n, op)

				special := map[[2]int]string{
					{r1, c1}: "1",
					{r2, c2}: "2",
					{r3, c3}: "3",
					{rt, ct}: "2026",
				}
				input := generateDay06Part2GridInput(n, int64(9900+sIdx*10+op), special, false)

				got, err := solveDay06Part2(context.Background(), input)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != "41,47" {
					t.Fatalf("got %q, want %q", got, "41,47")
				}
				cross := bruteForceD4Solve(t, input, realAnchors, "2026")
				if got != cross {
					t.Fatalf("solver %q != bruteForceD4Solve %q", got, cross)
				}
			})
		}
	}
}

func TestSolveDay06Part2ScaledAndRotatedGrid(t *testing.T) {
	tests := []struct {
		name   string
		er     day06Point
		ec     day06Point
		origin day06Point
	}{
		{
			name:   "uniform scale x2",
			er:     day06Point{x: 2, y: 0},
			ec:     day06Point{x: 0, y: 2},
			origin: day06Point{x: 10, y: -6},
		},
		{
			name:   "pythagorean rotation and scale (3,4),(-4,3)",
			er:     day06Point{x: 3, y: 4},
			ec:     day06Point{x: -4, y: 3},
			origin: day06Point{x: 100, y: 200},
		},
		{
			name:   "reflected pythagorean rotation (3,4),(4,-3)",
			er:     day06Point{x: 3, y: 4},
			ec:     day06Point{x: 4, y: -3},
			origin: day06Point{x: -50, y: 25},
		},
	}

	for idx, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n := 5
			p := func(r, c int) day06Point {
				return day06Point{
					x: tc.origin.x + int64(r)*tc.er.x + int64(c)*tc.ec.x,
					y: tc.origin.y + int64(r)*tc.er.y + int64(c)*tc.ec.y,
				}
			}
			special := map[[2]int]string{
				{0, 0}: "1",
				{0, 4}: "2",
				{3, 1}: "3",
				{4, 3}: "2026",
			}
			input := generateDay06Part2GridInput(n, int64(555+idx), special, false)
			anchors := [3]day06Anchor{
				{id: "1", pos: p(0, 0)},
				{id: "2", pos: p(0, 4)},
				{id: "3", pos: p(3, 1)},
			}
			wantPt := p(4, 3)
			want := fmt.Sprintf("%d,%d", wantPt.x, wantPt.y)

			got, err := solveDay06Part2WithConfig(context.Background(), input, anchors, "2026")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestSolveDay06Part2EdgeCases(t *testing.T) {
	t.Run("target is an anchor light", func(t *testing.T) {
		anchors := [3]day06Anchor{
			{id: "1", pos: day06Point{x: 11, y: 20}},
			{id: "2", pos: day06Point{x: 10, y: 22}},
			{id: "3", pos: day06Point{x: 12, y: 20}},
		}
		got, err := solveDay06Part2WithConfig(context.Background(), day06SampleInput, anchors, "1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "11,20" {
			t.Fatalf("got %q, want %q", got, "11,20")
		}
	})

	t.Run("negative coordinates", func(t *testing.T) {
		anchors := [3]day06Anchor{
			{id: "1", pos: day06Point{x: -5, y: -12}},
			{id: "2", pos: day06Point{x: -6, y: -10}},
			{id: "3", pos: day06Point{x: -4, y: -12}},
		}
		got, err := solveDay06Part2WithConfig(context.Background(), day06SampleInput, anchors, "7")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "-4,-10" {
			t.Fatalf("got %q, want %q", got, "-4,-10")
		}
	})

	t.Run("crlf extra whitespace and duplicate edges", func(t *testing.T) {
		input := "\r\n  7 - 8 \r\n\r\n\t6 - 9 , 8 \t\r1-4,6,4\r\n\n5 - 7, 6, 2\n9-2,4\r3-1\n  8-3,6  \n\n"
		anchors := [3]day06Anchor{
			{id: "1", pos: day06Point{x: 11, y: 20}},
			{id: "2", pos: day06Point{x: 10, y: 22}},
			{id: "3", pos: day06Point{x: 12, y: 20}},
		}
		got, err := solveDay06Part2WithConfig(context.Background(), input, anchors, "7")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12,22" {
			t.Fatalf("got %q, want %q", got, "12,22")
		}
	})
}

func TestSolveDay06Part2InvalidInputs(t *testing.T) {
	valid31 := func() string {
		special := map[[2]int]string{
			{18, 0}:  "1",
			{0, 29}:  "2",
			{27, 5}:  "3",
			{10, 10}: "2026",
		}
		return generateDay06Part2GridInput(31, 4242, special, false)
	}()

	t.Run("missing anchor 1", func(t *testing.T) {
		anchors := [3]day06Anchor{
			{id: "missing", pos: day06Point{x: 11, y: 20}},
			{id: "2", pos: day06Point{x: 10, y: 22}},
			{id: "3", pos: day06Point{x: 12, y: 20}},
		}
		if _, err := solveDay06Part2WithConfig(context.Background(), day06SampleInput, anchors, "7"); err == nil {
			t.Fatalf("expected error for missing anchor")
		}
	})

	t.Run("missing target 2026", func(t *testing.T) {
		if _, err := solveDay06Part2(context.Background(), day06SampleInput); err == nil {
			t.Fatalf("expected error for missing target 2026")
		}
	})

	t.Run("collinear anchors", func(t *testing.T) {
		// In day06SampleInput, 4, 9, 2 lie on the same top row.
		anchors := [3]day06Anchor{
			{id: "4", pos: day06Point{x: 0, y: 0}},
			{id: "9", pos: day06Point{x: 0, y: 1}},
			{id: "2", pos: day06Point{x: 0, y: 2}},
		}
		if _, err := solveDay06Part2WithConfig(context.Background(), day06SampleInput, anchors, "7"); err == nil {
			t.Fatalf("expected error for collinear anchors")
		}
	})

	t.Run("sheared non-orthogonal anchors", func(t *testing.T) {
		// 1=(1,0), 2=(0,2), 3=(2,0) in grid space; shift 2 to break orthogonality.
		anchors := [3]day06Anchor{
			{id: "1", pos: day06Point{x: 11, y: 20}},
			{id: "2", pos: day06Point{x: 11, y: 22}},
			{id: "3", pos: day06Point{x: 12, y: 20}},
		}
		if _, err := solveDay06Part2WithConfig(context.Background(), day06SampleInput, anchors, "7"); err == nil {
			t.Fatalf("expected error for non-orthogonal anchors")
		}
	})

	t.Run("stretched non-square anchors", func(t *testing.T) {
		anchors := [3]day06Anchor{
			{id: "1", pos: day06Point{x: 11, y: 20}},
			{id: "2", pos: day06Point{x: 10, y: 24}},
			{id: "3", pos: day06Point{x: 12, y: 20}},
		}
		if _, err := solveDay06Part2WithConfig(context.Background(), day06SampleInput, anchors, "7"); err == nil {
			t.Fatalf("expected error for stretched anchors")
		}
	})

	t.Run("non-integer target coordinates", func(t *testing.T) {
		// Grid is 3x3; 1=(1,0), 3=(2,0), 6=(1,1) -> det=1? Instead use 4=(0,0), 2=(0,2), 3=(2,0) with det=4
		// and map to odd-scaled step? Wait: if (0,0)->(0,0), (0,2)->(0,1), (2,0)->(1,0),
		// then step is 1/2, so (1,1) maps to (0.5, 0.5), which is non-integer!
		anchors := [3]day06Anchor{
			{id: "4", pos: day06Point{x: 0, y: 0}},
			{id: "2", pos: day06Point{x: 0, y: 1}},
			{id: "3", pos: day06Point{x: 1, y: 0}},
		}
		if _, err := solveDay06Part2WithConfig(context.Background(), day06SampleInput, anchors, "6"); err == nil {
			t.Fatalf("expected error for non-integer target coordinates")
		}
	})

	t.Run("empty input", func(t *testing.T) {
		if _, err := solveDay06Part2(context.Background(), ""); err == nil {
			t.Fatalf("expected error for empty input")
		}
	})

	t.Run("valid 31x31 sanity", func(t *testing.T) {
		got, err := solveDay06Part2(context.Background(), valid31)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "39,40" {
			t.Fatalf("got %q, want %q", got, "39,40")
		}
	})
}

func TestSolveDay06Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay06Part2(ctx, day06SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay06Part2Registry(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 6, 2) to be registered")
	}

	special := map[[2]int]string{
		{18, 0}: "1",
		{0, 29}: "2",
		{27, 5}: "3",
		{5, 7}:  "2026",
	}
	input := generateDay06Part2GridInput(31, 20260602, special, false)

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "34,37" {
		t.Fatalf("got %q, want %q", got, "34,37")
	}
}
