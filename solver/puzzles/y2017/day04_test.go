package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay04Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 4, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 4, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 4, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "valid_all_distinct", input: "aa bb cc dd ee", want: "1"},
		{name: "invalid_duplicate_aa", input: "aa bb cc dd aa", want: "0"},
		{name: "valid_different_lengths", input: "aa bb cc dd aaa", want: "1"},
		{
			name:  "combined_three_line_sample",
			input: "aa bb cc dd ee\naa bb cc dd aa\naa bb cc dd aaa\n",
			want:  "2",
		},
		{name: "single_word", input: "hello", want: "1"},
		{
			name:  "duplicate_positions_and_adjacent",
			input: "ab cd ab\nxx xx\nab cd ef\n",
			want:  "1",
		},
		{name: "distinct_prefix_substrings", input: "a aa aaa aaaa\n", want: "1"},
		{
			name:  "whitespace_crlf_tabs_blank_lines",
			input: "  aa\tbb  cc\r\n\r\naa bb aa\r\n\t\r\nxx yy zz\r\n",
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

func TestDay04Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 4, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n "},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay04Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 4, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "aa bb cc dd ee\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
