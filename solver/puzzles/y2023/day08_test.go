package y2023

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day08SampleInput1 = "" +
	"RL\n" +
	"\n" +
	"AAA = (BBB, CCC)\n" +
	"BBB = (DDD, EEE)\n" +
	"CCC = (ZZZ, GGG)\n" +
	"DDD = (DDD, DDD)\n" +
	"EEE = (EEE, EEE)\n" +
	"GGG = (GGG, GGG)\n" +
	"ZZZ = (ZZZ, ZZZ)\n"

const day08SampleInput2 = "" +
	"LLR\n" +
	"\n" +
	"AAA = (BBB, BBB)\n" +
	"BBB = (AAA, ZZZ)\n" +
	"ZZZ = (ZZZ, ZZZ)\n"

func TestDay08Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 8, 1) solver to be registered")
	}
}

func TestSolveDay08Part1Samples(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample 1",
			input: day08SampleInput1,
			want:  "2",
		},
		{
			name:  "sample 2",
			input: day08SampleInput2,
			want:  "6",
		},
		{
			name:  "crlf blank lines and extra spaces sample 1",
			input: "\r\n   \r\n" + strings.ReplaceAll(strings.ReplaceAll(day08SampleInput1, "=", " = "), "\n", "\r\n\r\n") + "\r\n",
			want:  "2",
		},
		{
			name: "crlf blank lines and extra spaces sample 2",
			input: "\r\nLLR\r\n\r\n" +
				"  AAA   =  ( BBB ,  BBB ) \r\n" +
				"  BBB   =  ( AAA ,  ZZZ ) \r\n" +
				"  ZZZ   =  ( ZZZ ,  ZZZ ) \r\n\r\n",
			want: "6",
		},
		{
			name: "alphanumeric node labels",
			input: "LR\n\n" +
				"AAA = (11A, 22B)\n" +
				"11A = (ZZZ, ZZZ)\n" +
				"22B = (AAA, AAA)\n" +
				"ZZZ = (ZZZ, ZZZ)\n",
			want: "2",
		},
		{
			name: "multi-cycle wrapping and sink ZZZ",
			input: "LR\n\n" +
				"AAA = (AAA, ZZZ)\n",
			want: "2",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay08Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay08Part1Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n"},
		{name: "invalid instruction char", input: "LRX\n\nAAA = (ZZZ, ZZZ)\nZZZ = (ZZZ, ZZZ)\n"},
		{name: "missing node section", input: "RL\n\n"},
		{name: "missing equals", input: "RL\n\nAAA (ZZZ, ZZZ)\n"},
		{name: "extra equals", input: "RL\n\nAAA = (ZZZ, = ZZZ)\n"},
		{name: "missing parens", input: "RL\n\nAAA = ZZZ, ZZZ\n"},
		{name: "missing comma", input: "RL\n\nAAA = (ZZZ ZZZ)\n"},
		{name: "extra comma", input: "RL\n\nAAA = (ZZZ, ZZZ, ZZZ)\n"},
		{name: "empty node name", input: "RL\n\n = (ZZZ, ZZZ)\n"},
		{name: "empty left name", input: "RL\n\nAAA = (, ZZZ)\n"},
		{name: "empty right name", input: "RL\n\nAAA = (ZZZ, )\n"},
		{name: "whitespace in node name", input: "RL\n\nAA A = (ZZZ, ZZZ)\n"},
		{name: "whitespace in left name", input: "RL\n\nAAA = (ZZ Z, ZZZ)\n"},
		{name: "whitespace in right name", input: "RL\n\nAAA = (ZZZ, ZZ Z)\n"},
		{name: "duplicate node definition", input: "RL\n\nAAA = (BBB, BBB)\nAAA = (ZZZ, ZZZ)\nZZZ = (ZZZ, ZZZ)\n"},
		{name: "missing start node AAA", input: "RL\n\nBBB = (ZZZ, ZZZ)\nZZZ = (ZZZ, ZZZ)\n"},
		{name: "missing target node ZZZ", input: "RL\n\nAAA = (BBB, BBB)\nBBB = (AAA, AAA)\n"},
		{
			name: "unreachable ZZZ disconnected component cycle",
			input: "RL\n\n" +
				"AAA = (BBB, BBB)\n" +
				"BBB = (AAA, AAA)\n" +
				"ZZZ = (ZZZ, ZZZ)\n",
		},
		{
			name: "undefined target node traversed during walk",
			input: "L\n\n" +
				"AAA = (MISSING, ZZZ)\n" +
				"ZZZ = (ZZZ, ZZZ)\n",
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay08Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay08Part1(ctx, day08SampleInput1)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}
