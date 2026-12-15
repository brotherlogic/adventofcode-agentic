package y2025

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day08SampleInput = `162,817,812
57,618,57
906,360,560
592,479,940
352,342,300
466,668,158
542,29,236
431,825,988
739,650,466
52,470,668
216,146,977
819,987,18
117,168,530
805,96,715
346,949,466
970,615,88
941,993,340
862,61,35
984,92,344
425,690,689
`

func day08SyntheticDefaultInput() string {
	var sb strings.Builder
	// Cluster A: 46 points (1035 intra-cluster pairs, max dist^2 = 2025).
	for x := 0; x < 46; x++ {
		fmt.Fprintf(&sb, "%d,0,0\n", x)
	}
	// Cluster B: 3 points (3 intra-cluster pairs, max dist^2 = 4).
	for x := 10000; x <= 10002; x++ {
		fmt.Fprintf(&sb, "%d,0,0\n", x)
	}
	// Cluster C: 2 points (1 intra-cluster pair, dist^2 = 1).
	fmt.Fprintf(&sb, "20000,0,0\n20001,0,0\n")
	// Cluster D: 1 isolated point.
	fmt.Fprintf(&sb, "30000,0,0\n")
	return sb.String()
}

func TestSolveDay08Part1Sample(t *testing.T) {
	got, err := solveDay08Part1WithConnections(context.Background(), day08SampleInput, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

func TestSolveDay08Part1WhitespaceAndLineEndings(t *testing.T) {
	input := "\r\n  162, 817, 812  \r\n\r" +
		"\t57,618,57\t\r\n" +
		"906,360,560\r" +
		"  592,479,940\n\n" +
		"352,342,300\r\n" +
		"466,668,158\r\n" +
		"542,29,236\n" +
		"431,825,988\r" +
		"739,650,466\r\n" +
		"52,470,668\n" +
		"216,146,977\r\n" +
		"819,987,18\r\n" +
		"117,168,530\n" +
		"805,96,715\r\n" +
		"346,949,466\r\n" +
		"970,615,88\n" +
		"941,993,340\r\n" +
		"862,61,35\r\n" +
		"984,92,344\r\n" +
		"  425,690,689  \n\n"

	got, err := solveDay08Part1WithConnections(context.Background(), input, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

func TestSolveDay08Part1EdgeCases(t *testing.T) {
	t.Run("zero connections", func(t *testing.T) {
		input := "0,0,0\n1,0,0\n2,0,0\n3,0,0\n4,0,0\n"
		got, err := solveDay08Part1WithConnections(context.Background(), input, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1" {
			t.Fatalf("got %q, want %q", got, "1")
		}
	})

	t.Run("redundant pair still counts toward K", func(t *testing.T) {
		input := "0,0,0\n1,0,0\n0,1,0\n100,0,0\n200,0,0\n"
		got, err := solveDay08Part1WithConnections(context.Background(), input, 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3" {
			t.Fatalf("got %q, want %q", got, "3")
		}
	})

	t.Run("negative and large coordinates", func(t *testing.T) {
		input := "-1000000,-1000000,-1000000\n" +
			"-1000001,-1000000,-1000000\n" +
			"1000000,1000000,1000000\n" +
			"1000001,1000000,1000000\n" +
			"1000000,1000002,1000000\n" +
			"0,0,0\n"
		got, err := solveDay08Part1WithConnections(context.Background(), input, 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "6" {
			t.Fatalf("got %q, want %q", got, "6")
		}
	})

	t.Run("default 1000 connections on synthetic multi-cluster input", func(t *testing.T) {
		got, err := solveDay08Part1(context.Background(), day08SyntheticDefaultInput())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "276" {
			t.Fatalf("got %q, want %q", got, "276")
		}
	})
}

func TestSolveDay08Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		connections int
	}{
		{
			name:        "empty string",
			input:       "",
			connections: 10,
		},
		{
			name:        "whitespace only",
			input:       "  \n\t\r\n ",
			connections: 10,
		},
		{
			name:        "too few fields",
			input:       "1,2\n3,4,5\n6,7,8\n",
			connections: 1,
		},
		{
			name:        "too many fields",
			input:       "1,2,3,4\n5,6,7\n8,9,10\n",
			connections: 1,
		},
		{
			name:        "non-integer coordinate",
			input:       "1,abc,3\n4,5,6\n7,8,9\n",
			connections: 1,
		},
		{
			name:        "negative connections",
			input:       "0,0,0\n1,0,0\n2,0,0\n",
			connections: -1,
		},
		{
			name:        "fewer than 3 boxes",
			input:       "0,0,0\n1,0,0\n",
			connections: 1,
		},
		{
			name:        "too few circuits remaining after connecting",
			input:       "0,0,0\n1,0,0\n2,0,0\n3,0,0\n",
			connections: 6,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay08Part1WithConnections(context.Background(), tc.input, tc.connections); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay08Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay08Part1WithConnections(ctx, day08SampleInput, 10); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay08Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 8, 1) to be registered")
	}

	got, err := fn(context.Background(), day08SyntheticDefaultInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "276" {
		t.Fatalf("got %q, want %q", got, "276")
	}
}

func TestSolveDay08Part2Sample(t *testing.T) {
	got, err := solveDay08Part2(context.Background(), day08SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "25272" {
		t.Fatalf("got %q, want %q", got, "25272")
	}
}

func TestSolveDay08Part2EdgeCases(t *testing.T) {
	t.Run("two junction boxes", func(t *testing.T) {
		input := "12,34,56\n78,90,12\n"
		got, err := solveDay08Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "936" {
			t.Fatalf("got %q, want %q", got, "936")
		}
	})

	t.Run("equidistant tie breaking", func(t *testing.T) {
		// Equilateral triangle in 3D: (10,0,0), (0,10,0), (0,0,10) all have dist^2 = 200.
		// Sorted pairs by (dist2, i, j): (0,1), (0,2), (1,2).
		// Kruskal's connects (0,1) then (0,2); all 3 are in one circuit.
		// Last connected pair is (0,2) with X coords 10 and 0 -> product 0.
		// If we shift X coordinates by +5: (15,0,0), (5,10,0), (5,0,10):
		// Last connected pair (0,2) has X product 15 * 5 = 75.
		input := "15,0,0\n5,10,0\n5,0,10\n"
		got, err := solveDay08Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "75" {
			t.Fatalf("got %q, want %q", got, "75")
		}
	})

	t.Run("negative coordinates", func(t *testing.T) {
		input := "-20,0,0\n-19,0,0\n50,0,0\n"
		got, err := solveDay08Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "-950" {
			t.Fatalf("got %q, want %q", got, "-950")
		}
	})
}

func TestSolveDay08Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "single junction box",
			input: "10,20,30\n",
		},
		{
			name:  "malformed coordinate",
			input: "10,20,30\n40,bad,60\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay08Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay08Part2CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay08Part2(ctx, day08SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay08Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 8, 2) to be registered")
	}

	got, err := fn(context.Background(), day08SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "25272" {
		t.Fatalf("got %q, want %q", got, "25272")
	}
}
