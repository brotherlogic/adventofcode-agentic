package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay06Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 6, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "1, 1\n1, 6\n8, 3\n3, 4\n5, 5\n8, 9\n",
			want:  "17",
		},
		{
			name:  "sample_crlf_and_blank_lines",
			input: "\r\n  1 ,  1 \r\n\r\n1, 6\r\n8, 3\r\n3, 4\r\n5, 5\r\n8, 9  \r\n\r\n",
			want:  "17",
		},
		{
			name:  "centered_finite_point",
			input: "0, 0\n4, 0\n0, 4\n4, 4\n2, 2\n",
			want:  "5",
		},
		{
			name:  "negative_coordinates",
			input: "-9, -19\n-9, -14\n-2, -17\n-7, -16\n-5, -15\n-2, -11\n",
			want:  "17",
		},
		{
			name:  "duplicate_interior_coordinate",
			input: "1, 1\n1, 6\n8, 3\n3, 4\n5, 5\n5, 5\n8, 9\n",
			want:  "9",
		},
		{
			name:  "single_point_infinite",
			input: "3, 4\n",
			want:  "0",
		},
		{
			name:  "two_points_all_infinite",
			input: "0, 0\n5, 5\n",
			want:  "0",
		},
		{
			name:  "four_corners_all_infinite",
			input: "0, 0\n0, 4\n4, 0\n4, 4\n",
			want:  "0",
		},
		{
			name:  "collinear_points_all_infinite",
			input: "0, 0\n2, 0\n4, 0\n",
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

func TestDay06Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_comma", input: "1 2\n"},
		{name: "extra_comma", input: "1, 2, 3\n"},
		{name: "non_numeric_x", input: "a, 2\n"},
		{name: "non_numeric_y", input: "1, b\n"},
		{name: "missing_y", input: "1,\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay06Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1, 1\n1, 6\n8, 3\n3, 4\n5, 5\n8, 9\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
