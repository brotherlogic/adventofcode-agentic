package y2023

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day20Sample1 = "" +
	"broadcaster -> a, b, c\n" +
	"%a -> b\n" +
	"%b -> c\n" +
	"%c -> inv\n" +
	"&inv -> a\n"

const day20Sample2 = "" +
	"broadcaster -> a\n" +
	"%a -> inv, con\n" +
	"&inv -> b\n" +
	"%b -> con\n" +
	"&con -> output\n"

func TestDay20Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 20, 1) solver to be registered")
	}
}

func TestSolveDay20Part1SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample 1",
			input: day20Sample1,
			want:  "32000000",
		},
		{
			name:  "official sample 2",
			input: day20Sample2,
			want:  "11687500",
		},
		{
			name: "crlf and blank lines on sample 1",
			input: "\r\n\r\n" +
				strings.ReplaceAll(day20Sample1, "\n", "\r\n\r\n") +
				"\r\n",
			want: "32000000",
		},
		{
			name: "crlf and blank lines on sample 2",
			input: "\r\n" +
				strings.ReplaceAll(day20Sample2, "\n", "\r\n") +
				"\r\n\r\n",
			want: "11687500",
		},
		{
			name:  "broadcaster to untyped sink only",
			input: "broadcaster -> out\n",
			want:  "0",
		},
		{
			name: "single flip-flop toggle",
			input: "" +
				"broadcaster -> a\n" +
				"%a -> out\n",
			want: "1250000",
		},
		{
			name: "fifo ordering and flip-flop ignores high pulse",
			input: "" +
				"broadcaster -> a, b\n" +
				"%a -> b\n" +
				"%b -> out\n",
			want: "5312500",
		},
		{
			name: "conjunction with broadcaster as one of multiple inputs",
			input: "" +
				"broadcaster -> a, con\n" +
				"%a -> con\n" +
				"&con -> out\n",
			want: "8750000",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay20Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay20Part1 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("solveDay20Part1 = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSimulateDay20Part1StepCounts(t *testing.T) {
	want := []struct {
		presses int
		low     int64
		high    int64
	}{
		{presses: 1, low: 4, high: 4},
		{presses: 2, low: 8, high: 6},
		{presses: 3, low: 13, high: 9},
		{presses: 4, low: 17, high: 11},
	}

	for _, tc := range want {
		net, err := parseDay20Input(context.Background(), day20Sample2)
		if err != nil {
			t.Fatalf("parseDay20Input unexpected error: %v", err)
		}
		low, high, err := simulateDay20Part1(context.Background(), net, tc.presses)
		if err != nil {
			t.Fatalf("simulateDay20Part1(%d) unexpected error: %v", tc.presses, err)
		}
		if low != tc.low || high != tc.high {
			t.Fatalf("presses=%d: got (%d, %d), want (%d, %d)", tc.presses, low, high, tc.low, tc.high)
		}
	}
}

func TestSolveDay20Part1Errors(t *testing.T) {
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
			input: "   \n\t\r\n  ",
		},
		{
			name:  "missing broadcaster",
			input: "%a -> b\n&b -> out\n",
		},
		{
			name:  "missing arrow",
			input: "broadcaster a\n",
		},
		{
			name:  "extra arrow in rhs",
			input: "broadcaster -> a -> b\n",
		},
		{
			name: "duplicate module names with different prefixes",
			input: "" +
				"broadcaster -> a\n" +
				"%a -> out\n" +
				"&a -> out\n",
		},
		{
			name: "duplicate broadcaster",
			input: "" +
				"broadcaster -> a\n" +
				"broadcaster -> b\n",
		},
		{
			name: "invalid untyped lhs module",
			input: "" +
				"broadcaster -> a\n" +
				"a -> out\n",
		},
		{
			name: "empty module name after flip-flop prefix",
			input: "" +
				"broadcaster -> a\n" +
				"% -> a\n",
		},
		{
			name: "empty module name after conjunction prefix",
			input: "" +
				"broadcaster -> a\n" +
				"& -> a\n",
		},
		{
			name:  "empty destination list",
			input: "broadcaster ->   \n",
		},
		{
			name:  "trailing comma in destinations",
			input: "broadcaster -> a,\n%a -> out\n",
		},
		{
			name:  "whitespace inside module name",
			input: "broadcaster -> a\n%a b -> out\n",
		},
		{
			name:  "whitespace inside destination name",
			input: "broadcaster -> a b\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay20Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay20Part1(ctx, day20Sample1)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func buildDay20BinaryCounterNetwork(bits int, thresholds []int) string {
	var sb strings.Builder

	broadcasterDests := make([]string, len(thresholds))
	finalName := "final"
	for i := range thresholds {
		broadcasterDests[i] = fmt.Sprintf("c%d_b0", i)
	}
	fmt.Fprintf(&sb, "broadcaster -> %s\n", strings.Join(broadcasterDests, ", "))

	for i, threshold := range thresholds {
		conName := fmt.Sprintf("c%d_con", i)
		invName := fmt.Sprintf("c%d_inv", i)
		conDests := []string{invName, fmt.Sprintf("c%d_b0", i)}

		for k := 0; k < bits; k++ {
			bName := fmt.Sprintf("c%d_b%d", i, k)
			var dests []string
			if k+1 < bits {
				dests = append(dests, fmt.Sprintf("c%d_b%d", i, k+1))
			}
			if (threshold>>k)&1 == 1 {
				dests = append(dests, conName)
			} else {
				conDests = append(conDests, bName)
			}
			fmt.Fprintf(&sb, "%%%s -> %s\n", bName, strings.Join(dests, ", "))
		}

		fmt.Fprintf(&sb, "&%s -> %s\n", conName, strings.Join(conDests, ", "))
		fmt.Fprintf(&sb, "&%s -> %s\n", invName, finalName)
	}

	fmt.Fprintf(&sb, "&%s -> rx\n", finalName)
	return sb.String()
}

func bruteForceDay20Part2(t *testing.T, input string, limit int) int {
	t.Helper()
	net, err := parseDay20Input(context.Background(), input)
	if err != nil {
		t.Fatalf("parseDay20Input unexpected error: %v", err)
	}

	rxID := -1
	for i, mod := range net.modules {
		if mod.name == "rx" {
			rxID = i
			break
		}
	}
	if rxID < 0 {
		t.Fatalf("rx module not found")
	}

	var queue []day20Pulse
	for press := 1; press <= limit; press++ {
		queue = append(queue[:0], day20Pulse{
			from: -1,
			to:   net.broadcasterID,
			high: false,
		})
		for head := 0; head < len(queue); head++ {
			pulse := queue[head]
			if pulse.to == rxID && !pulse.high {
				return press
			}
			mod := &net.modules[pulse.to]
			var outHigh bool
			var send bool
			switch mod.kind {
			case day20Broadcaster:
				outHigh = pulse.high
				send = true
			case day20FlipFlop:
				if !pulse.high {
					mod.flipOn = !mod.flipOn
					outHigh = mod.flipOn
					send = true
				}
			case day20Conjunction:
				prev := mod.memory[pulse.from]
				if prev != pulse.high {
					mod.memory[pulse.from] = pulse.high
					if pulse.high {
						mod.highCount++
					} else {
						mod.highCount--
					}
				}
				outHigh = mod.highCount != len(mod.memory)
				send = true
			}
			if !send {
				continue
			}
			for _, d := range mod.dests {
				queue = append(queue, day20Pulse{
					from: pulse.to,
					to:   d,
					high: outHigh,
				})
			}
		}
	}
	t.Fatalf("bruteForceDay20Part2 exceeded limit %d", limit)
	return 0
}

func TestDay20Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 20, 2) solver to be registered")
	}
}

