package y2021

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func buildTestMonad(params [][3]int64) string {
	var b strings.Builder
	for _, p := range params {
		fmt.Fprintf(&b, "inp w\n")
		fmt.Fprintf(&b, "mul x 0\n")
		fmt.Fprintf(&b, "add x z\n")
		fmt.Fprintf(&b, "mod x 26\n")
		fmt.Fprintf(&b, "div z %d\n", p[0])
		fmt.Fprintf(&b, "add x %d\n", p[1])
		fmt.Fprintf(&b, "eql x w\n")
		fmt.Fprintf(&b, "eql x 0\n")
		fmt.Fprintf(&b, "mul y 0\n")
		fmt.Fprintf(&b, "add y 25\n")
		fmt.Fprintf(&b, "mul y x\n")
		fmt.Fprintf(&b, "add y 1\n")
		fmt.Fprintf(&b, "mul z y\n")
		fmt.Fprintf(&b, "mul y 0\n")
		fmt.Fprintf(&b, "add y w\n")
		fmt.Fprintf(&b, "add y %d\n", p[2])
		fmt.Fprintf(&b, "mul y x\n")
		fmt.Fprintf(&b, "add z y\n")
	}
	return b.String()
}

func digitsFromString(t *testing.T, s string) []int64 {
	t.Helper()
	digits := make([]int64, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] < '1' || s[i] > '9' {
			t.Fatalf("expected digit 1..9 at index %d in %q", i, s)
		}
		digits[i] = int64(s[i] - '0')
	}
	return digits
}

func TestDay24ALUSpecExamples(t *testing.T) {
	negProg, err := parseDay24Program("inp x\nmul x -1\n")
	if err != nil {
		t.Fatalf("parse negProg failed: %v", err)
	}
	for _, tc := range []struct {
		in   int64
		want int64
	}{
		{5, -5},
		{0, 0},
		{-9, 9},
	} {
		regs, err := runDay24ALU(negProg, []int64{tc.in})
		if err != nil {
			t.Fatalf("run negProg(%d) failed: %v", tc.in, err)
		}
		if regs[day24RegX] != tc.want {
			t.Fatalf("negProg(%d): got x=%d, want %d", tc.in, regs[day24RegX], tc.want)
		}
	}

	tripleProg, err := parseDay24Program("inp z\ninp x\nmul z 3\neql z x\n")
	if err != nil {
		t.Fatalf("parse tripleProg failed: %v", err)
	}
	for _, tc := range []struct {
		a, b int64
		want int64
	}{
		{2, 6, 1},
		{3, 9, 1},
		{3, 8, 0},
		{0, 0, 1},
	} {
		regs, err := runDay24ALU(tripleProg, []int64{tc.a, tc.b})
		if err != nil {
			t.Fatalf("run tripleProg(%d,%d) failed: %v", tc.a, tc.b, err)
		}
		if regs[day24RegZ] != tc.want {
			t.Fatalf("tripleProg(%d,%d): got z=%d, want %d", tc.a, tc.b, regs[day24RegZ], tc.want)
		}
	}

	binProg, err := parseDay24Program(strings.Join([]string{
		"inp w",
		"add z w",
		"mod z 2",
		"div w 2",
		"add y w",
		"mod y 2",
		"div w 2",
		"add x w",
		"mod x 2",
		"div w 2",
		"mod w 2",
	}, "\n"))
	if err != nil {
		t.Fatalf("parse binProg failed: %v", err)
	}
	for _, tc := range []struct {
		in   int64
		want [4]int64 // w, x, y, z
	}{
		{0, [4]int64{0, 0, 0, 0}},
		{5, [4]int64{0, 1, 0, 1}},
		{10, [4]int64{1, 0, 1, 0}},
		{15, [4]int64{1, 1, 1, 1}},
	} {
		regs, err := runDay24ALU(binProg, []int64{tc.in})
		if err != nil {
			t.Fatalf("run binProg(%d) failed: %v", tc.in, err)
		}
		if regs != tc.want {
			t.Fatalf("binProg(%d): got %v, want %v", tc.in, regs, tc.want)
		}
	}

	// Verify div truncates toward zero for negative operands.
	divProg, err := parseDay24Program("inp x\ninp y\ndiv x y\n")
	if err != nil {
		t.Fatalf("parse divProg failed: %v", err)
	}
	for _, tc := range []struct {
		a, b int64
		want int64
	}{
		{-7, 2, -3},
		{7, -2, -3},
		{-7, -2, 3},
	} {
		regs, err := runDay24ALU(divProg, []int64{tc.a, tc.b})
		if err != nil {
			t.Fatalf("run divProg(%d,%d) failed: %v", tc.a, tc.b, err)
		}
		if regs[day24RegX] != tc.want {
			t.Fatalf("divProg(%d,%d): got %d, want %d", tc.a, tc.b, regs[day24RegX], tc.want)
		}
	}
}

