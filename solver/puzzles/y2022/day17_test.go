package y2022

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day17SampleInput = ">>><<><>><<<>><>>><<<>>><<<><<<>><>><<>>"

func TestDay17Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 17, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 17, 1) to be registered in default registry")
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
	if got != "3068" {
		t.Fatalf("got %q, want %q", got, "3068")
	}
}

func TestDay17Part1SampleProgression(t *testing.T) {
	cases := []struct {
		rocks int
		want  int
	}{
		{rocks: 0, want: 0},
		{rocks: 1, want: 1},
		{rocks: 2, want: 4},
		{rocks: 3, want: 6},
		{rocks: 4, want: 7},
		{rocks: 5, want: 9},
		{rocks: 6, want: 10},
		{rocks: 7, want: 13},
		{rocks: 8, want: 15},
		{rocks: 9, want: 17},
		{rocks: 10, want: 17},
		{rocks: 2022, want: 3068},
	}

	for _, tc := range cases {
		got, err := simulateDay17(context.Background(), day17SampleInput, tc.rocks)
		if err != nil {
			t.Fatalf("simulateDay17(%d) unexpected error: %v", tc.rocks, err)
		}
		if got != tc.want {
			t.Fatalf("simulateDay17(%d) = %d, want %d", tc.rocks, got, tc.want)
		}
	}
}

func TestDay17Part1EdgeCases(t *testing.T) {
	t.Run("surrounding whitespace and CRLF", func(t *testing.T) {
		got, err := solveDay17Part1(context.Background(), "  \r\n"+day17SampleInput+"\r\n  ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3068" {
			t.Fatalf("got %q, want %q", got, "3068")
		}
	})

	t.Run("single rock height", func(t *testing.T) {
		for _, jets := range []string{"<", ">"} {
			got, err := simulateDay17(context.Background(), jets, 1)
			if err != nil {
				t.Fatalf("simulateDay17(%q, 1) unexpected error: %v", jets, err)
			}
			if got != 1 {
				t.Fatalf("simulateDay17(%q, 1) = %d, want 1", jets, got)
			}
		}
	})

	t.Run("two rocks against left or right wall", func(t *testing.T) {
		for _, jets := range []string{"<", ">"} {
			got, err := simulateDay17(context.Background(), jets, 2)
			if err != nil {
				t.Fatalf("simulateDay17(%q, 2) unexpected error: %v", jets, err)
			}
			if got != 4 {
				t.Fatalf("simulateDay17(%q, 2) = %d, want 4", jets, got)
			}
		}
	})
}

func TestDay17Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
		rocks int
	}{
		{
			name:  "empty input",
			input: "",
			rocks: 2022,
		},
		{
			name:  "whitespace only",
			input: " \n\t\r\n ",
			rocks: 2022,
		},
		{
			name:  "invalid letter in jets",
			input: ">>x<<",
			rocks: 2022,
		},
		{
			name:  "space inside jets",
			input: ">> <<",
			rocks: 2022,
		},
		{
			name:  "newline inside jets",
			input: ">\n<",
			rocks: 2022,
		},
		{
			name:  "negative rock count",
			input: "<>",
			rocks: -1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := simulateDay17(context.Background(), tc.input, tc.rocks); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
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
	key := registry.Key{Year: 2022, Day: 17, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 17, 2) to be registered in default registry")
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
	if got != "1514285714288" {
		t.Fatalf("got %q, want %q", got, "1514285714288")
	}
}

func simulateDay17BruteForce(jets string, rockCount int) int {
	jets = strings.TrimSpace(jets)
	if rockCount == 0 {
		return 0
	}

	chamber := make([]uint8, 0, rockCount*2)
	jetIdx := 0

	for rock := 0; rock < rockCount; rock++ {
		shape := day17Shapes[rock%len(day17Shapes)]
		h := len(shape)
		var cur [4]uint8
		copy(cur[:h], shape)

		y := len(chamber) + 3
		for {
			jet := jets[jetIdx]
			jetIdx++
			if jetIdx == len(jets) {
				jetIdx = 0
			}

			tryShiftDay17Rock(&cur, h, y, jet, chamber)

			if canFallDay17Rock(&cur, h, y, chamber) {
				y--
				continue
			}

			for len(chamber) < y+h {
				chamber = append(chamber, 0)
			}
			for i := 0; i < h; i++ {
				chamber[y+i] |= cur[i]
			}
			break
		}
	}

	return len(chamber)
}

func TestDay17Part2CycleMatchesBruteForce(t *testing.T) {
	patterns := []struct {
		name string
		jets string
	}{
		{name: "sample", jets: day17SampleInput},
		{name: "all left", jets: "<"},
		{name: "all right", jets: ">"},
		{name: "alternating", jets: "<>"},
		{name: "left2 right3", jets: "<<>>>"},
		{name: "mixed", jets: ">><<<><>><><>>><<"},
	}
	rockCounts := []int{0, 1, 50, 200, 2022, 4000}

	for _, pat := range patterns {
		for _, n := range rockCounts {
			want := int64(simulateDay17BruteForce(pat.jets, n))
			got, err := simulateDay17Height(context.Background(), pat.jets, int64(n))
			if err != nil {
				t.Fatalf("%s n=%d unexpected error: %v", pat.name, n, err)
			}
			if got != want {
				t.Fatalf("%s n=%d got %d, want %d", pat.name, n, got, want)
			}
		}
	}
}

func TestDay17Part2EdgeCases(t *testing.T) {
	t.Run("surrounding whitespace and CRLF", func(t *testing.T) {
		got, err := solveDay17Part2(context.Background(), "  \r\n"+day17SampleInput+"\r\n  ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1514285714288" {
			t.Fatalf("got %q, want %q", got, "1514285714288")
		}
	})

	t.Run("constant jets large rock count", func(t *testing.T) {
		for _, jets := range []string{"<", ">"} {
			got, err := solveDay17Part2(context.Background(), jets)
			if err != nil {
				t.Fatalf("solveDay17Part2(%q) unexpected error: %v", jets, err)
			}
			// Against a solid wall with constant jet direction, every 5 rocks form a repeating
			// period of 5 rocks once the initial floor interaction settles.
			const period = 5
			baseRock := 500
			hBase := int64(simulateDay17BruteForce(jets, baseRock))
			hNext := int64(simulateDay17BruteForce(jets, baseRock+period))
			dh := hNext - hBase
			rem := day17Part2RockCount - int64(baseRock)
			cycles := rem / period
			remAfter := int(rem % period)
			hTail := int64(simulateDay17BruteForce(jets, baseRock+remAfter)) - hBase
			want := hBase + cycles*dh + hTail

			gotVal, err := simulateDay17Height(context.Background(), jets, day17Part2RockCount)
			if err != nil {
				t.Fatalf("simulateDay17Height(%q) unexpected error: %v", jets, err)
			}
			if gotVal != want {
				t.Fatalf("simulateDay17Height(%q, 1e12) = %d, want %d (str=%s)", jets, gotVal, want, got)
			}
		}
	})
}

func TestDay17Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
		rocks int64
	}{
		{name: "empty input", input: "", rocks: day17Part2RockCount},
		{name: "whitespace only", input: " \n\t\r\n ", rocks: day17Part2RockCount},
		{name: "invalid letter in jets", input: ">>x<<", rocks: day17Part2RockCount},
		{name: "negative rock count", input: "<>", rocks: -1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := simulateDay17Height(context.Background(), tc.input, tc.rocks); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	if _, err := solveDay17Part2(context.Background(), ""); err == nil {
		t.Fatalf("expected error from solveDay17Part2 on empty input, got nil")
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
