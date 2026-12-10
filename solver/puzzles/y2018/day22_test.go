package y2018

import (
	"container/heap"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay22Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 22, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 22, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay22Part1Sample(t *testing.T) {
	got, err := solveDay22Part1(context.Background(), "depth: 510\ntarget: 10,10\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "114" {
		t.Fatalf("got %q, want %q", got, "114")
	}
}

func TestDay22ErosionGridSpotChecks(t *testing.T) {
	cfg := day22Config{depth: 510, targetX: 10, targetY: 10}
	const width, height = 16, 16
	grid, err := day22ErosionGrid(context.Background(), cfg, width, height)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(grid) != width*height {
		t.Fatalf("grid length = %d, want %d", len(grid), width*height)
	}

	cases := []struct {
		x, y        int
		wantErosion int
		wantType    int
	}{
		{0, 0, 510, 0},
		{1, 0, 17317, 1},
		{0, 1, 8415, 0},
		{1, 1, 1805, 2},
		{10, 10, 510, 0},
	}

	for _, tc := range cases {
		erosion := grid[tc.y*width+tc.x]
		if erosion != tc.wantErosion {
			t.Errorf("(%d,%d) erosion = %d, want %d", tc.x, tc.y, erosion, tc.wantErosion)
		}
		if regionType := erosion % 3; regionType != tc.wantType {
			t.Errorf("(%d,%d) type = %d, want %d", tc.x, tc.y, regionType, tc.wantType)
		}
	}
}

func TestDay22ErosionGridSampleMap16x16(t *testing.T) {
	cfg := day22Config{depth: 510, targetX: 10, targetY: 10}
	const width, height = 16, 16
	grid, err := day22ErosionGrid(context.Background(), cfg, width, height)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var b strings.Builder
	for y := 0; y < height; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		for x := 0; x < width; x++ {
			switch {
			case x == 0 && y == 0:
				b.WriteByte('M')
			case x == cfg.targetX && y == cfg.targetY:
				b.WriteByte('T')
			default:
				switch grid[y*width+x] % 3 {
				case 0:
					b.WriteByte('.')
				case 1:
					b.WriteByte('=')
				case 2:
					b.WriteByte('|')
				}
			}
		}
	}

	want := strings.Join([]string{
		"M=.|=.|.|=.|=|=.",
		".|=|=|||..|.=...",
		".==|....||=..|==",
		"=.|....|.==.|==.",
		"=|..==...=.|==..",
		"=||.=.=||=|=..|=",
		"|.=.===|||..=..|",
		"|..==||=.|==|===",
		".=..===..=|.|||.",
		".======|||=|=.|=",
		".===|=|===T===||",
		"=|||...|==..|=.|",
		"=.=|=.=..=.||==|",
		"||=|=...|==.=|==",
		"|=.=||===.|||===",
		"||.|==.|.|.||=||",
	}, "\n")

	if got := b.String(); got != want {
		t.Fatalf("rendered map mismatch:\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestDay22Part1EdgeCases(t *testing.T) {
	t.Run("target at origin", func(t *testing.T) {
		got, err := solveDay22Part1(context.Background(), "depth: 512\ntarget: 0,0\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// (0 + 512) % 20183 = 512; 512 % 3 = 2
		if got != "2" {
			t.Fatalf("got %q, want %q", got, "2")
		}
	})

	t.Run("target on top edge uses geologic index 0", func(t *testing.T) {
		cfg := day22Config{depth: 7, targetX: 5, targetY: 0}
		grid, err := day22ErosionGrid(context.Background(), cfg, 6, 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// At (5,0), geologic index must be 0 (not 5*16807), so erosion == depth%20183 == 7.
		if got := grid[5]; got != 7 {
			t.Fatalf("(5,0) erosion = %d, want 7", got)
		}
		risk, err := day22RiskLevel(context.Background(), cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := 0
		for _, e := range grid {
			want += e % 3
		}
		if risk != want {
			t.Fatalf("risk = %d, want %d", risk, want)
		}
	})

	t.Run("target on left edge uses geologic index 0", func(t *testing.T) {
		cfg := day22Config{depth: 11, targetX: 0, targetY: 5}
		grid, err := day22ErosionGrid(context.Background(), cfg, 1, 6)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// At (0,5), geologic index must be 0 (not 5*48271), so erosion == depth%20183 == 11.
		if got := grid[5]; got != 11 {
			t.Fatalf("(0,5) erosion = %d, want 11", got)
		}
		risk, err := day22RiskLevel(context.Background(), cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := 0
		for _, e := range grid {
			want += e % 3
		}
		if risk != want {
			t.Fatalf("risk = %d, want %d", risk, want)
		}
	})

	t.Run("zero depth small target", func(t *testing.T) {
		got, err := solveDay22Part1(context.Background(), "depth: 0\ntarget: 2,2\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		grid, err := day22ErosionGrid(context.Background(), day22Config{depth: 0, targetX: 2, targetY: 2}, 3, 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := 0
		for _, e := range grid {
			want += e % 3
		}
		risk, err := day22RiskLevel(context.Background(), day22Config{depth: 0, targetX: 2, targetY: 2})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if risk != want {
			t.Fatalf("risk = %d, want %d (got=%s)", risk, want, got)
		}
	})

	t.Run("risk matches erosion grid across synthetic configs", func(t *testing.T) {
		configs := []day22Config{
			{depth: 510, targetX: 10, targetY: 10},
			{depth: 0, targetX: 4, targetY: 7},
			{depth: 12345, targetX: 12, targetY: 3},
			{depth: 1000000000, targetX: 3, targetY: 3},
		}
		for _, cfg := range configs {
			grid, err := day22ErosionGrid(context.Background(), cfg, cfg.targetX+1, cfg.targetY+1)
			if err != nil {
				t.Fatalf("grid error for %+v: %v", cfg, err)
			}
			want := 0
			for _, e := range grid {
				want += e % 3
			}
			got, err := day22RiskLevel(context.Background(), cfg)
			if err != nil {
				t.Fatalf("risk error for %+v: %v", cfg, err)
			}
			if got != want {
				t.Fatalf("cfg %+v: risk = %d, want %d", cfg, got, want)
			}
		}
	})

	t.Run("whitespace crlf and reversed order", func(t *testing.T) {
		got, err := solveDay22Part1(context.Background(), "  target: 10 , 10 \r\n\r\n depth: 510 \r\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "114" {
			t.Fatalf("got %q, want %q", got, "114")
		}
	})

	t.Run("large depth modulo overflow safety", func(t *testing.T) {
		got, err := solveDay22Part1(context.Background(), "depth: 1000000000\ntarget: 3,3\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == "" {
			t.Fatalf("expected non-empty result")
		}
	})
}

func TestDay22CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay22Part1(ctx, "depth: 510\ntarget: 10,10\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("solveDay22Part1 error = %v, want %v", err, context.Canceled)
	}
	if _, err := solveDay22Part2(ctx, "depth: 510\ntarget: 10,10\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("solveDay22Part2 error = %v, want %v", err, context.Canceled)
	}
	if _, err := day22ErosionGrid(ctx, day22Config{depth: 510, targetX: 10, targetY: 10}, 11, 11); !errors.Is(err, context.Canceled) {
		t.Fatalf("day22ErosionGrid error = %v, want %v", err, context.Canceled)
	}
}

func TestDay22ParseAndValidationErrors(t *testing.T) {
	invalidInputs := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"whitespace only", "   \n\t\r\n"},
		{"missing depth", "target: 10,10\n"},
		{"missing target", "depth: 510\n"},
		{"duplicate depth", "depth: 510\ndepth: 510\ntarget: 10,10\n"},
		{"duplicate target", "depth: 510\ntarget: 10,10\ntarget: 10,10\n"},
		{"negative depth", "depth: -1\ntarget: 10,10\n"},
		{"negative target x", "depth: 510\ntarget: -1,10\n"},
		{"negative target y", "depth: 510\ntarget: 10,-1\n"},
		{"non-integer depth", "depth: abc\ntarget: 10,10\n"},
		{"non-integer target x", "depth: 510\ntarget: x,10\n"},
		{"non-integer target y", "depth: 510\ntarget: 10,y\n"},
		{"malformed target single value", "depth: 510\ntarget: 10\n"},
		{"malformed target three values", "depth: 510\ntarget: 1,2,3\n"},
		{"unexpected extra line", "depth: 510\ntarget: 10,10\nfoo: bar\n"},
	}

	for _, tc := range invalidInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("part1: expected error for %s, got nil", tc.name)
			}
			if _, err := solveDay22Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("part2: expected error for %s, got nil", tc.name)
			}
		})
	}

	if _, err := day22ErosionGrid(context.Background(), day22Config{depth: 510, targetX: 10, targetY: 10}, 0, 5); err == nil {
		t.Fatalf("expected error for zero width")
	}
	if _, err := day22ErosionGrid(context.Background(), day22Config{depth: 510, targetX: 10, targetY: 10}, 5, 0); err == nil {
		t.Fatalf("expected error for zero height")
	}
}

