package y2018

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day10SampleInput = `position=< 9,  1> velocity=< 0,  2>
position=< 7,  0> velocity=<-1,  0>
position=< 3, -2> velocity=<-1,  1>
position=< 6, 10> velocity=<-2, -1>
position=< 2, -4> velocity=< 2,  2>
position=<-6, 10> velocity=< 2, -2>
position=< 1,  8> velocity=< 1, -1>
position=< 1,  7> velocity=< 1,  0>
position=<-3, 11> velocity=< 1, -2>
position=< 7,  6> velocity=<-1, -1>
position=<-2,  3> velocity=< 1,  0>
position=<-4,  3> velocity=< 2,  0>
position=<10, -3> velocity=<-1,  1>
position=< 5, 11> velocity=< 1, -2>
position=< 4,  7> velocity=< 0, -1>
position=< 8, -2> velocity=< 0,  1>
position=<15,  0> velocity=<-2,  0>
position=< 1,  6> velocity=< 1,  0>
position=< 8,  9> velocity=< 0, -1>
position=< 3,  3> velocity=<-1,  1>
position=< 0,  5> velocity=< 0, -1>
position=<-2,  2> velocity=< 2,  0>
position=< 5, -2> velocity=< 1,  2>
position=< 1,  4> velocity=< 2,  1>
position=<-2,  7> velocity=< 2, -2>
position=< 3,  6> velocity=<-1, -1>
position=< 5,  0> velocity=< 1,  0>
position=<-6,  0> velocity=< 2,  0>
position=< 5,  9> velocity=< 1, -2>
position=<14,  7> velocity=<-2,  0>
position=<-3,  6> velocity=< 2, -1>
`

var testDay10Glyphs6x10 = map[rune][]string{
	'A': {
		"..##..",
		".#..#.",
		"#....#",
		"#....#",
		"#....#",
		"######",
		"#....#",
		"#....#",
		"#....#",
		"#....#",
	},
	'B': {
		"#####.",
		"#....#",
		"#....#",
		"#....#",
		"#####.",
		"#....#",
		"#....#",
		"#....#",
		"#....#",
		"#####.",
	},
	'C': {
		".####.",
		"#....#",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"#....#",
		".####.",
	},
	'E': {
		"######",
		"#.....",
		"#.....",
		"#.....",
		"#####.",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"######",
	},
	'F': {
		"######",
		"#.....",
		"#.....",
		"#.....",
		"#####.",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
	},
	'G': {
		".####.",
		"#....#",
		"#.....",
		"#.....",
		"#.....",
		"#..###",
		"#....#",
		"#....#",
		"#...##",
		".###.#",
	},
	'H': {
		"#....#",
		"#....#",
		"#....#",
		"#....#",
		"######",
		"#....#",
		"#....#",
		"#....#",
		"#....#",
		"#....#",
	},
	'J': {
		"...###",
		"....#.",
		"....#.",
		"....#.",
		"....#.",
		"....#.",
		"....#.",
		"#...#.",
		"#...#.",
		".###..",
	},
	'K': {
		"#....#",
		"#...#.",
		"#..#..",
		"#.#...",
		"##....",
		"##....",
		"#.#...",
		"#..#..",
		"#...#.",
		"#....#",
	},
	'L': {
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"######",
	},
	'N': {
		"#....#",
		"##...#",
		"##...#",
		"#.#..#",
		"#.#..#",
		"#..#.#",
		"#..#.#",
		"#...##",
		"#...##",
		"#....#",
	},
	'P': {
		"#####.",
		"#....#",
		"#....#",
		"#....#",
		"#####.",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
		"#.....",
	},
	'R': {
		"#####.",
		"#....#",
		"#....#",
		"#....#",
		"#####.",
		"#..#..",
		"#...#.",
		"#...#.",
		"#....#",
		"#....#",
	},
	'X': {
		"#....#",
		"#....#",
		".#..#.",
		".#..#.",
		"..##..",
		"..##..",
		".#..#.",
		".#..#.",
		"#....#",
		"#....#",
	},
	'Z': {
		"######",
		".....#",
		".....#",
		"....#.",
		"...#..",
		"..#...",
		".#....",
		"#.....",
		"#.....",
		"######",
	},
}

func buildDay10InputFromWord(t *testing.T, word string, alignTime, originX, originY int64, stationary, addDuplicate bool) string {
	t.Helper()

	var b strings.Builder
	idx := 0
	firstTargetSet := false
	var firstX, firstY int64

	for charPos, ch := range word {
		rows, ok := testDay10Glyphs6x10[ch]
		if !ok {
			t.Fatalf("missing test glyph for %q", ch)
		}
		xBase := originX + int64(charPos)*8
		for dy, row := range rows {
			for dx, cell := range row {
				if cell != '#' {
					continue
				}
				tx := xBase + int64(dx)
				ty := originY + int64(dy)
				if !firstTargetSet {
					firstX, firstY = tx, ty
					firstTargetSet = true
				}
				var vx, vy int64
				if !stationary {
					vx = int64((idx%5)+1) * (1 - 2*int64(idx%2))
					vy = int64(((idx/5)%5)+1) * (1 - 2*int64((idx/3)%2))
				}
				x0 := tx - alignTime*vx
				y0 := ty - alignTime*vy
				fmt.Fprintf(&b, "position=<%6d, %6d> velocity=<%2d, %2d>\n", x0, y0, vx, vy)
				idx++
			}
		}
	}

	if addDuplicate && firstTargetSet {
		vx, vy := int64(4), int64(-3)
		if stationary {
			vx, vy = 0, 0
		}
		fmt.Fprintf(&b, "position=<%6d, %6d> velocity=<%2d, %2d>\n", firstX-alignTime*vx, firstY-alignTime*vy, vx, vy)
	}

	return b.String()
}

