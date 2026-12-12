package y2021

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day07SampleInput = "16,1,2,0,4,2,7,1,2,14\n"

func TestDay07Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 7, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 7, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07ConstantFuelCost(t *testing.T) {
	positions, err := parseDay07Input(context.Background(), day07SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	cases := []struct {
		target int64
		want   int64
	}{
		{target: 2, want: 37},
		{target: 1, want: 41},
		{target: 3, want: 39},
		{target: 10, want: 71},
	}

	for _, tc := range cases {
		got, err := day07ConstantFuelCost(context.Background(), positions, tc.target)
		if err != nil {
			t.Fatalf("day07ConstantFuelCost(sample, %d) error: %v", tc.target, err)
		}
		if got != tc.want {
			t.Fatalf("day07ConstantFuelCost(sample, %d) = %d, want %d", tc.target, got, tc.want)
		}
	}
}

func TestDay07Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 7, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day07SampleInput,
			want:  "37",
		},
		{
			name:  "crlf_and_whitespace",
			input: " \r\n 16, 1, 2, 0, 4, 2, 7, 1, 2, 14 \r\n ",
			want:  "37",
		},
		{
			name:  "single_position",
			input: "42",
			want:  "0",
		},
		{
			name:  "all_equal",
			input: "7,7,7,7",
			want:  "0",
		},
		{
			name:  "even_count_gap",
			input: "0,10",
			want:  "10",
		},
		{
			name:  "odd_count",
			input: "0,1,100",
			want:  "100",
		},
		{
			name:  "negative_positions",
			input: "-5,0,5",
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

func TestDay07Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 7, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "empty_token", input: "1,,2"},
		{name: "trailing_comma", input: "1,2,"},
		{name: "leading_comma", input: ",1,2"},
		{name: "non_integer", input: "1,abc,2"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay07Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 7, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day07SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
