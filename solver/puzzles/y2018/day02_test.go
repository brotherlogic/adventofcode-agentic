package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay02Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 2, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "full_sample",
			input: "abcdef\nbababc\nabbcde\nabcccd\naabcdd\nabcdee\nababab\n",
			want:  "12",
		},
		{
			name:  "single_neither",
			input: "abcdef",
			want:  "0",
		},
		{
			name:  "single_both_two_and_three",
			input: "bababc",
			want:  "1",
		},
		{
			name:  "single_multiple_twos_only",
			input: "aabcdd",
			want:  "0",
		},
		{
			name:  "single_multiple_threes_only",
			input: "ababab",
			want:  "0",
		},
		{
			name:  "four_of_a_kind_not_counted",
			input: "aaaabbbb",
			want:  "0",
		},
		{
			name:  "combined_multiple_twos_and_threes",
			input: "aabcdd\nababab\n",
			want:  "1",
		},
		{
			name:  "blank_lines_and_crlf",
			input: "  bababc\r\n\r\nabbcde\n  abcccd  \r\n",
			want:  "4",
		},
		{
			name:  "single_char_ids",
			input: "a\nb\n",
			want:  "0",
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

func TestDay02Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay02Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "abcdef\nbababc\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