func TestDay22Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 22, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 22, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay22Part2Sample(t *testing.T) {
	got, err := solveDay22Part2(context.Background(), "depth: 510\ntarget: 10,10\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "45" {
		t.Fatalf("got %q, want %q", got, "45")
	}
}

type testDay22DijkstraItem struct {
	x, y, tool, dist int
}

type testDay22DijkstraHeap []testDay22DijkstraItem

func (h testDay22DijkstraHeap) Len() int           { return len(h) }
func (h testDay22DijkstraHeap) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h testDay22DijkstraHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *testDay22DijkstraHeap) Push(x any)        { *h = append(*h, x.(testDay22DijkstraItem)) }
func (h *testDay22DijkstraHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func referenceDay22Dijkstra(t *testing.T, cfg day22Config, pad int) int {
	t.Helper()
	width := cfg.targetX + pad + 1
	height := cfg.targetY + pad + 1
	grid, err := day22ErosionGrid(context.Background(), cfg, width, height)
	if err != nil {
		t.Fatalf("grid error: %v", err)
	}

	// Tool encoding in reference: 0=neither, 1=torch, 2=climbing; invalid iff tool == regionType.
	const inf = int(1e9)
	dist := make([][3]int, width*height)
	for i := range dist {
		dist[i] = [3]int{inf, inf, inf}
	}

	const torch = 1
	dist[0][torch] = 0
	pq := &testDay22DijkstraHeap{{0, 0, torch, 0}}
	heap.Init(pq)

	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(testDay22DijkstraItem)
		idx := cur.y*width + cur.x
		if cur.dist > dist[idx][cur.tool] {
			continue
		}
		if cur.x == cfg.targetX && cur.y == cfg.targetY && cur.tool == torch {
			return cur.dist
		}

		region := grid[idx] % 3
		for nextTool := 0; nextTool < 3; nextTool++ {
			if nextTool == cur.tool || nextTool == region {
				continue
			}
			nd := cur.dist + 7
			if nd < dist[idx][nextTool] {
				dist[idx][nextTool] = nd
				heap.Push(pq, testDay22DijkstraItem{cur.x, cur.y, nextTool, nd})
			}
		}

		for _, d := range dirs {
			nx, ny := cur.x+d[0], cur.y+d[1]
			if nx < 0 || nx >= width || ny < 0 || ny >= height {
				continue
			}
			nidx := ny*width + nx
			nregion := grid[nidx] % 3
			if nregion == cur.tool {
				continue
			}
			nd := cur.dist + 1
			if nd < dist[nidx][cur.tool] {
				dist[nidx][cur.tool] = nd
				heap.Push(pq, testDay22DijkstraItem{nx, ny, cur.tool, nd})
			}
		}
	}

	t.Fatalf("reference Dijkstra did not reach target for %+v", cfg)
	return -1
}