func TestSolveDay20Part2SamplesAndCounterNetworks(t *testing.T) {
	smallCoprime := buildDay20BinaryCounterNetwork(4, []int{11, 13})
	smallNonCoprime := buildDay20BinaryCounterNetwork(4, []int{9, 15})
	smallEqual := buildDay20BinaryCounterNetwork(4, []int{9, 9})
	doubleInverted := strings.ReplaceAll(
		buildDay20BinaryCounterNetwork(3, []int{5, 7}),
		"&final -> rx\n",
		"&final -> inv1\n&inv1 -> inv2\n&inv2 -> rx\n",
	)
	largeCoprime := buildDay20BinaryCounterNetwork(12, []int{3761, 3889, 3947, 4019})
	largeNonCoprime := buildDay20BinaryCounterNetwork(12, []int{3765, 3885, 3945, 4005})

	cases := []struct {
		name           string
		input          string
		want           string
		bruteForceCap  int
	}{
		{
			name:          "direct low pulse from broadcaster",
			input:         "broadcaster -> rx\n",
			want:          "1",
			bruteForceCap: 10,
		},
		{
			name:          "single flip-flop to rx",
			input:         "broadcaster -> a\n%a -> rx\n",
			want:          "2",
			bruteForceCap: 10,
		},
		{
			name:          "single-input conjunction inverter to rx",
			input:         "broadcaster -> a\n%a -> inv\n&inv -> rx\n",
			want:          "1",
			bruteForceCap: 10,
		},
		{
			name:          "double-inverted multi-input conjunction",
			input:         doubleInverted,
			want:          "35",
			bruteForceCap: 100,
		},
		{
			name:          "small coprime binary counters",
			input:         smallCoprime,
			want:          "143",
			bruteForceCap: 500,
		},
		{
			name:          "small non-coprime binary counters",
			input:         smallNonCoprime,
			want:          "45",
			bruteForceCap: 500,
		},
		{
			name:          "equal period binary counters",
			input:         smallEqual,
			want:          "9",
			bruteForceCap: 100,
		},
		{
			name:          "multi-press-high flip-flop counter",
			input:         "broadcaster -> a, c\n%a -> b\n%b -> final\n%c -> final\n&final -> rx\n",
			want:          "3",
			bruteForceCap: 50,
		},
		{
			name:          "crlf and blank lines formatting",
			input:         "\r\n\r\n" + strings.ReplaceAll(smallNonCoprime, "\n", "\r\n\r\n") + "\r\n",
			want:          "45",
			bruteForceCap: 500,
		},
		{
			name:  "large 4-counter 12-bit coprime network",
			input: largeCoprime,
			want:  "232020527141297",
		},
		{
			name:  "large 4-counter 12-bit non-coprime network",
			input: largeNonCoprime,
			want:  "68474954835",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.bruteForceCap > 0 {
				bf := bruteForceDay20Part2(t, tc.input, tc.bruteForceCap)
				if fmt.Sprintf("%d", bf) != tc.want {
					t.Fatalf("bruteForce = %d, want %s", bf, tc.want)
				}
			}

			got, err := solveDay20Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay20Part2 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("solveDay20Part2 = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay20Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "missing broadcaster",
			input: "%a -> rx\n",
		},
		{
			name:  "invalid syntax",
			input: "broadcaster rx\n",
		},
		{
			name:  "missing rx in sample 1",
			input: day20Sample1,
		},
		{
			name:  "missing rx in sample 2",
			input: day20Sample2,
		},
		{
			name:  "rx defined with no incoming edges",
			input: "broadcaster -> a\n%rx -> a\n",
		},
		{
			name:  "rx never receives low pulse from inverter",
			input: "broadcaster -> inv\n&inv -> rx\n",
		},
		{
			name:  "rx never receives low pulse due to broadcaster low input",
			input: "broadcaster -> final, a\n%a -> final\n&final -> rx\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay20Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay20Part2(ctx, buildDay20BinaryCounterNetwork(3, []int{5, 7}))
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
