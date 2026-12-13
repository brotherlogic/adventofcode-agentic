package y2022

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day13SampleInput = `[1,1,3,1,1]
[1,1,5,1,1]

[[1],[2,3,4]]
[[1],4]

[9]
[[8,7,6]]

[[4,4],4,4]
[[4,4],4,4,4]

[7,7,7,7]
[7,7,7]

[]
[3]

[[[]]]
[[]]

[1,[2,[3,[4,[5,6,7]]]],8,9]
[1,[2,[3,[4,[5,6,0]]]],8,9]`

func TestDay13Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 13, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 13, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part1Sample(t *testing.T) {
	got, err := solveDay13Part1(context.Background(), day13SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "13" {
		t.Fatalf("got %q, want %q", got, "13")
	}
}

func TestDay13ComparePairs(t *testing.T) {
	cases := []struct {
		name  string
		left  string
		right string
		want  int
	}{
		{
			name:  "sample pair 1",
			left:  "[1,1,3,1,1]",
			right: "[1,1,5,1,1]",
			want:  -1,
		},
		{
			name:  "sample pair 2",
			left:  "[[1],[2,3,4]]",
			right: "[[1],4]",
			want:  -1,
		},
		{
			name:  "sample pair 3",
			left:  "[9]",
			right: "[[8,7,6]]",
			want:  1,
		},
		{
			name:  "sample pair 4",
			left:  "[[4,4],4,4]",
			right: "[[4,4],4,4,4]",
			want:  -1,
		},
		{
			name:  "sample pair 5",
			left:  "[7,7,7,7]",
			right: "[7,7,7]",
			want:  1,
		},
		{
			name:  "sample pair 6",
			left:  "[]",
			right: "[3]",
			want:  -1,
		},
		{
			name:  "sample pair 7",
			left:  "[[[]]]",
			right: "[[]]",
			want:  1,
		},
		{
			name:  "sample pair 8",
			left:  "[1,[2,[3,[4,[5,6,7]]]],8,9]",
			right: "[1,[2,[3,[4,[5,6,0]]]],8,9]",
			want:  1,
		},
		{
			name:  "equal packets",
			left:  "[1,[2,3],[]]",
			right: "[1,[2,3],[]]",
			want:  0,
		},
		{
			name:  "multi-digit numeric order 10 vs 2",
			left:  "[10]",
			right: "[2]",
			want:  1,
		},
		{
			name:  "multi-digit numeric order 2 vs 10",
			left:  "[2]",
			right: "[10]",
			want:  -1,
		},
		{
			name:  "deep nested empty lists left shorter",
			left:  "[[[]]]",
			right: "[[[[]]]]",
			want:  -1,
		},
		{
			name:  "mixed int vs nested empty list",
			left:  "[0]",
			right: "[[]]",
			want:  1,
		},
		{
			name:  "mixed nested empty list vs int",
			left:  "[[]]",
			right: "[0]",
			want:  -1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			left, err := parseDay13Packet(tc.left)
			if err != nil {
				t.Fatalf("parse left %q: %v", tc.left, err)
			}
			right, err := parseDay13Packet(tc.right)
			if err != nil {
				t.Fatalf("parse right %q: %v", tc.right, err)
			}
			got := compareDay13Packets(left, right)
			if got != tc.want {
				t.Fatalf("compare(%s, %s) = %d, want %d", tc.left, tc.right, got, tc.want)
			}
		})
	}
}

func TestDay13Part1EdgeCases(t *testing.T) {
	t.Run("CRLF and leading/trailing/multiple blank lines", func(t *testing.T) {
		input := "\r\n\r\n" + strings.ReplaceAll(strings.ReplaceAll(day13SampleInput, "\n\n", "\n\n\n"), "\n", "\r\n") + "\r\n\r\n"
		got, err := solveDay13Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "13" {
			t.Fatalf("got %q, want %q", got, "13")
		}
	})

	t.Run("multi-digit integers", func(t *testing.T) {
		input := "[10]\n[2]\n\n[2]\n[10]"
		got, err := solveDay13Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2" {
			t.Fatalf("got %q, want %q", got, "2")
		}
	})

	t.Run("equal pair not counted", func(t *testing.T) {
		got, err := solveDay13Part1(context.Background(), "[1,2]\n[1,2]")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay13Part1(ctx, day13SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})

	errorCases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "   \n\t\n",
		},
		{
			name:  "odd incomplete pair",
			input: "[1,2]",
		},
		{
			name:  "three line block",
			input: "[1]\n[2]\n[3]",
		},
		{
			name:  "unclosed bracket",
			input: "[1,2\n[1,2]",
		},
		{
			name:  "trailing characters",
			input: "[1]x\n[1]",
		},
		{
			name:  "non-list root",
			input: "5\n[5]",
		},
		{
			name:  "trailing comma",
			input: "[1,]\n[1]",
		},
		{
			name:  "leading comma",
			input: "[,1]\n[1]",
		},
		{
			name:  "invalid token",
			input: "[a]\n[1]",
		},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay13Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay13Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 13, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 13, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part2Sample(t *testing.T) {
	got, err := solveDay13Part2(context.Background(), day13SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "140" {
		t.Fatalf("got %q, want %q", got, "140")
	}
}

func TestDay13Part2EdgeCases(t *testing.T) {
	t.Run("CRLF and leading/trailing/multiple blank lines", func(t *testing.T) {
		input := "\r\n\r\n" + strings.ReplaceAll(strings.ReplaceAll(day13SampleInput, "\n\n", "\n\n\n"), "\n", "\r\n") + "\r\n\r\n"
		got, err := solveDay13Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "140" {
			t.Fatalf("got %q, want %q", got, "140")
		}
	})

	t.Run("no blank lines between packets", func(t *testing.T) {
		input := strings.ReplaceAll(day13SampleInput, "\n\n", "\n")
		got, err := solveDay13Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "140" {
			t.Fatalf("got %q, want %q", got, "140")
		}
	})

	boundaryCases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single packet before both dividers",
			input: "[1]",
			want:  "6",
		},
		{
			name:  "single packet between dividers",
			input: "[4]",
			want:  "3",
		},
		{
			name:  "single packet after both dividers with multi-digit int",
			input: "[10]",
			want:  "2",
		},
	}

	for _, tc := range boundaryCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay13Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay13Part2(ctx, day13SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})

	errorCases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "   \n\t\n",
		},
		{
			name:  "unclosed bracket",
			input: "[1,2",
		},
		{
			name:  "trailing characters",
			input: "[1]x",
		},
		{
			name:  "non-list root",
			input: "5",
		},
		{
			name:  "trailing comma",
			input: "[1,]",
		},
		{
			name:  "invalid token",
			input: "[a]",
		},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay13Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
