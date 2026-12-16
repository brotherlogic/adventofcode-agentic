package y2026

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day11SampleInput = `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359
`

func TestSolveDay11Part1Sample(t *testing.T) {
	got, err := solveDay11Part1(context.Background(), day11SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3545" {
		t.Fatalf("got %q, want %q", got, "3545")
	}
}

func TestEvalDay11Examples(t *testing.T) {
	tests := []struct {
		name    string
		initial int64
		program string
		want    string
	}{
		{
			name:    "add negative then subtract from constant",
			initial: 11,
			program: "acc = acc + -3\nacc = 93 - acc\n",
			want:    "85",
		},
		{
			name:    "conditional threshold reached stops second execution",
			initial: 90,
			program: "acc = acc + 10 if acc < 100\nacc = acc + 10 if acc < 100\n",
			want:    "100",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			insts, err := parseDay11Program(context.Background(), tc.program)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			got, err := evalDay11Program(context.Background(), insts, big.NewInt(tc.initial))
			if err != nil {
				t.Fatalf("eval error: %v", err)
			}
			if got.String() != tc.want {
				t.Fatalf("got %q, want %q", got.String(), tc.want)
			}
		})
	}
}

func TestSolveDay11Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "strict less than and greater than when equal",
			input: "acc = acc + 100 if acc < 2026\n" +
				"acc = acc + 100 if acc > 2026\n",
			want: "2026",
		},
		{
			name: "negative constants and negative final accumulator",
			input: "acc = -1000 - acc\n" +
				"acc = acc + -500 if acc < -2000\n" +
				"acc = acc + 100 if acc > -4000\n",
			want: "-3426",
		},
		{
			name: "zero operands and conditions",
			input: "acc = acc + 0\n" +
				"acc = 0 - acc if acc > 0\n" +
				"acc = acc + 2026 if acc < 0\n",
			want: "0",
		},
		{
			name: "arbitrary precision exceeding uint64",
			input: "acc = acc + 18446744073709551616\n" +
				"acc = 36893488147419103232 - acc if acc > 18446744073709551616\n",
			want: "18446744073709549590",
		},
		{
			name:  "crlf cr blank lines and extra whitespace",
			input: "\r\n  acc = acc + 10 \r\n\r\n\tacc\t=\t5000\t-\tacc\tif\tacc\t>\t2000\r\n\n",
			want:  "2964",
		},
		{
			name: "double subtraction involution restores accumulator",
			input: "acc = 12345 - acc\n" +
				"acc = 12345 - acc\n",
			want: "2026",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay11Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay11Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: " \n\t\r\n "},
		{name: "wrong lhs register", input: "x = acc + 1\n"},
		{name: "wrong rhs register in add", input: "acc = x + 1\n"},
		{name: "wrong rhs register in sub", input: "acc = 10 - x\n"},
		{name: "wrong condition register", input: "acc = acc + 1 if x < 10\n"},
		{name: "unsupported op acc - X", input: "acc = acc - 5\n"},
		{name: "unsupported op X + acc", input: "acc = 5 + acc\n"},
		{name: "unsupported op multiply", input: "acc = acc * 2\n"},
		{name: "unsupported condition <=", input: "acc = acc + 1 if acc <= 10\n"},
		{name: "unsupported condition >=", input: "acc = acc + 1 if acc >= 10\n"},
		{name: "unsupported condition ==", input: "acc = acc + 1 if acc == 10\n"},
		{name: "plus sign on int", input: "acc = acc + +5\n"},
		{name: "lone minus on int", input: "acc = acc + -\n"},
		{name: "underscore in int", input: "acc = acc + 1_000\n"},
		{name: "decimal int", input: "acc = acc + 12.5\n"},
		{name: "non-numeric int", input: "acc = acc + abc\n"},
		{name: "invalid condition int", input: "acc = acc + 1 if acc < 1_0\n"},
		{name: "missing assignment operator", input: "acc acc + 1\n"},
		{name: "missing if keyword", input: "acc = acc + 1 when acc < 10\n"},
		{name: "truncated line", input: "acc = acc +\n"},
		{name: "truncated condition", input: "acc = acc + 1 if acc <\n"},
		{name: "extra trailing token", input: "acc = acc + 1 extra\n"},
		{name: "extra trailing token on condition", input: "acc = acc + 1 if acc < 10 extra\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay11Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay11Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay11Part1(ctx, day11SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay11Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 11, 1) to be registered")
	}
	got, err := fn(context.Background(), day11SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3545" {
		t.Fatalf("got %q, want %q", got, "3545")
	}

	fn2, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 11, Part: 2})
	if !ok || fn2 == nil {
		t.Fatalf("expected (2026, 11, 2) to be registered")
	}
	got2, err := fn2(context.Background(), day11SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got2 != "40" {
		t.Fatalf("got %q, want %q", got2, "40")
	}
}

