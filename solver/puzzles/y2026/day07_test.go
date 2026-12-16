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

func TestSolveDay07Part2SamplesAndVariants(t *testing.T) {
	t.Run("standard 45-degree X with shovel, noise, unanchored and inconsistent components", func(t *testing.T) {
		var sb strings.Builder
		sb.WriteString(day07SampleInput)
		// Unrelated inconsistent cycle that must not abort Part 2.
		sb.WriteString("U is +1,+1 from V\nV is +1,+1 from U\n")
		// Build a 45-degree X centered at 500,600 using mixed rules (at, from, between).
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
		// Add unrelated noise points.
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

	t.Run("coupled linear tridiagonal between chains with attached free var", func(t *testing.T) {
		var sb strings.Builder
		// Chain 1 along y = x (x = 0, 10, 20, 30, 40) centered at (20,20).
		sb.WriteString("CA is at 0,0\nCE is at 40,40\n")
		sb.WriteString("CB is between CA and CC\n")
		sb.WriteString("CC is between CB and CD\n")
		sb.WriteString("CD is between CC and CE\n")
		// Attach a free variable to CC.
		sb.WriteString("W is between CC and FREEVAR\n")
		// Chain 2 along x + y = 40 (x = 0, 10, 30, 40) centered at (20,20).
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

	t.Run("non-45-degree symmetric slope +2 and -2", func(t *testing.T) {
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

	t.Run("thick 3-pixel band X returns exact centerline", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		for _, off := range []int64{-1, 0, 1} {
			for k := int64(-20); k <= 20; k += 2 {
				if k >= -2 && k <= 2 {
					continue
				}
				n1 := day07NameOf(idx)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", n1, 1000+k, 2000+k+off)
				n2 := day07NameOf(idx)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", n2, 1000+k, 2000-k+off)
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
				n1 := day07NameOf(idx)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", n1, 500+k, -400+k+off)
				n2 := day07NameOf(idx)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", n2, 500+k, -400-k+off)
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

	t.Run("bresenham rounded tilted X", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		// Line 1: y - 300 = (3/5)*(x - 200) -> rounded to int
		// Line 2: y - 300 = (-3/5)*(x - 200) -> rounded to int
		for dx := int64(-25); dx <= 25; dx += 2 {
			if dx >= -2 && dx <= 2 {
				continue
			}
			y1 := 300 + (3*dx+2)/5
			if dx < 0 {
				y1 = 300 + (3*dx-2)/5
			}
			y2 := 300 - (3*dx+2)/5
			if dx < 0 {
				y2 = 300 - (3*dx-2)/5
			}
			n1 := day07NameOf(idx)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", n1, 200+dx, y1)
			n2 := day07NameOf(idx)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", n2, 200+dx, y2)
		}
		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "200,300" {
			t.Fatalf("got %q, want %q", got, "200,300")
		}
	})

	t.Run("distractor rejection plus sign, diamond, V and T alongside giant X", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		// Big + sign at (0,0)
		for k := int64(-15); k <= 15; k++ {
			if k == 0 {
				continue
			}
			fmt.Fprintf(&sb, "%s is at %d,0\n", day07NameOf(idx), k)
			idx++
			fmt.Fprintf(&sb, "%s is at 0,%d\n", day07NameOf(idx), k)
			idx++
		}
		// Diamond around (1000,1000) with radius 20 (each edge has 6 pts)
		for k := int64(2); k <= 18; k += 3 {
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

func TestSolveDay07Part2InvalidInputs(t *testing.T) {
	// Build a plus sign, a V shape, and a diamond to verify each is rejected when alone.
	var plusSB strings.Builder
	idx := 0
	for k := int64(-6); k <= 6; k++ {
		if k == 0 {
			continue
		}
		fmt.Fprintf(&plusSB, "%s is at %d,0\n", day07NameOf(idx), k)
		idx++
		fmt.Fprintf(&plusSB, "%s is at 0,%d\n", day07NameOf(idx), k)
		idx++
	}

	var vSB strings.Builder
	idx = 0
	for k := int64(1); k <= 6; k++ {
		fmt.Fprintf(&vSB, "%s is at %d,%d\n", day07NameOf(idx), k, k)
		idx++
		fmt.Fprintf(&vSB, "%s is at %d,%d\n", day07NameOf(idx), -k, k)
		idx++
	}

	var diamondSB strings.Builder
	idx = 0
	for k := int64(2); k <= 8; k += 2 {
		fmt.Fprintf(&diamondSB, "%s is at %d,%d\n", day07NameOf(idx), k, 10-k)
		idx++
		fmt.Fprintf(&diamondSB, "%s is at %d,%d\n", day07NameOf(idx), k, -(10 - k))
		idx++
		fmt.Fprintf(&diamondSB, "%s is at %d,%d\n", day07NameOf(idx), -k, 10-k)
		idx++
		fmt.Fprintf(&diamondSB, "%s is at %d,%d\n", day07NameOf(idx), -k, -(10 - k))
		idx++
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "no resolvable locations", input: "A is +1,+2 from B\nB is +3,+4 from C\n"},
		{name: "part 1 sample input no X", input: day07SampleInput},
		{name: "only plus sign", input: plusSB.String()},
		{name: "only V shape", input: vSB.String()},
		{name: "only diamond", input: diamondSB.String()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay07Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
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

func TestSolveDay07Part2ClutterAndEdgeRegressions(t *testing.T) {
	// Use names starting with Z/Y prefixes or 6-letter unique names to avoid SHOVEL collisions.
	appendNoise := func(sb *strings.Builder, idx *int, rng *rand.Rand, count int, xMin, xMax, yMin, yMax int64) {
		for i := 0; i < count; i++ {
			x := xMin + rng.Int63n(xMax-xMin+1)
			y := yMin + rng.Int63n(yMax-yMin+1)
			fmt.Fprintf(sb, "%s is at %d,%d\n", day07NameOf(*idx), x, y)
			*idx++
		}
	}

	t.Run("thin exact 45-degree X in heavy background clutter", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(1001))
		appendNoise(&sb, &idx, rng, 2000, 9800, 10800, 12300, 13300)
		var steps []int64
		for k := int64(1); k <= 10; k++ {
			steps = append(steps, -k*20, k*20)
		}
		appendDay07XPoints(&sb, &idx, 10345, 12789, 1, 1, 1, -1, steps, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10345,12789" {
			t.Fatalf("got %q, want %q", got, "10345,12789")
		}
	})

	t.Run("thin exact non-45-degree X slope 2/3 in heavy clutter", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(1002))
		appendNoise(&sb, &idx, rng, 2000, 0, 1000, 0, 1000)
		var steps []int64
		for k := int64(1); k <= 10; k++ {
			steps = append(steps, -k*10, k*10)
		}
		appendDay07XPoints(&sb, &idx, 512, 488, 3, 2, 3, -2, steps, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "512,488" {
			t.Fatalf("got %q, want %q", got, "512,488")
		}
	})

	t.Run("thick 5-pixel solid X with asymmetric outer edge sparsity in heavy clutter", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(1003))
		appendNoise(&sb, &idx, rng, 2000, 0, 1000, 0, 1000)
		cx, cy := int64(450), int64(550)
		for _, off := range []int64{-2, -1, 0, 1, 2} {
			step := int64(4)
			if off == -2 || off == 2 {
				step = 10 // ~40% density on outer border lines
			}
			for k := int64(-100); k <= 100; k += step {
				if k >= -6 && k <= 6 {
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
		if got != "450,550" {
			t.Fatalf("got %q, want %q", got, "450,550")
		}
	})

	t.Run("hollow 2-border X in heavy clutter", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(1004))
		appendNoise(&sb, &idx, rng, 2000, -500, 500, -500, 500)
		cx, cy := int64(-120), int64(80)
		for _, off := range []int64{-2, 2} {
			for k := int64(-90); k <= 90; k += 5 {
				if k >= -5 && k <= 5 {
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
		if got != "-120,80" {
			t.Fatalf("got %q, want %q", got, "-120,80")
		}
	})

	t.Run("bresenham rounded tilted X in heavy clutter", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(1005))
		appendNoise(&sb, &idx, rng, 2000, 0, 1000, 0, 1000)
		cx, cy := int64(500), int64(500)
		// Rounded slope +/- 0.618 (near golden ratio) so no 3 points are strictly collinear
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

	t.Run("tree-hidden X where sinks form the X and helpers are noise", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(1006))
		nextName := func() string {
			n := day07NameOf(idx)
			idx++
			return n
		}
		// Clean 6-node tree per sink: n0(at) -> n1(from n0), n2(at) -> n3(between n1 and n2), n4(at), sink(between n3 and n4)
		emitCleanTree := func(tx, ty int64) {
			n0 := nextName()
			n1 := nextName()
			n2 := nextName()
			n3 := nextName()
			n4 := nextName()
			sink := nextName()

			x0 := rng.Int63n(4000) - 2000
			y0 := rng.Int63n(4000) - 2000
			x1 := rng.Int63n(4000) - 2000
			y1 := rng.Int63n(4000) - 2000
			x2 := x1 + 2*(rng.Int63n(1000)-500)
			y2 := y1 + 2*(rng.Int63n(1000)-500)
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

		// Sinks form a 40-point X at (300, -400)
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

	t.Run("compact X with distant outlier in large noise cloud", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(1007))
		appendNoise(&sb, &idx, rng, 2500, -5000, 5000, -5000, 5000)
		// Single distant outlier
		fmt.Fprintf(&sb, "%s is at 500000,500000\n", day07NameOf(idx))
		idx++
		// Compact X with span 80 centered at 1234,-2345
		var steps []int64
		for k := int64(1); k <= 8; k++ {
			steps = append(steps, -k*5, k*5)
		}
		appendDay07XPoints(&sb, &idx, 1234, -2345, 1, 1, 1, -1, steps, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1234,-2345" {
			t.Fatalf("got %q, want %q", got, "1234,-2345")
		}
	})

	t.Run("distractors plus noise alongside giant X", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(1008))
		appendNoise(&sb, &idx, rng, 500, -1000, 1000, -1000, 1000)
		// Plus sign at (0,0)
		for k := int64(-15); k <= 15; k++ {
			if k == 0 {
				continue
			}
			fmt.Fprintf(&sb, "%s is at %d,0\n", day07NameOf(idx), k*10)
			idx++
			fmt.Fprintf(&sb, "%s is at 0,%d\n", day07NameOf(idx), k*10)
			idx++
		}
		// Diamond around (500,500)
		for k := int64(2); k <= 18; k += 2 {
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 500+k*5, 500+(20-k)*5)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 500+k*5, 500-(20-k)*5)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 500-k*5, 500+(20-k)*5)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 500-k*5, 500-(20-k)*5)
			idx++
		}
		// V shape at (-500,-500)
		for k := int64(1); k <= 12; k++ {
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), -500+k*10, -500+k*10)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), -500-k*10, -500+k*10)
			idx++
		}
		// Giant X at (-250, 350)
		var steps []int64
		for k := int64(1); k <= 10; k++ {
			steps = append(steps, -k*15, k*15)
		}
		appendDay07XPoints(&sb, &idx, -250, 350, 1, 1, 1, -1, steps, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "-250,350" {
			t.Fatalf("got %q, want %q", got, "-250,350")
		}
	})

	t.Run("wide-stroke jittered X at large scale", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(1009))
		appendNoise(&sb, &idx, rng, 1000, -3000, 3000, -3000, 3000)
		cx, cy := int64(750), int64(-625)
		for i := 0; i < 80; i++ {
			tVal := int64(-2000 + i*50)
			if tVal >= -150 && tVal <= 150 {
				continue
			}
			// Symmetric bounded jitter around the centerline
			j := (i % 7) - 3
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+tVal+int64(j*3), cy+tVal-int64(j*3))
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+tVal+int64(j*3), cy-tVal+int64(j*3))
			idx++
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "750,-625" {
			t.Fatalf("got %q, want %q", got, "750,-625")
		}
	})

	t.Run("constrained-sum degree-1 variable via shared between endpoints", func(t *testing.T) {
		var sb strings.Builder
		// Known center A at 10,20, free U, V with A between U and V, and B between U and V => B = 10,20.
		sb.WriteString("A is at 10,20\n")
		sb.WriteString("A is between U and V\n")
		sb.WriteString("B is between U and V\n")
		// Build X centered at 10,20 using B as one of the X arm points!
		sb.WriteString("PA is +5,+5 from B\n")
		sb.WriteString("PB is +10,+10 from B\n")
		sb.WriteString("PC is -5,-5 from B\n")
		sb.WriteString("PD is -10,-10 from B\n")
		sb.WriteString("NA is +5,-5 from B\n")
		sb.WriteString("NB is +10,-10 from B\n")
		sb.WriteString("NC is -5,+5 from B\n")
		sb.WriteString("ND is -10,+10 from B\n")

		// Verify B is actually resolved in solveAllDay07Locations
		rules, err := parseDay07Rules(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		known, _, _, err := solveAllDay07Locations(context.Background(), rules)
		if err != nil {
			t.Fatalf("solveAllDay07Locations error: %v", err)
		}
		bPt, ok := known["B"]
		if !ok {
			t.Fatalf("expected B to be resolved, but it was missing from known")
		}
		if bPt.x.Num().Int64() != 10 || bPt.y.Num().Int64() != 20 {
			t.Fatalf("B got (%s,%s), want (10,20)", bPt.x.RatString(), bPt.y.RatString())
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10,20" {
			t.Fatalf("got %q, want %q", got, "10,20")
		}
	})
}

