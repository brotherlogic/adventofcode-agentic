package y2023

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day08SampleInput1 = "" +
	"RL\n" +
	"\n" +
	"AAA = (BBB, CCC)\n" +
	"BBB = (DDD, EEE)\n" +
	"CCC = (ZZZ, GGG)\n" +
	"DDD = (DDD, DDD)\n" +
	"EEE = (EEE, EEE)\n" +
	"GGG = (GGG, GGG)\n" +
	"ZZZ = (ZZZ, ZZZ)\n"

const day08SampleInput2 = "" +
	"LLR\n" +
	"\n" +
	"AAA = (BBB, BBB)\n" +
	"BBB = (AAA, ZZZ)\n" +
	"ZZZ = (ZZZ, ZZZ)\n"

func TestDay08Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 8, 1) solver to be registered")
	}
}

func TestSolveDay08Part1Samples(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample 1",
			input: day08SampleInput1,
			want:  "2",
		},
		{
			name:  "sample 2",
			input: day08SampleInput2,
			want:  "6",
		},
		{
			name:  "crlf blank lines and extra spaces sample 1",
			input: "\r\n   \r\n" + strings.ReplaceAll(strings.ReplaceAll(day08SampleInput1, "=", " = "), "\n", "\r\n\r\n") + "\r\n",
			want:  "2",
		},
		{
			name: "crlf blank lines and extra spaces sample 2",
			input: "\r\nLLR\r\n\r\n" +
				"  AAA   =  ( BBB ,  BBB ) \r\n" +
				"  BBB   =  ( AAA ,  ZZZ ) \r\n" +
				"  ZZZ   =  ( ZZZ ,  ZZZ ) \r\n\r\n",
			want: "6",
		},
		{
			name: "alphanumeric node labels",
			input: "LR\n\n" +
				"AAA = (11A, 22B)\n" +
				"11A = (ZZZ, ZZZ)\n" +
				"22B = (AAA, AAA)\n" +
				"ZZZ = (ZZZ, ZZZ)\n",
			want: "2",
		},
		{
			name: "multi-cycle wrapping and sink ZZZ",
			input: "LR\n\n" +
				"AAA = (AAA, ZZZ)\n",
			want: "2",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay08Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay08Part1Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n"},
		{name: "invalid instruction char", input: "LRX\n\nAAA = (ZZZ, ZZZ)\nZZZ = (ZZZ, ZZZ)\n"},
		{name: "missing node section", input: "RL\n\n"},
		{name: "missing equals", input: "RL\n\nAAA (ZZZ, ZZZ)\n"},
		{name: "extra equals", input: "RL\n\nAAA = (ZZZ, = ZZZ)\n"},
		{name: "missing parens", input: "RL\n\nAAA = ZZZ, ZZZ\n"},
		{name: "missing comma", input: "RL\n\nAAA = (ZZZ ZZZ)\n"},
		{name: "extra comma", input: "RL\n\nAAA = (ZZZ, ZZZ, ZZZ)\n"},
		{name: "empty node name", input: "RL\n\n = (ZZZ, ZZZ)\n"},
		{name: "empty left name", input: "RL\n\nAAA = (, ZZZ)\n"},
		{name: "empty right name", input: "RL\n\nAAA = (ZZZ, )\n"},
		{name: "whitespace in node name", input: "RL\n\nAA A = (ZZZ, ZZZ)\n"},
		{name: "whitespace in left name", input: "RL\n\nAAA = (ZZ Z, ZZZ)\n"},
		{name: "whitespace in right name", input: "RL\n\nAAA = (ZZZ, ZZ Z)\n"},
		{name: "duplicate node definition", input: "RL\n\nAAA = (BBB, BBB)\nAAA = (ZZZ, ZZZ)\nZZZ = (ZZZ, ZZZ)\n"},
		{name: "missing start node AAA", input: "RL\n\nBBB = (ZZZ, ZZZ)\nZZZ = (ZZZ, ZZZ)\n"},
		{name: "missing target node ZZZ", input: "RL\n\nAAA = (BBB, BBB)\nBBB = (AAA, AAA)\n"},
		{
			name: "unreachable ZZZ disconnected component cycle",
			input: "RL\n\n" +
				"AAA = (BBB, BBB)\n" +
				"BBB = (AAA, AAA)\n" +
				"ZZZ = (ZZZ, ZZZ)\n",
		},
		{
			name: "undefined target node traversed during walk",
			input: "L\n\n" +
				"AAA = (MISSING, ZZZ)\n" +
				"ZZZ = (ZZZ, ZZZ)\n",
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay08Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay08Part1(ctx, day08SampleInput1)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}

const day08Part2SampleInput = "" +
	"LR\n" +
	"\n" +
	"11A = (11B, XXX)\n" +
	"11B = (XXX, 11Z)\n" +
	"11Z = (11B, XXX)\n" +
	"22A = (22B, XXX)\n" +
	"22B = (22C, 22C)\n" +
	"22C = (22Z, 22Z)\n" +
	"22Z = (22B, 22B)\n" +
	"XXX = (XXX, XXX)\n"

func TestDay08Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 8, 2) solver to be registered")
	}
}

