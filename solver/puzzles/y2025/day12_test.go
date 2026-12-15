package y2025

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day12SampleInput = `0:
###
##.
##.

1:
###
##.
.##

2:
.##
###
##.

3:
##.
###
##.

4:
###
#..
###

5:
###
.#.
###

4x4: 0 0 0 0 2 0
12x5: 1 0 1 0 2 2
12x5: 1 0 1 0 3 2
`

const day12SampleShapes = `0:
###
##.
##.

1:
###
##.
.##

2:
.##
###
##.

3:
##.
###
##.

4:
###
#..
###

5:
###
.#.
###
`

func TestSolveDay12Part1Sample(t *testing.T) {
	got, err := solveDay12Part1(context.Background(), day12SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestSolveDay12Part1IndividualSampleRegions(t *testing.T) {
	tests := []struct {
		name   string
		region string
		want   string
	}{
		{
			name:   "first region 4x4 fits two shape 4",
			region: "4x4: 0 0 0 0 2 0\n",
			want:   "1",
		},
		{
			name:   "second region 12x5 fits",
			region: "12x5: 1 0 1 0 2 2\n",
			want:   "1",
		},
		{
			name:   "third region 12x5 does not fit",
			region: "12x5: 1 0 1 0 3 2\n",
			want:   "0",
		},
		{
			name:   "5x12 transposed region fits",
			region: "5x12: 1 0 1 0 2 2\n",
			want:   "1",
		},
		{
			name:   "5x12 transposed region does not fit",
			region: "5x12: 1 0 1 0 3 2\n",
			want:   "0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := day12SampleShapes + "\n" + tc.region
			got, err := solveDay12Part1(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay12Part1LineEndingsAndBlankLines(t *testing.T) {
	withExtraBlanks := strings.ReplaceAll(day12SampleInput, "\n\n", "\n\n\n")
	crlf := "\r\n\r\n" + strings.ReplaceAll(withExtraBlanks, "\n", "\r\n")
	got, err := solveDay12Part1(context.Background(), crlf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestSolveDay12Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "zero quantities always fit",
			input: day12SampleShapes + "\n1x1: 0 0 0 0 0 0\n2x2: 0 0 0 0 0 0\n",
			want:  "2",
		},
		{
			name:  "area exceeds region capacity",
			input: day12SampleShapes + "\n3x3: 0 0 0 0 2 0\n",
			want:  "0",
		},
		{
			name:  "piece bounding box exceeds region dimension",
			input: "0:\n####\n\n3x3: 1\n",
			want:  "0",
		},
		{
			name:  "large region bounding-box trivially packable",
			input: day12SampleShapes + "\n50x50: 40 40 40 40 20 20\n",
			want:  "1",
		},
		{
			name:  "large region impossible by area",
			input: day12SampleShapes + "\n50x50: 0 0 0 0 400 0\n",
			want:  "0",
		},
		{
			name:  "large region requiring interlocking",
			input: day12SampleShapes + "\n40x40: 0 0 0 0 200 0\n",
			want:  "1",
		},
		{
			name: "reflection required for chiral shape",
			input: `0:
##.
.##
.#.

1:
#..
#..
###

3x4: 1 1
`,
			want: "1",
		},
		{
			name: "reflection required on 4x3 rotated grid",
			input: `0:
###
..#

1:
###
#..

4x3: 1 1
`,
			want: "1",
		},
		{
			name: "non-3x3 shapes with padding dots",
			input: `0:
....
.##.
.##.
....

1:
....
####
....

4x3: 1 1
2x6: 1 1
2x5: 1 1
2x3: 1 1
`,
			want: "2",
		},
		{
			name: "disconnected shape fits around solid piece",
			input: `0:
#.#
...
#.#

1:
.#.
###
.#.

3x3: 1 1
`,
			want: "1",
		},
		{
			name: "congruent duplicate shape definitions merged",
			input: `0:
###
#..
###

1:
###
..#
###

4x4: 1 1
4x4: 2 1
`,
			want: "1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay12Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay12Part1GeneralBitsetFallback(t *testing.T) {
	// Exercise a wide region where maxDelta >= 64 (e.g. 32x32 with a tall shape)
	// and also directly verify the general bitset exact solver on tight cases.
	tallBar := `0:
#
#
#
#
#

1:
###
#..
###

`
	// 32x32 grid with tall 5x1 bars and shape 1: fast and exact.
	got, err := solveDay12Part1(context.Background(), tallBar+"32x32: 10 10\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}

	// Directly invoke the exact backtracking solver with general bitset fallback
	// (bypassing greedy/fast paths) on both a wide region (maxDelta >= 64) and a tight UNSAT region.
	wideSat := "0:\n" +
		strings.Repeat("#", 29) + "\n" +
		strings.Repeat("#", 29) + "\n" +
		strings.Repeat("#", 29) + "\n\n" +
		"1:\n###\n#..\n###\n\n" +
		"32x3: 1 1\n"
	parsedSatShapes, parsedSatRegions, err := parseDay12Input(context.Background(), wideSat)
	if err != nil {
		t.Fatalf("parse wideSat failed: %v", err)
	}
	fit0, err := solveDay12GeneralExactForTest(context.Background(), parsedSatShapes, parsedSatRegions[0], 32, 3)
	if err != nil {
		t.Fatalf("general exact solver error: %v", err)
	}
	if !fit0 {
		t.Fatalf("expected 32x3 with 29x3 + 3x3 to fit")
	}

	wideUnsat := "0:\n" +
		strings.Repeat("#", 29) + "\n" +
		strings.Repeat("#", 29) + "\n" +
		strings.Repeat("#", 29) + "\n\n" +
		"1:\n####\n.#..\n####\n\n" +
		"32x3: 1 1\n"
	parsedUnsatShapes, parsedUnsatRegions, err := parseDay12Input(context.Background(), wideUnsat)
	if err != nil {
		t.Fatalf("parse wideUnsat failed: %v", err)
	}
	fitWideUnsat, err := solveDay12GeneralExactForTest(context.Background(), parsedUnsatShapes, parsedUnsatRegions[0], 32, 3)
	if err != nil {
		t.Fatalf("general exact solver wide unsat error: %v", err)
	}
	if fitWideUnsat {
		t.Fatalf("expected 32x3 with 29x3 + 4x3 to not fit")
	}

	sampleShapes, sampleRegions, err := parseDay12Input(context.Background(), day12SampleInput)
	if err != nil {
		t.Fatalf("parse sample failed: %v", err)
	}
	fitSampleUnsat, err := solveDay12GeneralExactForTest(context.Background(), sampleShapes, sampleRegions[2], 12, 5)
	if err != nil {
		t.Fatalf("general exact solver sample unsat error: %v", err)
	}
	if fitSampleUnsat {
		t.Fatalf("expected 12x5 sample region 2 to not fit")
	}
}

func TestSolveDay12Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "   \n\n",
		},
		{
			name:  "missing regions",
			input: day12SampleShapes,
		},
		{
			name:  "missing shapes",
			input: "4x4: 0 0\n",
		},
		{
			name:  "malformed header",
			input: "not_a_header\n###\n4x4: 1\n",
		},
		{
			name:  "duplicate shape id",
			input: "0:\n#\n\n0:\n##\n\n2x2: 1\n",
		},
		{
			name:  "non-contiguous shape id",
			input: "0:\n#\n\n2:\n#\n\n2x2: 1 0 1\n",
		},
		{
			name:  "invalid grid character",
			input: "0:\n#x#\n\n3x3: 1\n",
		},
		{
			name:  "empty shape without hash",
			input: "0:\n...\n...\n\n3x3: 1\n",
		},
		{
			name:  "non-positive width",
			input: "0:\n#\n\n0x4: 1\n",
		},
		{
			name:  "non-positive height",
			input: "0:\n#\n\n4x0: 1\n",
		},
		{
			name:  "negative count",
			input: "0:\n#\n\n4x4: -1\n",
		},
		{
			name:  "out of range shape index in counts",
			input: "0:\n#\n\n4x4: 1 1\n",
		},
		{
			name:  "mismatched row width in shape",
			input: "0:\n##\n#\n\n4x4: 1\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay12Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay12Part1CancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay12Part1(ctx, day12SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay12Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 12, 1) to be registered in default registry")
	}
	got, err := fn(context.Background(), day12SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}
