package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay01Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 1, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "newline_example_1", input: "+1\n-2\n+3\n+1\n", want: "3"},
		{name: "newline_example_2", input: "+1\n+1\n+1\n", want: "3"},
		{name: "newline_example_3", input: "+1\n+1\n-2\n", want: "0"},
		{name: "newline_example_4", input: "-1\n-2\n-3\n", want: "-6"},
		{name: "comma_example_1", input: "+1, -2, +3, +1", want: "3"},
		{name: "comma_example_2", input: "+1, +1, +1", want: "3"},
		{name: "comma_example_3", input: "+1, +1, -2", want: "0"},
		{name: "comma_example_4", input: "-1, -2, -3", want: "-6"},
		{name: "single_positive", input: "+7", want: "7"},
		{name: "single_negative", input: "-4", want: "-4"},
		{name: "single_zero", input: "0", want: "0"},
		{name: "unsigned_int", input: "10\n-3\n", want: "7"},
		{name: "blank_lines_and_crlf", input: "  +1\r\n\r\n-2\t+3\n+1  ", want: "3"},
		{name: "large_int64", input: "+10000000000\n-5000000000\n", want: "5000000000"},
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

func TestDay01Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t "},
		{name: "commas_and_spaces_only", input: ", , "},
		{name: "non_numeric_token", input: "+1\nabc\n"},
		{name: "bare_plus", input: "+"},
		{name: "bare_minus", input: "-"},
		{name: "double_minus", input: "--1"},
		{name: "double_plus", input: "++1"},
		{name: "decimal", input: "+1.5"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay01Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "+1\n-2\n+3\n+1\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