func TestDay24ALURuntimeErrors(t *testing.T) {
	cases := []struct {
		name   string
		prog   string
		inputs []int64
	}{
		{
			name:   "div by zero literal",
			prog:   "inp w\ndiv w 0\n",
			inputs: []int64{5},
		},
		{
			name:   "div by zero register",
			prog:   "inp w\ndiv w x\n",
			inputs: []int64{5},
		},
		{
			name:   "mod negative dividend",
			prog:   "inp w\nmod w 5\n",
			inputs: []int64{-1},
		},
		{
			name:   "mod zero divisor",
			prog:   "inp w\nmod w 0\n",
			inputs: []int64{5},
		},
		{
			name:   "mod negative divisor",
			prog:   "inp w\nmod w -3\n",
			inputs: []int64{5},
		},
		{
			name:   "insufficient inputs",
			prog:   "inp w\ninp x\n",
			inputs: []int64{5},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prog, err := parseDay24Program(tc.prog)
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}
			if _, err := runDay24ALU(prog, tc.inputs); err == nil {
				t.Fatalf("expected runtime error, got nil")
			}
		})
	}
}

func TestSolveDay24Part1MonadTier1(t *testing.T) {
	cases := []struct {
		name   string
		params [][3]int64
		want   string
	}{
		{
			name: "mixed nested and sequential 14-block MONAD",
			params: [][3]int64{
				{1, 11, 6},
				{1, 13, 14},
				{1, 15, 13},
				{26, -7, 1},
				{1, 11, 6},
				{1, 10, 13},
				{26, -12, 6},
				{26, -6, 3},
				{1, 14, 8},
				{26, -8, 14},
				{26, -11, 4},
				{1, 12, 5},
				{26, -9, 7},
				{26, -1, 12},
			},
			want: "46399899999959",
		},
		{
			name: "deeply nested 14-block MONAD",
			params: [][3]int64{
				{1, 12, 1},
				{1, 13, 2},
				{1, 14, 10},
				{1, 15, 3},
				{1, 10, 8},
				{1, 11, 15},
				{1, 12, 4},
				{26, -12, 1},
				{26, -7, 2},
				{26, -8, 3},
				{26, -5, 4},
				{26, -15, 5},
				{26, -2, 6},
				{26, -9, 7},
			},
			want: "99999191997491",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := buildTestMonad(tc.params)
			got, err := solveDay24Part1(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			prog, err := parseDay24Program(input)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			regs, err := runDay24ALU(prog, digitsFromString(t, got))
			if err != nil {
				t.Fatalf("ALU execution failed: %v", err)
			}
			if regs[day24RegZ] != 0 {
				t.Fatalf("expected z == 0 for %q, got %d", got, regs[day24RegZ])
			}

			// Cross-check against Tier 2 generalized MONAD DFS.
			_, rawBlocks := splitDay24Blocks(prog)
			monadBlocks, ok := extractDay24MonadBlocks(rawBlocks)
			if !ok {
				t.Fatalf("expected MONAD block extraction to succeed")
			}
			dfsDigits, err := solveDay24MonadDFS(context.Background(), monadBlocks, true)
			if err != nil {
				t.Fatalf("Tier 2 DFS failed: %v", err)
			}
			if formatDay24Digits(dfsDigits) != tc.want {
				t.Fatalf("Tier 2 DFS got %q, want %q", formatDay24Digits(dfsDigits), tc.want)
			}
		})
	}
}

