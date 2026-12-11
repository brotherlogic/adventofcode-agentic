package y2021

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay02Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 2, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 2, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "forward 5\ndown 5\nforward 8\nup 3\ndown 8\nforward 2\n",
			want:  "150",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "  forward 5\r\n\r\ndown 5\r\nforward 8\n  up 3 \r\ndown 8\r\nforward 2  \r\n",
			want:  "150",
		},
		{
			name:  "forward_only",
			input: "forward 7\n",
			want:  "0",
		},
		{
			name:  "vertical_only",
			input: "down 4\nup 1\n",
			want:  "0",
		},
		{
			name:  "zero_magnitudes",
			input: "forward 0\ndown 0\nup 0\n",
			want:  "0",
		},
		{
			name:  "canceling_depth",
			input: "forward 10\ndown 4\nup 4\n",
			want:  "0",
		},
		{
			name:  "large_values",
			input: "forward 1000000\ndown 2000000\n",
			want:  "2000000000000",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 2, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t "},
		{name: "unknown_command", input: "left 5\n"},
		{name: "missing_amount", input: "forward\n"},
		{name: "extra_tokens", input: "forward 5 extra\n"},
		{name: "non_numeric_amount", input: "forward abc\n"},
		{name: "negative_amount", input: "forward -3\n"},
		{name: "overflow_int64", input: "forward 99999999999999999999999999\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 2, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "forward 5\ndown 5\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay02Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 2, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 2, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 2, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "forward 5\ndown 5\nforward 8\nup 3\ndown 8\nforward 2\n",
			want:  "900",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "  forward 5\r\n\r\ndown 5\r\nforward 8\n  up 3 \r\ndown 8\r\nforward 2  \r\n",
			want:  "900",
		},
		{
			name:  "forward_only",
			input: "forward 7\n",
			want:  "0",
		},
		{
			name:  "aim_only_no_forward",
			input: "down 4\nup 1\n",
			want:  "0",
		},
		{
			name:  "zero_magnitudes",
			input: "forward 0\ndown 0\nup 0\n",
			want:  "0",
		},
		{
			name:  "aim_reaches_zero_before_forward",
			input: "down 5\nup 5\nforward 10\n",
			want:  "0",
		},
		{
			name:  "negative_aim",
			input: "up 3\nforward 4\n",
			want:  "-48",
		},
		{
			name:  "large_values",
			input: "down 100000\nforward 100000\n",
			want:  "1000000000000000",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 2, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t "},
		{name: "unknown_command", input: "left 5\n"},
		{name: "missing_amount", input: "forward\n"},
		{name: "extra_tokens", input: "forward 5 extra\n"},
		{name: "non_numeric_amount", input: "forward abc\n"},
		{name: "negative_amount", input: "forward -3\n"},
		{name: "overflow_int64", input: "forward 99999999999999999999999999\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 2, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "forward 5\ndown 5\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
