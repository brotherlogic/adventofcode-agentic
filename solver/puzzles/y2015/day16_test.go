package y2015

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day16SampleInput = `Sue 1: cars: 9, akitas: 3, goldfish: 0
Sue 2: akitas: 0, children: 3, trees: 3
Sue 3: vizslas: 1, perfumes: 1, samoyeds: 2`

func TestDay16Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 16, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 16, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 16, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "basic_missing_compounds_ignored",
			input: day16SampleInput,
			want:  "2",
		},
		{
			name: "explicit_zero_mismatch_vs_zero_target_match",
			input: strings.Join([]string{
				"Sue 1: goldfish: 0, children: 3",
				"Sue 2: akitas: 0, vizslas: 0, pomeranians: 3",
				"Sue 3: cats: 7, vizslas: 2",
			}, "\n"),
			want: "2",
		},
		{
			name: "all_ten_properties_matching",
			input: strings.Join([]string{
				"Sue 1: children: 3, cats: 7, samoyeds: 2, pomeranians: 3, akitas: 0, vizslas: 0, goldfish: 5, trees: 3, cars: 2, perfumes: 2",
				"Sue 2: children: 3, cats: 7, samoyeds: 2, pomeranians: 3, akitas: 0, vizslas: 0, goldfish: 5, trees: 3, cars: 2, perfumes: 1",
			}, "\n"),
			want: "2",
		},
		{
			name: "single_property_matching",
			input: strings.Join([]string{
				"Sue 1: cars: 4",
				"Sue 2: perfumes: 1",
				"Sue 3: trees: 9",
			}, "\n"),
			want: "2",
		},
		{
			name: "non_sequential_sue_numbers",
			input: strings.Join([]string{
				"Sue 40: cats: 6, cars: 2",
				"Sue 500: samoyeds: 2, perfumes: 1, goldfish: 5",
			}, "\n"),
			want: "500",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(day16SampleInput, "\n", "\r\n\r\n") + "\r\n",
			want:  "2",
		},
		{
			name: "extra_whitespace_around_delimiters",
			input: strings.Join([]string{
				"  Sue   10 :  cars :  9 ,  akitas : 0  ",
				"  Sue   42 :  akitas : 0 ,  children :  3 ,  trees : 3  ",
			}, "\n"),
			want: "42",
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

func TestDay16Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 16, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_outer_colon", input: "Sue 1 cars: 2"},
		{name: "invalid_header_prefix", input: "Aunt 1: cars: 2"},
		{name: "missing_sue_number", input: "Sue: cars: 2"},
		{name: "non_numeric_sue_number", input: "Sue abc: cars: 2"},
		{name: "zero_sue_number", input: "Sue 0: cars: 2"},
		{name: "negative_sue_number", input: "Sue -1: cars: 2"},
		{name: "extra_header_token", input: "Sue 1 extra: cars: 2"},
		{name: "empty_properties_section", input: "Sue 1:   "},
		{name: "property_missing_colon", input: "Sue 1: cars 2"},
		{name: "trailing_comma_empty_segment", input: "Sue 1: cars: 2,"},
		{name: "non_integer_property_value", input: "Sue 1: cars: two"},
		{name: "negative_property_value", input: "Sue 1: cars: -1"},
		{name: "unknown_compound", input: "Sue 1: dogs: 2"},
		{name: "duplicate_compound", input: "Sue 1: cars: 2, cars: 2"},
		{
			name: "no_matching_sue",
			input: strings.Join([]string{
				"Sue 1: cars: 1",
				"Sue 2: cats: 8",
			}, "\n"),
		},
		{
			name: "multiple_matching_sues",
			input: strings.Join([]string{
				"Sue 1: cars: 2",
				"Sue 2: trees: 3",
			}, "\n"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay16Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 16, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, day16SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay16Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 16, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 16, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 16, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "cats_greater_than_boundary",
			input: strings.Join([]string{
				"Sue 1: cats: 7, children: 3",
				"Sue 2: cats: 8, children: 3",
			}, "\n"),
			want: "2",
		},
		{
			name: "trees_greater_than_boundary",
			input: strings.Join([]string{
				"Sue 1: trees: 3, cars: 2",
				"Sue 2: trees: 4, cars: 2",
			}, "\n"),
			want: "2",
		},
		{
			name: "pomeranians_fewer_than_boundary",
			input: strings.Join([]string{
				"Sue 1: pomeranians: 3, perfumes: 1",
				"Sue 2: pomeranians: 2, perfumes: 1",
			}, "\n"),
			want: "2",
		},
		{
			name: "pomeranians_zero_accepted",
			input: strings.Join([]string{
				"Sue 1: pomeranians: 4, samoyeds: 2",
				"Sue 2: pomeranians: 0, samoyeds: 2",
			}, "\n"),
			want: "2",
		},
		{
			name: "goldfish_fewer_than_boundary",
			input: strings.Join([]string{
				"Sue 1: goldfish: 5, akitas: 0",
				"Sue 2: goldfish: 4, akitas: 0",
			}, "\n"),
			want: "2",
		},
		{
			name: "goldfish_zero_accepted",
			input: strings.Join([]string{
				"Sue 1: goldfish: 6, vizslas: 0",
				"Sue 2: goldfish: 0, vizslas: 0",
			}, "\n"),
			want: "2",
		},
		{
			name: "part1_vs_part2_divergence",
			input: strings.Join([]string{
				"Sue 1: cats: 7, trees: 3, pomeranians: 3, goldfish: 5",
				"Sue 2: cats: 8, trees: 4, pomeranians: 2, goldfish: 4",
			}, "\n"),
			want: "2",
		},
		{
			name: "all_ten_properties_matching",
			input: strings.Join([]string{
				"Sue 1: children: 3, cats: 7, samoyeds: 2, pomeranians: 3, akitas: 0, vizslas: 0, goldfish: 5, trees: 3, cars: 2, perfumes: 1",
				"Sue 2: children: 3, cats: 8, samoyeds: 2, pomeranians: 2, akitas: 0, vizslas: 0, goldfish: 4, trees: 4, cars: 2, perfumes: 1",
			}, "\n"),
			want: "2",
		},
		{
			name: "non_sequential_sue_numbers",
			input: strings.Join([]string{
				"Sue 40: cats: 7, cars: 2",
				"Sue 500: cats: 10, goldfish: 1, perfumes: 1",
			}, "\n"),
			want: "500",
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n" + strings.Join([]string{
				"Sue 1: cats: 7, children: 3",
				"",
				"Sue 2: cats: 8, children: 3",
			}, "\r\n") + "\r\n",
			want: "2",
		},
		{
			name: "extra_whitespace_around_delimiters",
			input: strings.Join([]string{
				"  Sue   10 :  goldfish :  5 ,  akitas : 0  ",
				"  Sue   42 :  goldfish :  0 ,  akitas : 0 ,  trees : 4  ",
			}, "\n"),
			want: "42",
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

func TestDay16Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 16, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_outer_colon", input: "Sue 1 cars: 2"},
		{name: "unknown_compound", input: "Sue 1: dogs: 2"},
		{name: "duplicate_compound", input: "Sue 1: cats: 8, cats: 9"},
		{
			name: "exact_target_ranges_only_no_match",
			input: strings.Join([]string{
				"Sue 1: cats: 7, children: 3",
				"Sue 2: trees: 3, cars: 2",
				"Sue 3: pomeranians: 3, perfumes: 1",
				"Sue 4: goldfish: 5, samoyeds: 2",
			}, "\n"),
		},
		{
			name: "multiple_matching_sues",
			input: strings.Join([]string{
				"Sue 1: cats: 8",
				"Sue 2: goldfish: 2",
			}, "\n"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay16Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 16, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, "Sue 1: cats: 8, goldfish: 4, children: 3")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