func TestSolveDay07Part2RobustRegressions(t *testing.T) {
	appendNoise := func(sb *strings.Builder, idx *int, rng *rand.Rand, count int, xMin, xMax, yMin, yMax int64) {
		for i := 0; i < count; i++ {
			x := xMin + rng.Int63n(xMax-xMin+1)
			y := yMin + rng.Int63n(yMax-yMin+1)
			fmt.Fprintf(sb, "%s is at %d,%d\n", day07NameOf(*idx), x, y)
			*idx++
		}
	}

	t.Run("wide hollow 2-border X in heavy clutter", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(2001))
		appendNoise(&sb, &idx, rng, 2000, -1000, 1000, -1000, 1000)
		cx, cy := int64(120), int64(-150)
		// Two parallel border lines at y - x = off and y + x = off with off in {-40, +40}.
		// Avoid placing points inside the central crossing box [-55, 55] so notch corners aren't artificially boosted.
		for _, off := range []int64{-40, 40} {
			for k := int64(-300); k <= 300; k += 15 {
				if k >= -55 && k <= 55 {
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
		if got != "120,-150" {
			t.Fatalf("got %q, want %q", got, "120,-150")
		}
	})

	t.Run("wide filled scattered X in heavy noise", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(2002))
		appendNoise(&sb, &idx, rng, 2000, -1200, 1200, -1200, 1200)
		cx, cy := int64(-310), int64(240)
		// Scattered points uniformly filling a bold X of stroke half-width 35, span 1000.
		for i := 0; i < 160; i++ {
			k := int64(-500 + (i*1000)/159)
			if k >= -60 && k <= 60 {
				continue
			}
			// Symmetric offsets around centerline
			off := int64((i%7)-3) * 10
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy+k+off)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy-k-off)
			idx++
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "-310,240" {
			t.Fatalf("got %q, want %q", got, "-310,240")
		}
	})

	t.Run("dense local noise cluster alongside separate giant X", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(2003))
		// Dense 500-point blob in [0, 100] x [0, 100]
		appendNoise(&sb, &idx, rng, 500, 0, 100, 0, 100)
		// Background sparse noise across [-2000, 2000]
		appendNoise(&sb, &idx, rng, 800, -2000, 2000, -2000, 2000)
		// Giant X centered at (-800, 900)
		var steps []int64
		for k := int64(1); k <= 12; k++ {
			steps = append(steps, -k*35, k*35)
		}
		appendDay07XPoints(&sb, &idx, -800, 900, 1, 1, 1, -1, steps, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "-800,900" {
			t.Fatalf("got %q, want %q", got, "-800,900")
		}
	})

	t.Run("sparse giant exact X in heavy noise", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(2004))
		appendNoise(&sb, &idx, rng, 1500, -2500, 2500, -2500, 2500)
		// 8 points per diagonal line over span ~3000 (4 points per arm)
		steps := []int64{-1500, -1100, -700, -300, 300, 700, 1100, 1500}
		appendDay07XPoints(&sb, &idx, 420, -330, 1, 1, 1, -1, steps, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "420,-330" {
			t.Fatalf("got %q, want %q", got, "420,-330")
		}
	})

	t.Run("bresenham tilted X with distant strip clutter", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(2005))
		appendNoise(&sb, &idx, rng, 1200, -2000, 2000, -2000, 2000)
		cx, cy := int64(200), int64(300)
		// Tilted X with slope +/-0.618, radius ~250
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
		// Heavy asymmetric clutter specifically along the distant extensions (dx in [600, 1800])
		for i := 0; i < 60; i++ {
			dx := int64(600 + i*20)
			dy1 := int64(math.Round(0.618*float64(dx))) + int64((i%5)*3)
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+dx, cy+dy1)
			idx++
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "200,300" {
			t.Fatalf("got %q, want %q", got, "200,300")
		}
	})

	t.Run("scaled serif pixel-art X in clutter", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(2006))
		appendNoise(&sb, &idx, rng, 1200, -1000, 1000, -1000, 1000)
		cx, cy := int64(-150), int64(220)
		// Vertical top/bottom stems at x = cx +/- 120, |y - cy| in [120..220]
		for yOff := int64(120); yOff <= 220; yOff += 20 {
			for _, xSign := range []int64{-1, 1} {
				for _, ySign := range []int64{-1, 1} {
					fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+xSign*120, cy+ySign*yOff)
					idx++
				}
			}
		}
		// Diagonal crossing between (-120,-120)..(120,120) and (-120,120)..(120,-120)
		for k := int64(-100); k <= 100; k += 20 {
			if k == 0 {
				continue
			}
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy+k)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k, cy-k)
			idx++
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "-150,220" {
			t.Fatalf("got %q, want %q", got, "-150,220")
		}
	})

	t.Run("non-SHOVEL X with dense SHOVEL distractor component", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(2007))
		// Dense SHOVEL-connected component forming an unrelated dense grid/blob around (0,0)
		sb.WriteString("SHOVEL is at 0,0\n")
		prev := "SHOVEL"
		for i := 0; i < 400; i++ {
			name := day07NameOf(idx)
			idx++
			tx := rng.Int63n(120) - 60
			ty := rng.Int63n(120) - 60
			fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", name, tx, ty, prev)
			// Re-anchor near origin via SHOVEL every step
			if i%2 == 0 {
				prev = "SHOVEL"
			}
		}
		// Separate non-SHOVEL component forming a clean giant X at (1500, -1200)
		var steps []int64
		for k := int64(1); k <= 10; k++ {
			steps = append(steps, -k*20, k*20)
		}
		appendDay07XPoints(&sb, &idx, 1500, -1200, 1, 1, 1, -1, steps, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1500,-1200" {
			t.Fatalf("got %q, want %q", got, "1500,-1200")
		}
	})

	t.Run("negative-space void giant X", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		cx, cy := int64(300), int64(400)
		// Dense 35x35 grid spaced by 20 around (300, 400), carving out an X-shaped void.
		for gx := int64(-340); gx <= 340; gx += 20 {
			for gy := int64(-340); gy <= 340; gy += 20 {
				// Carve out points within distance <= 45 of y=x or y=-x inside radius 260
				inSquare := gx >= -260 && gx <= 260 && gy >= -260 && gy <= 260
				nearDiag1 := gx-gy >= -45 && gx-gy <= 45
				nearDiag2 := gx+gy >= -45 && gx+gy <= 45
				if inSquare && (nearDiag1 || nearDiag2) {
					continue
				}
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+gx, cy+gy)
				idx++
			}
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "300,400" {
			t.Fatalf("got %q, want %q", got, "300,400")
		}
	})

	t.Run("large residual system (>350 rows) with constrained-sum degree-1 variable", func(t *testing.T) {
		var sb strings.Builder
		// Known center A at 10,20, free U, V with A between U and V, and B between U and V => B = 10,20.
		sb.WriteString("A is at 10,20\n")
		sb.WriteString("A is between U and V\n")
		sb.WriteString("B is between U and V\n")
		// Attach a >350-row coupled residual chain to V so activeRows > day07PeelThreshold (300)
		// while keeping the entire component coupled in one residual component!
		// Chain: W0 is between V and W1, W1 is between W0 and W2, ..., W360 is at 50,60
		// (Wait: if W360 is at 50,60, then propagation solves nothing because V is free, and it's one residual component with >350 rows!)
		const chainLen = 360
		sb.WriteString("WAAAAAA is between V and WAAAAAB\n")
		for i := 1; i < chainLen; i++ {
			prev := fmt.Sprintf("W%s", day07NameOf(i-1))
			cur := fmt.Sprintf("W%s", day07NameOf(i))
			next := fmt.Sprintf("W%s", day07NameOf(i+1))
			fmt.Fprintf(&sb, "%s is between %s and %s\n", cur, prev, next)
		}
		last := fmt.Sprintf("W%s", day07NameOf(chainLen))
		fmt.Fprintf(&sb, "%s is at 50,60\n", last)

		// Verify B is resolved by solveAllDay07Locations
		rules, err := parseDay07Rules(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		known, _, _, err := solveAllDay07Locations(context.Background(), rules)
		if err != nil {
			t.Fatalf("solveAllDay07Locations error: %v", err)
		}
		bPt, ok := known["B"]
		if !ok {
			t.Fatalf("expected B to be resolved in >350-row residual system, but it was missing from known")
		}
		if bPt.x.Num().Int64() != 10 || bPt.y.Num().Int64() != 20 {
			t.Fatalf("B got (%s,%s), want (10,20)", bPt.x.RatString(), bPt.y.RatString())
		}

		// Also build an X anchored on B
		sb.WriteString("PA is +5,+5 from B\n")
		sb.WriteString("PB is +10,+10 from B\n")
		sb.WriteString("PC is -5,-5 from B\n")
		sb.WriteString("PD is -10,-10 from B\n")
		sb.WriteString("NA is +5,-5 from B\n")
		sb.WriteString("NB is +10,-10 from B\n")
		sb.WriteString("NC is -5,+5 from B\n")
		sb.WriteString("ND is -10,+10 from B\n")

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10,20" {
			t.Fatalf("got %q, want %q", got, "10,20")
		}
	})
}

