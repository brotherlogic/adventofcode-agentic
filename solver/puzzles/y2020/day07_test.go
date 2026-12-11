package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay07Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 7, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 7, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 7, 1) to be registered")
	}

	const specSample = "light red bags contain 1 bright white bag, 2 muted yellow bags.\n" +
		"dark orange bags contain 3 bright white bags, 4 muted yellow bags.\n" +
		"bright white bags contain 1 shiny gold bag.\n" +
		"muted yellow bags contain 2 shiny gold bags, 9 faded blue bags.\n" +
		"shiny gold bags contain 1 dark olive bag, 2 vibrant plum bags.\n" +
		"dark olive bags contain 3 faded blue bags, 4 dotted black bags.\n" +
		"vibrant plum bags contain 5 faded blue bags, 6 dotted black bags.\n" +
		"faded blue bags contain no other bags.\n" +
		"dotted black bags contain no other bags.\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: specSample,
			want:  "4",
		},
		{
			name: "direct_and_deep_chain",
			input: "a b bags contain 1 c d bag.\n" +
				"c d bags contain 2 e f bags.\n" +
				"e f bags contain 1 shiny gold bag.\n" +
				"shiny gold bags contain no other bags.\n",
			want: "3",
		},
		{
			name: "diamond_graph_no_double_count",
			input: "top outer bags contain 1 left mid bag, 1 right mid bag.\n" +
				"left mid bags contain 1 shiny gold bag.\n" +
				"right mid bags contain 2 shiny gold bags.\n" +
				"shiny gold bags contain no other bags.\n",
			want: "3",
		},
		{
			name: "no_container_for_shiny_gold",
			input: "shiny gold bags contain 1 faded blue bag.\n" +
				"faded blue bags contain no other bags.\n" +
				"bright white bags contain 2 faded blue bags.\n",
			want: "0",
		},
		{
			name: "shiny_gold_not_present_in_rules",
			input: "faded blue bags contain no other bags.\n" +
				"bright white bags contain 2 faded blue bags.\n",
			want: "0",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: "\r\n  light red bags contain 1 bright white bag, 2 muted yellow bags.  \r\n\r\n" +
				"dark orange bags contain 3 bright white bags, 4 muted yellow bags.\r\n" +
				"bright white bags contain 1 shiny gold bag.\r\n" +
				"\r\n" +
				"muted yellow bags contain 2 shiny gold bags, 9 faded blue bags.\r\n" +
				"shiny gold bags contain 1 dark olive bag, 2 vibrant plum bags.\r\n" +
				"dark olive bags contain 3 faded blue bags, 4 dotted black bags.\r\n" +
				"vibrant plum bags contain 5 faded blue bags, 6 dotted black bags.\r\n" +
				"faded blue bags contain no other bags.\r\n" +
				"dotted black bags contain no other bags.",
			want: "4",
		},
		{
			name: "cycle_does_not_infinite_loop_or_count_target",
			input: "shiny gold bags contain 1 bright white bag.\n" +
				"bright white bags contain 1 shiny gold bag.\n",
			want: "1",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 7, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n\n"},
		{name: "missing_trailing_period", input: "bright white bags contain 1 shiny gold bag\n"},
		{name: "missing_bags_contain_separator", input: "bright white contain 1 shiny gold bag.\n"},
		{name: "empty_outer_color", input: " bags contain no other bags.\n"},
		{name: "zero_count", input: "bright white bags contain 0 shiny gold bags.\n"},
		{name: "negative_count", input: "bright white bags contain -1 shiny gold bag.\n"},
		{name: "non_numeric_count", input: "bright white bags contain one shiny gold bag.\n"},
		{name: "missing_bag_unit", input: "bright white bags contain 1 shiny gold.\n"},
		{name: "missing_inner_color", input: "bright white bags contain 1 bag.\n"},
		{name: "empty_clause_trailing_comma", input: "bright white bags contain 1 shiny gold bag, .\n"},
		{
			name: "duplicate_outer_color",
			input: "faded blue bags contain no other bags.\n" +
				"faded blue bags contain 1 shiny gold bag.\n",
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

func TestDay07Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 7, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "bright white bags contain 1 shiny gold bag.\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
