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
