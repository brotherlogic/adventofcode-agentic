package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day17SampleInput = "" +
	"x=495, y=2..7\n" +
	"y=7, x=495..501\n" +
	"x=501, y=3..7\n" +
	"x=498, y=2..4\n" +
	"x=506, y=1..2\n" +
	"x=498, y=10..13\n" +
	"x=504, y=10..13\n" +
	"y=13, x=498..504\n"

func TestDay17Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 17, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 17, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17Part1Sample(t *testing.T) {
	got, err := solveDay17Part1(context.Background(), day17SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "57" {
		t.Fatalf("solveDay17Part1(sample) = %q, want %q", got, "57")
	}

	veins, err := parseDay17Input(day17SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	reached, settled, err := simulateDay17(context.Background(), veins)
	if err != nil {
		t.Fatalf("unexpected simulate error: %v", err)
	}
	if reached != 57 || settled != 29 {
		t.Fatalf("simulateDay17(sample) = (reached=%d, settled=%d), want (57, 29)", reached, settled)
	}
}

func TestDay17Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantReached int
		wantSettled int
	}{
		{
			name: "nested_cup_inside_outer_cup",
			input: "" +
				"x=499, y=5..6\n" +
				"x=501, y=5..6\n" +
				"y=6, x=499..501\n" +
				"x=495, y=2..10\n" +
				"x=505, y=2..10\n" +
				"y=10, x=495..505\n",
			wantReached: 85,
			wantSettled: 67,
		},
		{
			name: "split_platform_merging_into_lower_basin",
			input: "" +
				"y=3, x=499..501\n" +
				"x=496, y=6..8\n" +
				"x=504, y=6..8\n" +
				"y=8, x=496..504\n",
			wantReached: 35,
			wantSettled: 14,
		},
		{
			name: "asymmetric_basin_single_side_overflow",
			input: "" +
				"x=497, y=2..6\n" +
				"y=6, x=497..502\n" +
				"x=502, y=4..6\n",
			wantReached: 18,
			wantSettled: 8,
		},
		{
			name:        "no_clay_in_spring_path",
			input:       "x=510, y=3..7\n",
			wantReached: 5,
			wantSettled: 0,
		},
		{
			name:        "single_tile_vein",
			input:       "x=500, y=5..5\n",
			wantReached: 2,
			wantSettled: 0,
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n" +
				"x=495, y=2..7\r\n" +
				"\r\n" +
				"y=7, x=495..501\r\n" +
				"x=501, y=3..7\r\n" +
				"x=498, y=2..4\r\n" +
				"x=506, y=1..2\r\n" +
				"x=498, y=10..13\r\n" +
				"x=504, y=10..13\r\n" +
				"y=13, x=498..504\r\n\r\n",
			wantReached: 57,
			wantSettled: 29,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			veins, err := parseDay17Input(tc.input)
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}
			reached, settled, err := simulateDay17(context.Background(), veins)
			if err != nil {
				t.Fatalf("unexpected simulate error: %v", err)
			}
			if reached != tc.wantReached || settled != tc.wantSettled {
				t.Fatalf("simulateDay17(%s) = (reached=%d, settled=%d), want (%d, %d)",
					tc.name, reached, settled, tc.wantReached, tc.wantSettled)
			}
		})
	}
}

func TestDay17Part1InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "missing_comma", input: "x=495 y=2..7\n"},
		{name: "duplicate_axes_x", input: "x=1, x=2..3\n"},
		{name: "duplicate_axes_y", input: "y=1, y=2..3\n"},
		{name: "unknown_axis", input: "z=1, y=2..3\n"},
		{name: "missing_range_dots", input: "x=495, y=2.7\n"},
		{name: "reversed_range", input: "x=495, y=7..2\n"},
		{name: "non_integer_single", input: "x=abc, y=2..7\n"},
		{name: "non_integer_range_start", input: "x=495, y=abc..7\n"},
		{name: "non_integer_range_end", input: "x=495, y=2..xyz\n"},
		{name: "extra_comma", input: "x=495, y=2..7, z=1\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay17Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input %q, got nil", tc.name, tc.input)
			}
		})
	}
}

func TestDay17Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay17Part1(ctx, day17SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay17Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 17, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 17, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17Part2Sample(t *testing.T) {
	got, err := solveDay17Part2(context.Background(), day17SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "29" {
		t.Fatalf("solveDay17Part2(sample) = %q, want %q", got, "29")
	}
}

func TestDay17Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "nested_cup_inside_outer_cup",
			input: "" +
				"x=499, y=5..6\n" +
				"x=501, y=5..6\n" +
				"y=6, x=499..501\n" +
				"x=495, y=2..10\n" +
				"x=505, y=2..10\n" +
				"y=10, x=495..505\n",
			want: "67",
		},
		{
			name: "split_platform_merging_into_lower_basin",
			input: "" +
				"y=3, x=499..501\n" +
				"x=496, y=6..8\n" +
				"x=504, y=6..8\n" +
				"y=8, x=496..504\n",
			want: "14",
		},
		{
			name: "asymmetric_basin_single_side_overflow",
			input: "" +
				"x=497, y=2..6\n" +
				"y=6, x=497..502\n" +
				"x=502, y=4..6\n",
			want: "8",
		},
		{
			name:  "no_clay_in_spring_path",
			input: "x=510, y=3..7\n",
			want:  "0",
		},
		{
			name:  "single_tile_vein",
			input: "x=500, y=5..5\n",
			want:  "0",
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n" +
				"x=495, y=2..7\r\n" +
				"\r\n" +
				"y=7, x=495..501\r\n" +
				"x=501, y=3..7\r\n" +
				"x=498, y=2..4\r\n" +
				"x=506, y=1..2\r\n" +
				"x=498, y=10..13\r\n" +
				"x=504, y=10..13\r\n" +
				"y=13, x=498..504\r\n\r\n",
			want: "29",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay17Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("solveDay17Part2(%s) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestDay17Part2InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "missing_comma", input: "x=495 y=2..7\n"},
		{name: "duplicate_axes_x", input: "x=1, x=2..3\n"},
		{name: "reversed_range", input: "x=495, y=7..2\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay17Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input %q, got nil", tc.name, tc.input)
			}
		})
	}
}

func TestDay17Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay17Part2(ctx, day17SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
