package y2026

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day07SampleInput = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`

func TestSolveDay07Part1Sample(t *testing.T) {
	got, err := solveDay07Part1(context.Background(), day07SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10185,13797" {
		t.Fatalf("got %q, want %q", got, "10185,13797")
	}
}

func TestSolveDay07Part1EdgeCases(t *testing.T) {
	bigChain := func() string {
		const steps = 5000
		// Build valid uppercase names using base-26 encoding.
		nameOf := func(idx int) string {
			var buf [6]byte
			v := idx
			for p := 5; p >= 0; p-- {
				buf[p] = byte('A' + (v % 26))
				v /= 26
			}
			return string(buf[:])
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "%s is at 10,-20\n", nameOf(0))
		for i := 1; i < steps; i++ {
			fmt.Fprintf(&sb, "%s is +1,-2 from %s\n", nameOf(i), nameOf(i-1))
		}
		fmt.Fprintf(&sb, "SHOVEL is +1,-2 from %s\n", nameOf(steps-1))
		return sb.String()
	}()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "direct origin",
			input: "SHOVEL is at 0,0\n",
			want:  "0,0",
		},
		{
			name:  "direct negative coordinates",
			input: "SHOVEL is at -5,-10\n",
			want:  "-5,-10",
		},
		{
			name:  "reverse offset deduction",
			input: "A is at 10,20\nA is +2,-3 from SHOVEL\n",
			want:  "8,23",
		},
		{
			name:  "reverse midpoint deduction",
			input: "M is between SHOVEL and A\nM is at 10,20\nA is at 4,6\n",
			want:  "16,34",
		},
		{
			name:  "degenerate midpoint both refs same",
			input: "SHOVEL is between A and A\nA is at 7,-9\n",
			want:  "7,-9",
		},
		{
			name:  "degenerate midpoint target equals ref",
			input: "A is between A and SHOVEL\nA is at 7,-9\n",
			want:  "7,-9",
		},
		{
			name:  "intermediate half-integer resolving to integer shovel",
			input: "A is at 0,0\nB is at 1,0\nC is at 2,0\nP is between A and B\nQ is between B and C\nSHOVEL is between P and Q\n",
			want:  "1,0",
		},
		{
			name:  "coupled linear system requiring RREF",
			input: "A is at 0,0\nB is at 30,60\nSHOVEL is between A and X\nX is between SHOVEL and B\n",
			want:  "10,20",
		},
		{
			name:  "coupled linear system with attached free variable",
			input: "A is at 0,0\nB is at 30,60\nSHOVEL is between A and X\nX is between SHOVEL and B\nW is between SHOVEL and FREE\n",
			want:  "10,20",
		},
		{
			name:  "large coordinates exceeding int64 and uint64",
			input: "A is at 100000000000000000000,-100000000000000000000\nSHOVEL is +1,-2 from A\n",
			want:  "100000000000000000001,-100000000000000000002",
		},
		{
			name:  "unrelated dangling and cyclic components ignored",
			input: "G is +0,-0 from H\nU is +1,+1 from V\nV is +1,+1 from U\nSHOVEL is at 42,99\n",
			want:  "42,99",
		},
		{
			name:  "deep iterative chain",
			input: bigChain,
			want:  "5010,-10020",
		},
		{
			name:  "crlf cr blank lines and extra spaces",
			input: "\r\n  A   is  at   10,20 \r\n\r\n\tSHOVEL is -3,+4 from A\r\n\n",
			want:  "7,24",
		},
		{
			name:  "self-consistent redundant constraints",
			input: "SHOVEL is +0,-0 from SHOVEL\nSHOVEL is at 5,6\nSHOVEL is at +5,+6\n",
			want:  "5,6",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay07Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay07Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: " \n\t\r\n "},
		{name: "missing SHOVEL", input: "A is at 1,2\nB is +3,+4 from A\n"},
		{name: "underdetermined offset", input: "SHOVEL is +1,+2 from MISSING\n"},
		{name: "underdetermined midpoint", input: "A is at 1,2\nSHOVEL is between A and MISSING\n"},
		{name: "non-integer final coordinate", input: "A is at 0,0\nB is at 1,0\nSHOVEL is between A and B\n"},
		{name: "conflicting direct positions", input: "SHOVEL is at 1,2\nSHOVEL is at 3,4\n"},
		{name: "conflicting offsets", input: "A is at 0,0\nSHOVEL is +1,+1 from A\nSHOVEL is +2,+2 from A\n"},
		{name: "inconsistent self-offset", input: "SHOVEL is +1,+0 from SHOVEL\n"},
		{name: "inconsistent linear cycle", input: "SHOVEL is between A and B\nA is +2,+0 from B\nB is +2,+0 from A\n"},
		{name: "lowercase location name", input: "shovel is at 1,2\n"},
		{name: "digits in location name", input: "A1 is at 1,2\nSHOVEL is +0,+0 from A1\n"},
		{name: "missing comma in coords", input: "SHOVEL is at 1 2\n"},
		{name: "extra comma in coords", input: "SHOVEL is at 1,2,3\n"},
		{name: "space around comma in coords", input: "SHOVEL is at 1, 2\n"},
		{name: "non-numeric coord", input: "SHOVEL is at 1,abc\n"},
		{name: "underscore in coord", input: "SHOVEL is at 1_000,2\n"},
		{name: "wrong keyword", input: "SHOVEL are at 1,2\n"},
		{name: "wrong field count for at", input: "SHOVEL is at 1,2 extra\n"},
		{name: "wrong field count for from", input: "SHOVEL is +1,+2 to A\n"},
		{name: "wrong keyword for between", input: "SHOVEL is between A or B\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay07Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay07Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay07Part1(ctx, day07SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay07Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 7, 1) to be registered")
	}
	got, err := fn(context.Background(), day07SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10185,13797" {
		t.Fatalf("got %q, want %q", got, "10185,13797")
	}
}

// --- Part 2 Clean-Slate Tests ---

func day07NameOf(idx int) string {
	var buf [6]byte
	v := idx
	for p := 5; p >= 0; p-- {
		buf[p] = byte('A' + (v % 26))
		v /= 26
	}
	return string(buf[:])
}

func appendDay07XPoints(sb *strings.Builder, idx *int, cx, cy, dx1, dy1, dx2, dy2 int64, steps []int64, includeCenter bool) {
	addPt := func(x, y int64) {
		n := day07NameOf(*idx)
		*idx++
		fmt.Fprintf(sb, "%s is at %d,%d\n", n, x, y)
	}
	if includeCenter {
		addPt(cx, cy)
	}
	for _, k := range steps {
		if k == 0 {
			continue
		}
		addPt(cx+k*dx1, cy+k*dy1)
		addPt(cx+k*dx2, cy+k*dy2)
	}
}

func appendDay07Noise(sb *strings.Builder, idx *int, rng *rand.Rand, count int, xMin, xMax, yMin, yMax int64) {
	for i := 0; i < count; i++ {
		x := xMin + rng.Int63n(xMax-xMin+1)
		y := yMin + rng.Int63n(yMax-yMin+1)
		fmt.Fprintf(sb, "%s is at %d,%d\n", day07NameOf(*idx), x, y)
		*idx++
	}
}

func TestSolveDay07Part2LiteralNames(t *testing.T) {
	t.Run("unique 1-letter X resolved via coupled linear rules", func(t *testing.T) {
		input := strings.Join([]string{
			"AA is at 0,0",
			"BB is at 30,60",
			"SHOVEL is between AA and X",
			"X is between SHOVEL and BB",
			"CC is +5,-3 from X",
		}, "\n")
		got, err := solveDay07Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "20,40" {
			t.Fatalf("got %q, want %q", got, "20,40")
		}
	})

	t.Run("literal GIANTX alongside multiple 1-letter names", func(t *testing.T) {
		input := strings.Join([]string{
			"A is at 1,2",
			"B is at 3,4",
			"X is at 5,6",
			"GIANTX is +10,-20 from B",
		}, "\n")
		got, err := solveDay07Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "13,-16" {
			t.Fatalf("got %q, want %q", got, "13,-16")
		}
	})

	t.Run("literal X among many 1-letter names is the answer", func(t *testing.T) {
		var sb strings.Builder
		for ch := 'A'; ch <= 'Z'; ch++ {
			if ch == 'X' {
				continue
			}
			fmt.Fprintf(&sb, "%c is at %d,%d\n", ch, int(ch-'A')*100, int(ch-'A')*37)
		}
		sb.WriteString("X is -3,+4 from Q\n")
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1597,596" {
			t.Fatalf("got %q, want %q", got, "1597,596")
		}
	})

	t.Run("anti-false-positive generic 1-letter names A..Z (no X) plus geometric X", func(t *testing.T) {
		var sb strings.Builder
		// Emit A..Z as generic 1-letter noise points (so X is not unique 1-letter name).
		for ch := 'A'; ch <= 'Z'; ch++ {
			if ch == 'X' {
				continue
			}
			fmt.Fprintf(&sb, "%c is at %d,%d\n", ch, int(ch-'A')*100, int(ch-'A')*37)
		}
		idx := 100
		appendDay07XPoints(&sb, &idx, 777, -888, 1, 1, 1, -1, []int64{-5, -3, -1, 1, 3, 5}, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "777,-888" {
			t.Fatalf("got %q, want %q", got, "777,-888")
		}
	})
}

func TestSolveDay07Part2ExactAndLinearVariants(t *testing.T) {
	t.Run("standard 45-degree X with shovel, unanchored, and inconsistent cycle", func(t *testing.T) {
		var sb strings.Builder
		sb.WriteString(day07SampleInput)
		sb.WriteString("U is +1,+1 from V\nV is +1,+1 from U\n")
		sb.WriteString("XBASE is at 500,600\n")
		sb.WriteString("XPA is +10,+10 from XBASE\n")
		sb.WriteString("XPB is +20,+20 from XBASE\n")
		sb.WriteString("XPC is -10,-10 from XBASE\n")
		sb.WriteString("XPD is -20,-20 from XBASE\n")
		sb.WriteString("XNA is +10,-10 from XBASE\n")
		sb.WriteString("XNB is +20,-20 from XBASE\n")
		sb.WriteString("XNC is -10,+10 from XBASE\n")
		sb.WriteString("XND is between XBASE and XNE\n")
		sb.WriteString("XNE is at 480,620\n")
		sb.WriteString("NOISEA is at 1,2\nNOISEB is at 17,99\nNOISEC is at -300,400\n")

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "500,600" {
			t.Fatalf("got %q, want %q", got, "500,600")
		}
	})

	t.Run("hole at center with no point at intersection", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		appendDay07XPoints(&sb, &idx, 250, -140, 1, 1, 1, -1, []int64{-6, -4, -2, 2, 4, 6}, false)
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "250,-140" {
			t.Fatalf("got %q, want %q", got, "250,-140")
		}
	})

	t.Run("coupled tridiagonal between chains with attached free var", func(t *testing.T) {
		var sb strings.Builder
		sb.WriteString("CA is at 0,0\nCE is at 40,40\n")
		sb.WriteString("CB is between CA and CC\n")
		sb.WriteString("CC is between CB and CD\n")
		sb.WriteString("CD is between CC and CE\n")
		sb.WriteString("W is between CC and FREEVAR\n")
		sb.WriteString("DA is at 0,40\nDE is at 40,0\n")
		sb.WriteString("DB is between DA and DC\n")
		sb.WriteString("DC is between DB and DD\n")
		sb.WriteString("DD is between DC and DE\n")

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "20,20" {
			t.Fatalf("got %q, want %q", got, "20,20")
		}
	})

	t.Run("non-45-degree symmetric slopes +2 and -2", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		appendDay07XPoints(&sb, &idx, -12, 35, 1, 2, 1, -2, []int64{-5, -3, -1, 1, 3, 5}, false)
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "-12,35" {
			t.Fatalf("got %q, want %q", got, "-12,35")
		}
	})

	t.Run("arbitrary coprime slopes +7/11 and -7/11", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		appendDay07XPoints(&sb, &idx, 100, 200, 11, 7, 11, -7, []int64{-4, -3, -2, -1, 1, 2, 3, 4}, false)
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "100,200" {
			t.Fatalf("got %q, want %q", got, "100,200")
		}
	})

	t.Run("rotated asymmetric slopes +2 and -1/2", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		appendDay07XPoints(&sb, &idx, -85, 145, 1, 2, 2, -1, []int64{-6, -4, -2, 2, 4, 6}, false)
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "-85,145" {
			t.Fatalf("got %q, want %q", got, "-85,145")
		}
	})

	t.Run("thick 3-pixel band X returns exact centerline", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		for _, off := range []int64{-1, 0, 1} {
			for k := int64(-20); k <= 20; k += 2 {
				if k >= -2 && k <= 2 {
					continue
				}
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 1000+k, 2000+k+off)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 1000+k, 2000-k+off)
				idx++
			}
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1000,2000" {
			t.Fatalf("got %q, want %q", got, "1000,2000")
		}
	})

	t.Run("hollow 2-border-line X returns exact centerline", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		for _, off := range []int64{-2, 2} {
			for k := int64(-30); k <= 30; k += 3 {
				if k >= -3 && k <= 3 {
					continue
				}
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 500+k, -400+k+off)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 500+k, -400-k+off)
				idx++
			}
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "500,-400" {
			t.Fatalf("got %q, want %q", got, "500,-400")
		}
	})

	t.Run("hollow 12-vertex block-letter symmetric X", func(t *testing.T) {
		// Outline vertices + sparse boundary points of a block X centered at (120, -240).
		cx, cy := int64(120), int64(-240)
		pts := [][2]int64{
			// 4 diagonal arm tips (flat top/bottom serifs) and inner notches
			{10, 20}, {16, 20}, {22, 20},
			{-10, 20}, {-16, 20}, {-22, 20},
			{10, -20}, {16, -20}, {22, -20},
			{-10, -20}, {-16, -20}, {-22, -20},
			// Outer/inner slanted sides (avoiding strict cardinal axes)
			{8, 12}, {15, 13},
			{-8, 12}, {-15, 13},
			{8, -12}, {15, -13},
			{-8, -12}, {-15, -13},
			{4, 6}, {-4, 6}, {4, -6}, {-4, -6},
		}
		var sb strings.Builder
		for i, p := range pts {
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(i), cx+p[0], cy+p[1])
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "120,-240" {
			t.Fatalf("got %q, want %q", got, "120,-240")
		}
	})

	t.Run("large coordinates exceeding int64", func(t *testing.T) {
		var sb strings.Builder
		sb.WriteString("BASE is at 100000000000000000000,-100000000000000000000\n")
		sb.WriteString("PA is +5,+5 from BASE\n")
		sb.WriteString("PB is +10,+10 from BASE\n")
		sb.WriteString("PC is -5,-5 from BASE\n")
		sb.WriteString("PD is -10,-10 from BASE\n")
		sb.WriteString("NA is +5,-5 from BASE\n")
		sb.WriteString("NB is +10,-10 from BASE\n")
		sb.WriteString("NC is -5,+5 from BASE\n")
		sb.WriteString("ND is -10,+10 from BASE\n")

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "100000000000000000000,-100000000000000000000" {
			t.Fatalf("got %q, want %q", got, "100000000000000000000,-100000000000000000000")
		}
	})
}

func TestSolveDay07Part2ClutterClustersAndStructures(t *testing.T) {
	t.Run("bresenham rounded tilted X in 2000-point clutter", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(2001))
		appendDay07Noise(&sb, &idx, rng, 2000, 0, 1000, 0, 1000)
		cx, cy := int64(500), int64(500)
		for dx := int64(-250); dx <= 250; dx += 10 {
			if dx >= -20 && dx <= 20 {
				continue
			}
			dy1 := int64(math.Round(0.618 * float64(dx)))
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+dx, cy+dy1)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+dx, cy-dy1)
			idx++
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "500,500" {
			t.Fatalf("got %q, want %q", got, "500,500")
		}
	})

	t.Run("tree-hidden X where sinks form X and helper trees scatter +/-300", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(2002))
		nextName := func() string {
			n := day07NameOf(idx)
			idx++
			return n
		}
		emitCleanTree := func(tx, ty int64) {
			n0 := nextName()
			n1 := nextName()
			n2 := nextName()
			n3 := nextName()
			n4 := nextName()
			sink := nextName()

			x0 := tx + rng.Int63n(601) - 300
			y0 := ty + rng.Int63n(601) - 300
			x1 := tx + rng.Int63n(601) - 300
			y1 := ty + rng.Int63n(601) - 300
			x2 := x1 + 2*(rng.Int63n(301)-150)
			y2 := y1 + 2*(rng.Int63n(301)-150)
			x3 := (x1 + x2) / 2
			y3 := (y1 + y2) / 2
			x4 := 2*tx - x3
			y4 := 2*ty - y3

			fmt.Fprintf(&sb, "%s is at %d,%d\n", n0, x0, y0)
			fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", n1, x1-x0, y1-y0, n0)
			fmt.Fprintf(&sb, "%s is at %d,%d\n", n2, x2, y2)
			fmt.Fprintf(&sb, "%s is between %s and %s\n", n3, n1, n2)
			fmt.Fprintf(&sb, "%s is at %d,%d\n", n4, x4, y4)
			fmt.Fprintf(&sb, "%s is between %s and %s\n", sink, n3, n4)
		}

		for k := int64(-10); k <= 10; k++ {
			if k == 0 {
				continue
			}
			emitCleanTree(300+k*15, -400+k*15)
			emitCleanTree(300+k*15, -400-k*15)
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "300,-400" {
			t.Fatalf("got %q, want %q", got, "300,-400")
		}
	})

	t.Run("compact X isolated by spatial proximity inside 2500 noise points + outlier", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(2003))
		appendDay07Noise(&sb, &idx, rng, 2500, -10000, 10000, -10000, 10000)
		fmt.Fprintf(&sb, "%s is at 800000,-800000\n", day07NameOf(idx))
		idx++

		var steps []int64
		for k := int64(1); k <= 8; k++ {
			steps = append(steps, -k*3, k*3)
		}
		appendDay07XPoints(&sb, &idx, 4321, -5678, 1, 1, 1, -1, steps, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "4321,-5678" {
			t.Fatalf("got %q, want %q", got, "4321,-5678")
		}
	})

	t.Run("X in connected component #12 out of 15 components", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(2004))

		emitNoiseChainComp := func(cnt int, bx, by int64) {
			prev := day07NameOf(idx)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", prev, bx, by)
			for i := 1; i < cnt; i++ {
				cur := day07NameOf(idx)
				idx++
				dx := rng.Int63n(200) - 100
				dy := rng.Int63n(200) - 100
				fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", cur, dx, dy, prev)
				prev = cur
			}
		}

		// Components 1..11: larger random chains (25 points each)
		for c := 0; c < 11; c++ {
			emitNoiseChainComp(25, int64(c)*1000, 0)
		}

		// Component 12: 16-point connected X centered at (-950, 720)
		base := day07NameOf(idx)
		idx++
		fmt.Fprintf(&sb, "%s is at -950,720\n", base)
		for _, k := range []int64{-12, -8, -4, 4, 8, 12} {
			fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", day07NameOf(idx), k, k, base)
			idx++
			fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", day07NameOf(idx), k, -k, base)
			idx++
		}

		// Components 13..15: more noise chains
		for c := 0; c < 3; c++ {
			emitNoiseChainComp(25, int64(c)*1000, 5000)
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "-950,720" {
			t.Fatalf("got %q, want %q", got, "-950,720")
		}
	})

	t.Run("negative-space void-X carved out of dense uniform grid", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		cx, cy := int64(200), int64(-300)
		// Dense grid [170..230] x [-330..-270] with a 45-degree X carved out.
		for y := cy - 30; y <= cy+30; y += 2 {
			for x := cx - 30; x <= cx+30; x += 2 {
				dx := x - cx
				dy := y - cy
				if dx >= -22 && dx <= 22 && dy >= -22 && dy <= 22 {
					d1 := dx - dy
					if d1 < 0 {
						d1 = -d1
					}
					d2 := dx + dy
					if d2 < 0 {
						d2 = -d2
					}
					if d1 <= 3 || d2 <= 3 {
						continue
					}
				}
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), x, y)
				idx++
			}
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "200,-300" {
			t.Fatalf("got %q, want %q", got, "200,-300")
		}
	})
}

func TestSolveDay07Part2DistractorsAndInvalid(t *testing.T) {
	t.Run("distractors plus lattice alongside real X", func(t *testing.T) {
		var sb strings.Builder
		idx := 0

		// Plus sign at (0,0)
		for k := int64(-15); k <= 15; k++ {
			if k == 0 {
				continue
			}
			fmt.Fprintf(&sb, "%s is at %d,0\n", day07NameOf(idx), k*5)
			idx++
			fmt.Fprintf(&sb, "%s is at 0,%d\n", day07NameOf(idx), k*5)
			idx++
		}
		// Regular lattice at (2000, 2000)
		for gx := int64(0); gx < 10; gx++ {
			for gy := int64(0); gy < 10; gy++ {
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 2000+gx*10, 2000+gy*10)
				idx++
			}
		}
		// Diamond around (1000,1000)
		for k := int64(2); k <= 18; k += 2 {
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 1000+k, 1000+(20-k))
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 1000+k, 1000-(20-k))
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 1000-k, 1000+(20-k))
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 1000-k, 1000-(20-k))
			idx++
		}
		// V shape at (-500, -500)
		for k := int64(1); k <= 10; k++ {
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), -500+k, -500+k)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), -500-k, -500+k)
			idx++
		}
		// Real giant X at (333, -777)
		appendDay07XPoints(&sb, &idx, 333, -777, 1, 1, 1, -1, []int64{-6, -5, -4, -3, -2, -1, 1, 2, 3, 4, 5, 6}, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "333,-777" {
			t.Fatalf("got %q, want %q", got, "333,-777")
		}
	})

	buildPlus := func() string {
		var sb strings.Builder
		idx := 0
		for k := int64(-6); k <= 6; k++ {
			if k == 0 {
				continue
			}
			fmt.Fprintf(&sb, "%s is at %d,0\n", day07NameOf(idx), k)
			idx++
			fmt.Fprintf(&sb, "%s is at 0,%d\n", day07NameOf(idx), k)
			idx++
		}
		return sb.String()
	}()

	buildV := func() string {
		var sb strings.Builder
		idx := 0
		for k := int64(1); k <= 6; k++ {
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), k, k)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), -k, k)
			idx++
		}
		return sb.String()
	}()

	buildT := func() string {
		var sb strings.Builder
		idx := 0
		for k := int64(-6); k <= 6; k++ {
			fmt.Fprintf(&sb, "%s is at %d,10\n", day07NameOf(idx), k)
			idx++
		}
		for k := int64(0); k < 10; k++ {
			fmt.Fprintf(&sb, "%s is at 0,%d\n", day07NameOf(idx), k)
			idx++
		}
		return sb.String()
	}()

	buildDiamond := func() string {
		var sb strings.Builder
		idx := 0
		for k := int64(2); k <= 8; k += 2 {
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), k, 10-k)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), k, -(10 - k))
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), -k, 10-k)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), -k, -(10 - k))
			idx++
		}
		return sb.String()
	}()

	buildCircle := func() string {
		var sb strings.Builder
		for i := 0; i < 36; i++ {
			ang := float64(i) * 2.0 * math.Pi / 36.0
			x := int64(math.Round(100.0 * math.Cos(ang)))
			y := int64(math.Round(100.0 * math.Sin(ang)))
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(i), x, y)
		}
		return sb.String()
	}()

	buildLattice := func() string {
		var sb strings.Builder
		idx := 0
		for gx := int64(0); gx < 8; gx++ {
			for gy := int64(0); gy < 8; gy++ {
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), gx*10, gy*10)
				idx++
			}
		}
		return sb.String()
	}()

	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "no resolvable locations", input: "AA is +1,+2 from BB\nBB is +3,+4 from CC\n"},
		{name: "part 1 sample input no X", input: day07SampleInput},
		{name: "only plus sign", input: buildPlus},
		{name: "only V shape", input: buildV},
		{name: "only T shape", input: buildT},
		{name: "only diamond", input: buildDiamond},
		{name: "only circle", input: buildCircle},
		{name: "only regular lattice", input: buildLattice},
	}

	for seed := int64(1); seed <= 10; seed++ {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(9000 + seed))
		appendDay07Noise(&sb, &idx, rng, 468, 10000, 15000, 12800, 14700)
		invalidCases = append(invalidCases, struct {
			name  string
			input string
		}{
			name:  fmt.Sprintf("pure_random_468_seed_%d", seed),
			input: sb.String(),
		})
	}

	// Normal SHOVEL tree with between & from rules inside 450 random noise points (no X).
	{
		var sb strings.Builder
		sb.WriteString(day07SampleInput)
		idx := 100
		rng := rand.New(rand.NewSource(9099))
		appendDay07Noise(&sb, &idx, rng, 450, 10000, 15000, 12800, 14700)
		invalidCases = append(invalidCases, struct {
			name  string
			input string
		}{
			name:  "shovel_tree_plus_450_noise_no_X",
			input: sb.String(),
		})
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := solveDay07Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got %q", tc.name, got)
			}
		})
	}
}

func TestSolveDay07Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var sb strings.Builder
	idx := 0
	appendDay07XPoints(&sb, &idx, 10, 20, 1, 1, 1, -1, []int64{-2, -1, 1, 2}, false)
	if _, err := solveDay07Part2(ctx, sb.String()); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestSolveDay07Part2Sparse468AndDetectorGaps(t *testing.T) {
	t.Run("exact 4pt per arm 45-deg X in 468 points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(46801))
		appendDay07Noise(&sb, &idx, rng, 452, 10000, 15000, 12800, 14700)
		appendDay07XPoints(&sb, &idx, 12450, 13750, 1, 1, 1, -1, []int64{-800, -520, -280, -90, 90, 280, 520, 800}, false)
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12450,13750" {
			t.Fatalf("got %q, want %q", got, "12450,13750")
		}
	})

	t.Run("exact 4pt per arm coprime 7/11 X in 468 points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(46802))
		appendDay07Noise(&sb, &idx, rng, 452, 10000, 15000, 12800, 14700)
		appendDay07XPoints(&sb, &idx, 12600, 13700, 11, 7, 11, -7, []int64{-20, -14, -8, -3, 3, 8, 14, 20}, false)
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12600,13700" {
			t.Fatalf("got %q, want %q", got, "12600,13700")
		}
	})

	t.Run("jittered +-1 45-deg giant X R=1200 in 468 points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(46803))
		appendDay07Noise(&sb, &idx, rng, 420, 10000, 15000, 12800, 14700)
		cx, cy := int64(12500), int64(13750)
		fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx, cy)
		idx++
		for k := int64(-1200); k <= 1200; k += 100 {
			if k == 0 {
				continue
			}
			j1 := rng.Int63n(3) - 1
			j2 := rng.Int63n(3) - 1
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy+k+j1)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy-k+j2)
			idx++
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12500,13750" {
			t.Fatalf("got %q, want %q", got, "12500,13750")
		}
	})

	t.Run("bresenham rounded 31-deg slope +-0.6 giant X R=1500 in 468 points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(46804))
		appendDay07Noise(&sb, &idx, rng, 420, 10000, 15000, 12800, 14700)
		cx, cy := int64(12500), int64(13750)
		fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx, cy)
		idx++
		for dx := int64(-1500); dx <= 1500; dx += 125 {
			if dx == 0 {
				continue
			}
			dy := int64(math.Round(0.6 * float64(dx)))
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+dx, cy+dy)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+dx, cy-dy)
			idx++
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12500,13750" {
			t.Fatalf("got %q, want %q", got, "12500,13750")
		}
	})

	t.Run("exact thin minArm=2 8-pt giant X in 468 points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(46805))
		appendDay07Noise(&sb, &idx, rng, 460, 10000, 15000, 12800, 14700)
		appendDay07XPoints(&sb, &idx, 12345, 13654, 1, 1, 1, -1, []int64{-120, -45, 45, 120}, false)
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12345,13654" {
			t.Fatalf("got %q, want %q", got, "12345,13654")
		}
	})

	t.Run("rotated exact X with two positive slopes +1/4 and +3/1 in 468 points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(46806))
		appendDay07Noise(&sb, &idx, rng, 452, 10000, 15000, 12800, 14700)
		appendDay07XPoints(&sb, &idx, 12500, 13700, 4, 1, 1, 3, []int64{-80, -50, -30, -10, 10, 30, 50, 80}, false)
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12500,13700" {
			t.Fatalf("got %q, want %q", got, "12500,13700")
		}
	})

	t.Run("thick bold wide-band X aspect 5:2 in 5000x2000 box with unique center", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(46807))
		cx, cy := int64(12500), int64(13750)
		// Emit unique center point at crossing.
		fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx, cy)
		idx++
		// 48 points in a wide 5:2 bold X (half-span X=500, Y=200, stroke width ~15% of radius).
		for s := int64(-480); s <= 480; s += 80 {
			if s == 0 {
				continue
			}
			for _, w := range []int64{-24, 0, 24} {
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+s+w, cy+(s*2)/5)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+s+w, cy-(s*2)/5)
				idx++
			}
		}
		// Remaining background noise up to 468 points outside the immediate X box.
		for idx < 468 {
			x := 10000 + rng.Int63n(5001)
			y := 12800 + rng.Int63n(1901)
			if x >= cx-550 && x <= cx+550 && y >= cy-250 && y <= cy+250 {
				continue
			}
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), x, y)
			idx++
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12500,13750" {
			t.Fatalf("got %q, want %q", got, "12500,13750")
		}
	})

	t.Run("12-vertex hollow block-letter X with inner cardinal notches at 0.25R", func(t *testing.T) {
		cx, cy := int64(12500), int64(13750)
		// Outer corner vertices around R~100 (maxR/minR ~ 1.25) plus inner cardinal notches at 0.25R.
		pts := [][2]int64{
			{75, 100}, {95, 100}, {100, 75},
			{-75, 100}, {-95, 100}, {-100, 75},
			{75, -100}, {95, -100}, {100, -75},
			{-75, -100}, {-95, -100}, {-100, -75},
			// Inner cardinal notches at distance 25 (= 0.25*100)
			{0, 25}, {0, -25}, {25, 0}, {-25, 0},
		}
		var sb strings.Builder
		for i, p := range pts {
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(i), cx+p[0], cy+p[1])
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12500,13750" {
			t.Fatalf("got %q, want %q", got, "12500,13750")
		}
	})

	t.Run("negative-space void-X carved out of 468-point field", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		cx, cy := int64(12500), int64(13750)
		// 24x22 grid = 528 cells minus carved X leaves ~460 points.
		for gy := int64(-11); gy <= 10; gy++ {
			for gx := int64(-12); gx <= 11; gx++ {
				if gx >= -8 && gx <= 8 && gy >= -8 && gy <= 8 {
					d1 := gx - gy
					if d1 < 0 {
						d1 = -d1
					}
					d2 := gx + gy
					if d2 < 0 {
						d2 = -d2
					}
					if d1 <= 1 || d2 <= 1 {
						continue
					}
				}
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+gx*10, cy+gy*10)
				idx++
			}
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12500,13750" {
			t.Fatalf("got %q, want %q", got, "12500,13750")
		}
	})
}

func TestSolveDay07Part2GraphSegmentAndCompactVariants(t *testing.T) {
	t.Run("shared-midpoint between X (5 points) in 463 noise points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(47001))
		appendDay07Noise(&sb, &idx, rng, 463, 10000, 15000, 12800, 14700)
		cx, cy := int64(12345), int64(13678)
		nA, nB, nC, nD, nM := day07NameOf(idx), day07NameOf(idx+1), day07NameOf(idx+2), day07NameOf(idx+3), day07NameOf(idx+4)
		fmt.Fprintf(&sb, "%s is at %d,%d\n", nA, cx-210, cy-190)
		fmt.Fprintf(&sb, "%s is at %d,%d\n", nB, cx+210, cy+190)
		fmt.Fprintf(&sb, "%s is at %d,%d\n", nC, cx-190, cy+210)
		fmt.Fprintf(&sb, "%s is at %d,%d\n", nD, cx+190, cy-210)
		fmt.Fprintf(&sb, "%s is between %s and %s\n", nM, nA, nB)
		fmt.Fprintf(&sb, "%s is between %s and %s\n", nM, nC, nD)
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12345,13678" {
			t.Fatalf("got %q, want %q", got, "12345,13678")
		}
	})

	t.Run("crossing giant from segments X in 463 noise points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(47002))
		appendDay07Noise(&sb, &idx, rng, 463, 10000, 15000, 12800, 14700)
		cx, cy := int64(12400), int64(13800)
		n1, n2, n3, n4 := day07NameOf(idx), day07NameOf(idx+1), day07NameOf(idx+2), day07NameOf(idx+3)
		fmt.Fprintf(&sb, "%s is at %d,%d\n", n1, cx-350, cy-350)
		fmt.Fprintf(&sb, "%s is +700,+700 from %s\n", n2, n1)
		fmt.Fprintf(&sb, "%s is at %d,%d\n", n3, cx-350, cy+350)
		fmt.Fprintf(&sb, "%s is +700,-700 from %s\n", n4, n3)
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12400,13800" {
			t.Fatalf("got %q, want %q", got, "12400,13800")
		}
	})

	t.Run("edge-drawn 12-vertex hollow block-letter X embedded in 456 noise points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(47003))
		appendDay07Noise(&sb, &idx, rng, 456, 10000, 15000, 12800, 14700)
		cx, cy := int64(13100), int64(13500)
		outline := [][2]int64{
			{-30, 50}, {-15, 50}, {0, 20}, {15, 50}, {30, 50}, {12, 0},
			{30, -50}, {15, -50}, {0, -20}, {-15, -50}, {-30, -50}, {-12, 0},
		}
		names := make([]string, len(outline))
		for i := range outline {
			names[i] = day07NameOf(idx)
			idx++
		}
		fmt.Fprintf(&sb, "%s is at %d,%d\n", names[0], cx+outline[0][0], cy+outline[0][1])
		for i := 1; i < len(outline); i++ {
			dx := outline[i][0] - outline[i-1][0]
			dy := outline[i][1] - outline[i-1][1]
			fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", names[i], dx, dy, names[i-1])
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "13100,13500" {
			t.Fatalf("got %q, want %q", got, "13100,13500")
		}
	})

	t.Run("compact jittered Bresenham X radius 40 in 450 uniform noise points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(47004))
		appendDay07Noise(&sb, &idx, rng, 450, 10000, 15000, 12800, 14700)
		cx, cy := int64(11800), int64(13400)
		fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx, cy)
		idx++
		for k := int64(-40); k <= 40; k += 8 {
			if k == 0 {
				continue
			}
			j1 := rng.Int63n(3) - 1
			j2 := rng.Int63n(3) - 1
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy+k+j1)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy-k+j2)
			idx++
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "11800,13400" {
			t.Fatalf("got %q, want %q", got, "11800,13400")
		}
	})

	t.Run("thick jittered X with internal noise near arms and center", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(47005))
		appendDay07Noise(&sb, &idx, rng, 410, 10000, 15000, 12800, 14700)
		cx, cy := int64(12500), int64(13750)
		// Add background points inside the X bounding box including near center/arms.
		appendDay07Noise(&sb, &idx, rng, 20, cx-250, cx+250, cy-250, cy+250)
		for k := int64(-240); k <= 240; k += 24 {
			if k == 0 {
				continue
			}
			j1 := rng.Int63n(5) - 2
			j2 := rng.Int63n(5) - 2
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy+k+j1)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy-k+j2)
			idx++
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12500,13750" {
			t.Fatalf("got %q, want %q", got, "12500,13750")
		}
	})

	t.Run("steep flat aspect-ratio 1:10 X in 452 noise points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(47006))
		appendDay07Noise(&sb, &idx, rng, 452, 10000, 15000, 12800, 14700)
		appendDay07XPoints(&sb, &idx, 12700, 13600, 10, 1, 10, -1, []int64{-80, -60, -40, -20, 20, 40, 60, 80}, false)
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12700,13600" {
			t.Fatalf("got %q, want %q", got, "12700,13600")
		}
	})

	t.Run("classic 5x7 AoC pixel-art letter X in 450 noise points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(47007))
		appendDay07Noise(&sb, &idx, rng, 450, 10000, 15000, 12800, 14700)
		cx, cy := int64(11500), int64(13200)
		glyph := []string{
			"#...#",
			"#...#",
			".#.#.",
			"..#..",
			".#.#.",
			"#...#",
			"#...#",
		}
		for r, row := range glyph {
			for c, ch := range row {
				if ch == '#' {
					px := cx + int64(c-2)*12
					py := cy + int64(3-r)*12
					fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), px, py)
					idx++
				}
			}
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "11500,13200" {
			t.Fatalf("got %q, want %q", got, "11500,13200")
		}
	})

	t.Run("fat hollow block-letter X (~25% stroke width) in 420 noise points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(47008))
		appendDay07Noise(&sb, &idx, rng, 420, 10000, 15000, 12800, 14700)
		cx, cy := int64(12200), int64(13900)
		// Two parallel borders per arm separated by ~25% of half-span (R=100, border offset +-12).
		for _, off := range []int64{-12, 12} {
			for k := int64(-96); k <= 96; k += 16 {
				if k >= -16 && k <= 16 {
					continue
				}
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy+k+off)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy-k+off)
				idx++
			}
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12200,13900" {
			t.Fatalf("got %q, want %q", got, "12200,13900")
		}
	})
}

func TestDay07Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 7, 2) to be registered")
	}
	var sb strings.Builder
	idx := 0
	appendDay07XPoints(&sb, &idx, 42, -7, 1, 1, 1, -1, []int64{-3, -2, -1, 1, 2, 3}, false)
	got, err := fn(context.Background(), sb.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "42,-7" {
		t.Fatalf("got %q, want %q", got, "42,-7")
	}
}
