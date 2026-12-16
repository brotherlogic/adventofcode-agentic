package y2026

import (
	"context"
	"errors"
	"math/big"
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
}
