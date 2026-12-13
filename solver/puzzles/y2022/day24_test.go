package y2022

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day24ComplexSampleInput = `#.######
#>>.<^<#
#.<..<<#
#>v.><>#
#<^v^^>#
######.#`

const day24SmallSampleInput = `#.#####
#.....#
#>....#
#.....#
#...v.#
#.....#
#####.#`

func TestDay24Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 24, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 24, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay24Part1ComplexSample(t *testing.T) {
	got, err := solveDay24Part1(context.Background(), day24ComplexSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "18" {
		t.Fatalf("got %q, want %q", got, "18")
	}
}

func TestDay24Part1SmallSampleAndBlizzardMotion(t *testing.T) {
	valley, err := parseDay24Valley(context.Background(), day24SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	if valley.innerH != 5 || valley.innerW != 5 {
		t.Fatalf("got inner dims (%d, %d), want (5, 5)", valley.innerH, valley.innerW)
	}
	if valley.start != (day24Pos{r: 0, c: 1}) || valley.goal != (day24Pos{r: 6, c: 5}) {
		t.Fatalf("got start=%+v goal=%+v, want (0,1) and (6,5)", valley.start, valley.goal)
	}

	wantOccupied := map[int][2]day24Pos{
		0: {{1, 0}, {3, 3}},
		1: {{1, 1}, {4, 3}},
		2: {{1, 2}, {0, 3}},
		3: {{1, 3}, {1, 3}},
		4: {{1, 4}, {2, 3}},
		5: {{1, 0}, {3, 3}},
	}

	for minute, positions := range wantOccupied {
		tModH := minute % valley.innerH
		tModW := minute % valley.innerW
		for ir := 0; ir < valley.innerH; ir++ {
			for ic := 0; ic < valley.innerW; ic++ {
				want := (ir == positions[0].r && ic == positions[0].c) ||
					(ir == positions[1].r && ic == positions[1].c)
				got := valley.hasBlizzard(ir, ic, tModH, tModW)
				if got != want {
					t.Fatalf("minute %d cell (%d,%d): hasBlizzard=%v, want %v", minute, ir, ic, got, want)
				}
			}
		}
	}

	got, err := solveDay24Part1(context.Background(), day24SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10" {
		t.Fatalf("got %q, want %q", got, "10")
	}
}

func TestDay24Part1EdgeCases(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "minimal_3x3_empty",
			input: "#.#\n#.#\n#.#",
			want:  "2",
		},
		{
			name:  "forced_wait_at_start",
			input: "#.##\n#.<#\n##.#",
			want:  "4",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(day24ComplexSampleInput, "\n", "\r\n") + "\r\n\r\n",
			want:  "18",
		},
		{
			name:    "unreachable_goal",
			input:   "#.#\n#>#\n#.#",
			wantErr: true,
		},
		{
			name:    "empty_input",
			input:   "   \n\t\n",
			wantErr: true,
		},
		{
			name:    "grid_too_small",
			input:   "#.#\n#.#",
			wantErr: true,
		},
		{
			name:    "ragged_rows",
			input:   "#.##\n#..#\n###.#",
			wantErr: true,
		},
		{
			name:    "missing_top_opening",
			input:   "####\n#..#\n##.#",
			wantErr: true,
		},
		{
			name:    "multiple_bottom_openings",
			input:   "#.##\n#..#\n#..#",
			wantErr: true,
		},
		{
			name:    "broken_side_wall",
			input:   "#.##\n...#\n##.#",
			wantErr: true,
		},
		{
			name:    "invalid_interior_char",
			input:   "#.##\n#.x#\n##.#",
			wantErr: true,
		},
		{
			name:    "invalid_top_wall_char",
			input:   "#.>#\n#..#\n##.#",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay24Part1(context.Background(), tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay24Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay24Part1(ctx, day24ComplexSampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay24Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 24, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 24, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay24Part2ComplexSample(t *testing.T) {
	got, err := solveDay24Part2(context.Background(), day24ComplexSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "54" {
		t.Fatalf("got %q, want %q", got, "54")
	}

	valley, err := parseDay24Valley(context.Background(), day24ComplexSampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	leg1, err := shortestDay24Time(context.Background(), valley, valley.start, valley.goal, 0)
	if err != nil {
		t.Fatalf("leg 1 unexpected error: %v", err)
	}
	if leg1 != 18 {
		t.Fatalf("leg 1 got %d, want 18", leg1)
	}

	leg2, err := shortestDay24Time(context.Background(), valley, valley.goal, valley.start, leg1)
	if err != nil {
		t.Fatalf("leg 2 unexpected error: %v", err)
	}
	if leg2 != 41 {
		t.Fatalf("leg 2 got %d, want 41", leg2)
	}

	leg3, err := shortestDay24Time(context.Background(), valley, valley.start, valley.goal, leg2)
	if err != nil {
		t.Fatalf("leg 3 unexpected error: %v", err)
	}
	if leg3 != 54 {
		t.Fatalf("leg 3 got %d, want 54", leg3)
	}
}

func TestDay24Part2EdgeCases(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "minimal_3x3_empty",
			input: "#.#\n#.#\n#.#",
			want:  "6",
		},
		{
			name:  "forced_wait_at_start",
			input: "#.##\n#.<#\n##.#",
			want:  "10",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(day24ComplexSampleInput, "\n", "\r\n") + "\r\n\r\n",
			want:  "54",
		},
		{
			name:    "unreachable_goal",
			input:   "#.#\n#>#\n#.#",
			wantErr: true,
		},
		{
			name:    "empty_input",
			input:   "   \n\t\n",
			wantErr: true,
		},
		{
			name:    "invalid_interior_char",
			input:   "#.##\n#.x#\n##.#",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay24Part2(context.Background(), tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay24Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay24Part2(ctx, day24ComplexSampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