func TestSolveDay24Part1MonadUnsatisfiable(t *testing.T) {
	// Block 13 forces d13 = d0 + 9, which has no solution for d0, d13 in 1..9.
	params := [][3]int64{
		{1, 11, 6},
		{1, 13, 14},
		{1, 15, 13},
		{26, -7, 1},
		{1, 11, 6},
		{1, 10, 13},
		{26, -12, 6},
		{26, -6, 3},
		{1, 14, 8},
		{26, -8, 14},
		{26, -11, 4},
		{1, 12, 5},
		{26, -9, 7},
		{26, 3, 12},
	}
	input := buildTestMonad(params)
	if _, err := solveDay24Part1(context.Background(), input); err == nil {
		t.Fatalf("expected error for unsatisfiable MONAD program, got nil")
	}
}

func TestSolveDay24Part1MonadTier2Fallback(t *testing.T) {
	cases := []struct {
		name   string
		params [][3]int64
		want   string
	}{
		{
			name: "divZ 1 with addX < 10",
			params: [][3]int64{
				{1, 10, 3},
				{1, 4, 2},
				{26, 1, 1},
			},
			want: "296",
		},
		{
			name: "addY > 16 and unbalanced pops",
			params: [][3]int64{
				{1, 10, 18},
				{26, 0, 2},
				{26, 0, 1},
			},
			want: "911",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := buildTestMonad(tc.params)
			prog, err := parseDay24Program(input)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			_, rawBlocks := splitDay24Blocks(prog)
			monadBlocks, ok := extractDay24MonadBlocks(rawBlocks)
			if !ok {
				t.Fatalf("expected MONAD block extraction to succeed")
			}
			if _, applicable, _ := solveDay24MonadStack(monadBlocks, true); applicable {
				t.Fatalf("expected Tier 1 stack solver not to be applicable")
			}

			got, err := solveDay24Part1(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			regs, err := runDay24ALU(prog, digitsFromString(t, got))
			if err != nil {
				t.Fatalf("ALU execution failed: %v", err)
			}
			if regs[day24RegZ] != 0 {
				t.Fatalf("expected z == 0 for %q, got %d", got, regs[day24RegZ])
			}
		})
	}
}

func TestSolveDay24Part1GeneralTier3Fallback(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "custom non-MONAD 2-digit constraint",
			input: strings.Join([]string{
				"inp w",
				"mul w 3",
				"inp x",
				"mul x -1",
				"add w x",
				"add z w",
			}, "\n"),
			want: "39",
		},
		{
			name: "program with preamble and dead register writes",
			input: strings.Join([]string{
				"add z 5",
				"add y 99",
				"inp w",
				"mul w -1",
				"add z w",
				"inp x",
				"add y x",
				"add z x",
			}, "\n"),
			want: "94",
		},
		{
			name: "skips div-by-zero digit branch cleanly",
			input: strings.Join([]string{
				"inp w",
				"add w -9",
				"div z w",
				"inp x",
				"add z w",
				"add z x",
				"add z -1",
			}, "\n"),
			want: "82",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay24Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			prog, err := parseDay24Program(tc.input)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			regs, err := runDay24ALU(prog, digitsFromString(t, got))
			if err != nil {
				t.Fatalf("ALU execution failed: %v", err)
			}
			if regs[day24RegZ] != 0 {
				t.Fatalf("expected z == 0 for %q, got %d", got, regs[day24RegZ])
			}
		})
	}
}

