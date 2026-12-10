package y2019

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay03Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 3, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 3, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 3, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "example_1",
			input: "R8,U5,L5,D3\nU7,R6,D4,L4\n",
			want:  "6",
		},
		{
			name:  "example_2",
			input: "R75,D30,R83,U83,L12,D49,R71,U7,L72\nU62,R66,U55,R34,D71,R55,D58,R83\n",
			want:  "159",
		},
		{
			name:  "example_3",
			input: "R98,U47,R26,D63,R33,U87,L62,D20,R33,U53,R51\nU98,R91,D20,R16,D67,R40,U7,R15,U6,R7\n",
			want:  "135",
		},
		{
			name:  "whitespace_and_crlf",
			input: "\r\n  R8, U5, L5, D3 \r\n\r\n U7, R6, D4, L4 \r\n",
			want:  "6",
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

func TestDay03Part1EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 3, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "origin_revisited_ignored",
			input: "R3,U3,L3,D5,R10\nL3,U4,R13,D6\n",
			want:  "12",
		},
		{
			name:  "self_intersection_ignored",
			input: "R1,U2,R1,D1,L3,U5,R5\nD1,R4,U7\n",
			want:  "10",
		},
		{
			name:  "collinear_horizontal_same_direction",
			input: "R5\nR3\n",
			want:  "1",
		},
		{
			name:  "collinear_horizontal_opposite_at_origin_only",
			input: "R5,U4,R2\nL5,U4,R12\n",
			want:  "9",
		},
		{
			name:  "collinear_overlap_crossing_axis",
			input: "U4,L3,R6\nR5,U4,L7\n",
			want:  "4",
		},
		{
			name:  "collinear_overlap_along_y0_off_origin",
			input: "U2,R3,D2,L6\nD2,L3,U2,R6\n",
			want:  "1",
		},
		{
			name:  "collinear_vertical_overlap",
			input: "U5\nU3\n",
			want:  "1",
		},
		{
			name:  "corner_endpoint_intersection",
			input: "R4,U3\nU3,R4\n",
			want:  "7",
		},
		{
			name:  "negative_quadrant",
			input: "L5,D4\nD4,L5\n",
			want:  "9",
		},
		{
			name:  "large_coordinates",
			input: "R100000000,U100000000\nU100000000,R100000000\n",
			want:  "200000000",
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

func TestDay03Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 3, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n "},
		{name: "single_wire", input: "R8,U5,L5,D3\n"},
		{name: "three_wires", input: "R8,U5\nU7,R6\nL1,D1\n"},
		{name: "empty_token", input: "R8,,U5\nU7,R6\n"},
		{name: "trailing_comma", input: "R8,U5,\nU7,R6\n"},
		{name: "unknown_direction", input: "X5\nU5\n"},
		{name: "lowercase_direction", input: "r5\nU5\n"},
		{name: "missing_distance", input: "R\nU5\n"},
		{name: "non_integer_distance", input: "Rabc\nU5\n"},
		{name: "zero_distance", input: "R0\nU5\n"},
		{name: "negative_distance", input: "R-5\nU5\n"},
		{name: "overflow_int64", input: "R99999999999999999999999999\nU5\n"},
		{name: "no_intersection_origin_only", input: "R5\nU5\n"},
		{name: "no_intersection_opposite", input: "R5\nL5\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 3, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "R8,U5,L5,D3\nU7,R6,D4,L4\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay03Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 3, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 3, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 3, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "example_1",
			input: "R8,U5,L5,D3\nU7,R6,D4,L4\n",
			want:  "30",
		},
		{
			name:  "example_2",
			input: "R75,D30,R83,U83,L12,D49,R71,U7,L72\nU62,R66,U55,R34,D71,R55,D58,R83\n",
			want:  "610",
		},
		{
			name:  "example_3",
			input: "R98,U47,R26,D63,R33,U87,L62,D20,R33,U53,R51\nU98,R91,D20,R16,D67,R40,U7,R15,U6,R7\n",
			want:  "410",
		},
		{
			name:  "whitespace_and_crlf",
			input: "\r\n  R8, U5, L5, D3 \r\n\r\n U7, R6, D4, L4 \r\n",
			want:  "30",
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

func TestDay03Part2EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 3, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "origin_revisited_by_both_wires_ignored",
			input: "R1,U1,L1,D1,R5\nL1,D1,R1,U1,D2,R5,U2\n",
			want:  "22",
		},
		{
			name:  "wire_revisits_intersection_uses_first_visit",
			input: "R2,U2,L1,D3,R1,U1,R3\nD2,R1,U4\n",
			want:  "6",
		},
		{
			name:  "collinear_horizontal_same_direction",
			input: "R5\nR3\n",
			want:  "2",
		},
		{
			name:  "collinear_horizontal_same_direction_negative",
			input: "L5\nL3\n",
			want:  "2",
		},
		{
			name:  "collinear_horizontal_opposite_directions",
			input: "U2,R5\nR5,U2,L4\n",
			want:  "14",
		},
		{
			name:  "collinear_horizontal_opposite_at_origin_only",
			input: "R5,U4,R2\nL5,U4,R12\n",
			want:  "28",
		},
		{
			name:  "collinear_overlap_along_y0_off_origin",
			input: "U2,R3,D2,L6\nD2,L3,U2,R6\n",
			want:  "20",
		},
		{
			name:  "collinear_vertical_same_direction",
			input: "U5\nU3\n",
			want:  "2",
		},
		{
			name:  "collinear_vertical_same_direction_negative",
			input: "D5\nD3\n",
			want:  "2",
		},
		{
			name:  "collinear_vertical_opposite_directions",
			input: "R2,U5\nU5,R2,D4\n",
			want:  "14",
		},
		{
			name:  "corner_endpoint_intersection",
			input: "R4,U3\nU3,R4\n",
			want:  "14",
		},
		{
			name:  "large_coordinates",
			input: "R100000000,U100000000\nU100000000,R100000000\n",
			want:  "400000000",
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

func TestDay03Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 3, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n "},
		{name: "single_wire", input: "R8,U5,L5,D3\n"},
		{name: "three_wires", input: "R8,U5\nU7,R6\nL1,D1\n"},
		{name: "empty_token", input: "R8,,U5\nU7,R6\n"},
		{name: "trailing_comma", input: "R8,U5,\nU7,R6\n"},
		{name: "unknown_direction", input: "X5\nU5\n"},
		{name: "lowercase_direction", input: "r5\nU5\n"},
		{name: "missing_distance", input: "R\nU5\n"},
		{name: "non_integer_distance", input: "Rabc\nU5\n"},
		{name: "zero_distance", input: "R0\nU5\n"},
		{name: "negative_distance", input: "R-5\nU5\n"},
		{name: "overflow_int64", input: "R99999999999999999999999999\nU5\n"},
		{name: "no_intersection_origin_only", input: "R5\nU5\n"},
		{name: "no_intersection_opposite", input: "R5\nL5\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 3, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "R8,U5,L5,D3\nU7,R6,D4,L4\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