func TestDay22Part2EdgeCases(t *testing.T) {
	t.Run("target at origin", func(t *testing.T) {
		got, err := solveDay22Part2(context.Background(), "depth: 510\ntarget: 0,0\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("whitespace crlf and reversed order", func(t *testing.T) {
		got, err := solveDay22Part2(context.Background(), "  target: 10 , 10 \r\n\r\n depth: 510 \r\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "45" {
			t.Fatalf("got %q, want %q", got, "45")
		}
	})

	t.Run("cross-check against reference Dijkstra", func(t *testing.T) {
		configs := []day22Config{
			{depth: 510, targetX: 10, targetY: 10},
			{depth: 0, targetX: 5, targetY: 5},
			{depth: 300, targetX: 3, targetY: 7},
			{depth: 12345, targetX: 8, targetY: 4},
			{depth: 9999, targetX: 1, targetY: 12},
		}
		for _, cfg := range configs {
			want := referenceDay22Dijkstra(t, cfg, 40)
			input := "depth: " + strconv.Itoa(cfg.depth) + "\ntarget: " + strconv.Itoa(cfg.targetX) + "," + strconv.Itoa(cfg.targetY) + "\n"
			gotStr, err := solveDay22Part2(context.Background(), input)
			if err != nil {
				t.Fatalf("cfg %+v unexpected error: %v", cfg, err)
			}
			got, err := strconv.Atoi(gotStr)
			if err != nil {
				t.Fatalf("cfg %+v non-integer output %q: %v", cfg, gotStr, err)
			}
			if got != want {
				t.Fatalf("cfg %+v: got %d, want %d", cfg, got, want)
			}
		}
	})

	t.Run("unreachable wet mouth and target", func(t *testing.T) {
		// depth=1 => (0 + 1) % 20183 = 1, 1 % 3 = 1 (wet), where torch is invalid.
		if _, err := solveDay22Part2(context.Background(), "depth: 1\ntarget: 2,2\n"); err == nil {
			t.Fatalf("expected error for wet mouth/target, got nil")
		}
	})

	t.Run("moderate scale target", func(t *testing.T) {
		gotStr, err := solveDay22Part2(context.Background(), "depth: 510\ntarget: 20,200\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got, err := strconv.Atoi(gotStr)
		if err != nil || got <= 0 {
			t.Fatalf("expected positive integer, got %q (err=%v)", gotStr, err)
		}
	})
}
