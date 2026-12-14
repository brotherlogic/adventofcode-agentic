package y2023

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const day24SampleInput = `19, 13, 30 @ -2,  1, -2
18, 19, 22 @ -1, -1, -2
20, 25, 34 @ -2, -2, -4
12, 31, 28 @ -1, -2, -1
20, 19, 15 @  1, -5, -3
`

func TestDay24Part1Sample(t *testing.T) {
	ctx := context.Background()

	stones, err := parseDay24Input(ctx, day24SampleInput)
	if err != nil {
		t.Fatalf("parseDay24Input failed: %v", err)
	}
	if len(stones) != 5 {
		t.Fatalf("got %d stones, want 5", len(stones))
	}

	got, err := countDay24Intersections(ctx, stones, 7, 27)
	if err != nil {
		t.Fatalf("countDay24Intersections failed: %v", err)
	}
	if got != 2 {
		t.Fatalf("got %d, want 2", got)
	}

	// Verify CRLF line endings and extra whitespace around delimiters.
	crlfInput := strings.ReplaceAll(day24SampleInput, "\n", "\r\n")
	crlfInput = strings.ReplaceAll(crlfInput, ",", " , ")
	crlfInput = strings.ReplaceAll(crlfInput, "@", "  @  ")
	crlfStones, err := parseDay24Input(ctx, "\r\n"+crlfInput+"\r\n")
	if err != nil {
		t.Fatalf("parseDay24Input CRLF failed: %v", err)
	}
	gotCRLF, err := countDay24Intersections(ctx, crlfStones, 7, 27)
	if err != nil {
		t.Fatalf("countDay24Intersections CRLF failed: %v", err)
	}
	if gotCRLF != 2 {
		t.Fatalf("CRLF got %d, want 2", gotCRLF)
	}
}

func TestDay24Part1PairOutcomes(t *testing.T) {
	ctx := context.Background()
	stones, err := parseDay24Input(ctx, day24SampleInput)
	if err != nil {
		t.Fatalf("parseDay24Input failed: %v", err)
	}

	cases := []struct {
		name string
		i, j int
		want int
	}{
		{name: "0_1_inside", i: 0, j: 1, want: 1},
		{name: "0_2_inside", i: 0, j: 2, want: 1},
		{name: "0_3_outside", i: 0, j: 3, want: 0},
		{name: "0_4_past_first", i: 0, j: 4, want: 0},
		{name: "1_2_parallel", i: 1, j: 2, want: 0},
		{name: "1_3_outside", i: 1, j: 3, want: 0},
		{name: "1_4_past_both", i: 1, j: 4, want: 0},
		{name: "2_3_outside", i: 2, j: 3, want: 0},
		{name: "2_4_past_second", i: 2, j: 4, want: 0},
		{name: "3_4_past_both", i: 3, j: 4, want: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := countDay24Intersections(ctx, []day24Hailstone{stones[tc.i], stones[tc.j]}, 7, 27)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("pair (%d, %d): got %d, want %d", tc.i, tc.j, got, tc.want)
			}
		})
	}
}

func TestDay24Part1BoundaryAndPrecision(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "exact_min_boundary",
			input: "" +
				"200000000000000, 199999999999990, 0 @ 0, 1, 0\n" +
				"199999999999990, 200000000000000, 0 @ 1, 0, 0\n",
			want: "1",
		},
		{
			name: "exact_max_boundary",
			input: "" +
				"400000000000000, 399999999999990, 0 @ 0, 1, 0\n" +
				"399999999999990, 400000000000000, 0 @ 1, 0, 0\n",
			want: "1",
		},
		{
			name: "sub_ulp_outside_by_0_01",
			input: "" +
				"199999999999999, 250000000000000, 0 @ 99, 0, 0\n" +
				"200000000000000, 249999999999900, 0 @ -1, 10000, 0\n",
			want: "0",
		},
		{
			name: "sub_ulp_inside_by_0_01",
			input: "" +
				"200000000000000, 250000000000000, 0 @ 1, 0, 0\n" +
				"200000000000001, 249999999999900, 0 @ -99, 10000, 0\n",
			want: "1",
		},
		{
			name: "intersection_at_t0_inside",
			input: "" +
				"250000000000000, 250000000000000, 0 @ 1, 2, 0\n" +
				"250000000000000, 250000000000000, 0 @ -3, 4, 0\n",
			want: "1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay24Part1(ctx, tc.input)
			if err != nil {
				t.Fatalf("solveDay24Part1 failed: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay24Part1InvalidInput(t *testing.T) {
	ctx := context.Background()

	badInputs := []struct {
		name  string
		input string
	}{
		{name: "empty", input: "   \n\n  "},
		{name: "missing_at", input: "1, 2, 3, 4, 5, 6"},
		{name: "extra_at", input: "1, 2, 3 @ 4, 5, 6 @ 7"},
		{name: "wrong_pos_count", input: "1, 2 @ 4, 5, 6"},
		{name: "wrong_vel_count", input: "1, 2, 3 @ 4, 5"},
		{name: "non_integer", input: "1, two, 3 @ 4, 5, 6"},
	}

	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay24Part1(ctx, tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	if _, err := countDay24Intersections(ctx, nil, 10, 5); err == nil {
		t.Fatalf("expected error when minCoord > maxCoord, got nil")
	}
}

func TestDay24Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := parseDay24Input(ctx, day24SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("parseDay24Input: got %v, want context.Canceled", err)
	}

	stones := []day24Hailstone{
		{px: 19, py: 13, pz: 30, vx: -2, vy: 1, vz: -2},
		{px: 18, py: 19, pz: 22, vx: -1, vy: -1, vz: -2},
	}
	if _, err := countDay24Intersections(ctx, stones, 7, 27); !errors.Is(err, context.Canceled) {
		t.Fatalf("countDay24Intersections: got %v, want context.Canceled", err)
	}

	if _, err := solveDay24Part1(ctx, day24SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("solveDay24Part1: got %v, want context.Canceled", err)
	}
}
