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
