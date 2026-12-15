package y2024

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day19SampleInput = `r, wr, b, g, bwu, rb, gb, br

brwrr
bggr
gbbr
rrbgbr
ubwu
bwurrg
brgr
bbrgwb
`

func TestSolveDay19Part1Sample(t *testing.T) {
	got, err := solveDay19Part1(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("solveDay19Part1 returned unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestDay19CanMakeDesignSampleCases(t *testing.T) {
	parsed, err := parseDay19Input(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("parseDay19Input returned unexpected error: %v", err)
	}
	trie := buildDay19Trie(parsed.patterns)

	cases := []struct {
		design string
		want   bool
	}{
		{design: "brwrr", want: true},
		{design: "bggr", want: true},
		{design: "gbbr", want: true},
		{design: "rrbgbr", want: true},
		{design: "ubwu", want: false},
		{design: "bwurrg", want: true},
		{design: "brgr", want: true},
		{design: "bbrgwb", want: false},
	}

	for _, tc := range cases {
		if got := day19CanMakeDesign(trie, tc.design); got != tc.want {
			t.Errorf("day19CanMakeDesign(%q) = %v, want %v", tc.design, got, tc.want)
		}
	}
}

func TestSolveDay19Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single pattern possible",
			input: "w\n\nwww\n",
			want:  "1",
		},
		{
			name:  "single pattern impossible",
			input: "w\n\nwwu\n",
			want:  "0",
		},
		{
			name:  "greedy longest prefix trap requires backtracking",
			input: "rw, rwb, bg\n\nrwbg\n",
			want:  "1",
		},
		{
			name:  "duplicate patterns",
			input: "r, r, br, br\n\nbrr\nu\n",
			want:  "1",
		},
		{
			name:  "crlf whitespace and extra blank lines",
			input: "\r\n  r ,  wr , br  \r\n\r\n\r\n  brwrr  \r\n\r\n  ubwu \r\n\r\n",
			want:  "1",
		},
		{
			name:  "pattern longer than design",
			input: "bwurrg\n\nbwu\nbwurrg\n",
			want:  "1",
		},
		{
			name:  "long adversarial impossible design",
			input: "r, rr, rrr, rrrr\n\n" + strings.Repeat("r", 60) + "u\n",
			want:  "0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay19Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay19Part1Errors(t *testing.T) {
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
			name:  "missing blank line separator",
			input: "r, wr, b\nbrwrr\n",
		},
		{
			name:  "missing designs section",
			input: "r, wr, b\n\n",
		},
		{
			name:  "empty pattern token",
			input: "r, , b\n\nrb\n",
		},
		{
			name:  "invalid stripe in pattern",
			input: "r, x\n\nr\n",
		},
		{
			name:  "invalid stripe in design",
			input: "r, b\n\nrbz\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay19Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay19Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay19Part1(ctx, day19SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay19Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 19, 1) to be registered")
	}

	got, err := fn(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("registered solver returned unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}
