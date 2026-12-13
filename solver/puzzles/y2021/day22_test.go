package y2021

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day22SmallSampleInput = `on x=10..12,y=10..12,z=10..12
on x=11..13,y=11..13,z=11..13
off x=9..11,y=9..11,z=9..11
on x=10..10,y=10..10,z=10..10
`

const day22LargeSampleInput = `on x=-20..26,y=-36..17,z=-47..7
on x=-20..33,y=-21..23,z=-26..28
on x=-22..28,y=-29..23,z=-38..16
on x=-46..7,y=-6..46,z=-50..-1
on x=-49..1,y=-3..46,z=-24..28
on x=2..47,y=-22..22,z=-23..27
on x=-27..23,y=-28..26,z=-21..29
on x=-39..5,y=-6..47,z=-3..44
on x=-30..21,y=-8..43,z=-13..34
on x=-22..26,y=-27..20,z=-29..19
off x=-48..-32,y=26..41,z=-47..-37
on x=-12..35,y=6..50,z=-50..-2
off x=-48..-32,y=-32..-16,z=-15..-5
on x=-18..26,y=-33..15,z=-7..46
off x=-40..-22,y=-38..-28,z=23..41
on x=-16..35,y=-41..10,z=-47..6
off x=-32..-23,y=11..30,z=-14..3
on x=-49..-5,y=-3..45,z=-29..18
off x=18..30,y=-20..-8,z=-3..13
on x=-41..9,y=-7..43,z=-33..15
on x=-54112..-39298,y=-85059..-49293,z=-27449..7877
on x=967..23432,y=45373..81175,z=27513..53682
`

func TestSolveDay22Part1SmallSample(t *testing.T) {
	got, err := solveDay22Part1(context.Background(), day22SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "39" {
		t.Fatalf("got %q, want %q", got, "39")
	}
}

func TestSolveDay22Part1LargeSample(t *testing.T) {
	got, err := solveDay22Part1(context.Background(), day22LargeSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "590784" {
		t.Fatalf("got %q, want %q", got, "590784")
	}
}

func TestSolveDay22Part1PartialOverlapAndBounds(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "partial overlap with init bounds",
			input: "on x=-60..-49,y=-50..-50,z=50..55\n",
			want:  "2",
		},
		{
			name: "completely outside bounds",
			input: strings.Join([]string{
				"on x=-100..-51,y=0..10,z=0..10",
				"on x=51..100,y=-10..10,z=-10..10",
			}, "\n"),
			want: "0",
		},
		{
			name: "turn off all previously on cubes",
			input: strings.Join([]string{
				"on x=-10..10,y=-10..10,z=-10..10",
				"off x=-20..20,y=-20..20,z=-20..20",
			}, "\n"),
			want: "0",
		},
		{
			name:  "exact boundary single cube",
			input: "on x=-50..-50,y=50..50,z=-50..-50\n",
			want:  "1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay22Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func bruteForceDay22Part1(t *testing.T, input string) string {
	t.Helper()
	steps, err := parseDay22Input(input)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	var grid [101][101][101]bool
	for _, st := range steps {
		x1 := max(st.cuboid.x1, -50)
		x2 := min(st.cuboid.x2, 50)
		y1 := max(st.cuboid.y1, -50)
		y2 := min(st.cuboid.y2, 50)
		z1 := max(st.cuboid.z1, -50)
		z2 := min(st.cuboid.z2, 50)
		if x1 > x2 || y1 > y2 || z1 > z2 {
			continue
		}
		for x := x1; x <= x2; x++ {
			for y := y1; y <= y2; y++ {
				for z := z1; z <= z2; z++ {
					grid[x+50][y+50][z+50] = st.on
				}
			}
		}
	}

	var count int
	for x := range grid {
		for y := range grid[x] {
			for z := range grid[x][y] {
				if grid[x][y][z] {
					count++
				}
			}
		}
	}
	return strconv.Itoa(count)
}

func TestSolveDay22Part1MatchesBruteForceGrid(t *testing.T) {
	overlapAndRemoval := strings.Join([]string{
		"on x=-55..5,y=-10..10,z=-5..5",
		"off x=-5..10,y=-2..2,z=-1..3",
		"on x=0..60,y=8..12,z=4..8",
		"off x=-60..60,y=-10..-5,z=-10..10",
		"on x=-50..-50,y=-10..-10,z=-5..-5",
	}, "\n")

	cases := []struct {
		name  string
		input string
	}{
		{name: "small sample", input: day22SmallSampleInput},
		{name: "large sample", input: day22LargeSampleInput},
		{name: "partial overlaps and complete removals", input: overlapAndRemoval},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay22Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := bruteForceDay22Part1(t, tc.input)
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestSolveDay22Part1WhitespaceAndCRLF(t *testing.T) {
	input := "\r\n  on   x=10..12,y=10..12,z=10..12  \r\n\r\n" +
		"  on x=11..13,y=11..13,z=11..13\r\n" +
		"  off x=9..11,y=9..11,z=9..11  \r\n\r\n" +
		"  on x=10..10,y=10..10,z=10..10\r\n\r\n"

	got, err := solveDay22Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "39" {
		t.Fatalf("got %q, want %q", got, "39")
	}
}

func TestSolveDay22Part1InvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n  "},
		{name: "invalid action", input: "toggle x=1..2,y=1..2,z=1..2\n"},
		{name: "missing axis", input: "on x=1..2,y=1..2\n"},
		{name: "wrong axis order", input: "on y=1..2,x=1..2,z=1..2\n"},
		{name: "missing range separator", input: "on x=1,y=1..2,z=1..2\n"},
		{name: "non-integer coordinate", input: "on x=a..2,y=1..2,z=1..2\n"},
		{name: "inverted range", input: "on x=12..10,y=1..2,z=1..2\n"},
		{name: "extra trailing field", input: "on x=1..2,y=1..2,z=1..2 extra\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input", tc.name)
			}
		})
	}
}

func TestSolveDay22Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay22Part1(ctx, day22SmallSampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay22RegistryRegistration(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatal("expected (2021, 22, 1) to be registered")
	}

	got, err := fn(context.Background(), day22SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "39" {
		t.Fatalf("got %q, want %q", got, "39")
	}
}
