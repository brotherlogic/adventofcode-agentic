package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay14Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 14, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 14, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 14, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample_9", input: "9", want: "5158916779"},
		{name: "sample_5", input: "5", want: "0124515891"},
		{name: "sample_18", input: "18", want: "9251071085"},
		{name: "sample_2018", input: "2018", want: "5941429882"},
		{name: "boundary_0", input: "0", want: "3710101245"},
		{name: "boundary_1", input: "1", want: "7101012451"},
		{name: "crlf_whitespace", input: "\r\n  9 \n", want: "5158916779"},
		{name: "leading_zeros", input: "00009", want: "5158916779"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error for input %q: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay14Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 14, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \r\n\t "},
		{name: "non_integer", input: "abc"},
		{name: "negative", input: "-1"},
		{name: "above_max_limit", input: "50000001"},
		{name: "multiline_garbage", input: "9\n10"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err == nil {
				t.Fatalf("expected error for invalid input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay14Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 14, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := fn(ctx, "9"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
