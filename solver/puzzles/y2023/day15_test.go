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

func TestDay15Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 15, 2) solver to be registered")
	}
}

func TestSolveDay15Part2SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample",
			input: day15Sample,
			want:  "145",
		},
		{
			name:  "embedded lf and crlf across steps",
			input: "rn=1,\ncm-,\r\nqp=3,cm=2,\nqp-,pc=4,ot=9,ab=5,pc-,pc=6,ot=7\r\n",
			want:  "145",
		},
		{
			name:  "replace lens in-place preserving slot order",
			input: "rn=1,cm=2,rn=9",
			want:  "13",
		},
		{
			name:  "remove only lens leaves empty boxes",
			input: "rn=1,rn-",
			want:  "0",
		},
		{
			name:  "remove missing lens is no-op",
			input: "cm-",
			want:  "0",
		},
		{
			name:  "remove middle lens shifts later lenses forward",
			input: "pc=4,ot=9,ab=5,ot-",
			want:  "56",
		},
		{
			name:  "remove and re-add moves lens to back",
			input: "pc=4,ot=9,pc-,pc=6",
			want:  "84",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay15Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay15Part2 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay15Part2Errors(t *testing.T) {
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
			name:  "empty step",
			input: "rn=1,,cm-",
		},
		{
			name:  "non-ASCII byte",
			input: "rn=1,\xff",
		},
		{
			name:  "missing operator",
			input: "rn",
		},
		{
			name:  "empty label on equals",
			input: "=1",
		},
		{
			name:  "empty label on dash",
			input: "-",
		},
		{
			name:  "non-letter label with digit",
			input: "r1=2",
		},
		{
			name:  "non-letter label with dash",
			input: "rn-1=2",
		},
		{
			name:  "missing focal length",
			input: "rn=",
		},
		{
			name:  "focal length zero",
			input: "rn=0",
		},
		{
			name:  "focal length ten",
			input: "rn=10",
		},
		{
			name:  "focal length with plus",
			input: "rn=+1",
		},
		{
			name:  "trailing chars after dash",
			input: "rn-1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay15Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay15Part2(ctx, day15Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}
