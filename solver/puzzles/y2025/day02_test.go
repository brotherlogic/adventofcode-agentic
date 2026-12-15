package y2025

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day02SampleInput = `11-22,95-115,998-1012,1188511880-1188511890,222220-222224,
1698522-1698528,446443-446449,38593856-38593862,565653-565659,
824824821-824824827,2121212118-2121212124
`

func TestSolveDay02Part1Sample(t *testing.T) {
	got, err := solveDay02Part1(context.Background(), day02SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1227775554" {
		t.Fatalf("got %q, want %q", got, "1227775554")
	}
}

func TestSolveDay02Part1SingleLineSample(t *testing.T) {
	singleLine := strings.ReplaceAll(day02SampleInput, "\n", "") + "\n"
	got, err := solveDay02Part1(context.Background(), singleLine)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1227775554" {
		t.Fatalf("got %q, want %q", got, "1227775554")
	}
}

func TestSolveDay02Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample range 11-22", input: "11-22", want: "33"},
		{name: "sample range 95-115", input: "95-115", want: "99"},
		{name: "sample range 998-1012", input: "998-1012", want: "1010"},
		{name: "sample range 1188511880-1188511890", input: "1188511880-1188511890", want: "1188511885"},
		{name: "sample range 222220-222224", input: "222220-222224", want: "222222"},
		{name: "sample range 1698522-1698528", input: "1698522-1698528", want: "0"},
		{name: "sample range 446443-446449", input: "446443-446449", want: "446446"},
		{name: "sample range 38593856-38593862", input: "38593856-38593862", want: "38593859"},
		{name: "sample range 565653-565659", input: "565653-565659", want: "0"},
		{name: "sample range 824824821-824824827", input: "824824821-824824827", want: "0"},
		{name: "sample range 2121212118-2121212124", input: "2121212118-2121212124", want: "0"},
		{name: "exact single invalid ID", input: "11-11", want: "11"},
		{name: "exact single valid even-digit ID", input: "10-10", want: "0"},
		{name: "exact single odd-digit ID", input: "101-101", want: "0"},
		{name: "zero through ten has no invalid IDs", input: "0-10", want: "0"},
		{name: "cross-digit-length boundary 99-1010", input: "99-1010", want: "1109"},
		{name: "all 1-to-4 digit numbers", input: "1-9999", want: "495900"},
		{name: "overlapping ranges merged without double count", input: "11-22,15-33", want: "66"},
		{name: "duplicate ranges merged without double count", input: "11-22,11-22", want: "33"},
		{name: "crlf and whitespace around commas", input: "\r\n 11-22 , \r\n 95-115 \r\n", want: "132"},
		{name: "very large range beyond uint64", input: "1000000000000000000000-1000000000010000000000", want: "1000000000010000000000"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay02Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay02Part1MatchesBruteForce(t *testing.T) {
	isInvalid := func(n int) bool {
		s := strconv.Itoa(n)
		if len(s)%2 != 0 {
			return false
		}
		half := len(s) / 2
		return s[:half] == s[half:]
	}

	bruteForce := func(ranges [][2]int) int {
		seen := make(map[int]struct{})
		sum := 0
		for _, r := range ranges {
			for n := r[0]; n <= r[1]; n++ {
				if isInvalid(n) {
					if _, ok := seen[n]; !ok {
						seen[n] = struct{}{}
						sum += n
					}
				}
			}
		}
		return sum
	}

	cases := []struct {
		input  string
		ranges [][2]int
	}{
		{input: "0-2500", ranges: [][2]int{{0, 2500}}},
		{input: "990-1020", ranges: [][2]int{{990, 1020}}},
		{input: "9990-10110", ranges: [][2]int{{9990, 10110}}},
		{input: "222200-222250", ranges: [][2]int{{222200, 222250}}},
		{input: "11-22,15-105,99-1012,1000-1200", ranges: [][2]int{{11, 22}, {15, 105}, {99, 1012}, {1000, 1200}}},
	}

	for _, tc := range cases {
		want := strconv.Itoa(bruteForce(tc.ranges))
		got, err := solveDay02Part1(context.Background(), tc.input)
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", tc.input, err)
		}
		if got != want {
			t.Fatalf("for %q: got %q, want %q", tc.input, got, want)
		}
	}
}

func TestSolveDay02Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n "},
		{name: "missing dash", input: "11"},
		{name: "extra dash", input: "11-22-33"},
		{name: "reversed range", input: "22-11"},
		{name: "negative bound", input: "-5-10"},
		{name: "non-numeric bound", input: "11-ab"},
		{name: "empty token between commas", input: "11-22,,33-44"},
		{name: "trailing comma", input: "11-22,"},
		{name: "internal spaces around dash", input: "11 - 22"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay02Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay02Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay02Part1(ctx, day02SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay02Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 2, 1) to be registered")
	}
	got, err := fn(context.Background(), day02SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1227775554" {
		t.Fatalf("got %q, want %q", got, "1227775554")
	}
}
