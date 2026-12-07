package y2015

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay20Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 20, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 20, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay20Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 20, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "min_1", input: "1", want: "1"},
		{name: "house_1_exact", input: "10", want: "1"},
		{name: "house_2_min", input: "11", want: "2"},
		{name: "house_2_exact", input: "30", want: "2"},
		{name: "house_3_min", input: "31", want: "3"},
		{name: "house_3_exact", input: "40", want: "3"},
		{name: "house_4_min", input: "41", want: "4"},
		{name: "house_4_beats_5", input: "60", want: "4"},
		{name: "house_4_exact", input: "70", want: "4"},
		{name: "house_6_min", input: "71", want: "6"},
		{name: "house_6_beats_7", input: "80", want: "6"},
		{name: "house_6_exact", input: "120", want: "6"},
		{name: "house_8_min", input: "121", want: "8"},
		{name: "house_8_beats_9", input: "130", want: "8"},
		{name: "house_8_exact", input: "150", want: "8"},
		{name: "house_10_min", input: "151", want: "10"},
		{name: "whitespace_and_crlf", input: "  \r\n 150 \t\n", want: "8"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func referenceDay20LowestHouse(targetPresents int64) int64 {
	targetSum := (targetPresents-1)/10 + 1
	sums := make([]int64, targetSum+1)
	for elf := int64(1); elf <= targetSum; elf++ {
		for house := elf; house <= targetSum; house += elf {
			sums[house] += elf
		}
	}
	for house := int64(1); house <= targetSum; house++ {
		if sums[house] >= targetSum {
			return house
		}
	}
	return targetSum
}

func TestDay20Part1CrossCheckAndLargeTargets(t *testing.T) {
	// Verify exact divisor-sum thresholds for houses 1..9:
	// 10, 30, 40, 70, 60, 120, 80, 150, 130.
	firstNine := []int64{10, 30, 40, 70, 60, 120, 80, 150, 130}
	var bestSoFar int64
	for idx, presents := range firstNine {
		house := int64(idx + 1)
		if presents > bestSoFar {
			got, err := findLowestDay20HousePart1(context.Background(), presents)
			if err != nil {
				t.Fatalf("house %d (%d presents): unexpected error: %v", house, presents, err)
			}
			if got != house {
				t.Fatalf("target %d: got %d, want %d", presents, got, house)
			}
			bestSoFar = presents
		}
	}

	// Cross-check segmented sieve against a full direct sieve across block boundaries.
	targets := []int64{
		1000,
		50000,
		655360,     // targetSum == day20BlockSize (65536)
		655361,     // targetSum == day20BlockSize + 1
		2500000,    // answer > day20BlockSize
		30000000,   // AoC-scale target
	}
	for _, target := range targets {
		want := referenceDay20LowestHouse(target)
		got, err := findLowestDay20HousePart1(context.Background(), target)
		if err != nil {
			t.Fatalf("target %d: unexpected error: %v", target, err)
		}
		if got != want {
			t.Fatalf("target %d: got %d, want %d", target, got, want)
		}

		// Also verify end-to-end string solver.
		strGot, err := solveDay20Part1(context.Background(), strconv.FormatInt(target, 10))
		if err != nil {
			t.Fatalf("solveDay20Part1(%d): unexpected error: %v", target, err)
		}
		if strGot != strconv.FormatInt(want, 10) {
			t.Fatalf("solveDay20Part1(%d): got %q, want %d", target, strGot, want)
		}
	}

	// Verify exact block boundary targetSum == day20BlockSize and day20BlockSize+1
	// where the answer itself is near the block boundary.
	exactBoundaryTarget := day20BlockSize * 10
	wantBoundary := referenceDay20LowestHouse(exactBoundaryTarget)
	gotBoundary, err := findLowestDay20HousePart1(context.Background(), exactBoundaryTarget)
	if err != nil {
		t.Fatalf("exactBoundaryTarget: unexpected error: %v", err)
	}
	if gotBoundary != wantBoundary {
		t.Fatalf("exactBoundaryTarget: got %d, want %d", gotBoundary, wantBoundary)
	}
}

func TestDay20Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 20, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "zero", input: "0"},
		{name: "negative", input: "-10"},
		{name: "non_numeric", input: "abc"},
		{name: "trailing_text", input: "150 presents"},
		{name: "float", input: "150.0"},
		{name: "multiple_lines", input: "100\n200\n"},
		{name: "int64_overflow", input: "99999999999999999999999999999"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay20Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 20, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, "150")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func directDivisorSum(n int64) int64 {
	var sum int64
	for d := int64(1); d <= n/d; d++ {
		if n%d == 0 {
			sum += d
			if q := n / d; q != d {
				sum += q
			}
		}
	}
	return sum
}

func TestDay20Part1SmallBoundaryAndDirectVerification(t *testing.T) {
	// Exercise small targetSum values 1..4 where hi < 4 and hi == 4 so the d >= 2 loop
	// executes 0 or 1 iterations.
	smallCases := []struct {
		input string
		want  string
	}{
		{input: "1", want: "1"},
		{input: "10", want: "1"},
		{input: "11", want: "2"},
		{input: "20", want: "2"},
		{input: "30", want: "2"},
		{input: "31", want: "3"},
		{input: "40", want: "3"},
		{input: "41", want: "4"},
		{input: "70", want: "4"},
	}
	for _, tc := range smallCases {
		got, err := solveDay20Part1(context.Background(), tc.input)
		if err != nil {
			t.Fatalf("solveDay20Part1(%q): unexpected error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Fatalf("solveDay20Part1(%q): got %q, want %q", tc.input, got, tc.want)
		}
	}

	for _, target := range []int64{34_000_000, 36_000_000} {
		got, err := findLowestDay20HousePart1(context.Background(), target)
		if err != nil {
			t.Fatalf("findLowestDay20HousePart1(%d): unexpected error: %v", target, err)
		}
		if presents := 10 * directDivisorSum(got); presents < target {
			t.Fatalf("target %d: house %d only gets %d presents", target, got, presents)
		}
		want := referenceDay20LowestHouse(target)
		if got != want {
			t.Fatalf("target %d: got %d, want %d", target, got, want)
		}
	}
}