func TestSolveDay07Part2Attempt4Regressions(t *testing.T) {
	appendNoise := func(sb *strings.Builder, idx *int, rng *rand.Rand, count int, xMin, xMax, yMin, yMax int64) {
		for i := 0; i < count; i++ {
			x := xMin + rng.Int63n(xMax-xMin+1)
			y := yMin + rng.Int63n(yMax-yMin+1)
			fmt.Fprintf(sb, "%s is at %d,%d\n", day07NameOf(*idx), x, y)
			*idx++
		}
	}

	t.Run("void-X must not hijack real positive X near single-wedge dense cluster or plus-shape", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(4001))
		// Dense plus-shape of 200 points around (10000, 10000) creating adjacent empty diagonal quadrants,
		// plus a dense 240-point one-sided cluster next to empty space.
		for k := int64(-50); k <= 50; k++ {
			if k == 0 {
				continue
			}
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 10000+k*5, 10000)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 10000, 10000+k*5)
			idx++
		}
		appendNoise(&sb, &idx, rng, 240, 12000, 12300, 10000, 10300)
		// Clean exact diagonal X (7 points per arm) centered at (11200, 13400).
		steps := []int64{-140, -120, -100, -80, -60, -40, -20, 20, 40, 60, 80, 100, 120, 140}
		appendDay07XPoints(&sb, &idx, 11200, 13400, 1, 1, 1, -1, steps, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "11200,13400" {
			t.Fatalf("got %q, want %q", got, "11200,13400")
		}
	})

	t.Run("dense cluster must not evict real X inside insertTop", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(4002))
		// Dense 500-point grid around (10500, 12900) generating >250 crossing exact line pairs.
		for gx := int64(0); gx < 25; gx++ {
			for gy := int64(0); gy < 20; gy++ {
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 10500+gx*8, 12900+gy*8)
				idx++
			}
		}
		appendNoise(&sb, &idx, rng, 800, 10000, 15000, 10000, 15000)
		// Clean exact X (8 points per arm) at (13200, 14100).
		steps := []int64{-160, -140, -120, -100, -80, -60, -40, -20, 20, 40, 60, 80, 100, 120, 140, 160}
		appendDay07XPoints(&sb, &idx, 13200, 14100, 1, 1, 1, -1, steps, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "13200,14100" {
			t.Fatalf("got %q, want %q", got, "13200,14100")
		}
	})

	t.Run("non-45-degree tall thick/jittered X (slope +/-2) in background noise", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(4003))
		appendNoise(&sb, &idx, rng, 1200, 10000, 15000, 10000, 15000)
		cx, cy := int64(12400), int64(13600)
		// Tall thick/jittered X with arms along dy = +/- 2*dx, |dx| in [20..240].
		for dx := int64(20); dx <= 240; dx += 15 {
			for _, off := range []int64{-4, 0, 4} {
				j1 := rng.Int63n(3) - 1
				j2 := rng.Int63n(3) - 1
				// Positive slope arm pair (symmetric around center)
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+dx+j1, cy+2*dx+off+j2)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-dx-j1, cy-2*dx-off-j2)
				idx++
				// Negative slope arm pair (symmetric around center)
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+dx+j2, cy-2*dx+off+j1)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-dx-j2, cy+2*dx-off-j1)
				idx++
			}
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12400,13600" {
			t.Fatalf("got %q, want %q", got, "12400,13600")
		}
	})

	t.Run("compact off-center non-exact X (~6% of map span) in large noisy cloud", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(4004))
		appendNoise(&sb, &idx, rng, 1200, 10000, 15000, 10000, 15000)
		cx, cy := int64(10900), int64(14400)
		// Compact off-center jittered thick X: radius ~250, stroke half-width ~12, symmetric pairs.
		for k := int64(20); k <= 250; k += 16 {
			for _, off := range []int64{-10, -3, 4, 11} {
				jx := rng.Int63n(5) - 2
				jy := rng.Int63n(5) - 2
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k+jx, cy+k+off+jy)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-k-jx, cy-k-off-jy)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k+jy, cy-k+off+jx)
				idx++
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-k-jy, cy+k-off-jx)
				idx++
			}
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10900,14400" {
			t.Fatalf("got %q, want %q", got, "10900,14400")
		}
	})

	t.Run("curved/serif 180-degree symmetric X (non-straight arms) buried in 1500 noise points", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(4005))
		appendNoise(&sb, &idx, rng, 1500, 10000, 15000, 10000, 15000)
		cx, cy := int64(11850), int64(12750)
		// Curved diagonal arms dy = +/-(dx + dx*dx/400) in symmetric pairs.
		for dx := int64(25); dx <= 250; dx += 15 {
			dy := dx + (dx*dx)/400
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+dx, cy+dy)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-dx, cy-dy)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+dx, cy-dy)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-dx, cy+dy)
			idx++
		}
		// Horizontal serifs at ends (symmetric pairs).
		endDy := int64(250 + (250*250)/400)
		for sx := int64(220); sx <= 280; sx += 15 {
			if sx == 250 {
				continue
			}
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+sx, cy+endDy)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-sx, cy-endDy)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+sx, cy-endDy)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-sx, cy+endDy)
			idx++
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "11850,12750" {
			t.Fatalf("got %q, want %q", got, "11850,12750")
		}
	})

	t.Run("clean sinkPoints X buried in 10x helper-tree cloud", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(4006))
		// SHOVEL tree elsewhere.
		sb.WriteString("SHOVELA is at 10000,10000\n")
		sb.WriteString("SHOVELB is +20,-30 from SHOVELA\n")
		sb.WriteString("SHOVEL is between SHOVELA and SHOVELB\n")

		cx, cy := int64(12100), int64(13300)
		var xTargets [][2]int64
		for k := int64(1); k <= 10; k++ {
			d := k * 25
			xTargets = append(xTargets,
				[2]int64{cx + d, cy + d},
				[2]int64{cx - d, cy - d},
				[2]int64{cx + d, cy - d},
				[2]int64{cx - d, cy + d},
			)
		}
		// Compute each of the 40 sink points via an 8-node helper tree scattered within +/-250.
		for _, pt := range xTargets {
			tx, ty := pt[0], pt[1]
			helpers := make([]string, 8)
			coords := make([][2]int64, 8)
			for h := 0; h < 8; h++ {
				helpers[h] = day07NameOf(idx)
				idx++
			}
			// Root helper 0 at random offset near target
			coords[0] = [2]int64{tx + rng.Int63n(501) - 250, ty + rng.Int63n(501) - 250}
			fmt.Fprintf(&sb, "%s is at %d,%d\n", helpers[0], coords[0][0], coords[0][1])
			// Helpers 1..6 via random offsets from earlier helpers
			for h := 1; h < 7; h++ {
				dx := rng.Int63n(501) - 250
				dy := rng.Int63n(501) - 250
				coords[h] = [2]int64{coords[h-1][0] + dx, coords[h-1][1] + dy}
				fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", helpers[h], dx, dy, helpers[h-1])
			}
			// Helper 7 positioned so target is halfway between helper 6 and helper 7
			coords[7] = [2]int64{2*tx - coords[6][0], 2*ty - coords[6][1]}
			fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", helpers[7], coords[7][0]-coords[0][0], coords[7][1]-coords[0][1], helpers[0])
			sink := day07NameOf(idx)
			idx++
			fmt.Fprintf(&sb, "%s is between %s and %s\n", sink, helpers[6], helpers[7])
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12100,13300" {
			t.Fatalf("got %q, want %q", got, "12100,13300")
		}
	})

	t.Run("dedicated non-SHOVEL connected component X among noisy distractor components", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(4007))
		// SHOVEL component
		sb.WriteString("SHOVEL is at 10000,10000\n")
		prev := "SHOVEL"
		for i := 0; i < 60; i++ {
			n := day07NameOf(idx)
			idx++
			fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", n, rng.Int63n(201)-100, rng.Int63n(201)-100, prev)
			if i%2 == 0 {
				prev = "SHOVEL"
			}
		}
		// 5 large noisy distractor components (~120 points each)
		for comp := 0; comp < 5; comp++ {
			root := day07NameOf(idx)
			idx++
			rx := int64(10500 + comp*400)
			ry := int64(11000 + comp*300)
			fmt.Fprintf(&sb, "%s is at %d,%d\n", root, rx, ry)
			for j := 0; j < 120; j++ {
				n := day07NameOf(idx)
				idx++
				fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", n, rng.Int63n(601)-300, rng.Int63n(601)-300, root)
			}
		}
		// Dedicated non-SHOVEL connected component forming a clean X at (13700, 12200)
		cx, cy := int64(13700), int64(12200)
		anchor := day07NameOf(idx)
		idx++
		fmt.Fprintf(&sb, "%s is at %d,%d\n", anchor, cx+20, cy+20)
		for k := int64(1); k <= 8; k++ {
			d := k * 20
			for _, off := range [][2]int64{{d, d}, {-d, -d}, {d, -d}, {-d, d}} {
				if off[0] == 20 && off[1] == 20 {
					continue
				}
				n := day07NameOf(idx)
				idx++
				fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", n, off[0]-20, off[1]-20, anchor)
			}
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "13700,12200" {
			t.Fatalf("got %q, want %q", got, "13700,12200")
		}
	})
}