func TestSolveDay24Part1ErrorsAndCancel(t *testing.T) {
	invalidInputs := []struct {
		name  string
		input string
	}{
		{"empty", "   \n\t\n"},
		{"unknown opcode", "noop w 1\n"},
		{"inp wrong arity", "inp w 1\n"},
		{"add wrong arity", "add w\n"},
		{"invalid dest register", "inp a\n"},
		{"invalid rhs token", "add w foo\n"},
		{"zero inp instructions", "add z 1\n"},
	}

	for _, tc := range invalidInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay24Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input, got nil", tc.name)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	input := buildTestMonad([][3]int64{
		{1, 11, 6},
		{26, -1, 12},
	})
	if _, err := solveDay24Part1(ctx, input); err == nil {
		t.Fatalf("expected context cancellation error, got nil")
	}
}

func TestDay24Registration(t *testing.T) {
	for _, part := range []int32{1, 2} {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 24, Part: part})
		if !ok || fn == nil {
			t.Fatalf("expected (2021, 24, %d) to be registered", part)
		}
	}
}

func TestSolveDay24Part2MonadTier1(t *testing.T) {
	cases := []struct {
		name   string
		params [][3]int64
		want   string
	}{
		{
			name: "mixed nested and sequential 14-block MONAD",
			params: [][3]int64{
				{1, 11, 6},
				{1, 13, 14},
				{1, 15, 13},
				{26, -7, 1},
				{1, 11, 6},
				{1, 10, 13},
				{26, -12, 6},
				{26, -6, 3},
				{1, 14, 8},
				{26, -8, 14},
				{26, -11, 4},
				{1, 12, 5},
				{26, -9, 7},
				{26, -1, 12},
			},
			want: "11171121114516",
		},
		{
			name: "deeply nested 14-block MONAD",
			params: [][3]int64{
				{1, 12, 1},
				{1, 13, 2},
				{1, 14, 10},
				{1, 15, 3},
				{1, 10, 8},
				{1, 11, 15},
				{1, 12, 4},
				{26, -12, 1},
				{26, -7, 2},
				{26, -8, 3},
				{26, -5, 4},
				{26, -15, 5},
				{26, -2, 6},
				{26, -9, 7},
			},
			want: "91631191911111",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := buildTestMonad(tc.params)
			got, err := solveDay24Part2(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			prog, err := parseDay24Program(input)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			regs, err := runDay24ALU(prog, digitsFromString(t, got))
			if err != nil {
				t.Fatalf("ALU execution failed: %v", err)
			}
			if regs[day24RegZ] != 0 {
				t.Fatalf("expected z == 0 for %q, got %d", got, regs[day24RegZ])
			}

			// Cross-check against Tier 2 generalized MONAD DFS.
			_, rawBlocks := splitDay24Blocks(prog)
			monadBlocks, ok := extractDay24MonadBlocks(rawBlocks)
			if !ok {
				t.Fatalf("expected MONAD block extraction to succeed")
			}
			dfsDigits, err := solveDay24MonadDFS(context.Background(), monadBlocks, false)
			if err != nil {
				t.Fatalf("Tier 2 DFS failed: %v", err)
			}
			if formatDay24Digits(dfsDigits) != tc.want {
				t.Fatalf("Tier 2 DFS got %q, want %q", formatDay24Digits(dfsDigits), tc.want)
			}
		})
	}
}

