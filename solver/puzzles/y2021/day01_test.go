package y2021

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay01Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 1, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 1, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 1, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "199\n200\n208\n210\n200\n207\n240\n269\n260\n263\n",
			want:  "7",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "  199\r\n\r\n200\r\n208\n 210 \r\n200\n207\r\n240\n269\n260\n263  \r\n",
			want:  "7",
		},
		{
			name:  "single_measurement",
			input: "199\n",
			want:  "0",
		},
		{
			name:  "equal_measurements",
			input: "100\n100\n100\n",
			want:  "0",
		},
		{
			name:  "strictly_decreasing",
			input: "300\n200\n100\n",
			want:  "0",
		},
		{
			name:  "strictly_increasing",
			input: "10\n20\n30\n40\n",
			want:  "3",
		},
		{
			name:  "negative_and_zero",
			input: "-5\n-5\n-1\n0\n-2\n3\n",
			want:  "3",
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

func TestDay01Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 1, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t "},
		{name: "non_numeric_token", input: "199\nabc\n200\n"},
		{name: "decimal", input: "199.5\n200\n"},
		{name: "overflow_int64", input: "99999999999999999999999999\n200\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 1, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "199\n200\n208\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay01Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 1, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 1, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 1, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "199\n200\n208\n210\n200\n207\n240\n269\n260\n263\n",
			want:  "5",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "  199\r\n\r\n200\r\n208\n 210 \r\n200\n207\r\n240\n269\n260\n263  \r\n",
			want:  "5",
		},
		{
			name:  "single_measurement",
			input: "199\n",
			want:  "0",
		},
		{
			name:  "two_measurements",
			input: "199\n200\n",
			want:  "0",
		},
		{
			name:  "three_measurements_single_window",
			input: "199\n200\n208\n",
			want:  "0",
		},
		{
			name:  "four_measurements_increase",
			input: "1\n2\n3\n2\n",
			want:  "1",
		},
		{
			name:  "four_measurements_equal",
			input: "1\n2\n3\n1\n",
			want:  "0",
		},
		{
			name:  "strictly_decreasing",
			input: "400\n300\n200\n100\n",
			want:  "0",
		},
		{
			name:  "strictly_increasing",
			input: "10\n20\n30\n40\n50\n",
			want:  "2",
		},
		{
			name:  "negative_and_zero",
			input: "-5\n-5\n-1\n0\n-2\n3\n",
			want:  "3",
		},
		{
			name:  "large_int64_no_sum_overflow",
			input: "9223372036854775800\n9223372036854775801\n9223372036854775802\n9223372036854775803\n",
			want:  "1",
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

func TestDay01Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 1, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t "},
		{name: "non_numeric_token", input: "199\nabc\n200\n"},
		{name: "decimal", input: "199.5\n200\n"},
		{name: "overflow_int64", input: "99999999999999999999999999\n200\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay01Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 1, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "199\n200\n208\n210\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
