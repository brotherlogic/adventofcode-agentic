package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day05SampleInput = `0,9 -> 5,9
8,0 -> 0,8
9,4 -> 3,4
2,2 -> 2,1
7,0 -> 7,4
6,4 -> 2,0
0,9 -> 2,9
3,4 -> 1,4
0,0 -> 8,8
5,5 -> 8,2
`

func TestDay05Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 5, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 5, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 5, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day05SampleInput,
			want:  "5",
		},
		{
			name:  "crlf_and_extra_blank_lines",
			input: "\r\n\r\n" + strings.ReplaceAll(day05SampleInput, "\n", "\r\n\r\n") + "\r\n  \r\n",
			want:  "5",
		},
		{
			name:  "single_point_no_overlap",
			input: "3,3 -> 3,3\n",
			want:  "0",
		},
		{
			name:  "single_point_overlap",
			input: "3,3 -> 3,3\n3,3 -> 3,3\n",
			want:  "1",
		},
		{
			name:  "diagonals_only_ignored",
			input: "0,0 -> 5,5\n5,0 -> 0,5\n",
			want:  "0",
		},
		{
			name:  "reversed_horizontal_and_vertical_crossing",
			input: "5,2 -> 1,2\n3,4 -> 3,0\n",
			want:  "1",
		},
		{
			name:  "triple_overlap_counted_once",
			input: "0,0 -> 1,0\n0,0 -> 2,0\n0,0 -> 1,0\n",
			want:  "2",
		},
		{
			name:  "negative_coordinates",
			input: "-2,-1 -> 1,-1\n0,-3 -> 0,1\n",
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

func TestDay05Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 5, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n "},
		{name: "missing_arrow", input: "0,9 5,9\n"},
		{name: "extra_arrow", input: "0,9 -> 5,9 -> 6,9\n"},
		{name: "missing_comma", input: "0 9 -> 5,9\n"},
		{name: "extra_comma", input: "0,9,1 -> 5,9\n"},
		{name: "non_integer_coordinate", input: "0,a -> 5,9\n"},
		{name: "empty_coordinate", input: "0, -> 5,9\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 5, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day05SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay05Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 5, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 5, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 5, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day05SampleInput,
			want:  "12",
		},
		{
			name:  "crlf_and_extra_blank_lines",
			input: "\r\n\r\n" + strings.ReplaceAll(day05SampleInput, "\n", "\r\n\r\n") + "\r\n  \r\n",
			want:  "12",
		},
		{
			name:  "diagonal_overlap_down_right",
			input: "1,1 -> 3,3\n1,1 -> 3,3\n",
			want:  "3",
		},
		{
			name:  "diagonal_cross_45_deg",
			input: "9,7 -> 7,9\n7,7 -> 9,9\n",
			want:  "1",
		},
		{
			name:  "all_four_diagonal_directions",
			input: "0,0 -> 2,2\n2,2 -> 0,0\n2,0 -> 0,2\n0,2 -> 2,0\n",
			want:  "5",
		},
		{
			name:  "horizontal_vertical_and_diagonal_triple_overlap",
			input: "0,2 -> 4,2\n2,0 -> 2,4\n0,0 -> 4,4\n",
			want:  "1",
		},
		{
			name:  "single_point_overlap",
			input: "3,3 -> 3,3\n3,3 -> 3,3\n",
			want:  "1",
		},
		{
			name:  "negative_coordinates_diagonal_no_integer_intersection",
			input: "-2,-2 -> 1,1\n-2,1 -> 1,-2\n",
			want:  "0",
		},
		{
			name:  "negative_coordinates_diagonal_intersection",
			input: "-2,-2 -> 2,2\n-2,2 -> 2,-2\n",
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

func TestDay05Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 5, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n "},
		{name: "missing_arrow", input: "0,9 5,9\n"},
		{name: "extra_arrow", input: "0,9 -> 5,9 -> 6,9\n"},
		{name: "missing_comma", input: "0 9 -> 5,9\n"},
		{name: "extra_comma", input: "0,9,1 -> 5,9\n"},
		{name: "non_integer_coordinate", input: "0,a -> 5,9\n"},
		{name: "empty_coordinate", input: "0, -> 5,9\n"},
		{name: "non_45_degree_diagonal", input: "0,0 -> 2,1\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 5, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day05SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
