package y2025

import (
	"context"
	"errors"
	"fmt"
	"math/bits"
	"math/rand"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day10SampleInput = `[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}
[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}
[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}
`

func TestSolveDay10Part1Sample(t *testing.T) {
	got, err := solveDay10Part1(context.Background(), day10SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestSolveDay10Part1IndividualMachines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "first sample machine",
			input: "[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}\n",
			want:  "2",
		},
		{
			name:  "second sample machine",
			input: "[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}\n",
			want:  "3",
		},
		{
			name:  "third sample machine",
			input: "[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}\n",
			want:  "2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay10Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func bruteForceDay10Part1(target uint64, buttons []uint64) (int, bool) {
	n := len(buttons)
	best := n + 1
	limit := 1 << n
	for mask := 0; mask < limit; mask++ {
		w := bits.OnesCount(uint(mask))
		if w >= best {
			continue
		}
		var state uint64
		for i := 0; i < n; i++ {
			if (mask & (1 << i)) != 0 {
				state ^= buttons[i]
			}
		}
		if state == target {
			best = w
		}
	}
	if best > n {
		return 0, false
	}
	return best, true
}

func TestSolveDay10Part1EdgeCases(t *testing.T) {
	t.Run("all-off diagram requires zero presses", func(t *testing.T) {
		got, err := solveDay10Part1(context.Background(), "[....] (0,1) (2,3) {1,1,1,1}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("single light on", func(t *testing.T) {
		got, err := solveDay10Part1(context.Background(), "[#] (0) {1}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1" {
			t.Fatalf("got %q, want %q", got, "1")
		}
	})

	t.Run("duplicate buttons and self-canceling duplicate indices", func(t *testing.T) {
		// (0,0) toggles 0 twice -> no-op; (0,1) duplicated; only (0,1) + (1) = [#.].
		got, err := solveDay10Part1(context.Background(), "[#.] (0,0) (0,1) (0,1) (1) {1,2}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2" {
			t.Fatalf("got %q, want %q", got, "2")
		}
	})

	t.Run("nullspace optimization beats particular solution x0", func(t *testing.T) {
		// Buttons:
		// b0 = (0)
		// b1 = (1)
		// b2 = (2)
		// b3 = (0,1,2)
		// Target = [###] -> x0 from pivots b0,b1,b2 has weight 3, while b3 alone has weight 1.
		got, err := solveDay10Part1(context.Background(), "[###] (0) (1) (2) (0,1,2) {1,1,1}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1" {
			t.Fatalf("got %q, want %q", got, "1")
		}
	})

	t.Run("unique solution with F == 0", func(t *testing.T) {
		// Invertible 3x3 system: (0,1), (1,2), (0) -> target [#.#] requires (0) + (0,1) + (1,2)?
		// Wait: (0)=1,0,0; (0,1)=1,1,0; (1,2)=0,1,1. Target [##.] = (0,1) only -> 1 press.
		got, err := solveDay10Part1(context.Background(), "[##.] (0,1) (1,2) (0) {1,2,3}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1" {
			t.Fatalf("got %q, want %q", got, "1")
		}
	})

	t.Run("small numLights with many buttons exercises BFS branch", func(t *testing.T) {
		// 5 lights, 12 distinct buttons (F >= 7 > numLights = 5).
		// Target [#####] can be reached in 2 presses using (0,1,2) and (3,4).
		input := "[#####] (0) (1) (2) (3) (4) (0,1) (1,2) (2,3) (3,4) (0,4) (0,1,2) (1,3,4) {1,1,1,1,1}\n"
		got, err := solveDay10Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2" {
			t.Fatalf("got %q, want %q", got, "2")
		}
	})

	t.Run("multi-word bitset exceeding 64 lights", func(t *testing.T) {
		// 70 lights: target has lights 0, 63, 64, 69 on.
		var diag strings.Builder
		diag.WriteByte('[')
		for i := 0; i < 70; i++ {
			if i == 0 || i == 63 || i == 64 || i == 69 {
				diag.WriteByte('#')
			} else {
				diag.WriteByte('.')
			}
		}
		diag.WriteByte(']')
		input := diag.String() + " (0,63) (64,69) (0,64) (63) (69) {1}\n"
		got, err := solveDay10Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2" {
			t.Fatalf("got %q, want %q", got, "2")
		}
	})

	t.Run("optional joltage omitted", func(t *testing.T) {
		got, err := solveDay10Part1(context.Background(), "[#.#] (0,1) (1,2)\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2" {
			t.Fatalf("got %q, want %q", got, "2")
		}
	})

	t.Run("mixed line endings and whitespace", func(t *testing.T) {
		input := "\r\n  [.##.]   (3) (1,3) (2) (2,3) (0,2) (0,1)  {3,5,4,7} \r\n\r" +
			"\t[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}\t\r" +
			"\n\n  [.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}  \n\n"
		got, err := solveDay10Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "7" {
			t.Fatalf("got %q, want %q", got, "7")
		}
	})

	t.Run("deterministic random cross-check against brute force", func(t *testing.T) {
		rng := rand.New(rand.NewSource(20251001))
		for trial := 0; trial < 50; trial++ {
			numLights := 2 + rng.Intn(7) // 2..8
			numButtons := 2 + rng.Intn(9) // 2..10

			var target uint64
			for l := 0; l < numLights; l++ {
				if rng.Intn(2) == 1 {
					target |= uint64(1) << l
				}
			}

			var sb strings.Builder
			sb.WriteByte('[')
			for l := 0; l < numLights; l++ {
				if (target & (uint64(1) << l)) != 0 {
					sb.WriteByte('#')
				} else {
					sb.WriteByte('.')
				}
			}
			sb.WriteByte(']')

			buttonMasks := make([]uint64, 0, numButtons)
			for b := 0; b < numButtons; b++ {
				var bm uint64
				var idxs []string
				for l := 0; l < numLights; l++ {
					if rng.Intn(2) == 1 {
						bm |= uint64(1) << l
						idxs = append(idxs, fmt.Sprintf("%d", l))
					}
				}
				if len(idxs) == 0 {
					l := rng.Intn(numLights)
					bm |= uint64(1) << l
					idxs = append(idxs, fmt.Sprintf("%d", l))
				}
				buttonMasks = append(buttonMasks, bm)
				sb.WriteString(" (")
				sb.WriteString(strings.Join(idxs, ","))
				sb.WriteByte(')')
			}
			sb.WriteString(" {1}\n")

			want, solvable := bruteForceDay10Part1(target, buttonMasks)
			machines, err := parseDay10Machines(context.Background(), sb.String())
			if err != nil {
				t.Fatalf("trial %d parse error: %v (input=%q)", trial, err, sb.String())
			}
			got, err := minDay10Part1Presses(context.Background(), machines[0])
			if solvable {
				if err != nil {
					t.Fatalf("trial %d expected solvable (%d), got err: %v (input=%q)", trial, want, err, sb.String())
				}
				if got != want {
					t.Fatalf("trial %d got %d, want %d (input=%q)", trial, got, want, sb.String())
				}
			} else if err == nil {
				t.Fatalf("trial %d expected unsolvable error, got %d (input=%q)", trial, got, sb.String())
			}
		}
	})
}

func TestSolveDay10Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty string", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n "},
		{name: "missing opening bracket", input: ".##.] (0) {1}\n"},
		{name: "missing closing bracket", input: "[.##. (0) {1}\n"},
		{name: "empty diagram", input: "[] (0) {1}\n"},
		{name: "invalid diagram character", input: "[.x.] (0) {1}\n"},
		{name: "zero buttons", input: "[.#] {1}\n"},
		{name: "empty button parentheses", input: "[.#] () {1}\n"},
		{name: "unclosed button parentheses", input: "[.#] (0,1 {1}\n"},
		{name: "non-integer button index", input: "[.#] (a) {1}\n"},
		{name: "negative button index", input: "[.#] (-1) {1}\n"},
		{name: "out-of-range button index", input: "[.#] (2) {1}\n"},
		{name: "empty button entry after comma", input: "[.#] (0,) {1}\n"},
		{name: "unclosed joltage brace", input: "[.#] (1) {1,2\n"},
		{name: "button after joltage", input: "[.#] (1) {1} (0)\n"},
		{name: "trailing garbage", input: "[.#] (1) {1} extra\n"},
		{name: "unexpected token before button", input: "[.#] foo (1) {1}\n"},
		{name: "unsolvable machine", input: "[#.] (1) {1}\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay10Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay10Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay10Part1(ctx, day10SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay10Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 10, 1) to be registered")
	}

	got, err := fn(context.Background(), day10SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}
