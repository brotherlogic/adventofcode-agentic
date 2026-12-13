package y2023

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day15Sample = "rn=1,cm-,qp=3,cm=2,qp-,pc=4,ot=9,ab=5,pc-,pc=6,ot=7\n"

func TestDay15Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 15, 1) solver to be registered")
	}
}

func TestHashDay15(t *testing.T) {
	cases := []struct {
		step string
		want int
	}{
		{step: "HASH", want: 52},
		{step: "rn=1", want: 30},
		{step: "cm-", want: 253},
		{step: "qp=3", want: 97},
		{step: "cm=2", want: 47},
		{step: "qp-", want: 14},
		{step: "pc=4", want: 180},
		{step: "ot=9", want: 9},
		{step: "ab=5", want: 197},
		{step: "pc-", want: 48},
		{step: "pc=6", want: 214},
		{step: "ot=7", want: 231},
	}

	for _, tc := range cases {
		t.Run(tc.step, func(t *testing.T) {
			if got := hashDay15(tc.step); got != tc.want {
				t.Fatalf("hashDay15(%q) = %d, want %d", tc.step, got, tc.want)
			}
		})
	}
}

func TestSolveDay15Part1SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample",
			input: day15Sample,
			want:  "1320",
		},
		{
			name:  "single step HASH",
			input: "HASH",
			want:  "52",
		},
		{
			name:  "embedded lf and crlf across steps",
			input: "rn=1,\ncm-,\r\nqp=3,cm=2,\nqp-,pc=4,ot=9,ab=5,pc-,pc=6,ot=7\r\n",
			want:  "1320",
		},
		{
			name:  "embedded newlines inside step",
			input: "HA\nSH\r\n",
			want:  "52",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay15Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay15Part1 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay15Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace and newlines only",
			input: "  \r\n\t\n  ",
		},
		{
			name:  "empty step in middle",
			input: "rn=1,,cm-",
		},
		{
			name:  "leading comma empty step",
			input: ",rn=1",
		},
		{
			name:  "trailing comma empty step",
			input: "rn=1,",
		},
		{
			name:  "non-ASCII byte",
			input: "rn=1,\xff",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay15Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay15Part1(ctx, day15Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}
