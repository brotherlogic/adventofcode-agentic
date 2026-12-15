package y2026

import (
	"context"
	"errors"
	"fmt"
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
