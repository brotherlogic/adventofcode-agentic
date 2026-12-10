package y2018

import (
	"context"
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day25Sample1 = ` 0,0,0,0
 3,0,0,0
 0,3,0,0
 0,0,3,0
 0,0,0,3
 0,0,0,6
 9,0,0,0
12,0,0,0
`

const day25Sample1Merged = ` 0,0,0,0
 3,0,0,0
 0,3,0,0
 0,0,3,0
 0,0,0,3
 0,0,0,6
 6,0,0,0
 9,0,0,0
12,0,0,0
`

const day25Sample2 = `-1,2,2,0
0,0,2,-2
0,0,0,-2
-1,2,0,0
-2,-2,-2,2
3,0,2,-1
-1,3,2,2
-1,0,-1,0
0,2,1,-2
3,0,0,0
`

const day25Sample3 = `1,-1,0,1
2,0,-1,0
3,2,-1,0
0,0,3,1
0,0,-1,-1
2,3,-2,0
-2,2,0,0
2,-2,0,-1
1,-1,0,-1
3,2,0,2
`

const day25Sample4 = `1,-1,-1,-2
-2,-2,0,1
0,2,1,3
-2,3,-2,1
0,2,3,-2
-1,-1,1,-2
0,-2,-1,0
-2,2,3,-1
1,2,2,0
-1,-2,0,-2
`

func TestDay25Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 25, 1) to be registered")
	}

	got, err := fn(context.Background(), day25Sample1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestDay25Part1Samples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample1", input: day25Sample1, want: "2"},
		{name: "sample1_merged_with_bridge", input: day25Sample1Merged, want: "1"},
		{name: "sample2", input: day25Sample2, want: "4"},
		{name: "sample3", input: day25Sample3, want: "3"},
		{name: "sample4", input: day25Sample4, want: "8"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay25Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay25Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_point",
			input: "4,-2,7,1\n",
			want:  "1",
		},
		{
			name:  "duplicate_identical_points",
			input: "1,2,3,4\n1,2,3,4\n1,2,3,4\n",
			want:  "1",
		},
		{
			name:  "chain_spaced_by_distance_3",
			input: "0,0,0,0\n3,0,0,0\n6,0,0,0\n9,0,0,0\n9,1,1,1\n",
			want:  "1",
		},
		{
			name:  "distance_4_disconnected",
			input: "0,0,0,0\n1,1,1,1\n",
			want:  "2",
		},
		{
			name:  "whitespace_blank_lines_and_crlf",
			input: "\r\n  0 , 0 , 0 , 0  \r\n\r\n  1,1,1,0\r\n  10,10,10,10\r\n\r\n",
			want:  "2",
		},
		{
			name: "extreme_int64_no_overflow",
			input: fmt.Sprintf(
				"%d,%d,%d,%d\n%d,%d,%d,%d\n",
				math.MinInt64, math.MinInt64, math.MinInt64, math.MinInt64,
				math.MaxInt64, math.MaxInt64, math.MaxInt64, math.MaxInt64,
			),
			want: "2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay25Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay25Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n"},
		{name: "too_few_coords", input: "1,2,3\n"},
		{name: "too_many_coords", input: "1,2,3,4,5\n"},
		{name: "non_integer_coord", input: "1,2,foo,4\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay25Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for invalid input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay25Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay25Part1(ctx, day25Sample1)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
