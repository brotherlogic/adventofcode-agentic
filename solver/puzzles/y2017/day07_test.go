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

func TestDay07Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 7, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 7, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 7, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day07SampleInput,
			want:  "60",
		},
		{
			name: "sample_crlf_and_extra_whitespace",
			input: "\r\n  pbga (66)\r\n\txhth (57)  \r\n\r\nebii (61)\r\nhavc (66)\r\nktlj (57)\r\n" +
				"fwft (72) -> ktlj, cntj, xhth\r\nqoyq (66)\r\npadx (45) -> pbga, havc, qoyq\r\n" +
				"tknk (41) -> ugml, padx, fwft\r\njptl (61)\r\nugml (68) -> gyxo, ebii, jptl\r\n" +
				"gyxo (61)\r\ncntj (57)\r\n\r\n",
			want: "60",
		},
		{
			name: "too_light_node",
			input: "pbga (66)\nxhth (57)\nebii (61)\nhavc (66)\nktlj (57)\n" +
				"fwft (72) -> ktlj, cntj, xhth\nqoyq (66)\npadx (45) -> pbga, havc, qoyq\n" +
				"tknk (41) -> ugml, padx, fwft\njptl (61)\nugml (52) -> gyxo, ebii, jptl\n" +
				"gyxo (61)\ncntj (57)\n",
			want: "60",
		},
		{
			name: "deeper_leaf_imbalance",
			input: "pbga (66)\nxhth (57)\nebii (61)\nhavc (66)\nktlj (57)\n" +
				"fwft (72) -> ktlj, cntj, xhth\nqoyq (66)\npadx (45) -> pbga, havc, qoyq\n" +
				"tknk (41) -> ugml, padx, fwft\njptl (61)\nugml (60) -> gyxo, ebii, jptl\n" +
				"gyxo (69)\ncntj (57)\n",
			want: "61",
		},
		{
			name:  "two_child_disc_under_unbalanced_branch",
			input: "root (10) -> a, b, c\na (100)\nb (100)\nc (20) -> d, e\nd (45)\ne (40)\n",
			want:  "40",
		},
		{
			name:  "single_child_passthrough",
			input: "root (10) -> a, b, c\na (110)\nb (110)\nc (10) -> d\nd (10) -> x, y, z\nx (30)\ny (30)\nz (35)\n",
			want:  "30",
		},
		{
			name:  "two_child_root_with_deeper_imbalance",
			input: "root (10) -> a, b\na (10) -> a1, a2, a3\na1 (30)\na2 (30)\na3 (30)\nb (10) -> b1, b2, b3\nb1 (30)\nb2 (30)\nb3 (35)\n",
			want:  "30",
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

func TestDay07Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 7, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_child_definition", input: "tknk (41) -> unknown"},
		{name: "cycle_no_root", input: "a (10) -> b\nb (20) -> a"},
		{name: "multiple_roots", input: "a (10)\nb (20)"},
		{
			name: "already_balanced",
			input: "pbga (66)\nxhth (57)\nebii (61)\nhavc (66)\nktlj (57)\n" +
				"fwft (72) -> ktlj, cntj, xhth\nqoyq (66)\npadx (45) -> pbga, havc, qoyq\n" +
				"tknk (41) -> ugml, padx, fwft\njptl (61)\nugml (60) -> gyxo, ebii, jptl\n" +
				"gyxo (61)\ncntj (57)\n",
		},
		{name: "single_program_balanced", input: "solo (42)\n"},
		{name: "ambiguous_two_child_root", input: "root (10) -> a, b\na (20)\nb (25)\n"},
		{name: "three_distinct_child_weights", input: "root (10) -> a, b, c\na (10)\nb (20)\nc (30)\n"},
		{
			name:  "multiple_separate_imbalances",
			input: "root (10) -> a, b, c\na (100)\nb (10) -> b1, b2, b3\nb1 (20)\nb2 (20)\nb3 (50)\nc (105)\n",
		},
		{
			name:  "disconnected_cycle",
			input: "root (10) -> a, b, c\na (5)\nb (5)\nc (8)\nx (1) -> y\ny (1) -> x\n",
		},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay07Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 7, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day07SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
