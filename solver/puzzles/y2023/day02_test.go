package y2023

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay02Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2023, Day: 2, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 2, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample",
			input: "" +
				"Game 1: 3 blue, 4 red; 1 red, 2 green, 6 blue; 2 green\n" +
				"Game 2: 1 blue, 2 green; 3 green, 4 blue, 1 red; 1 green, 1 blue\n" +
				"Game 3: 8 green, 6 blue, 20 red; 5 blue, 4 red, 13 green; 5 green, 1 red\n" +
				"Game 4: 1 green, 3 red, 6 blue; 3 green, 6 red; 3 green, 15 blue, 14 red\n" +
				"Game 5: 6 red, 1 blue, 3 green; 2 blue, 1 red, 2 green\n",
			want: "8",
		},
		{
			name:  "exact_boundary_possible",
			input: "Game 9: 12 red, 13 green, 14 blue\n",
			want:  "9",
		},
		{
			name: "boundary_exceeded_by_one",
			input: "" +
				"Game 1: 13 red\n" +
				"Game 2: 14 green\n" +
				"Game 3: 15 blue\n",
			want: "0",
		},
		{
			name:  "repeated_color_in_same_reveal_impossible",
			input: "Game 7: 6 red, 7 red\n",
			want:  "0",
		},
		{
			name:  "repeated_color_in_same_reveal_possible",
			input: "Game 7: 6 red, 6 red\n",
			want:  "7",
		},
		{
			name: "crlf_and_blank_lines_no_trailing_newline",
			input: "\r\n  Game 1: 3 blue, 4 red; 2 green \r\n\r\n" +
				"  Game 4: 15 blue \r\n" +
				"Game 5: 6 red, 1 blue, 3 green",
			want: "6",
		},
		{
			name:  "zero_count_cubes",
			input: "Game 3: 0 red, 0 green, 0 blue\n",
			want:  "3",
		},
		{
			name:  "multi_digit_game_ids",
			input: "Game 100: 12 red; 13 green; 14 blue\n",
			want:  "100",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 2, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "missing_colon", input: "Game 1 3 blue\n"},
		{name: "malformed_header_prefix", input: "Round 1: 3 blue\n"},
		{name: "malformed_header_non_numeric_id", input: "Game abc: 3 blue\n"},
		{name: "malformed_header_negative_id", input: "Game -1: 3 blue\n"},
		{name: "empty_reveals", input: "Game 1: \n"},
		{name: "empty_subset", input: "Game 1: 3 blue; \n"},
		{name: "empty_color_entry", input: "Game 1: 3 blue, \n"},
		{name: "unknown_color", input: "Game 1: 3 yellow\n"},
		{name: "negative_count", input: "Game 1: -2 red\n"},
		{name: "non_numeric_count", input: "Game 1: two red\n"},
		{name: "wrong_field_count", input: "Game 1: 3 blue extra\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 2, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Game 1: 3 blue, 4 red\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay02Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2023, Day: 2, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 2, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 2, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample",
			input: "" +
				"Game 1: 3 blue, 4 red; 1 red, 2 green, 6 blue; 2 green\n" +
				"Game 2: 1 blue, 2 green; 3 green, 4 blue, 1 red; 1 green, 1 blue\n" +
				"Game 3: 8 green, 6 blue, 20 red; 5 blue, 4 red, 13 green; 5 green, 1 red\n" +
				"Game 4: 1 green, 3 red, 6 blue; 3 green, 6 red; 3 green, 15 blue, 14 red\n" +
				"Game 5: 6 red, 1 blue, 3 green; 2 blue, 1 red, 2 green\n",
			want: "2286",
		},
		{
			name:  "single_game_each_example",
			input: "Game 3: 8 green, 6 blue, 20 red; 5 blue, 4 red, 13 green; 5 green, 1 red\n",
			want:  "1560",
		},
		{
			name:  "missing_color_zero_power",
			input: "Game 1: 5 red, 3 blue\n",
			want:  "0",
		},
		{
			name:  "zero_count_cubes",
			input: "Game 3: 0 red, 0 green, 0 blue\n",
			want:  "0",
		},
		{
			name:  "repeated_color_in_same_reveal",
			input: "Game 7: 2 red, 3 red, 4 green, 5 blue\n",
			want:  "100",
		},
		{
			name: "crlf_and_blank_lines_no_trailing_newline",
			input: "\r\n  Game 1: 3 blue, 4 red; 1 red, 2 green, 6 blue; 2 green \r\n\r\n" +
				"Game 5: 6 red, 1 blue, 3 green; 2 blue, 1 red, 2 green",
			want: "84",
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

func TestDay02Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 2, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "missing_colon", input: "Game 1 3 blue\n"},
		{name: "malformed_header_prefix", input: "Round 1: 3 blue\n"},
		{name: "malformed_header_non_numeric_id", input: "Game abc: 3 blue\n"},
		{name: "malformed_header_negative_id", input: "Game -1: 3 blue\n"},
		{name: "empty_reveals", input: "Game 1: \n"},
		{name: "empty_subset", input: "Game 1: 3 blue; \n"},
		{name: "empty_color_entry", input: "Game 1: 3 blue, \n"},
		{name: "unknown_color", input: "Game 1: 3 yellow\n"},
		{name: "negative_count", input: "Game 1: -2 red\n"},
		{name: "non_numeric_count", input: "Game 1: two red\n"},
		{name: "wrong_field_count", input: "Game 1: 3 blue extra\n"},
		{name: "power_overflow", input: "Game 1: 3000000 red, 3000000 green, 3000000 blue\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay02Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 2, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Game 1: 3 blue, 4 red\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