func bruteForceDay08Part2(t *testing.T, input string, maxSteps int) string {
	t.Helper()
	net, err := parseDay08Network(context.Background(), input)
	if err != nil {
		t.Fatalf("bruteForce parse failed: %v", err)
	}
	var cur []int
	isZ := make([]bool, len(net.nodes))
	for i, n := range net.nodes {
		if strings.HasSuffix(n.name, "A") {
			cur = append(cur, i)
		}
		if strings.HasSuffix(n.name, "Z") {
			isZ[i] = true
		}
	}
	if len(cur) == 0 {
		t.Fatalf("bruteForce found no A nodes")
	}
	for step := 1; step <= maxSteps; step++ {
		instr := net.instructions[(step-1)%len(net.instructions)]
		allZ := true
		for i := range cur {
			if instr == 'L' {
				cur[i] = net.leftID[cur[i]]
			} else {
				cur[i] = net.rightID[cur[i]]
			}
			if !isZ[cur[i]] {
				allZ = false
			}
		}
		if allZ {
			return fmt.Sprintf("%d", step)
		}
	}
	t.Fatalf("bruteForce did not reach all Z within %d steps", maxSteps)
	return ""
}

func buildDay08GhostGraph(ghostIdx int, tailLen, cycleLen int, zOffsets []int) string {
	// Builds a single-instruction-looping ("L") component for one ghost:
	// tail nodes: G<idx>_0A -> G<idx>_1 -> ... -> G<idx>_(tailLen-1) -> cycle_0
	// cycle nodes: cycle_0 -> cycle_1 -> ... -> cycle_(cycleLen-1) -> cycle_0
	// Note: step 0 is the start node. If tailLen == 0, start node is cycle_0 (named ...A).
	zSet := make(map[int]bool, len(zOffsets))
	for _, off := range zOffsets {
		zSet[off] = true
	}
	nodeName := func(step int) string {
		if step == 0 {
			return fmt.Sprintf("G%dN0A", ghostIdx)
		}
		if zSet[step] {
			return fmt.Sprintf("G%dN%dZ", ghostIdx, step)
		}
		return fmt.Sprintf("G%dN%dX", ghostIdx, step)
	}
	var sb strings.Builder
	total := tailLen + cycleLen
	for i := 0; i < total; i++ {
		next := i + 1
		if next == total {
			next = tailLen
		}
		curName := nodeName(i)
		nextName := nodeName(next)
		fmt.Fprintf(&sb, "%s = (%s, %s)\n", curName, nextName, nextName)
	}
	return sb.String()
}

