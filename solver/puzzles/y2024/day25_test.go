package y2024

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day25SampleInput = `#####
.####
.####
.####
.#.#.
.#...
.....

#####
##.##
.#.##
...##
...#.
...#.
.....

.....
#....
#....
#...#
#.#.#
#.###
#####

.....
.....
#.#..
###..
###.#
###.#
#####

.....
.....
.....
#....
#.#..
#.#.#
#####
`

func TestDay25Part1Sample(t *testing.T) {
	got, err := solveDay25Part1(context.Background(), day25SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestDay25ParseSampleHeights(t *testing.T) {
	parsed, err := parseDay25Schematics(context.Background(), day25SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if parsed.maxHeight != 5 {
		t.Fatalf("maxHeight = %d, want 5", parsed.maxHeight)
	}

	wantLocks := [][]int{
		{0, 5, 3, 4, 3},
		{1, 2, 0, 5, 3},
	}
	wantKeys := [][]int{
		{5, 0, 2, 1, 3},
		{4, 3, 4, 0, 2},
		{3, 0, 2, 0, 1},
	}

	if len(parsed.locks) != len(wantLocks) {
		t.Fatalf("got %d locks, want %d", len(parsed.locks), len(wantLocks))
	}
	for i := range wantLocks {
		if !slices.Equal(parsed.locks[i], wantLocks[i]) {
			t.Fatalf("lock[%d] = %v, want %v", i, parsed.locks[i], wantLocks[i])
		}
	}

	if len(parsed.keys) != len(wantKeys) {
		t.Fatalf("got %d keys, want %d", len(parsed.keys), len(wantKeys))
	}
	for i := range wantKeys {
		if !slices.Equal(parsed.keys[i], wantKeys[i]) {
			t.Fatalf("key[%d] = %v, want %v", i, parsed.keys[i], wantKeys[i])
		}
	}
}

func TestDay25Part1ExactFitAndOffByOneOverlap(t *testing.T) {
	// Lock heights [5,0,3,2,4], key heights [0,5,2,3,1] -> sum [5,5,5,5,5] (exact fit).
	exactFit := strings.Join([]string{
		"#####",
		"#.###",
		"#.###",
		"#.#.#",
		"#...#",
		"#....",
		".....",
		"",
		".....",
		".#...",
		".#...",
		".#.#.",
		".###.",
		".####",
		"#####",
	}, "\n")

	got, err := solveDay25Part1(context.Background(), exactFit)
	if err != nil {
		t.Fatalf("exact fit unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("exact fit got %q, want %q", got, "1")
	}

	// Lock heights [5,0,3,2,5], key heights [0,5,2,3,1] -> sum [5,5,5,5,6] (overlap in col 4).
	overlap := strings.Join([]string{
		"#####",
		"#.###",
		"#.###",
		"#.#.#",
		"#...#",
		"#...#",
		".....",
		"",
		".....",
		".#...",
		".#...",
		".#.#.",
		".###.",
		".####",
		"#####",
	}, "\n")

	got, err = solveDay25Part1(context.Background(), overlap)
	if err != nil {
		t.Fatalf("overlap unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("overlap got %q, want %q", got, "0")
	}
}

func TestDay25Part1NormalizationAndExtraBlankLines(t *testing.T) {
	withExtraWhitespace := "\r\n\r\n" +
		strings.ReplaceAll(day25SampleInput, "\n\n", "\r\n\r\n\r\n") +
		"\r\n\r\n"

	got, err := solveDay25Part1(context.Background(), withExtraWhitespace)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestDay25Part1CustomDimensions(t *testing.T) {
	// 5 rows x 3 cols -> maxHeight = 3
	input := strings.Join([]string{
		"###",
		"#..",
		"#..",
		"...",
		"...",
		"",
		"...",
		"...",
		".#.",
		".##",
		"###",
		"",
		"...",
		"#..",
		"#..",
		"#.#",
		"###",
	}, "\n")

	got, err := solveDay25Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestDay25Part1OnlyLocksOrOnlyKeys(t *testing.T) {
	onlyLocks := strings.Join([]string{
		"#####",
		".####",
		".....",
		".....",
		"",
		"#####",
		"##...",
		".....",
		".....",
	}, "\n")

	got, err := solveDay25Part1(context.Background(), onlyLocks)
	if err != nil {
		t.Fatalf("only locks unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("only locks got %q, want %q", got, "0")
	}

	onlyKeys := strings.Join([]string{
		".....",
		".....",
		".####",
		"#####",
		"",
		".....",
		".....",
		"##...",
		"#####",
	}, "\n")

	got, err = solveDay25Part1(context.Background(), onlyKeys)
	if err != nil {
		t.Fatalf("only keys unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("only keys got %q, want %q", got, "0")
	}
}

func TestDay25Part1DuplicatesCountedPerPair(t *testing.T) {
	input := strings.Join([]string{
		"###",
		"#..",
		"...",
		"...",
		"",
		"###",
		"#..",
		"...",
		"...",
		"",
		"...",
		"...",
		".##",
		"###",
		"",
		"...",
		"...",
		".##",
		"###",
	}, "\n")

	got, err := solveDay25Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestDay25Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "  \n\r\n\t\n",
		},
		{
			name:  "invalid character",
			input: "###\n#x.\n...\n",
		},
		{
			name:  "ragged rows",
			input: "###\n#.\n...\n",
		},
		{
			name:  "height less than 2",
			input: "#####\n",
		},
		{
			name:  "ambiguous top and bottom both filled",
			input: "###\n...\n###\n",
		},
		{
			name:  "ambiguous top row mixed",
			input: "##.\n...\n...\n",
		},
		{
			name:  "mismatched width",
			input: "###\n#..\n...\n\n####\n#...\n....\n",
		},
		{
			name:  "mismatched height",
			input: "###\n#..\n...\n\n###\n#..\n#..\n...\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay25Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay25ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay25Part1(ctx, day25SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want %v", err, context.Canceled)
	}
}

func TestDay25Registration(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 25, 1) to be registered")
	}
	got, err := fn(context.Background(), day25SampleInput)
	if err != nil {
		t.Fatalf("registered solver error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}
