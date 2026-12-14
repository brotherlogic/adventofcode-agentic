package y2023

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day22Sample = "" +
	"1,0,1~1,2,1\n" +
	"0,0,2~2,0,2\n" +
	"0,2,3~2,2,3\n" +
	"0,0,4~0,2,4\n" +
	"2,0,5~2,2,5\n" +
	"0,1,6~2,1,6\n" +
	"1,1,8~1,1,9\n"

type day22Coord3 struct {
	x, y, z int
}

func bruteForceCanDropDay22(idx int, b day22Brick, occ map[day22Coord3]int) bool {
	if b.z1 <= 1 {
		return false
	}
	for x := b.x1; x <= b.x2; x++ {
		for y := b.y1; y <= b.y2; y++ {
			if owner, ok := occ[day22Coord3{x, y, b.z1 - 1}]; ok && owner != idx {
				return false
			}
		}
	}
	return true
}

func bruteForceSettleDay22StepLoop(settled []day22Brick, occupied map[day22Coord3]int, skipIdx int) {
	for {
		moved := false
		for i := range settled {
			if i == skipIdx {
				continue
			}
			for bruteForceCanDropDay22(i, settled[i], occupied) {
				b := settled[i]
				for x := b.x1; x <= b.x2; x++ {
					for y := b.y1; y <= b.y2; y++ {
						for z := b.z1; z <= b.z2; z++ {
							delete(occupied, day22Coord3{x, y, z})
						}
					}
				}
				settled[i].z1--
				settled[i].z2--
				b = settled[i]
				for x := b.x1; x <= b.x2; x++ {
					for y := b.y1; y <= b.y2; y++ {
						for z := b.z1; z <= b.z2; z++ {
							occupied[day22Coord3{x, y, z}] = i
						}
					}
				}
				moved = true
			}
		}
		if !moved {
			break
		}
	}
}

func bruteForceSettleDay22(bricks []day22Brick) ([]day22Brick, map[day22Coord3]int) {
	settled := make([]day22Brick, len(bricks))
	copy(settled, bricks)

	occupied := make(map[day22Coord3]int)
	for i, b := range settled {
		for x := b.x1; x <= b.x2; x++ {
			for y := b.y1; y <= b.y2; y++ {
				for z := b.z1; z <= b.z2; z++ {
					occupied[day22Coord3{x, y, z}] = i
				}
			}
		}
	}

	bruteForceSettleDay22StepLoop(settled, occupied, -1)
	return settled, occupied
}

// bruteForceDay22SafeCount settles bricks one z-step at a time in 3D and then
// checks for each brick whether removing it allows any other brick to drop by 1.
func bruteForceDay22SafeCount(bricks []day22Brick) int {
	settled, occupied := bruteForceSettleDay22(bricks)

	safe := 0
	for removed := range settled {
		// Remove brick temporarily from occupied map.
		rb := settled[removed]
		for x := rb.x1; x <= rb.x2; x++ {
			for y := rb.y1; y <= rb.y2; y++ {
				for z := rb.z1; z <= rb.z2; z++ {
					delete(occupied, day22Coord3{x, y, z})
				}
			}
		}

		anyFalls := false
		for i, b := range settled {
			if i == removed {
				continue
			}
			if bruteForceCanDropDay22(i, b, occupied) {
				anyFalls = true
				break
			}
		}
		if !anyFalls {
			safe++
		}

		// Restore removed brick.
		for x := rb.x1; x <= rb.x2; x++ {
			for y := rb.y1; y <= rb.y2; y++ {
				for z := rb.z1; z <= rb.z2; z++ {
					occupied[day22Coord3{x, y, z}] = removed
				}
			}
		}
	}
	return safe
}

// bruteForceDay22ChainReactionSum settles bricks in 3D and then, for each brick,
// removes it and re-runs 3D gravity to count how many other bricks fall.
func bruteForceDay22ChainReactionSum(bricks []day22Brick) int64 {
	settled, occupied := bruteForceSettleDay22(bricks)

	var total int64
	for removed := range settled {
		sim := make([]day22Brick, len(settled))
		copy(sim, settled)

		simOcc := make(map[day22Coord3]int, len(occupied))
		for k, owner := range occupied {
			if owner != removed {
				simOcc[k] = owner
			}
		}

		bruteForceSettleDay22StepLoop(sim, simOcc, removed)

		for i := range sim {
			if i != removed && sim[i].z1 < settled[i].z1 {
				total++
			}
		}
	}
	return total
}