func TestSolveDay08Part2Samples(t *testing.T) {
	multiZNonCoprimeInput := "L\n\n" +
		buildDay08GhostGraph(1, 0, 6, []int{1, 4}) +
		buildDay08GhostGraph(2, 0, 4, []int{2, 3})

	preTailCRTInput := "L\n\n" +
		buildDay08GhostGraph(1, 2, 4, []int{5}) +
		buildDay08GhostGraph(2, 3, 5, []int{7})

	largePrimeInput := "L\n\n" +
		buildDay08GhostGraph(1, 0, 101, []int{100}) +
		buildDay08GhostGraph(2, 0, 103, []int{102}) +
		buildDay08GhostGraph(3, 0, 107, []int{106}) +
		buildDay08GhostGraph(4, 0, 109, []int{108}) +
		buildDay08GhostGraph(5, 0, 113, []int{112}) +
		buildDay08GhostGraph(6, 0, 127, []int{126})

	cases := []struct {
		name       string
		input      string
		want       string
		bruteLimit int
	}{
		{
			name:  "official part 2 sample",
			input: day08Part2SampleInput,
			want:  "6",
		},
		{
			name: "crlf blank lines and extra spaces sample",
			input: "\r\n  \r\n" +
				strings.ReplaceAll(strings.ReplaceAll(day08Part2SampleInput, "=", " = "), "\n", "\r\n\r\n") +
				"\r\n",
			want: "6",
		},
		{
			name: "single ghost wrapping instructions",
			input: "LR\n\n" +
				"11A = (11A, 11Z)\n" +
				"11Z = (11Z, 11Z)\n",
			want:       "2",
			bruteLimit: 10,
		},
		{
			name: "simultaneous hit in pre-cycle region",
			input: "L\n\n" +
				"11A = (11B, 11B)\n" +
				"11B = (11Z, 11Z)\n" +
				"11Z = (11C, 11C)\n" +
				"11C = (11D, 11D)\n" +
				"11D = (11C, 11C)\n" +
				"22A = (22B, 22B)\n" +
				"22B = (22Z, 22Z)\n" +
				"22Z = (22A, 22A)\n",
			want:       "2",
			bruteLimit: 20,
		},
		{
			name:       "non-zero pre-cycle tails with non-zero CRT remainders",
			input:      preTailCRTInput,
			want:       "17",
			bruteLimit: 100,
		},
		{
			name:       "multiple Z hits per cycle with non-coprime cycle lengths",
			input:      multiZNonCoprimeInput,
			want:       "7",
			bruteLimit: 100,
		},
		{
			name:  "large multi-ghost coprime cycles (> 1e12)",
			input: largePrimeInput,
			want:  "1741209542338",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.bruteLimit > 0 {
				bf := bruteForceDay08Part2(t, tc.input, tc.bruteLimit)
				if bf != tc.want {
					t.Fatalf("bruteForce mismatch: got %q, want %q", bf, tc.want)
				}
			}
			got, err := solveDay08Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay08Part2Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n"},
		{name: "invalid instruction char", input: "LRX\n\n11A = (11Z, 11Z)\n11Z = (11Z, 11Z)\n"},
		{name: "malformed node line", input: "LR\n\n11A = (11Z\n"},
		{name: "no start nodes ending with A", input: "LR\n\n11B = (11Z, 11Z)\n11Z = (11Z, 11Z)\n"},
		{
			name: "ghost trapped in non-Z cycle",
			input: "L\n\n" +
				"11A = (11Z, 11Z)\n" +
				"11Z = (11Z, 11Z)\n" +
				"22A = (22B, 22B)\n" +
				"22B = (22A, 22A)\n",
		},
		{
			name: "incompatible Z parities",
			input: "L\n\n" +
				buildDay08GhostGraph(1, 0, 2, []int{1}) +
				buildDay08GhostGraph(2, 0, 2, []int{2}),
		},
		{
			name: "pre-cycle only Z never matched by other ghost",
			input: "L\n\n" +
				"11A = (11Z, 11Z)\n" +
				"11Z = (11B, 11B)\n" +
				"11B = (11B, 11B)\n" +
				"22A = (22B, 22B)\n" +
				"22B = (22Z, 22Z)\n" +
				"22Z = (22Z, 22Z)\n",
		},
		{
			name: "undefined target node during walk",
			input: "L\n\n" +
				"11A = (MISSING, 11Z)\n" +
				"11Z = (11Z, 11Z)\n",
		},
		{
			name: "synthetic ZZZ sink referenced in part 2",
			input: "L\n\n" +
				"11A = (ZZZ, ZZZ)\n",
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay08Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay08Part2(ctx, day08Part2SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}
