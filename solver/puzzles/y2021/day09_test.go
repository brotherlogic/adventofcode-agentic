package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day09SampleInput = `2199943210
3987894921
9856789892
8767896789
9899965678
`

func TestDay09Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 9, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 9, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 9, 1) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day09SampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day09SampleInput,
			want:  "15",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "15",
		},
		{
			name:  "plateaus_not_low_points_all_equal",
			input: "22\n22\n",
			want:  "0",
		},
		{
			name:  "plateaus_not_low_points_adjacent_pair",
			input: "9119\n",
			want:  "0",
		},
		{
			name:  "diagonal_lower_does_not_disqualify",
			input: "59\n94\n",
			want:  "11",
		},
		{
			name:  "single_cell_zero",
			input: "0",
			want:  "1",
		},
		{
			name:  "single_cell_nine",
			input: "9",
			want:  "10",
		},
		{
			name:  "single_row",
			input: "31204",
			want:  "3",
		},
		{
			name:  "single_column",
			input: "3\n1\n2\n0\n4\n",
			want:  "3",
		},
		{
			name:  "four_corners",
			input: "091\n999\n293\n",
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

func TestDay09Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 9, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "ragged_rows", input: "123\n12\n"},
		{name: "non_digit_letter", input: "12a\n456\n"},
		{name: "non_digit_space_inside_row", input: "12 3\n4567\n"},
		{name: "non_digit_sign", input: "-12\n345\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay09Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 9, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day09SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
