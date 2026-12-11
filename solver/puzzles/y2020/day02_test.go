package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay02Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 2, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 2, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "1-3 a: abcde\n1-3 b: cdefg\n2-9 c: ccccccccc\n",
			want:  "2",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "  1-3 a: abcde\r\n\r\n1-3 b: cdefg\r\n2-9 c: ccccccccc  \r\n",
			want:  "2",
		},
		{
			name:  "boundary_counts",
			input: "1-3 a: a\n1-3 a: aaa\n2-3 a: a\n1-3 a: aaaa\n0-0 a: bcd\n",
			want:  "3",
		},
		{
			name:  "multi_digit_bounds",
			input: "10-12 z: zzzzzzzzzz\n10-12 z: zzzzzzzzz\n10-12 z: zzzzzzzzzzzzz\n",
			want:  "1",
		},
		{
			name:  "none_valid",
			input: "1-3 b: cdefg\n2-4 x: x\n",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 2, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t "},
		{name: "missing_colon", input: "1-3 a abcde"},
		{name: "missing_hyphen", input: "13 a: abcde"},
		{name: "non_numeric_min", input: "a-3 x: x"},
		{name: "non_numeric_max", input: "1-b x: x"},
		{name: "negative_bound", input: "-1-3 a: a"},
		{name: "reversed_range", input: "3-1 a: aa"},
		{name: "multi_char_letter", input: "1-3 ab: abc"},
		{name: "missing_letter", input: "1-3 : abc"},
		{name: "empty_password", input: "1-3 a: "},
		{name: "password_internal_whitespace", input: "1-3 a: ab cd"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 2, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1-3 a: abcde\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay02Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 2, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 2, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 2, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "1-3 a: abcde\n1-3 b: cdefg\n2-9 c: ccccccccc\n",
			want:  "1",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "  1-3 a: abcde\r\n\r\n1-3 b: cdefg\r\n2-9 c: ccccccccc  \r\n",
			want:  "1",
		},
		{
			name:  "second_position_only_and_boundaries",
			input: "1-3 a: cba\n1-1 a: a\n2-5 b: xbbbb\n1-5 a: ab\n",
			want:  "2",
		},
		{
			name:  "multi_digit_positions",
			input: "10-12 z: xxxxxxxxxzxx\n10-12 z: xxxxxxxxxxxz\n10-12 z: xxxxxxxxxzxz\n",
			want:  "2",
		},
		{
			name:  "none_valid",
			input: "1-3 b: cdefg\n2-9 c: ccccccccc\n",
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

func TestDay02Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 2, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t "},
		{name: "missing_colon", input: "1-3 a abcde"},
		{name: "missing_hyphen", input: "13 a: abcde"},
		{name: "non_numeric_min", input: "a-3 x: x"},
		{name: "non_numeric_max", input: "1-b x: x"},
		{name: "negative_bound", input: "-1-3 a: a"},
		{name: "reversed_range", input: "3-1 a: aa"},
		{name: "multi_char_letter", input: "1-3 ab: abc"},
		{name: "missing_letter", input: "1-3 : abc"},
		{name: "empty_password", input: "1-3 a: "},
		{name: "password_internal_whitespace", input: "1-3 a: ab cd"},
		{name: "zero_position", input: "0-1 a: a"},
		{name: "zero_both_positions", input: "0-0 a: bcd"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 2, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1-3 a: abcde\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
