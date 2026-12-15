package y2025

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day09SampleInput = `7,1
11,1
11,7
9,7
9,5
2,5
2,3
7,3
`

func TestSolveDay09Part1Sample(t *testing.T) {
	got, err := solveDay09Part1(context.Background(), day09SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "50" {
		t.Fatalf("got %q, want %q", got, "50")
	}
}

func TestSolveDay09Part1ExamplePairs(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "2,5 and 9,7",
			input: "2,5\n9,7\n",
			want:  "24",
		},
		{
			name:  "7,1 and 11,7",
			input: "7,1\n11,7\n",
			want:  "35",
		},
		{
			name:  "7,3 and 2,3",
			input: "7,3\n2,3\n",
			want:  "6",
		},
		{
			name:  "2,5 and 11,1",
			input: "2,5\n11,1\n",
			want:  "50",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay09Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay09Part1WhitespaceAndLineEndings(t *testing.T) {
	input := "\r\n  7, 1  \r\n\r" +
		"\t11,1\t\r\n" +
		"11,7\r" +
		"  9 , 7\n\n" +
		"9,5\r\n" +
		"2, 5\r\n" +
		" 2,3 \n" +
		"  7,3  \n\n"

	got, err := solveDay09Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "50" {
		t.Fatalf("got %q, want %q", got, "50")
	}
}

func TestSolveDay09Part1EdgeCases(t *testing.T) {
	t.Run("thin vertical rectangle", func(t *testing.T) {
		got, err := solveDay09Part1(context.Background(), "5,1\n5,10\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10" {
			t.Fatalf("got %q, want %q", got, "10")
		}
	})

	t.Run("identical coordinates on two lines", func(t *testing.T) {
		got, err := solveDay09Part1(context.Background(), "4,4\n4,4\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1" {
			t.Fatalf("got %q, want %q", got, "1")
		}
	})

	t.Run("negative coordinates", func(t *testing.T) {
		got, err := solveDay09Part1(context.Background(), "-3,-2\n2,4\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "42" {
			t.Fatalf("got %q, want %q", got, "42")
		}
	})

	t.Run("large coordinates exceeding 32-bit area", func(t *testing.T) {
		got, err := solveDay09Part1(context.Background(), "0,0\n100000,100000\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10000200001" {
			t.Fatalf("got %q, want %q", got, "10000200001")
		}
	})

	t.Run("area overflow detection", func(t *testing.T) {
		if _, err := solveDay09Part1(context.Background(), "0,0\n10000000000,10000000000\n"); err == nil {
			t.Fatalf("expected overflow error, got nil")
		}
	})
}

func TestSolveDay09Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "  \n\t\r\n ",
		},
		{
			name:  "single red tile",
			input: "7,1\n",
		},
		{
			name:  "too few fields",
			input: "7\n11,1\n",
		},
		{
			name:  "too many fields",
			input: "7,1,2\n11,1\n",
		},
		{
			name:  "non-integer x",
			input: "abc,1\n11,1\n",
		},
		{
			name:  "non-integer y",
			input: "7,xyz\n11,1\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay09Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay09Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay09Part1(ctx, day09SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay09Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 9, 1) to be registered")
	}

	got, err := fn(context.Background(), day09SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "50" {
		t.Fatalf("got %q, want %q", got, "50")
	}
}

func TestSolveDay09Part2Sample(t *testing.T) {
	got, err := solveDay09Part2(context.Background(), day09SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "24" {
		t.Fatalf("got %q, want %q", got, "24")
	}
}

func TestSolveDay09Part2ShapesAndEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple rectangle",
			input: "0,0\n4,0\n4,3\n0,3\n",
			want:  "20",
		},
		{
			name:  "reversed sample winding order",
			input: "7,3\n2,3\n2,5\n9,5\n9,7\n11,7\n11,1\n7,1\n",
			want:  "24",
		},
		{
			name:  "U-shape rejects rectangle spanning exterior notch",
			input: "0,0\n6,0\n6,4\n4,4\n4,2\n2,2\n2,4\n0,4\n",
			want:  "15",
		},
		{
			name:  "pinched cavity with adjacent parallel walls",
			input: "0,0\n10,0\n10,10\n6,10\n6,8\n8,8\n8,2\n2,2\n2,8\n5,8\n5,10\n0,10\n",
			want:  "27",
		},
		{
			name:  "thin horizontal two-point loop",
			input: "2,3\n7,3\n",
			want:  "6",
		},
		{
			name:  "thin vertical two-point loop",
			input: "5,1\n5,10\n",
			want:  "10",
		},
		{
			name:  "identical two points",
			input: "4,4\n4,4\n",
			want:  "1",
		},
		{
			name:  "collinear intermediate red tile on edge",
			input: "0,0\n5,0\n10,0\n10,4\n0,4\n",
			want:  "55",
		},
		{
			name:  "negative coordinates",
			input: "-5,-5\n-1,-5\n-1,-2\n-5,-2\n",
			want:  "20",
		},
		{
			name:  "large coordinates exceeding 32-bit area",
			input: "0,0\n100000,0\n100000,100000\n0,100000\n",
			want:  "10000200001",
		},
		{
			name: "whitespace and mixed line endings",
			input: "\r\n  7, 1  \r\n\r" +
				"\t11,1\t\r\n" +
				"11,7\r" +
				"  9 , 7\n\n" +
				"9,5\r\n" +
				"2, 5\r\n" +
				" 2,3 \n" +
				"  7,3  \n\n",
			want: "24",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay09Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay09Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "  \n\t\r\n ",
		},
		{
			name:  "single red tile",
			input: "7,1\n",
		},
		{
			name:  "too few fields",
			input: "7\n11,1\n",
		},
		{
			name:  "non-axis-aligned two points",
			input: "0,0\n2,2\n",
		},
		{
			name:  "non-axis-aligned closing edge",
			input: "0,0\n2,0\n3,2\n0,2\n",
		},
		{
			name:  "area overflow detection",
			input: "0,0\n10000000000,0\n10000000000,10000000000\n0,10000000000\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay09Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay09Part2CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay09Part2(ctx, day09SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay09Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 9, 2) to be registered")
	}

	got, err := fn(context.Background(), day09SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "24" {
		t.Fatalf("got %q, want %q", got, "24")
	}
}
