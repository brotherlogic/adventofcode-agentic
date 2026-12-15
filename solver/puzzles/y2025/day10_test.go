package y2025

import (
	"context"
	"errors"
	"fmt"
	"math/bits"
	"math/rand"
	"slices"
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

func TestSolveDay10Part2Sample(t *testing.T) {
	got, err := solveDay10Part2(context.Background(), day10SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "33" {
		t.Fatalf("got %q, want %q", got, "33")
	}
}

func TestSolveDay10Part2IndividualMachines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "first sample machine",
			input: "[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}\n",
			want:  "10",
		},
		{
			name:  "second sample machine",
			input: "[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}\n",
			want:  "12",
		},
		{
			name:  "third sample machine",
			input: "[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}\n",
			want:  "11",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay10Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func bruteForceDay10Part2(joltages []int64, buttons [][]int) (int64, bool) {
	m := len(joltages)
	n := len(buttons)
	cur := make([]int64, m)
	best := int64(-1)

	var dfs func(idx int, presses int64)
	dfs = func(idx int, presses int64) {
		if best >= 0 && presses >= best {
			return
		}
		if idx == n {
			if slices.Equal(cur, joltages) {
				best = presses
			}
			return
		}
		btn := buttons[idx]
		maxAdd := int64(1 << 60)
		for _, c := range btn {
			rem := joltages[c] - cur[c]
			if rem < maxAdd {
				maxAdd = rem
			}
		}
		if maxAdd < 0 {
			return
		}
		for k := int64(0); k <= maxAdd; k++ {
			if best >= 0 && presses+k >= best {
				break
			}
			for _, c := range btn {
				cur[c] += k
			}
			dfs(idx+1, presses+k)
			for _, c := range btn {
				cur[c] -= k
			}
		}
	}

	dfs(0, 0)
	if best < 0 {
		return 0, false
	}
	return best, true
}

func TestSolveDay10Part2EdgeCases(t *testing.T) {
	t.Run("all-zero joltage requires zero presses", func(t *testing.T) {
		got, err := solveDay10Part2(context.Background(), "[....] (0,1) (2,3) {0,0,0,0}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("single counter", func(t *testing.T) {
		got, err := solveDay10Part2(context.Background(), "[.] (0) {5}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "5" {
			t.Fatalf("got %q, want %q", got, "5")
		}
	})

	t.Run("duplicate buttons and duplicate indices within button", func(t *testing.T) {
		got, err := solveDay10Part2(context.Background(), "[..] (0,1,0) (0,1) (1) {2,5}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "5" {
			t.Fatalf("got %q, want %q", got, "5")
		}
	})

	t.Run("unique solution with f == 0", func(t *testing.T) {
		// x0 + x1 = 4, x1 + x2 = 5, x2 = 2 => x2=2, x1=3, x0=1 => sum=6
		got, err := solveDay10Part2(context.Background(), "[...] (0) (0,1) (1,2) {4,5,2}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "6" {
			t.Fatalf("got %q, want %q", got, "6")
		}
	})

	t.Run("single free variable f == 1 with positive, negative, and fractional slopes", func(t *testing.T) {
		// Positive slope: b0=(0), b1=(1), b2=(0,1), target {3,4} -> x2=3, x0=0, x1=1 -> 4
		got, err := solveDay10Part2(context.Background(), "[..] (0) (1) (0,1) {3,4}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "4" {
			t.Fatalf("got %q, want %q", got, "4")
		}

		// Fractional RREF requiring integrality alignment (2*x0 + x1 = 3, x0 + x1 = 2? Using (0,1), (0,2), (1,2), (0,1,2))
		// Equations: x0+x1+x3=3, x0+x2+x3=3, x1+x2+x3=3 -> with x3 free: x0=x1=x2=(3-x3)/2, so x3 must be odd.
		// Total = 3*(3-x3)/2 + x3 = 4.5 - 0.5*x3 -> minimized at largest odd x3 <= 3, i.e., x3=3 -> total=3.
		got, err = solveDay10Part2(context.Background(), "[...] (0,1) (0,2) (1,2) (0,1,2) {3,3,3}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3" {
			t.Fatalf("got %q, want %q", got, "3")
		}
	})

	t.Run("multiple free variables with integrality gap and integer infeasibility", func(t *testing.T) {
		// 4 counters, 6 buttons:
		// b0=(0,1), b1=(1,2), b2=(0,2), b3=(3), b4=(0,1,2,3), b5=(0,3)
		// target {2,2,2,2} -> LP could try fractional combinations, integer min is 3: b0+b1+b2? (2,2,2,0) + 2*b3 = 5, or 2*b4 = 2!
		got, err := solveDay10Part2(context.Background(), "[....] (0,1) (1,2) (0,2) (3) (0,1,2,3) (0,3) {2,2,2,2}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2" {
			t.Fatalf("got %q, want %q", got, "2")
		}

		// Rational-feasible (0.5, 0.5, 0.5) for {1,1,1} with (0,1) (1,2) (0,2) + extra free variable (3) for {1,1,1,1}:
		// f >= 0, still integer infeasible!
		if _, err := solveDay10Part2(context.Background(), "[....] (0,1) (1,2) (0,2) (3) (3) {1,1,1,1}\n"); err == nil {
			t.Fatalf("expected error for integer-infeasible machine, got nil")
		}

		// Multi-free-variable with genuine integrality gap >= 1:
		// (0,1) (1,2) (0,2) (0,1,3) (2,3) {3,3,3,2}
		// Notice x3+x4=2. Try x3=1, x4=1 => remaining on {0,1,2} is {2,2,2} => (0,1)+(1,2)+(0,2) = 3 => total 5.
		// LP relaxation: x0=x1=x2=1/2? Wait: x0+x1+x2 = (sum012)/2; with x3+x4=2, remaining sum is 9 - (2*x3 + x4) = 7 - x3.
		// LP can set x3=2,x4=0 => rem={1,1,3} => x0=0,x1=1,x2=1? No, x0+x2=1,x0+x1=1,x1+x2=3 -> x1=1.5,x2=1.5,x0=-0.5 infeasible.
		// Let's cross-check directly with bruteForceDay10Part2:
		input := "[....] (0,1) (1,2) (0,2) (0,1,3) (2,3) {3,3,3,2}\n"
		machines, err := parseDay10Machines(context.Background(), input)
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		want, ok := bruteForceDay10Part2(machines[0].joltages, machines[0].buttonIndices)
		if !ok {
			t.Fatalf("expected solvable machine")
		}
		gotInt, err := minDay10Part2Presses(context.Background(), machines[0])
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gotInt != want {
			t.Fatalf("got %d, want %d", gotInt, want)
		}
	})

	t.Run("large target joltages scale cleanly", func(t *testing.T) {
		got, err := solveDay10Part2(context.Background(), "[...] (0,1) (1,2) (0,2) {100000000000,150000000000,50000000000}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// x0+x2=100e9, x0+x1=150e9, x1+x2=50e9 => x0=100e9, x1=50e9, x2=0 => sum=150e9
		if got != "150000000000" {
			t.Fatalf("got %q, want %q", got, "150000000000")
		}
	})

	t.Run("mixed line endings and whitespace", func(t *testing.T) {
		input := "\r\n  [.##.]   (3) (1,3) (2) (2,3) (0,2) (0,1)  {3,5,4,7} \r\n\r" +
			"\t[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}\t\r" +
			"\n\n  [.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}  \n\n"
		got, err := solveDay10Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "33" {
			t.Fatalf("got %q, want %q", got, "33")
		}
	})

	t.Run("deterministic random cross-check against brute force", func(t *testing.T) {
		rng := rand.New(rand.NewSource(20251002))
		for trial := 0; trial < 50; trial++ {
			numCounters := 2 + rng.Intn(4) // 2..5
			numButtons := 2 + rng.Intn(5)  // 2..6

			var sb strings.Builder
			sb.WriteByte('[')
			for c := 0; c < numCounters; c++ {
				sb.WriteByte('.')
			}
			sb.WriteByte(']')

			for b := 0; b < numButtons; b++ {
				var idxs []string
				for c := 0; c < numCounters; c++ {
					if rng.Intn(2) == 1 {
						idxs = append(idxs, fmt.Sprintf("%d", c))
					}
				}
				if len(idxs) == 0 {
					idxs = append(idxs, fmt.Sprintf("%d", rng.Intn(numCounters)))
				}
				sb.WriteString(" (")
				sb.WriteString(strings.Join(idxs, ","))
				sb.WriteByte(')')
			}

			joltStrs := make([]string, numCounters)
			for c := 0; c < numCounters; c++ {
				joltStrs[c] = fmt.Sprintf("%d", rng.Intn(8))
			}
			sb.WriteString(" {")
			sb.WriteString(strings.Join(joltStrs, ","))
			sb.WriteString("}\n")

			machines, err := parseDay10Machines(context.Background(), sb.String())
			if err != nil {
				t.Fatalf("trial %d parse error: %v (input=%q)", trial, err, sb.String())
			}
			want, solvable := bruteForceDay10Part2(machines[0].joltages, machines[0].buttonIndices)
			got, err := minDay10Part2Presses(context.Background(), machines[0])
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

	t.Run("realistic scale synthetic stress test", func(t *testing.T) {
		rng := rand.New(rand.NewSource(2025100299))
		for trial := 0; trial < 150; trial++ {
			numCounters := 6 + rng.Intn(5) // 6..10
			numButtons := 8 + rng.Intn(7)  // 8..14

			buttons := make([][]int, numButtons)
			trueX := make([]int64, numButtons)
			var trueSum int64
			targets := make([]int64, numCounters)

			for b := 0; b < numButtons; b++ {
				var btn []int
				for c := 0; c < numCounters; c++ {
					if rng.Intn(3) == 0 {
						btn = append(btn, c)
					}
				}
				if len(btn) == 0 {
					btn = append(btn, rng.Intn(numCounters))
				}
				buttons[b] = btn
				x := int64(rng.Intn(25))
				trueX[b] = x
				trueSum += x
				for _, c := range btn {
					targets[c] += x
				}
			}

			var sb strings.Builder
			sb.WriteByte('[')
			for c := 0; c < numCounters; c++ {
				sb.WriteByte('.')
			}
			sb.WriteByte(']')
			for _, btn := range buttons {
				sb.WriteString(" (")
				for i, c := range btn {
					if i > 0 {
						sb.WriteByte(',')
					}
					sb.WriteString(fmt.Sprintf("%d", c))
				}
				sb.WriteByte(')')
			}
			sb.WriteString(" {")
			for c, v := range targets {
				if c > 0 {
					sb.WriteByte(',')
				}
				sb.WriteString(fmt.Sprintf("%d", v))
			}
			sb.WriteString("}\n")

			machines, err := parseDay10Machines(context.Background(), sb.String())
			if err != nil {
				t.Fatalf("trial %d parse error: %v", trial, err)
			}
			got, err := minDay10Part2Presses(context.Background(), machines[0])
			if err != nil {
				t.Fatalf("trial %d unexpected error: %v", trial, err)
			}
			if got > trueSum || got < 0 {
				t.Fatalf("trial %d got %d, expected in [0, %d]", trial, got, trueSum)
			}
		}
	})
}

func TestSolveDay10Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty string", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n "},
		{name: "missing joltage specification", input: "[#.#] (0,1) (1,2)\n"},
		{name: "empty joltage specification", input: "[#.] (0) {}\n"},
		{name: "negative joltage", input: "[#.] (0) {-1,2}\n"},
		{name: "non-integer joltage", input: "[#.] (0) {1,a}\n"},
		{name: "trailing comma in joltage", input: "[#.] (0) {1,}\n"},
		{name: "button index out of joltage range", input: "[.##] (2) {1,1}\n"},
		{name: "uncovered nonzero counter", input: "[..] (0) {1,2}\n"},
		{name: "inconsistent linear equations", input: "[..] (0,1) {1,2}\n"},
		{name: "rational-feasible but integer-infeasible", input: "[...] (0,1) (1,2) (0,2) {1,1,1}\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay10Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay10Part2CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay10Part2(ctx, day10SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay10Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 10, 2) to be registered")
	}

	got, err := fn(context.Background(), day10SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "33" {
		t.Fatalf("got %q, want %q", got, "33")
	}
}
