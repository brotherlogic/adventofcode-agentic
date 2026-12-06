package y2015

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay02Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 2, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 2, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: "0"},
		{name: "whitespace_only", input: "  \n\r\n  ", want: "0"},
		{name: "example_2x3x4", input: "2x3x4", want: "58"},
		{name: "example_1x1x10", input: "1x1x10", want: "43"},
		{name: "combined_multiline", input: "2x3x4\n1x1x10\n", want: "101"},
		{name: "crlf_and_blank_lines", input: " 2x3x4 \r\n\r\n1x1x10\r\n", want: "101"},
		{name: "cube", input: "3x3x3", want: "63"},
		{name: "permuted_dimensions", input: "4x2x3", want: "58"},
		{name: "large_dimensions", input: "100000x100000x100000", want: "70000000000"},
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

func TestDay02Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "too_few_dimensions", input: "2x3"},
		{name: "too_many_dimensions", input: "2x3x4x5"},
		{name: "non_numeric_dimension", input: "2xax4"},
		{name: "negative_dimension", input: "-2x3x4"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay02Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 2, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "2x3x4")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay02Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 2, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 2, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 2, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: "0"},
		{name: "whitespace_only", input: "  \n\r\n  ", want: "0"},
		{name: "example_2x3x4", input: "2x3x4", want: "34"},
		{name: "example_1x1x10", input: "1x1x10", want: "14"},
		{name: "combined_multiline", input: "2x3x4\n1x1x10\n", want: "48"},
		{name: "crlf_and_blank_lines", input: " 2x3x4 \r\n\r\n1x1x10\r\n", want: "48"},
		{name: "cube", input: "3x3x3", want: "39"},
		{name: "permuted_dimensions", input: "4x2x3", want: "34"},
		{name: "permuted_dimensions_tie", input: "10x1x1", want: "14"},
		{name: "zero_dimension", input: "0x3x4", want: "6"},
		{name: "large_dimensions", input: "100000x100000x100000", want: "1000000000400000"},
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

func TestDay02Part2InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 2, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "too_few_dimensions", input: "2x3"},
		{name: "too_many_dimensions", input: "2x3x4x5"},
		{name: "non_numeric_dimension", input: "2xax4"},
		{name: "negative_dimension", input: "-2x3x4"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay02Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 2, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "2x3x4")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
