package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day07SampleInput = `pbga (66)
xhth (57)
ebii (61)
havc (66)
ktlj (57)
fwft (72) -> ktlj, cntj, xhth
qoyq (66)
padx (45) -> pbga, havc, qoyq
tknk (41) -> ugml, padx, fwft
jptl (61)
ugml (68) -> gyxo, ebii, jptl
gyxo (61)
cntj (57)
`

func TestDay07Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 7, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 7, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 7, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day07SampleInput,
			want:  "tknk",
		},
		{
			name: "sample_crlf_and_extra_whitespace",
			input: "\r\n  pbga (66)\r\n\txhth (57)  \r\n\r\nebii (61)\r\nhavc (66)\r\nktlj (57)\r\n" +
				"fwft (72) -> ktlj, cntj, xhth\r\nqoyq (66)\r\npadx (45) -> pbga, havc, qoyq\r\n" +
				"tknk (41) -> ugml, padx, fwft\r\njptl (61)\r\nugml (68) -> gyxo, ebii, jptl\r\n" +
				"gyxo (61)\r\ncntj (57)\r\n\r\n",
			want: "tknk",
		},
		{
			name:  "single_program",
			input: "solo (42)\n",
			want:  "solo",
		},
		{
			name:  "two_level_tower",
			input: "leafa (10)\nroot (50) -> leafa, leafb\nleafb (10)\n",
			want:  "root",
		},
		{
			name:  "linear_chain",
			input: "c (3) -> d\na (1) -> b\nd (4)\nb (2) -> c\n",
			want:  "a",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay07Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 7, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_weight", input: "pbga"},
		{name: "malformed_weight_parens", input: "pbga 66"},
		{name: "non_integer_weight", input: "pbga (abc)"},
		{name: "negative_weight", input: "pbga (-5)"},
		{name: "trailing_arrow_without_children", input: "tknk (41) -> "},
		{name: "empty_child_entry", input: "tknk (41) -> ugml, , fwft\nugml (68)\nfwft (72)"},
		{name: "missing_child_definition", input: "tknk (41) -> unknown"},
		{name: "duplicate_program", input: "pbga (66)\npbga (66)"},
		{name: "cycle_no_root", input: "a (10) -> b\nb (20) -> a"},
		{name: "multiple_roots", input: "a (10)\nb (20)"},
		{name: "child_with_multiple_parents", input: "a (10) -> c\nb (20) -> c\nc (5)"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay07Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 7, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day07SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