func TestSolveDay11Part2Sample(t *testing.T) {
	got, err := solveDay11Part2(context.Background(), day11SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}

	// Cross-check via forward evaluation over [-500, 1500] against the exact 40 locations.
	insts, err := parseDay11Program(context.Background(), day11SampleInput)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	target := big.NewInt(2026)
	var matches []int64
	for v := int64(-500); v <= 1500; v++ {
		out, err := evalDay11Program(context.Background(), insts, big.NewInt(v))
		if err != nil {
			t.Fatalf("eval error at %d: %v", v, err)
		}
		if out.Cmp(target) == 0 {
			matches = append(matches, v)
		}
	}
	wantMatches := []int64{
		412, 415, 416, 421, 422, 423, 424, 429, 430, 433, 438, 441, 442, 447,
		448, 449, 450, 455, 456, 459, 460, 463, 464, 469, 470, 471, 472, 477,
		478, 481, 486, 489, 490, 495, 496, 497, 498, 503, 504, 507,
	}
	if !reflect.DeepEqual(matches, wantMatches) {
		t.Fatalf("brute-force matches = %v, want %v", matches, wantMatches)
	}
}

func TestSolveDay11Part2EdgeCases(t *testing.T) {
	var exp70Builder strings.Builder
	for k := 69; k >= 0; k-- {
		p := new(big.Int).Lsh(big.NewInt(1), uint(k))
		y := new(big.Int).Sub(big.NewInt(2026), p)
		y.Add(y, big.NewInt(1))
		fmt.Fprintf(&exp70Builder, "acc = acc + %s if acc < %s\n", p.String(), y.String())
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "unconditional add",
			input: "acc = acc + 100\n",
			want:  "1",
		},
		{
			name:  "unconditional sub with negative preimage",
			input: "acc = 1000 - acc\n",
			want:  "1",
		},
		{
			name:  "zero preimages",
			input: "acc = 2000 - acc if acc > 1000\n",
			want:  "0",
		},
		{
			name:  "negative and positive preimages",
			input: "acc = acc + 5000 if acc < 0\n",
			want:  "2",
		},
		{
			name: "strict boundary lt 2026 add",
			input: "acc = acc + 0 if acc < 2026\n" +
				"acc = acc + 1 if acc < 2026\n",
			want: "2",
		},
		{
			name: "strict boundary gt 2026 add",
			input: "acc = acc + 0 if acc > 2026\n" +
				"acc = acc + -1 if acc > 2026\n",
			want: "2",
		},
		{
			name: "strict boundary lt and gt sub",
			input: "acc = 4052 - acc if acc < 2026\n" +
				"acc = 4052 - acc if acc > 2026\n",
			want: "1",
		},
		{
			name: "zero operand conditional fold",
			input: "acc = acc + 0 if acc < 2026\n" +
				"acc = 4052 - acc if acc > 2026\n",
			want: "1",
		},
		{
			name: "arbitrary precision exceeding uint64 positive and negative",
			input: "acc = acc + 18446744073709551616 if acc < -18446744073709540000\n" +
				"acc = 36893488147419103232 - acc if acc > 18446744073709551616\n",
			want: "3",
		},
		{
			name:  "exponential preimage count exceeding uint64",
			input: exp70Builder.String(),
			want:  "1180591620717411303424",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay11Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay11Part2BruteForceCrossCheck(t *testing.T) {
	rng := rand.New(rand.NewSource(20261102))
	targets := []int64{-17, 0, 12, 2026}

	for trial := 0; trial < 50; trial++ {
		nInst := 1 + rng.Intn(18)
		var b strings.Builder
		bound := int64(2026) // max |target|
		for i := 0; i < nInst; i++ {
			x := int64(rng.Intn(51) - 25)
			if x < 0 {
				bound += -x
			} else {
				bound += x
			}
			op := rng.Intn(2)
			cond := rng.Intn(3)
			y := int64(rng.Intn(51) - 25)

			if op == 0 {
				fmt.Fprintf(&b, "acc = acc + %d", x)
			} else {
				fmt.Fprintf(&b, "acc = %d - acc", x)
			}
			switch cond {
			case 1:
				fmt.Fprintf(&b, " if acc < %d", y)
			case 2:
				fmt.Fprintf(&b, " if acc > %d", y)
			}
			b.WriteByte('\n')
		}

		insts, err := parseDay11Program(context.Background(), b.String())
		if err != nil {
			t.Fatalf("trial %d parse error: %v", trial, err)
		}

		counts := make(map[int64]int64, len(targets))
		for v := -bound; v <= bound; v++ {
			out, err := evalDay11Program(context.Background(), insts, big.NewInt(v))
			if err != nil {
				t.Fatalf("trial %d eval error: %v", trial, err)
			}
			if out.IsInt64() {
				counts[out.Int64()]++
			}
		}

		for _, tgt := range targets {
			got, err := countDay11Preimages(context.Background(), insts, big.NewInt(tgt))
			if err != nil {
				t.Fatalf("trial %d target %d count error: %v", trial, tgt, err)
			}
			want := counts[tgt]
			if got.Cmp(big.NewInt(want)) != 0 {
				t.Fatalf("trial %d target %d: got %s, want %d\nprogram:\n%s", trial, tgt, got.String(), want, b.String())
			}
		}
	}
}

func TestSolveDay11Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: " \n\t\r\n "},
		{name: "wrong lhs register", input: "x = acc + 1\n"},
		{name: "unsupported op multiply", input: "acc = acc * 2\n"},
		{name: "unsupported condition <=", input: "acc = acc + 1 if acc <= 10\n"},
		{name: "extra trailing token", input: "acc = acc + 1 extra\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay11Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay11Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay11Part2(ctx, day11SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestSolveDay11Part2LinearPieceCount(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 200; i++ {
		if i%2 == 0 {
			fmt.Fprintf(&b, "acc = %d - acc if acc > %d\n", 4000+i, 1000+i)
		} else {
			fmt.Fprintf(&b, "acc = acc + %d if acc < %d\n", i-100, 2000-i)
		}
	}
	insts, err := parseDay11Program(context.Background(), b.String())
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	sf := day11StepFunc{leftVal: big.NewInt(1)}
	one := big.NewInt(1)
	for _, inst := range insts {
		switch inst.cond {
		case day11CondNone:
			sf, err = applyDay11StepOp(context.Background(), sf, inst.op, inst.x)
		case day11CondLT:
			var taken, untaken day11StepFunc
			taken, untaken, err = splitDay11StepFunc(context.Background(), sf, inst.y)
			if err == nil {
				taken, err = applyDay11StepOp(context.Background(), taken, inst.op, inst.x)
			}
			if err == nil {
				sf, err = mergeAddDay11StepFunc(context.Background(), taken, untaken)
			}
		case day11CondGT:
			var untaken, taken day11StepFunc
			untaken, taken, err = splitDay11StepFunc(context.Background(), sf, new(big.Int).Add(inst.y, one))
			if err == nil {
				taken, err = applyDay11StepOp(context.Background(), taken, inst.op, inst.x)
			}
			if err == nil {
				sf, err = mergeAddDay11StepFunc(context.Background(), untaken, taken)
			}
		}
		if err != nil {
			t.Fatalf("step error: %v", err)
		}
	}
	if len(sf.jumps) > 2*len(insts) {
		t.Fatalf("jump count %d exceeded 2*N (%d)", len(sf.jumps), 2*len(insts))
	}
	if _, err := solveDay11Part2(context.Background(), b.String()); err != nil {
		t.Fatalf("unexpected solve error: %v", err)
	}
}
