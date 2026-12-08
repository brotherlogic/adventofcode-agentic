package y2016

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay19Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 19, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 19, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part1SampleAndSmallCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample_five", input: "5", want: "3"},
		{name: "sample_five_whitespace", input: " 5 \n", want: "3"},
		{name: "one", input: "1", want: "1"},
		{name: "two", input: "2", want: "1"},
		{name: "three", input: "3", want: "3"},
		{name: "four", input: "4", want: "1"},
		{name: "six", input: "6", want: "5"},
		{name: "seven", input: "7", want: "7"},
		{name: "eight", input: "8", want: "1"},
		{name: "nine", input: "9", want: "3"},
		{name: "sixteen", input: "16", want: "1"},
		{name: "seventeen", input: "17", want: "3"},
		{name: "hundred", input: "100", want: "73"},
		{name: "power_of_two_large", input: "4194304", want: "1"},
		{name: "power_of_two_minus_one_large", input: "4194303", want: "4194303"},
		{name: "max_int64", input: "9223372036854775807", want: strconv.FormatInt(math.MaxInt64, 10)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay19Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func simulateDay19Part1(n int) int {
	next := make([]int, n+1)
	for i := 1; i < n; i++ {
		next[i] = i + 1
	}
	next[n] = 1

	cur := 1
	for next[cur] != cur {
		eliminated := next[cur]
		next[cur] = next[eliminated]
		cur = next[cur]
	}
	return cur
}

func TestDay19Part1MatchesSimulation(t *testing.T) {
	for n := 1; n <= 256; n++ {
		want := int64(simulateDay19Part1(n))
		got := josephusPart1(int64(n))
		if got != want {
			t.Fatalf("n=%d: josephusPart1=%d, simulation=%d", n, got, want)
		}
	}
}

func TestDay19Part1Errors(t *testing.T) {
	t.Run("invalid_inputs", func(t *testing.T) {
		inputs := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace_only", input: "   \n\t "},
			{name: "zero", input: "0"},
			{name: "negative", input: "-5"},
			{name: "non_integer", input: "abc"},
			{name: "multi_token", input: "5 6"},
		}

		for _, tc := range inputs {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := solveDay19Part1(context.Background(), tc.input); err == nil {
					t.Fatalf("expected error for input %q, got nil", tc.input)
				}
			})
		}
	})

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay19Part1(ctx, "5")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestDay19Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 19, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 19, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part2SampleAndSmallCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample_five", input: "5", want: "2"},
		{name: "sample_five_whitespace", input: " 5 \n", want: "2"},
		{name: "one", input: "1", want: "1"},
		{name: "two", input: "2", want: "1"},
		{name: "three", input: "3", want: "3"},
		{name: "four", input: "4", want: "1"},
		{name: "six", input: "6", want: "3"},
		{name: "seven", input: "7", want: "5"},
		{name: "eight", input: "8", want: "7"},
		{name: "nine", input: "9", want: "9"},
		{name: "ten", input: "10", want: "1"},
		{name: "twenty_seven", input: "27", want: "27"},
		{name: "twenty_eight", input: "28", want: "1"},
		{name: "eighty_one", input: "81", want: "81"},
		{name: "hundred", input: "100", want: "19"},
		{name: "power_of_three_large", input: "59049", want: "59049"},
		{name: "power_of_three_plus_one_large", input: "59050", want: "1"},
		{name: "max_int64", input: "9223372036854775807", want: "6289078614652622813"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay19Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func simulateDay19Part2(n int) int {
	elves := make([]int, n)
	for i := range elves {
		elves[i] = i + 1
	}

	idx := 0
	for len(elves) > 1 {
		victim := (idx + len(elves)/2) % len(elves)
		elves = append(elves[:victim], elves[victim+1:]...)
		if victim < idx {
			idx %= len(elves)
		} else {
			idx = (idx + 1) % len(elves)
		}
	}
	return elves[0]
}

func TestDay19Part2MatchesSimulation(t *testing.T) {
	for n := 1; n <= 300; n++ {
		want := int64(simulateDay19Part2(n))
		got := josephusPart2(int64(n))
		if got != want {
			t.Fatalf("n=%d: josephusPart2=%d, simulation=%d", n, got, want)
		}
	}
}

func TestDay19Part2Errors(t *testing.T) {
	t.Run("invalid_inputs", func(t *testing.T) {
		inputs := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace_only", input: "   \n\t "},
			{name: "zero", input: "0"},
			{name: "negative", input: "-5"},
			{name: "non_integer", input: "abc"},
			{name: "multi_token", input: "5 6"},
		}

		for _, tc := range inputs {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := solveDay19Part2(context.Background(), tc.input); err == nil {
					t.Fatalf("expected error for input %q, got nil", tc.input)
				}
			})
		}
	})

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay19Part2(ctx, "5")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
