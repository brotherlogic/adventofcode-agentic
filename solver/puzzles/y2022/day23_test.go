package y2022

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day23LargeSampleInput = `....#..
..###.#
#...#.#
.#...##
#.###..
##.#.##
.#..#..`

const day23SmallSampleInput = `.....
..##.
..#..
.....
..##.
.....`

func TestDay23Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 23, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 23, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay23Part1LargeSample(t *testing.T) {
	got, err := solveDay23Part1(context.Background(), day23LargeSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "110" {
		t.Fatalf("got %q, want %q", got, "110")
	}
}

func TestDay23Part1SmallSampleAndSnapshots(t *testing.T) {
	initial, err := parseDay23Elves(context.Background(), day23SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	assertPositions := func(round int, got []day23Pos, want []day23Pos) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("round %d: got %d elves, want %d", round, len(got), len(want))
		}
		gotSet := make(map[day23Pos]struct{}, len(got))
		for _, p := range got {
			gotSet[p] = struct{}{}
		}
		for _, w := range want {
			if _, ok := gotSet[w]; !ok {
				t.Fatalf("round %d: missing expected elf at %+v (got %+v)", round, w, got)
			}
		}
	}

	r1, err := simulateDay23Rounds(context.Background(), initial, 1)
	if err != nil {
		t.Fatalf("round 1 error: %v", err)
	}
	assertPositions(1, r1, []day23Pos{{0, 2}, {0, 3}, {2, 2}, {3, 3}, {4, 2}})

	r2, err := simulateDay23Rounds(context.Background(), initial, 2)
	if err != nil {
		t.Fatalf("round 2 error: %v", err)
	}
	assertPositions(2, r2, []day23Pos{{1, 2}, {1, 3}, {2, 1}, {3, 4}, {5, 2}})

	r3, err := simulateDay23Rounds(context.Background(), initial, 3)
	if err != nil {
		t.Fatalf("round 3 error: %v", err)
	}
	assertPositions(3, r3, []day23Pos{{0, 2}, {1, 4}, {2, 0}, {3, 4}, {5, 2}})

	got, err := solveDay23Part1(context.Background(), day23SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "25" {
		t.Fatalf("got %q, want %q", got, "25")
	}
}

func TestDay23Part1LargeSampleRound10Bounds(t *testing.T) {
	initial, err := parseDay23Elves(context.Background(), day23LargeSampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	after10, err := simulateDay23Rounds(context.Background(), initial, 10)
	if err != nil {
		t.Fatalf("unexpected simulation error: %v", err)
	}
	if len(after10) != 22 {
		t.Fatalf("got %d elves, want 22", len(after10))
	}
	if empty := day23EmptyGround(after10); empty != 110 {
		t.Fatalf("got %d empty ground tiles, want 110", empty)
	}
}

func TestDay23Part1EdgeCases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single elf",
			input: "#",
			want:  "0",
		},
		{
			name:  "already isolated elves never move",
			input: "#.#\n...\n#.#",
			want:  "5",
		},
		{
			name:  "two horizontally adjacent elves separate on round 3",
			input: "##",
			want:  "2",
		},
		{
			name:  "CRLF and surrounding blank lines",
			input: "  \r\n\r\n" + strings.ReplaceAll(day23LargeSampleInput, "\n", "\r\n") + "\r\n  \r\n",
			want:  "110",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay23Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay23Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: " \n\t\r\n ",
		},
		{
			name:  "no elves in grid",
			input: "...\n...",
		},
		{
			name:  "invalid character",
			input: ".#.\n.X.",
		},
		{
			name:  "blank line inside grid",
			input: ".#.\n\n.#.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay23Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay23Part1(ctx, day23LargeSampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

func assertDay23NoAdjacentElves(t *testing.T, elves []day23Pos) {
	t.Helper()
	occupied := make(map[day23Pos]struct{}, len(elves))
	for _, p := range elves {
		occupied[p] = struct{}{}
	}
	for _, p := range elves {
		for _, d := range day23Neighbors {
			if _, ok := occupied[day23Pos{r: p.r + d.r, c: p.c + d.c}]; ok {
				t.Fatalf("elf at %+v still has adjacent elf at (%d, %d)", p, p.r+d.r, p.c+d.c)
			}
		}
	}
}

func TestDay23Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 23, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 23, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay23Part2LargeSample(t *testing.T) {
	got, err := solveDay23Part2(context.Background(), day23LargeSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "20" {
		t.Fatalf("got %q, want %q", got, "20")
	}

	initial, err := parseDay23Elves(context.Background(), day23LargeSampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	after20, err := simulateDay23Rounds(context.Background(), initial, 20)
	if err != nil {
		t.Fatalf("unexpected simulation error: %v", err)
	}
	if len(after20) != 22 {
		t.Fatalf("got %d elves, want 22", len(after20))
	}
	assertDay23NoAdjacentElves(t, after20)
}

func TestDay23Part2SmallSample(t *testing.T) {
	got, err := solveDay23Part2(context.Background(), day23SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestDay23Part2EdgeCases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single elf",
			input: "#",
			want:  "1",
		},
		{
			name:  "already isolated elves",
			input: "#.#\n...\n#.#",
			want:  "1",
		},
		{
			name:  "two vertically adjacent elves",
			input: "#\n#",
			want:  "2",
		},
		{
			name:  "two horizontally adjacent elves",
			input: "##",
			want:  "4",
		},
		{
			name:  "CRLF and surrounding blank lines",
			input: "  \r\n\r\n" + strings.ReplaceAll(day23LargeSampleInput, "\n", "\r\n") + "\r\n  \r\n",
			want:  "20",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay23Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay23Part2DenseClusterExpansion(t *testing.T) {
	const size = 20
	row := strings.Repeat("#", size)
	rows := make([]string, size)
	for i := range rows {
		rows[i] = row
	}
	input := strings.Join(rows, "\n")

	got, err := solveDay23Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	initial, err := parseDay23Elves(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	elves, stoppedRound, err := simulateDay23(context.Background(), initial, 0)
	if err != nil {
		t.Fatalf("unexpected simulation error: %v", err)
	}
	if stoppedRound <= 1 {
		t.Fatalf("expected stoppedRound > 1 for dense %dx%d cluster, got %d", size, size, stoppedRound)
	}
	if len(elves) != size*size {
		t.Fatalf("got %d elves, want %d", len(elves), size*size)
	}
	if got == "0" || got == "1" {
		t.Fatalf("expected round > 1, got %q", got)
	}
	assertDay23NoAdjacentElves(t, elves)
}

func TestDay23Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: " \n\t\r\n ",
		},
		{
			name:  "no elves in grid",
			input: "...\n...",
		},
		{
			name:  "invalid character",
			input: ".#.\n.X.",
		},
		{
			name:  "blank line inside grid",
			input: ".#.\n\n.#.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay23Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay23Part2(ctx, day23LargeSampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}