func TestDay10Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 10, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 10, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10Part1Sample(t *testing.T) {
	points, err := parseDay10Input(day10SampleInput)
	if err != nil {
		t.Fatalf("parseDay10Input failed: %v", err)
	}

	alignTime, err := findDay10AlignmentTime(context.Background(), points)
	if err != nil {
		t.Fatalf("findDay10AlignmentTime failed: %v", err)
	}
	if alignTime != 3 {
		t.Fatalf("alignTime = %d, want 3", alignTime)
	}

	got, err := solveDay10Part1(context.Background(), day10SampleInput)
	if err != nil {
		t.Fatalf("solveDay10Part1 failed: %v", err)
	}
	if got != "HI" {
		t.Fatalf("got %q, want %q", got, "HI")
	}
}

func TestDay10Part1Full6x10Alphabet(t *testing.T) {
	words := []string{"ABCEFGHJ", "KLNPRXZ"}
	const wantTime = int64(10420)

	for _, want := range words {
		t.Run(want, func(t *testing.T) {
			input := buildDay10InputFromWord(t, want, wantTime, 120, 80, false, true)
			points, err := parseDay10Input(input)
			if err != nil {
				t.Fatalf("parseDay10Input failed: %v", err)
			}

			gotTime, err := findDay10AlignmentTime(context.Background(), points)
			if err != nil {
				t.Fatalf("findDay10AlignmentTime failed: %v", err)
			}
			if gotTime != wantTime {
				t.Fatalf("alignTime = %d, want %d", gotTime, wantTime)
			}

			got, err := solveDay10Part1(context.Background(), input)
			if err != nil {
				t.Fatalf("solveDay10Part1 failed: %v", err)
			}
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestDay10Part1AlreadyAlignedAtZero(t *testing.T) {
	input := buildDay10InputFromWord(t, "AZ", 0, 10, 20, true, false)
	points, err := parseDay10Input(input)
	if err != nil {
		t.Fatalf("parseDay10Input failed: %v", err)
	}

	gotTime, err := findDay10AlignmentTime(context.Background(), points)
	if err != nil {
		t.Fatalf("findDay10AlignmentTime failed: %v", err)
	}
	if gotTime != 0 {
		t.Fatalf("alignTime = %d, want 0", gotTime)
	}

	got, err := solveDay10Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("solveDay10Part1 failed: %v", err)
	}
	if got != "AZ" {
		t.Fatalf("got %q, want %q", got, "AZ")
	}
}

func TestDay10Part1NegativeCoordinatesAndLargeTime(t *testing.T) {
	const wantTime = int64(50000)
	input := buildDay10InputFromWord(t, "XER", wantTime, -50, -30, false, false)

	got, err := solveDay10Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("solveDay10Part1 failed: %v", err)
	}
	if got != "XER" {
		t.Fatalf("got %q, want %q", got, "XER")
	}
}

func TestDay10Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t\n  ",
		},
		{
			name:  "malformed_line",
			input: "position=<1, 2> velocity=bad\n",
		},
		{
			name:  "unsupported_height_1x1",
			input: "position=<0, 0> velocity=<0, 0>\n",
		},
		{
			name: "unrecognized_6x10_glyph",
			input: strings.Join([]string{
				"position=<0, 0> velocity=<0, 0>",
				"position=<1, 0> velocity=<0, 0>",
				"position=<2, 0> velocity=<0, 0>",
				"position=<3, 0> velocity=<0, 0>",
				"position=<4, 0> velocity=<0, 0>",
				"position=<5, 0> velocity=<0, 0>",
				"position=<0, 9> velocity=<0, 0>",
				"position=<5, 9> velocity=<0, 0>",
			}, "\n"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay10Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay10Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay10Part1(ctx, day10SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay10Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 10, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 10, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10Part2Sample(t *testing.T) {
	got, err := solveDay10Part2(context.Background(), day10SampleInput)
	if err != nil {
		t.Fatalf("solveDay10Part2 failed: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestDay10Part2SyntheticTimes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "already_aligned_at_zero",
			input: buildDay10InputFromWord(t, "AZ", 0, 10, 20, true, false),
			want:  "0",
		},
		{
			name:  "typical_time_with_duplicate",
			input: buildDay10InputFromWord(t, "ABCEFGHJ", 10420, 120, 80, false, true),
			want:  "10420",
		},
		{
			name:  "large_time_negative_origin",
			input: buildDay10InputFromWord(t, "XER", 50000, -50, -30, false, false),
			want:  "50000",
		},
		{
			name:  "single_point",
			input: "position=<5, -3> velocity=<1, 2>\n",
			want:  "0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay10Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay10Part2 failed: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay10Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t\n  ",
		},
		{
			name:  "malformed_line",
			input: "position=<1, 2> velocity=bad\n",
		},
		{
			name:  "position_out_of_bounds",
			input: "position=<1000000000001, 0> velocity=<1, 1>\n",
		},
		{
			name:  "velocity_out_of_bounds",
			input: "position=<0, 0> velocity=<1000000001, 0>\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay10Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay10Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay10Part2(ctx, day10SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}
