package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay06Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 6, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 6, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 6, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "0 2 7 0",
			want:  "5",
		},
		{
			name:  "sample_tabs_and_trailing_newline",
			input: "0\t2\t7\t0\n",
			want:  "5",
		},
		{
			name:  "sample_multiline_whitespace",
			input: "  0   2\r\n7\t0  \n",
			want:  "5",
		},
		{
			name:  "single_bank_zero",
			input: "0",
			want:  "1",
		},
		{
			name:  "single_bank_nonzero",
			input: "5",
			want:  "1",
		},
		{
			name:  "all_zeros",
			input: "0 0 0 0",
			want:  "1",
		},
		{
			name:  "returns_to_initial_state",
			input: "1 0",
			want:  "2",
		},
		{
			name:  "tie_broken_by_lowest_index",
			input: "2 2 0",
			want:  "3",
		},
		{
			name:  "large_block_count_wrapping_multiple_times",
			input: "10 0",
			want:  "6",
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

func TestDay06Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 6, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "non_integer", input: "0 2 abc 0"},
		{name: "negative_block_count", input: "0 -1 7 0"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay06Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 6, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0 2 7 0")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay06Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 6, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 6, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 6, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "0 2 7 0",
			want:  "4",
		},
		{
			name:  "sample_tabs_and_trailing_newline",
			input: "0\t2\t7\t0\n",
			want:  "4",
		},
		{
			name:  "sample_multiline_whitespace",
			input: "  0   2\r\n7\t0  \n",
			want:  "4",
		},
		{
			name:  "single_bank_zero",
			input: "0",
			want:  "1",
		},
		{
			name:  "single_bank_nonzero",
			input: "5",
			want:  "1",
		},
		{
			name:  "all_zeros",
			input: "0 0 0 0",
			want:  "1",
		},
		{
			name:  "returns_to_initial_state",
			input: "1 0",
			want:  "2",
		},
		{
			name:  "tie_broken_by_lowest_index",
			input: "2 2 0",
			want:  "3",
		},
		{
			name:  "large_block_count_wrapping_multiple_times",
			input: "10 0",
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

func TestDay06Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 6, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "non_integer", input: "0 2 abc 0"},
		{name: "negative_block_count", input: "0 -1 7 0"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay06Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 6, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0 2 7 0")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
