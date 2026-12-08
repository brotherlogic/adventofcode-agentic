package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay05Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 5, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 5, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 5, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "0\n3\n0\n1\n-3\n",
			want:  "5",
		},
		{
			name:  "immediate_positive_exit",
			input: "1",
			want:  "1",
		},
		{
			name:  "immediate_negative_exit",
			input: "-1",
			want:  "1",
		},
		{
			name:  "single_zero",
			input: "0",
			want:  "2",
		},
		{
			name:  "exit_before_start",
			input: "1\n-2",
			want:  "2",
		},
		{
			name:  "negative_loop_then_exit",
			input: "0\n-1",
			want:  "4",
		},
		{
			name:  "whitespace_crlf_blank_lines",
			input: "  0 \r\n\r\n3\r\n0\r\n1\r\n-3\r\n  \r\n",
			want:  "5",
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

func TestDay05Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 5, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n "},
		{name: "non_integer", input: "0\nabc\n1\n"},
		{name: "multiple_numbers_on_line", input: "0 3\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay05Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 5, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0\n3\n0\n1\n-3\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay05Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 5, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 5, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 5, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "0\n3\n0\n1\n-3\n",
			want:  "10",
		},
		{
			name:  "immediate_positive_exit",
			input: "1",
			want:  "1",
		},
		{
			name:  "immediate_negative_exit",
			input: "-1",
			want:  "1",
		},
		{
			name:  "single_zero",
			input: "0",
			want:  "2",
		},
		{
			name:  "offset_three_decrements_instead_of_incrementing",
			input: "3\n0\n0\n-3\n",
			want:  "9",
		},
		{
			name:  "offset_two_increments_to_three_then_decrements",
			input: "2\n0\n-2\n",
			want:  "3",
		},
		{
			name:  "whitespace_crlf_blank_lines",
			input: "  0 \r\n\r\n3\r\n0\r\n1\r\n-3\r\n  \r\n",
			want:  "10",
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

func TestDay05Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 5, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n "},
		{name: "non_integer", input: "0\nabc\n1\n"},
		{name: "multiple_numbers_on_line", input: "0 3\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay05Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 5, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0\n3\n0\n1\n-3\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
