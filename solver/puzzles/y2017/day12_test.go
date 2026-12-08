package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay12Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 12, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 12, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 12, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "official_sample",
			input: `0 <-> 2
1 <-> 1
2 <-> 0, 3, 4
3 <-> 2, 4
4 <-> 2, 3, 6
5 <-> 6
6 <-> 4, 5`,
			want: "6",
		},
		{
			name:  "single_program",
			input: "0 <-> 0",
			want:  "1",
		},
		{
			name: "single_chain_all_connected",
			input: `0 <-> 1
1 <-> 0, 2
2 <-> 1, 3
3 <-> 2`,
			want: "4",
		},
		{
			name: "isolated_zero_with_other_component",
			input: `0 <-> 0
1 <-> 2
2 <-> 1, 3
3 <-> 2`,
			want: "1",
		},
		{
			name: "cycle_with_zero_and_separate_cycle",
			input: `0 <-> 1, 2
1 <-> 0, 2
2 <-> 0, 1
3 <-> 4, 5
4 <-> 3, 5
5 <-> 3, 4`,
			want: "3",
		},
		{
			name: "non_sequential_large_ids",
			input: `0 <-> 100
100 <-> 0, 999
999 <-> 100
42 <-> 42`,
			want: "3",
		},
		{
			name: "unidirectional_listing_treated_bidirectionally",
			input: `0 <-> 2
3 <-> 2`,
			want: "3",
		},
		{
			name:  "duplicate_edges_blank_lines_and_crlf",
			input: "\r\n  0 <-> 2, 2, 0 \r\n\r\n 2 <-> 0, 3 \r\n 3 <-> 2 \r\n 9 <-> 9 \r\n",
			want:  "3",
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

func TestDay12Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 12, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_separator", input: "0 2"},
		{name: "multiple_separators", input: "0 <-> 1 <-> 2"},
		{name: "missing_left_side", input: "<-> 1"},
		{name: "missing_right_side", input: "0 <->"},
		{name: "invalid_left_id", input: "abc <-> 1"},
		{name: "negative_left_id", input: "-1 <-> 0"},
		{name: "invalid_right_id", input: "0 <-> 1, xyz"},
		{name: "negative_right_id", input: "0 <-> -2"},
		{name: "empty_neighbor_token", input: "0 <-> 1, , 2"},
		{name: "trailing_comma", input: "0 <-> 1,"},
		{name: "program_zero_absent", input: "1 <-> 2\n2 <-> 1"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay12Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 12, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0 <-> 1\n1 <-> 0")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay12Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 12, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 12, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 12, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "official_sample",
			input: `0 <-> 2
1 <-> 1
2 <-> 0, 3, 4
3 <-> 2, 4
4 <-> 2, 3, 6
5 <-> 6
6 <-> 4, 5`,
			want: "2",
		},
		{
			name:  "single_program",
			input: "0 <-> 0",
			want:  "1",
		},
		{
			name: "single_chain_all_connected",
			input: `0 <-> 1
1 <-> 0, 2
2 <-> 1, 3
3 <-> 2`,
			want: "1",
		},
		{
			name: "all_isolated_programs",
			input: `0 <-> 0
1 <-> 1
2 <-> 2
3 <-> 3`,
			want: "4",
		},
		{
			name: "isolated_zero_with_other_component",
			input: `0 <-> 0
1 <-> 2
2 <-> 1, 3
3 <-> 2`,
			want: "2",
		},
		{
			name: "two_separate_cycles",
			input: `0 <-> 1, 2
1 <-> 0, 2
2 <-> 0, 1
3 <-> 4, 5
4 <-> 3, 5
5 <-> 3, 4`,
			want: "2",
		},
		{
			name: "non_sequential_large_ids",
			input: `0 <-> 100
100 <-> 0, 999
999 <-> 100
42 <-> 42
777 <-> 888`,
			want: "3",
		},
		{
			name: "unidirectional_listing_treated_bidirectionally",
			input: `0 <-> 2
3 <-> 2
10 <-> 11`,
			want: "2",
		},
		{
			name: "without_program_zero",
			input: `1 <-> 2
2 <-> 1
5 <-> 5`,
			want: "2",
		},
		{
			name:  "duplicate_edges_blank_lines_and_crlf",
			input: "\r\n  0 <-> 2, 2, 0 \r\n\r\n 2 <-> 0, 3 \r\n 3 <-> 2 \r\n 9 <-> 9 \r\n",
			want:  "2",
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

func TestDay12Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 12, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_separator", input: "0 2"},
		{name: "multiple_separators", input: "0 <-> 1 <-> 2"},
		{name: "missing_left_side", input: "<-> 1"},
		{name: "missing_right_side", input: "0 <->"},
		{name: "invalid_left_id", input: "abc <-> 1"},
		{name: "negative_left_id", input: "-1 <-> 0"},
		{name: "invalid_right_id", input: "0 <-> 1, xyz"},
		{name: "negative_right_id", input: "0 <-> -2"},
		{name: "empty_neighbor_token", input: "0 <-> 1, , 2"},
		{name: "trailing_comma", input: "0 <-> 1,"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay12Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 12, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0 <-> 1\n1 <-> 0")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