func TestSolveDay24Part2MonadUnsatisfiable(t *testing.T) {
	// Block 13 forces d13 = d0 + 9, which has no solution for d0, d13 in 1..9.
	params := [][3]int64{
		{1, 11, 6},
		{1, 13, 14},
		{1, 15, 13},
		{26, -7, 1},
		{1, 11, 6},
		{1, 10, 13},
		{26, -12, 6},
		{26, -6, 3},
		{1, 14, 8},
		{26, -8, 14},
		{26, -11, 4},
		{1, 12, 5},
		{26, -9, 7},
		{26, 3, 12},
	}
	input := buildTestMonad(params)
	if _, err := solveDay24Part2(context.Background(), input); err == nil {
		t.Fatalf("expected error for unsatisfiable MONAD program, got nil")
	}
}

func TestSolveDay24Part2MonadTier2Fallback(t *testing.T) {
	cases := []struct {
		name   string
		params [][3]int64
		want   string
	}{
		{
			name: "divZ 1 with addX < 10",
			params: [][3]int64{
				{1, 10, 3},
				{1, 4, 2},
				{26, 1, 1},
			},
			want: "185",
		},
		{
			name: "addY > 16 and unbalanced pops",
			params: [][3]int64{
				{1, 10, 18},
				{26, 0, 2},
				{26, 0, 1},
			},
			want: "113",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := buildTestMonad(tc.params)
			prog, err := parseDay24Program(input)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			_, rawBlocks := splitDay24Blocks(prog)
			monadBlocks, ok := extractDay24MonadBlocks(rawBlocks)
			if !ok {
				t.Fatalf("expected MONAD block extraction to succeed")
			}
			if _, applicable, _ := solveDay24MonadStack(monadBlocks, false); applicable {
				t.Fatalf("expected Tier 1 stack solver not to be applicable")
			}

			got, err := solveDay24Part2(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			regs, err := runDay24ALU(prog, digitsFromString(t, got))
			if err != nil {
				t.Fatalf("ALU execution failed: %v", err)
			}
			if regs[day24RegZ] != 0 {
				t.Fatalf("expected z == 0 for %q, got %d", got, regs[day24RegZ])
			}
		})
	}
}

func TestSolveDay24Part2GeneralTier3Fallback(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "custom non-MONAD 2-digit constraint",
			input: strings.Join([]string{
				"inp w",
				"mul w 3",
				"inp x",
				"mul x -1",
				"add w x",
				"add z w",
			}, "\n"),
			want: "13",
		},
		{
			name: "program with preamble and dead register writes",
			input: strings.Join([]string{
				"add z 5",
				"add y 99",
				"inp w",
				"mul w -1",
				"add z w",
				"inp x",
				"add y x",
				"add z x",
			}, "\n"),
			want: "61",
		},
		{
			name: "skips div-by-zero digit branch cleanly",
			input: strings.Join([]string{
				"inp w",
				"add w -9",
				"div z w",
				"inp x",
				"add z w",
				"add z x",
				"add z -1",
			}, "\n"),
			want: "19",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay24Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			prog, err := parseDay24Program(tc.input)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			regs, err := runDay24ALU(prog, digitsFromString(t, got))
			if err != nil {
				t.Fatalf("ALU execution failed: %v", err)
			}
			if regs[day24RegZ] != 0 {
				t.Fatalf("expected z == 0 for %q, got %d", got, regs[day24RegZ])
			}
		})
	}
}

func TestSolveDay24Part2ErrorsAndCancel(t *testing.T) {
	invalidInputs := []struct {
		name  string
		input string
	}{
		{"empty", "   \n\t\n"},
		{"unknown opcode", "noop w 1\n"},
		{"inp wrong arity", "inp w 1\n"},
		{"add wrong arity", "add w\n"},
		{"invalid dest register", "inp a\n"},
		{"invalid rhs token", "add w foo\n"},
		{"zero inp instructions", "add z 1\n"},
	}

	for _, tc := range invalidInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay24Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input, got nil", tc.name)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	input := buildTestMonad([][3]int64{
		{1, 11, 6},
		{26, -1, 12},
	})
	if _, err := solveDay24Part2(ctx, input); err == nil {
		t.Fatalf("expected context cancellation error, got nil")
	}
}
