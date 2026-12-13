package y2022

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day21SampleInput = `root: pppw + sjmn
dbpl: 5
cczh: sllz + lgvd
zczc: 2
ptdq: humn - dvpt
dvpt: 3
lfqf: 4
humn: 5
ljgn: 2
sjmn: drzm * dbpl
sllz: 4
pppw: cczh / lfqf
lgvd: ljgn * ptdq
drzm: hmdt - zczc
hmdt: 32`

func TestDay21Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 21, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 21, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestSolveDay21Part1Sample(t *testing.T) {
	got, err := solveDay21Part1(context.Background(), day21SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "152" {
		t.Fatalf("got %q, want %q", got, "152")
	}
}

func TestSolveDay21Part1OperationsAndEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "constant root",
			input: "root: 42\n",
			want:  "42",
		},
		{
			name:  "negative constant root",
			input: "root: -17\n",
			want:  "-17",
		},
		{
			name: "all operations non-commutative and negative",
			input: strings.Join([]string{
				"root: sub_v + div_v",
				"sub_v: a - b",
				"div_v: c / d",
				"a: mul_v * e",
				"mul_v: 3",
				"e: -5",
				"b: 7",
				"c: -40",
				"d: 5",
			}, "\n"),
			// a = -15, sub_v = -15 - 7 = -22, div_v = -40 / 5 = -8, root = -30
			want: "-30",
		},
		{
			name: "diamond DAG and self-repeated operand",
			input: strings.Join([]string{
				"root: a + a",
				"a: b * b",
				"b: c + d",
				"c: e - f",
				"d: e + f",
				"e: 10",
				"f: 3",
			}, "\n"),
			// c = 7, d = 13, b = 20, a = 400, root = 800
			want: "800",
		},
		{
			name: "values exceeding int64",
			input: strings.Join([]string{
				"root: a * b",
				"a: 9223372036854775807",
				"b: 9223372036854775807",
			}, "\n"),
			want: "85070591730234615847396907784232501249",
		},
		{
			name: "CRLF and extra whitespace",
			input: "\r\n  root:   x + y  \r\n\r\n" +
				"  x: 10  \r\n" +
				"  y: 25\r\n\r\n",
			want: "35",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay21Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("deep linear chain", func(t *testing.T) {
		const depth = 5000
		var sb strings.Builder
		sb.WriteString("root: m0 + z\n")
		sb.WriteString("z: 1\n")
		for i := 0; i < depth; i++ {
			fmt.Fprintf(&sb, "m%d: m%d + z\n", i, i+1)
		}
		fmt.Fprintf(&sb, "m%d: 0\n", depth)

		got, err := solveDay21Part1(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error on deep chain: %v", err)
		}
		if want := fmt.Sprintf("%d", depth+1); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestSolveDay21Part1Errors(t *testing.T) {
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
			name:  "missing root",
			input: "aaaa: 5\nbbbb: 6\n",
		},
		{
			name:  "missing colon",
			input: "root 5\n",
		},
		{
			name:  "empty monkey name",
			input: ": 5\nroot: 1\n",
		},
		{
			name:  "whitespace in monkey name",
			input: "ro ot: 5\nroot: 1\n",
		},
		{
			name:  "wrong token count two tokens",
			input: "root: a +\na: 1\n",
		},
		{
			name:  "wrong token count four tokens",
			input: "root: a + b + c\na: 1\nb: 2\nc: 3\n",
		},
		{
			name:  "invalid integer",
			input: "root: abc\n",
		},
		{
			name:  "unknown operator",
			input: "root: a % b\na: 5\nb: 2\n",
		},
		{
			name:  "duplicate monkey",
			input: "root: a + b\na: 1\na: 2\nb: 3\n",
		},
		{
			name:  "undefined left operand",
			input: "root: missing + b\nb: 3\n",
		},
		{
			name:  "undefined right operand",
			input: "root: a + missing\na: 3\n",
		},
		{
			name:  "division by zero",
			input: "root: a / b\na: 10\nb: 0\n",
		},
		{
			name:  "direct self cycle",
			input: "root: root + a\na: 1\n",
		},
		{
			name:  "indirect cycle",
			input: "root: a + b\na: b + c\nb: a + c\nc: 1\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay21Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay21Part1(ctx, day21SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
