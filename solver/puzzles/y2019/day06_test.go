package y2019

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day06SampleInput = `COM)B
B)C
C)D
D)E
E)F
B)G
G)H
D)I
E)J
J)K
K)L
`

func TestDay06Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 6, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 6, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestSolveDay06Part1Sample(t *testing.T) {
	got, err := solveDay06Part1(context.Background(), day06SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "42" {
		t.Fatalf("got %q, want %q", got, "42")
	}
}

func TestSolveDay06Part1Variations(t *testing.T) {
	// Build reversed sample input
	sampleLines := strings.Split(strings.TrimSpace(day06SampleInput), "\n")
	slices.Reverse(sampleLines)
	reversedSample := strings.Join(sampleLines, "\n")

	// Build deep chain of 5000 edges (depths 1..5000, sum = 5000*5001/2 = 12502500)
	var deepBuilder strings.Builder
	prev := "COM"
	for i := 1; i <= 5000; i++ {
		next := fmt.Sprintf("OBJ%d", i)
		fmt.Fprintf(&deepBuilder, "%s)%s\n", prev, next)
		prev = next
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single_orbit", input: "COM)A\n", want: "1"},
		{name: "linear_chain", input: "COM)A\nA)B\nB)C\nC)D\n", want: "10"},
		{name: "star_graph", input: "COM)A\nCOM)B\nCOM)C\n", want: "3"},
		{name: "reversed_sample", input: reversedSample, want: "42"},
		{name: "crlf_blank_lines_whitespace", input: "  COM)B \r\n\r\n B)C  \n", want: "3"},
		{name: "alphanumeric_names", input: "COM)1A2\n1A2)XYZ\n", want: "3"},
		{name: "deep_chain_5000", input: deepBuilder.String(), want: "12502500"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay06Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay06Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n "},
		{name: "missing_delimiter", input: "COMB"},
		{name: "extra_delimiter", input: "COM)B)C"},
		{name: "empty_center", input: ")B"},
		{name: "empty_orbiter", input: "COM)"},
		{name: "duplicate_orbiter_different_parent", input: "COM)B\nA)B"},
		{name: "duplicate_identical_line", input: "COM)B\nCOM)B"},
		{name: "self_orbit", input: "A)A"},
		{name: "multi_node_cycle", input: "A)B\nB)C\nC)A"},
		{name: "detached_cycle", input: "COM)X\nA)B\nB)A"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay06Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay06Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay06Part1(ctx, day06SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