func TestDay22Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 22, 1) solver to be registered")
	}
}

func TestSolveDay22Part1Sample(t *testing.T) {
	got, err := solveDay22Part1(context.Background(), day22Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestSolveDay22Part1ShuffledAndReversedEndpoints(t *testing.T) {
	shuffledReversed := "" +
		"1,1,9~1,1,8\n" +
		"0,2,4~0,0,4\n" +
		"2,0,2~0,0,2\n" +
		"1,2,1~1,0,1\n" +
		"2,1,6~0,1,6\n" +
		"2,2,3~0,2,3\n" +
		"2,2,5~2,0,5\n"

	got, err := solveDay22Part1(context.Background(), shuffledReversed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestSolveDay22Part1Cases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single cube on ground",
			input: "2,2,1~2,2,1\n",
			want:  "1",
		},
		{
			name:  "single floating brick",
			input: "0,0,5~0,2,5\n",
			want:  "1",
		},
		{
			name: "multi-cell single supporter deduplication",
			input: "" +
				"0,0,1~3,0,1\n" +
				"0,0,5~3,0,5\n",
			want: "1",
		},
		{
			name: "stacked vertical bricks",
			input: "" +
				"1,1,1~1,1,3\n" +
				"1,1,5~1,1,7\n" +
				"1,1,10~1,1,11\n",
			want: "1",
		},
		{
			name: "horizontal brick on two vertical bricks",
			input: "" +
				"0,0,1~0,0,3\n" +
				"2,0,1~2,0,3\n" +
				"0,0,10~2,0,10\n",
			want: "3",
		},
		{
			name: "vertical brick on horizontal brick",
			input: "" +
				"0,0,2~2,0,2\n" +
				"1,0,5~1,0,8\n",
			want: "1",
		},
		{
			name: "multiple independent ground bricks",
			input: "" +
				"0,0,1~1,0,1\n" +
				"3,0,1~3,2,1\n" +
				"5,5,1~5,5,4\n",
			want: "3",
		},
		{
			name: "negative and large xy coordinates with CRLF and blank lines",
			input: "" +
				"\r\n" +
				"-1000,5000,2~-998,5000,2\r\n" +
				"\r\n" +
				"-999,5000,5~-999,5000,7\r\n" +
				"100000,-200000,1~100000,-200000,1\r\n\r\n",
			want: "2",
		},
	}

	for _, tc := range tests {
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

func TestSolveDay22Part1BruteForceCrossCheck(t *testing.T) {
	// Check sample against brute force first.
	sampleBricks, err := parseDay22Input(context.Background(), day22Sample)
	if err != nil {
		t.Fatalf("parse sample: %v", err)
	}
	if got, want := bruteForceDay22SafeCount(sampleBricks), 5; got != want {
		t.Fatalf("brute force sample got %d, want %d", got, want)
	}

	for seed := int64(1); seed <= 8; seed++ {
		t.Run(fmt.Sprintf("seed_%d", seed), func(t *testing.T) {
			rng := rand.New(rand.NewSource(seed * 97))
			nBricks := 20 + rng.Intn(21) // 20..40 bricks
			occupied := make(map[day22Coord3]bool)
			var sb strings.Builder

			curZ := 1
			for len(occupied) >= 0 && nBricks > 0 {
				x := rng.Intn(6)
				y := rng.Intn(6)
				z := curZ + rng.Intn(3)
				x2, y2, z2 := x, y, z

				switch rng.Intn(4) {
				case 0: // single cube
				case 1: // horizontal X
					x2 += 1 + rng.Intn(3)
				case 2: // horizontal Y
					y2 += 1 + rng.Intn(3)
				case 3: // vertical Z
					z2 += 1 + rng.Intn(3)
				}

				conflict := false
				for cx := x; cx <= x2 && !conflict; cx++ {
					for cy := y; cy <= y2 && !conflict; cy++ {
						for cz := z; cz <= z2; cz++ {
							if occupied[day22Coord3{cx, cy, cz}] {
								conflict = true
								break
							}
						}
					}
				}
				if conflict {
					curZ++
					continue
				}

				for cx := x; cx <= x2; cx++ {
					for cy := y; cy <= y2; cy++ {
						for cz := z; cz <= z2; cz++ {
							occupied[day22Coord3{cx, cy, cz}] = true
						}
					}
				}

				if rng.Intn(2) == 0 {
					fmt.Fprintf(&sb, "%d,%d,%d~%d,%d,%d\n", x, y, z, x2, y2, z2)
				} else {
					fmt.Fprintf(&sb, "%d,%d,%d~%d,%d,%d\n", x2, y2, z2, x, y, z)
				}
				curZ += rng.Intn(2)
				nBricks--
			}

			input := sb.String()
			bricks, err := parseDay22Input(context.Background(), input)
			if err != nil {
				t.Fatalf("parse generated input: %v", err)
			}
			want := strconv.Itoa(bruteForceDay22SafeCount(bricks))
			got, err := solveDay22Part1(context.Background(), input)
			if err != nil {
				t.Fatalf("solveDay22Part1 error: %v", err)
			}
			if got != want {
				t.Fatalf("seed %d: got %q, want %q\ninput:\n%s", seed, got, want, input)
			}
		})
	}
}

func TestSolveDay22Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n"},
		{name: "missing tilde", input: "1,0,1 1,2,1\n"},
		{name: "extra tilde", input: "1,0,1~1,2,1~1,3,1\n"},
		{name: "wrong coordinate count", input: "1,0~1,2,1\n"},
		{name: "extra coordinate", input: "1,0,1,2~1,2,1\n"},
		{name: "non-integer coordinate", input: "1,x,1~1,2,1\n"},
		{name: "zero z", input: "0,0,0~0,0,0\n"},
		{name: "negative z", input: "0,0,-1~0,0,2\n"},
		{name: "reversed negative z", input: "0,0,2~0,0,0\n"},
		{name: "diagonal xy", input: "0,0,1~1,1,1\n"},
		{name: "diagonal xyz", input: "0,0,1~1,1,2\n"},
		{
			name: "overlapping same z",
			input: "" +
				"0,0,2~2,0,2\n" +
				"1,0,2~1,2,2\n",
		},
		{
			name: "overlapping vertical",
			input: "" +
				"1,1,1~1,1,5\n" +
				"0,1,3~2,1,3\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay22Part1(ctx, day22Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestDay22Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 22, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 22, 2) solver to be registered")
	}
}

func TestSolveDay22Part2Sample(t *testing.T) {
	got, err := solveDay22Part2(context.Background(), day22Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestSolveDay22Part2ShuffledAndReversedEndpoints(t *testing.T) {
	shuffledReversed := "" +
		"1,1,9~1,1,8\n" +
		"0,2,4~0,0,4\n" +
		"2,0,2~0,0,2\n" +
		"1,2,1~1,0,1\n" +
		"2,1,6~0,1,6\n" +
		"2,2,3~0,2,3\n" +
		"2,2,5~2,0,5\n"

	got, err := solveDay22Part2(context.Background(), shuffledReversed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestSolveDay22Part2Cases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single cube on ground",
			input: "2,2,1~2,2,1\n",
			want:  "0",
		},
		{
			name:  "single floating brick",
			input: "0,0,5~0,2,5\n",
			want:  "0",
		},
		{
			name: "vertical stack of 4 bricks",
			input: "" +
				"1,1,1~1,1,2\n" +
				"1,1,4~1,1,5\n" +
				"1,1,7~1,1,8\n" +
				"1,1,10~1,1,11\n",
			want: "6",
		},
		{
			name: "diamond dependency",
			input: "" +
				"0,0,1~2,0,1\n" +
				"0,0,3~0,2,3\n" +
				"2,0,3~2,2,3\n" +
				"0,2,5~2,2,5\n",
			want: "3",
		},
		{
			name: "diamond with separate ground supports",
			input: "" +
				"0,0,1~0,0,1\n" +
				"2,0,1~2,0,1\n" +
				"0,0,3~0,2,3\n" +
				"2,0,3~2,2,3\n" +
				"0,2,5~2,2,5\n",
			want: "2",
		},
		{
			name: "multi-cell single-supporter chain of 3 bricks",
			input: "" +
				"0,0,1~3,0,1\n" +
				"0,0,3~3,0,3\n" +
				"0,0,5~3,0,5\n",
			want: "3",
		},
		{
			name: "horizontal brick on two ground bricks supporting a top brick",
			input: "" +
				"0,0,1~0,0,2\n" +
				"2,0,1~2,0,2\n" +
				"0,0,5~2,0,5\n" +
				"1,0,8~1,0,9\n",
			want: "1",
		},
		{
			name: "negative and large xy coordinates with CRLF and blank lines",
			input: "" +
				"\r\n" +
				"-1000,5000,2~-998,5000,2\r\n" +
				"\r\n" +
				"-999,5000,5~-999,5000,7\r\n" +
				"100000,-200000,1~100000,-200000,1\r\n\r\n",
			want: "1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay22Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay22Part2BruteForceCrossCheck(t *testing.T) {
	sampleBricks, err := parseDay22Input(context.Background(), day22Sample)
	if err != nil {
		t.Fatalf("parse sample: %v", err)
	}
	if got, want := bruteForceDay22ChainReactionSum(sampleBricks), int64(7); got != want {
		t.Fatalf("brute force sample got %d, want %d", got, want)
	}

	for seed := int64(1); seed <= 8; seed++ {
		t.Run(fmt.Sprintf("seed_%d", seed), func(t *testing.T) {
			rng := rand.New(rand.NewSource(seed * 97))
			nBricks := 20 + rng.Intn(21)
			occupied := make(map[day22Coord3]bool)
			var sb strings.Builder

			curZ := 1
			for len(occupied) >= 0 && nBricks > 0 {
				x := rng.Intn(6)
				y := rng.Intn(6)
				z := curZ + rng.Intn(3)
				x2, y2, z2 := x, y, z

				switch rng.Intn(4) {
				case 0:
				case 1:
					x2 += 1 + rng.Intn(3)
				case 2:
					y2 += 1 + rng.Intn(3)
				case 3:
					z2 += 1 + rng.Intn(3)
				}

				conflict := false
				for cx := x; cx <= x2 && !conflict; cx++ {
					for cy := y; cy <= y2 && !conflict; cy++ {
						for cz := z; cz <= z2; cz++ {
							if occupied[day22Coord3{cx, cy, cz}] {
								conflict = true
								break
							}
						}
					}
				}
				if conflict {
					curZ++
					continue
				}

				for cx := x; cx <= x2; cx++ {
					for cy := y; cy <= y2; cy++ {
						for cz := z; cz <= z2; cz++ {
							occupied[day22Coord3{cx, cy, cz}] = true
						}
					}
				}

				if rng.Intn(2) == 0 {
					fmt.Fprintf(&sb, "%d,%d,%d~%d,%d,%d\n", x, y, z, x2, y2, z2)
				} else {
					fmt.Fprintf(&sb, "%d,%d,%d~%d,%d,%d\n", x2, y2, z2, x, y, z)
				}
				curZ += rng.Intn(2)
				nBricks--
			}

			input := sb.String()
			bricks, err := parseDay22Input(context.Background(), input)
			if err != nil {
				t.Fatalf("parse generated input: %v", err)
			}
			want := strconv.FormatInt(bruteForceDay22ChainReactionSum(bricks), 10)
			got, err := solveDay22Part2(context.Background(), input)
			if err != nil {
				t.Fatalf("solveDay22Part2 error: %v", err)
			}
			if got != want {
				t.Fatalf("seed %d: got %q, want %q\ninput:\n%s", seed, got, want, input)
			}
		})
	}
}

func TestSolveDay22Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n"},
		{name: "missing tilde", input: "1,0,1 1,2,1\n"},
		{name: "extra tilde", input: "1,0,1~1,2,1~1,3,1\n"},
		{name: "wrong coordinate count", input: "1,0~1,2,1\n"},
		{name: "extra coordinate", input: "1,0,1,2~1,2,1\n"},
		{name: "non-integer coordinate", input: "1,x,1~1,2,1\n"},
		{name: "zero z", input: "0,0,0~0,0,0\n"},
		{name: "negative z", input: "0,0,-1~0,0,2\n"},
		{name: "reversed negative z", input: "0,0,2~0,0,0\n"},
		{name: "diagonal xy", input: "0,0,1~1,1,1\n"},
		{name: "diagonal xyz", input: "0,0,1~1,1,2\n"},
		{
			name: "overlapping same z",
			input: "" +
				"0,0,2~2,0,2\n" +
				"1,0,2~1,2,2\n",
		},
		{
			name: "overlapping vertical",
			input: "" +
				"1,1,1~1,1,5\n" +
				"0,1,3~2,1,3\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay22Part2(ctx, day22Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