func TestSolveDay07Part2Attempt5Regressions(t *testing.T) {
	appendNoise := func(sb *strings.Builder, idx *int, rng *rand.Rand, count int, xMin, xMax, yMin, yMax int64) {
		for i := 0; i < count; i++ {
			x := xMin + rng.Int63n(xMax-xMin+1)
			y := yMin + rng.Int63n(yMax-yMin+1)
			fmt.Fprintf(sb, "%s is at %d,%d\n", day07NameOf(*idx), x, y)
			*idx++
		}
	}

	abs64 := func(v int64) int64 {
		if v < 0 {
			return -v
		}
		return v
	}

	t.Run("void_x_on_spacing4_lattice", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		sb.WriteString("SHOVELA is at 9000,11000\n")
		sb.WriteString("SHOVELB is +10,+20 from SHOVELA\n")
		sb.WriteString("SHOVEL is between SHOVELA and SHOVELB\n")

		cx, cy := int64(10080), int64(12080)
		for gx := int64(0); gx <= 40; gx++ {
			for gy := int64(0); gy <= 40; gy++ {
				x := 10000 + 4*gx
				y := 12000 + 4*gy
				dx := x - cx
				dy := y - cy
				if abs64(dx) <= 60 && abs64(dy) <= 60 && (abs64(dy-dx) <= 6 || abs64(dy+dx) <= 6) {
					continue
				}
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), x, y)
				idx++
			}
		}
		// 2 stray noise points inside the void.
		fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+12, cy+12)
		idx++
		fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-16, cy+16)
		idx++

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10080,12080" {
			t.Fatalf("got %q, want %q", got, "10080,12080")
		}
	})

	t.Run("void_x_aspect_2x3_on_spacing4_lattice", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		cx, cy := int64(11200), int64(13400)
		for gx := int64(0); gx <= 40; gx++ {
			for gy := int64(0); gy <= 60; gy++ {
				x := 11120 + 4*gx
				y := 13280 + 4*gy
				dx := x - cx
				dy := y - cy
				// Slope 3/2 void X: |2*dy - 3*dx| <= 14 or |2*dy + 3*dx| <= 14 inside |dx|<=64, |dy|<=96.
				if abs64(dx) <= 64 && abs64(dy) <= 96 && (abs64(2*dy-3*dx) <= 14 || abs64(2*dy+3*dx) <= 14) {
					continue
				}
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), x, y)
				idx++
			}
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "11200,13400" {
			t.Fatalf("got %q, want %q", got, "11200,13400")
		}
	})

	t.Run("positive_jittered_x_vs_spacing4_decoy_grid", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(5003))
		// 35x35 spacing-4 filled square decoy.
		for gx := int64(0); gx < 35; gx++ {
			for gy := int64(0); gy < 35; gy++ {
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 10000+4*gx, 12000+4*gy)
				idx++
			}
		}
		appendNoise(&sb, &idx, rng, 300, 10000, 15000, 11500, 15500)
		// Genuine jittered giant X (radius 600, symmetric jitter +/-3) at (13500, 14100).
		cx, cy := int64(13500), int64(14100)
		for k := int64(30); k <= 600; k += 30 {
			j1x := rng.Int63n(7) - 3
			j1y := rng.Int63n(7) - 3
			j2x := rng.Int63n(7) - 3
			j2y := rng.Int63n(7) - 3
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k+j1x, cy+k+j1y)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-k-j1x, cy-k-j1y)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+k+j2x, cy-k+j2y)
			idx++
			fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-k-j2x, cy+k-j2y)
			idx++
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "13500,14100" {
			t.Fatalf("got %q, want %q", got, "13500,14100")
		}
	})

	t.Run("positive_hollow_x_vs_spacing4_decoy_grid", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(5004))
		for gx := int64(0); gx < 25; gx++ {
			for gy := int64(0); gy < 25; gy++ {
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), 10000+4*gx, 12000+4*gy)
				idx++
			}
		}
		appendNoise(&sb, &idx, rng, 300, 10000, 15000, 11500, 15500)
		// Hollow 2-border X centered at (12345, 13679).
		cx, cy := int64(12345), int64(13679)
		for k := int64(25); k <= 250; k += 25 {
			for _, off := range []int64{-4, 4} {
				for _, s := range [][2]int64{{1, 1}, {-1, -1}} {
					fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+s[0]*k, cy+s[1]*k+off)
					idx++
				}
				for _, s := range [][2]int64{{1, -1}, {-1, 1}} {
					fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+s[0]*k, cy+s[1]*k+off)
					idx++
				}
			}
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12345,13679" {
			t.Fatalf("got %q, want %q", got, "12345,13679")
		}
	})

	t.Run("sparse_giant_x_with_dense_clusters_in_wedges", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(5005))
		cx, cy := int64(12500), int64(13500)
		// Sparse giant X: 10 points per arm, radius 1500, slight jitter +/-1.
		for k := int64(150); k <= 1500; k += 150 {
			for _, s := range [][2]int64{{1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
				jx := rng.Int63n(3) - 1
				jy := rng.Int63n(3) - 1
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+s[0]*k+jx, cy+s[1]*k+jy)
				idx++
			}
		}
		// 4 dense 100-pt decoy clusters sitting inside the 4 wedges of the X.
		wedges := [][2]int64{
			{cx, cy + 750},
			{cx, cy - 750},
			{cx + 750, cy},
			{cx - 750, cy},
		}
		for _, w := range wedges {
			appendNoise(&sb, &idx, rng, 100, w[0]-80, w[0]+80, w[1]-80, w[1]+80)
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12500,13500" {
			t.Fatalf("got %q, want %q", got, "12500,13500")
		}
	})

	t.Run("full_span_corner_to_corner_x", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(5006))
		cx, cy := int64(11111), int64(12222)
		// Thick/noisy giant X spanning ~98% of the map.
		for k := int64(50); k <= 1000; k += 50 {
			for _, off := range []int64{-3, 0, 3} {
				for _, s := range [][2]int64{{1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
					jx := rng.Int63n(3) - 1
					jy := rng.Int63n(3) - 1
					fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+s[0]*k+jx, cy+s[1]*k+off+jy)
					idx++
				}
			}
		}
		appendNoise(&sb, &idx, rng, 120, cx-980, cx+980, cy-980, cy+980)
		// Slight corner outliers extending ~2% past the X.
		fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx-1020, cy-1020)
		idx++
		fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+1020, cy+1020)
		idx++

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "11111,12222" {
			t.Fatalf("got %q, want %q", got, "11111,12222")
		}
	})

	t.Run("compact_x_in_huge_map_outside_core", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(5007))
		// Dense 500-point core cloud around (10000, 13000).
		appendNoise(&sb, &idx, rng, 500, 9500, 10500, 12500, 13500)
		// Crisp compact jittered X (radius 40) outside the 5%-95% core at (18000, 19000).
		cx, cy := int64(18000), int64(19000)
		for k := int64(5); k <= 40; k += 5 {
			for _, s := range [][2]int64{{1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
				jx := rng.Int63n(3) - 1
				jy := rng.Int63n(3) - 1
				fmt.Fprintf(&sb, "%s is at %d,%d\n", day07NameOf(idx), cx+s[0]*k+jx, cy+s[1]*k+jy)
				idx++
			}
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "18000,19000" {
			t.Fatalf("got %q, want %q", got, "18000,19000")
		}
	})

	t.Run("giant_x_beats_accidental_micro_x", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(5008))
		appendNoise(&sb, &idx, rng, 800, 10000, 15000, 10000, 15000)
		// Tiny r=12 3-per-arm exact micro-X at (14200, 11200).
		appendDay07XPoints(&sb, &idx, 14200, 11200, 1, 1, 1, -1, []int64{-12, -8, -4, 4, 8, 12}, false)
		// Genuine giant r=1200 10-per-arm X at (12000, 13000).
		var bigSteps []int64
		for k := int64(120); k <= 1200; k += 120 {
			bigSteps = append(bigSteps, -k, k)
		}
		appendDay07XPoints(&sb, &idx, 12000, 13000, 1, 1, 1, -1, bigSteps, false)

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12000,13000" {
			t.Fatalf("got %q, want %q", got, "12000,13000")
		}
	})

	t.Run("at_anchors_subset_x", func(t *testing.T) {
		var sb strings.Builder
		idx := 0
		rng := rand.New(rand.NewSource(5009))
		// Clean X formed strictly by `is at` anchor locations at (13100, 14200).
		cx, cy := int64(13100), int64(14200)
		var anchorNames []string
		for k := int64(40); k <= 320; k += 40 {
			for _, s := range [][2]int64{{1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
				n := day07NameOf(idx)
				idx++
				anchorNames = append(anchorNames, n)
				fmt.Fprintf(&sb, "%s is at %d,%d\n", n, cx+s[0]*k, cy+s[1]*k)
			}
		}
		// 300 noisy `from` and `between` derived points that clutter allPoints and sinks.
		for i := 0; i < 150; i++ {
			base := anchorNames[rng.Intn(len(anchorNames))]
			d1 := day07NameOf(idx)
			idx++
			d2 := day07NameOf(idx)
			idx++
			fmt.Fprintf(&sb, "%s is %+d,%+d from %s\n", d1, rng.Int63n(601)-300, rng.Int63n(601)-300, base)
			fmt.Fprintf(&sb, "%s is between %s and %s\n", d2, d1, anchorNames[rng.Intn(len(anchorNames))])
		}

		got, err := solveDay07Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "13100,14200" {
			t.Fatalf("got %q, want %q", got, "13100,14200")
		}
	})
}
