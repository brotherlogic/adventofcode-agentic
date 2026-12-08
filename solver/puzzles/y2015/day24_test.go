package y2015

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay24Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 24, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 24, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay24Part1SpecExample(t *testing.T) {
	input := "1\n2\n3\n4\n5\n7\n8\n9\n10\n11\n"
	got, err := solveDay24Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("solveDay24Part1 unexpected error: %v", err)
	}
	if got != "99" {
		t.Fatalf("got %q, want %q", got, "99")
	}
}

func TestDay24Part1TieBreakingAndFormatting(t *testing.T) {
	t.Run("equal_size_prefers_smallest_quantum_entanglement", func(t *testing.T) {
		// Weights 1..9 sum to 45 (target 15).
		// Minimal group size is 2: {9, 6} (QE=54) and {8, 7} (QE=56).
		input := "1\n2\n3\n4\n5\n6\n7\n8\n9\n"
		got, err := solveDay24Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "54" {
			t.Fatalf("got %q, want %q", got, "54")
		}
	})

	t.Run("tolerates_crlf_whitespace_and_blank_lines", func(t *testing.T) {
		input := "\r\n 1 \r\n\r\n2\r\n 3\r\n4\r\n5\r\n7\r\n8\r\n9\r\n10\r\n11 \r\n\r\n"
		got, err := solveDay24Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "99" {
			t.Fatalf("got %q, want %q", got, "99")
		}
	})
}

func TestDay24Part1VerifiesRemainingPartition(t *testing.T) {
	// Sum is 39, target is 13.
	// Size-3 subset {1, 5, 7} has QE=35, but leaves {2, 4, 4, 4, 4, 4, 4} (all even),
	// which cannot be partitioned into two groups of odd weight 13.
	// Valid size-3 subset is {2, 4, 7} (QE=56), leaving {1, 4, 4, 4} and {4, 4, 5}.
	input := "1\n2\n4\n4\n4\n4\n4\n4\n5\n7\n"
	got, err := solveDay24Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "56" {
		t.Fatalf("got %q, want %q", got, "56")
	}
}

func TestDay24Part1LargeQuantumEntanglement(t *testing.T) {
	// 9 weights of 10_000_000: total 90_000_000, target 30_000_000.
	// Minimal group size is 3, QE = 10^21 > math.MaxUint64.
	input := "10000000\n10000000\n10000000\n10000000\n10000000\n10000000\n10000000\n10000000\n10000000\n"
	got, err := solveDay24Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "1000000000000000000000"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDay24Part1InvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "non_integer", input: "1\nabc\n2\n"},
		{name: "zero_weight", input: "0\n3\n3\n3\n"},
		{name: "negative_weight", input: "-1\n4\n3\n3\n"},
		{name: "fewer_than_three_packages", input: "3\n3\n"},
		{name: "not_divisible_by_three", input: "1\n2\n4\n"},
		{name: "weight_exceeds_target", input: "1\n1\n4\n"},
		{name: "unpartitionable_weights", input: "2\n2\n2\n3\n3\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay24Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for case %q, got nil", tc.name)
			}
		})
	}
}

func TestDay24Part1CancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay24Part1(ctx, "1\n2\n3\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
