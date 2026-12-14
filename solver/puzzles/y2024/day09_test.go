package y2024

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay09Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 9, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 9, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 9, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "main_sample",
			input: "2333133121414131402",
			want:  "1928",
		},
		{
			name:  "short_sample",
			input: "12345",
			want:  "60",
		},
		{
			name:  "no_free_space",
			input: "90909",
			want:  "513",
		},
		{
			name:  "single_file_only",
			input: "5",
			want:  "0",
		},
		{
			name:  "zero_length_file_and_space",
			input: "11011",
			want:  "2",
		},
		{
			name:  "trailing_free_space_even_length",
			input: "1234",
			want:  "6",
		},
		{
			name:  "all_zeros",
			input: "0000",
			want:  "0",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only_input",
			input: "  \r\n\t ",
			want:  "0",
		},
		{
			name:  "leading_and_trailing_whitespace_crlf",
			input: "\r\n  2333133121414131402  \r\n",
			want:  "1928",
		},
		{
			name:  "multi_digit_file_ids",
			input: "11111111111111111111111",
			want:  "381",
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

func TestDay09Part1InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "alpha_char",
			input: "12a34",
		},
		{
			name:  "dash_char",
			input: "12-34",
		},
		{
			name:  "dot_char",
			input: "12.34",
		},
		{
			name:  "internal_newline",
			input: "123\n456",
		},
		{
			name:  "internal_space",
			input: "123 456",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay09Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay09Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay09Part1(ctx, "2333133121414131402")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
