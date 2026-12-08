package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay13Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 13, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 13, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 13, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official_sample",
			input: "0: 3\n1: 2\n4: 4\n6: 4",
			want:  "24",
		},
		{
			name:  "caught_only_at_depth_zero",
			input: "0: 5\n1: 2\n3: 4",
			want:  "0",
		},
		{
			name:  "never_caught",
			input: "1: 2\n2: 3\n3: 4",
			want:  "0",
		},
		{
			name:  "range_one_always_caught",
			input: "0: 1\n3: 1\n5: 2",
			want:  "3",
		},
		{
			name:  "unsorted_depths_crlf_and_blank_lines",
			input: "\r\n 6: 4 \r\n\r\n 1: 2 \r\n 4: 4 \r\n 0: 3 \r\n",
			want:  "24",
		},
		{
			name:  "all_caught_multiple_layers",
			input: "0: 2\n2: 2\n4: 3\n12: 4",
			want:  "64",
		},
		{
			name:  "large_depth_and_range",
			input: "100000: 50001",
			want:  "5000100000",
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

func TestDay13Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 13, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_colon", input: "0 3"},
		{name: "multiple_colons", input: "0: 3: 4"},
		{name: "missing_depth", input: ": 3"},
		{name: "missing_range", input: "0:"},
		{name: "non_integer_depth", input: "abc: 3"},
		{name: "non_integer_range", input: "0: xyz"},
		{name: "negative_depth", input: "-1: 3"},
		{name: "zero_range", input: "0: 0"},
		{name: "negative_range", input: "0: -2"},
		{name: "duplicate_depth", input: "0: 3\n0: 4"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay13Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 13, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0: 3\n1: 2")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay13Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 13, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 13, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 13, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official_sample",
			input: "0: 3\n1: 2\n4: 4\n6: 4",
			want:  "10",
		},
		{
			name:  "zero_delay_already_safe",
			input: "1: 2\n2: 3\n3: 4",
			want:  "0",
		},
		{
			name:  "caught_only_at_depth_zero",
			input: "0: 3",
			want:  "1",
		},
		{
			name:  "depth_zero_and_one_delay_two",
			input: "0: 3\n1: 2",
			want:  "2",
		},
		{
			name:  "unsorted_depths_crlf_and_blank_lines",
			input: "\r\n 6: 4 \r\n\r\n 1: 2 \r\n 4: 4 \r\n 0: 3 \r\n",
			want:  "10",
		},
		{
			name:  "duplicate_periods_different_depths",
			input: "0: 2\n2: 2\n4: 2",
			want:  "1",
		},
		{
			name:  "larger_delay_needed",
			input: "0: 3\n1: 2\n4: 4\n6: 4\n10: 6\n20: 8",
			want:  "34",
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

func TestDay13Part2InvalidAndUnsatisfiableInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 13, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_colon", input: "0 3"},
		{name: "multiple_colons", input: "0: 3: 4"},
		{name: "missing_depth", input: ": 3"},
		{name: "missing_range", input: "0:"},
		{name: "non_integer_depth", input: "abc: 3"},
		{name: "non_integer_range", input: "0: xyz"},
		{name: "negative_depth", input: "-1: 3"},
		{name: "zero_range", input: "0: 0"},
		{name: "negative_range", input: "0: -2"},
		{name: "duplicate_depth", input: "0: 3\n0: 4"},
		{name: "range_one_always_caught", input: "0: 1\n1: 2"},
		{name: "all_residues_mod_two_blocked", input: "0: 2\n1: 2"},
		{name: "all_even_residues_mod_six_and_odds_blocked", input: "1: 2\n2: 4\n4: 4\n6: 4"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay13Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 13, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0: 3\n1: 2")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
