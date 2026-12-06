package y2015

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay03Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 3, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 3, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 3, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: "1"},
		{name: "whitespace_only", input: " \t\r\n ", want: "1"},
		{name: "single_east", input: ">", want: "2"},
		{name: "square_revisit_origin", input: "^>v<", want: "4"},
		{name: "oscillating_north_south", input: "^v^v^v^v^v", want: "2"},
		{name: "trailing_crlf", input: "^>v<\r\n", want: "4"},
		{name: "negative_coordinates", input: "<v<v", want: "5"},
		{name: "all_directions_revisit", input: "^^>>vv<<^", want: "8"},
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

func TestDay03Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 3, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "unexpected_letter_mid", input: "^x>"},
		{name: "unexpected_letter_only", input: "a"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 3, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "^>v<")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay03Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 3, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 3, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 3, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: "1"},
		{name: "whitespace_only", input: " \t\r\n ", want: "1"},
		{name: "single_east", input: ">", want: "2"},
		{name: "two_moves_opposite", input: "^v", want: "3"},
		{name: "square_return_origin", input: "^>v<", want: "3"},
		{name: "oscillating_north_south", input: "^v^v^v^v^v", want: "11"},
		{name: "trailing_crlf", input: "^>v<\r\n", want: "3"},
		{name: "interleaved_whitespace", input: "^ \n v", want: "3"},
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

func TestDay03Part2InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 3, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "unexpected_letter_mid", input: "^x>"},
		{name: "unexpected_letter_only", input: "a"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 3, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "^>v<")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
