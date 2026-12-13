package y2023

import (
	"context"
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day09SampleInput = "" +
	"0 3 6 9 12 15\n" +
	"1 3 6 10 15 21\n" +
	"10 13 16 21 30 45\n"

func TestDay09Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 9, 1) solver to be registered")
	}
}

func TestSolveDay09Part1Samples(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "full sample",
			input: day09SampleInput,
			want:  "114",
		},
		{
			name:  "sample history 1",
			input: "0 3 6 9 12 15\n",
			want:  "18",
		},
		{
			name:  "sample history 2",
			input: "1 3 6 10 15 21\n",
			want:  "28",
		},
		{
			name:  "sample history 3",
			input: "10 13 16 21 30 45\n",
			want:  "68",
		},
		{
			name: "crlf blank lines and extra spaces",
			input: "\r\n   \r\n" +
				"  0   3\t6  9  12  15  \r\n\r\n" +
				"1\t3 6 10 15 21\r\n" +
				"  10 13 16 21 30 45\r\n\r\n",
			want: "114",
		},
		{
			name:  "decreasing into negative",
			input: "10 7 4 1\n",
			want:  "-2",
		},
		{
			name:  "negative to positive",
			input: "-5 -3 -1 1\n",
			want:  "3",
		},
		{
			name:  "negated sample history 3",
			input: "-10 -13 -16 -21 -30 -45\n",
			want:  "-68",
		},
		{
			name:  "mixed histories summing to negative",
			input: "10 7 4 1\n-10 -13 -16 -21 -30 -45\n",
			want:  "-70",
		},
		{
			name:  "mixed histories canceling to zero",
			input: "10 13 16 21 30 45\n-10 -13 -16 -21 -30 -45\n",
			want:  "0",
		},
		{
			name:  "constant sequence",
			input: "5 5 5 5\n",
			want:  "5",
		},
		{
			name:  "all zero sequence",
			input: "0 0 0 0\n",
			want:  "0",
		},
		{
			name:  "single element non-zero",
			input: "7\n",
			want:  "7",
		},
		{
			name:  "single element zero",
			input: "0\n",
			want:  "0",
		},
		{
			name:  "two element sequence",
			input: "1 4\n",
			want:  "7",
		},
		{
			name: "large int64 values",
			input: fmt.Sprintf(
				"%d %d %d\n",
				int64(math.MaxInt32)*1000,
				int64(math.MaxInt32)*2000,
				int64(math.MaxInt32)*3000,
			),
			want: fmt.Sprintf("%d", int64(math.MaxInt32)*4000),
		},
	}

	for _, tc := range cases {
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

func TestSolveDay09Part1Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n"},
		{name: "invalid token", input: "1 2 foo 4\n"},
		{name: "parse overflow", input: "999999999999999999999999999\n"},
		{
			name:  "difference overflow",
			input: fmt.Sprintf("%d %d\n", math.MinInt64, math.MaxInt64),
		},
		{
			name:  "extrapolation overflow positive",
			input: fmt.Sprintf("0 %d\n", math.MaxInt64),
		},
		{
			name:  "extrapolation overflow negative",
			input: fmt.Sprintf("0 %d\n", math.MinInt64),
		},
		{
			name:  "summation overflow positive",
			input: fmt.Sprintf("%d %d\n1 1\n", math.MaxInt64, math.MaxInt64),
		},
		{
			name:  "summation overflow negative",
			input: fmt.Sprintf("%d %d\n-1 -1\n", math.MinInt64, math.MinInt64),
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay09Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay09Part1(ctx, day09SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}

func TestDay09Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 9, 2) solver to be registered")
	}
}

func TestSolveDay09Part2Samples(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "full sample",
			input: day09SampleInput,
			want:  "2",
		},
		{
			name:  "sample history 1",
			input: "0 3 6 9 12 15\n",
			want:  "-3",
		},
		{
			name:  "sample history 2",
			input: "1 3 6 10 15 21\n",
			want:  "0",
		},
		{
			name:  "sample history 3",
			input: "10 13 16 21 30 45\n",
			want:  "5",
		},
		{
			name: "crlf blank lines and extra spaces",
			input: "\r\n   \r\n" +
				"  0   3\t6  9  12  15  \r\n\r\n" +
				"1\t3 6 10 15 21\r\n" +
				"  10 13 16 21 30 45\r\n\r\n",
			want: "2",
		},
		{
			name:  "decreasing into negative",
			input: "10 7 4 1\n",
			want:  "13",
		},
		{
			name:  "negative to positive",
			input: "-5 -3 -1 1\n",
			want:  "-7",
		},
		{
			name:  "negated sample history 3",
			input: "-10 -13 -16 -21 -30 -45\n",
			want:  "-5",
		},
		{
			name:  "mixed histories summing to negative",
			input: "-10 -13 -16 -21 -30 -45\n0 3 6 9 12 15\n",
			want:  "-8",
		},
		{
			name:  "mixed histories canceling to zero",
			input: "10 13 16 21 30 45\n-10 -13 -16 -21 -30 -45\n",
			want:  "0",
		},
		{
			name:  "constant sequence",
			input: "5 5 5 5\n",
			want:  "5",
		},
		{
			name:  "all zero sequence",
			input: "0 0 0 0\n",
			want:  "0",
		},
		{
			name:  "single element non-zero",
			input: "7\n",
			want:  "7",
		},
		{
			name:  "single element zero",
			input: "0\n",
			want:  "0",
		},
		{
			name:  "two element sequence",
			input: "1 4\n",
			want:  "-2",
		},
		{
			name: "large int64 values",
			input: fmt.Sprintf(
				"%d %d %d\n",
				int64(math.MaxInt32)*2000,
				int64(math.MaxInt32)*3000,
				int64(math.MaxInt32)*4000,
			),
			want: fmt.Sprintf("%d", int64(math.MaxInt32)*1000),
		},
	}

	for _, tc := range cases {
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

func TestSolveDay09Part2Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n"},
		{name: "invalid token", input: "1 2 foo 4\n"},
		{name: "parse overflow", input: "999999999999999999999999999\n"},
		{
			name:  "difference overflow",
			input: fmt.Sprintf("%d %d\n", math.MinInt64, math.MaxInt64),
		},
		{
			name:  "extrapolation overflow positive",
			input: fmt.Sprintf("%d 0\n", math.MaxInt64),
		},
		{
			name:  "extrapolation overflow negative",
			input: fmt.Sprintf("%d 0\n", math.MinInt64+1),
		},
		{
			name:  "summation overflow positive",
			input: fmt.Sprintf("%d %d\n1 1\n", math.MaxInt64, math.MaxInt64),
		},
		{
			name:  "summation overflow negative",
			input: fmt.Sprintf("%d %d\n-1 -1\n", math.MinInt64, math.MinInt64),
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay09Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay09Part2(ctx, day09SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}
