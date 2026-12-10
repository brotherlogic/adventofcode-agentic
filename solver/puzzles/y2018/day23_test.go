package y2018

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day23Sample = `pos=<0,0,0>, r=4
pos=<1,0,0>, r=1
pos=<4,0,0>, r=3
pos=<0,2,0>, r=1
pos=<0,5,0>, r=3
pos=<0,0,3>, r=1
pos=<1,1,1>, r=1
pos=<1,1,2>, r=1
pos=<1,3,1>, r=1
`

func TestDay23Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 23, 1) to be registered")
	}
}

func TestSolveDay23Part1Sample(t *testing.T) {
	got, err := solveDay23Part1(context.Background(), day23Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestSolveDay23Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single nanobot",
			input: "pos=<10,-20,30>, r=0\n",
			want:  "1",
		},
		{
			name: "strongest not first with negative coordinates",
			input: "" +
				"pos=<-10,-10,-10>, r=2\n" +
				"pos=<-2,0,3>, r=1\n" +
				"pos=<-3,1,-1>, r=5\n" +
				"pos=<-3,1,-6>, r=0\n" +
				"pos=<-3,1,-7>, r=0\n",
			want: "2",
		},
		{
			name: "radius zero counts exact coincident bots only",
			input: "" +
				"pos=<5,-5,5>, r=0\n" +
				"pos=<5,-5,5>, r=0\n" +
				"pos=<5,-5,6>, r=0\n",
			want: "2",
		},
		{
			name: "exact distance boundary",
			input: "" +
				"pos=<0,0,0>, r=10\n" +
				"pos=<3,-4,3>, r=1\n" +
				"pos=<3,-4,4>, r=1\n",
			want: "2",
		},
		{
			name: "large int64 coordinates",
			input: "" +
				"pos=<50000000000,-50000000000,50000000000>, r=300000000000\n" +
				"pos=<-50000000000,50000000000,-50000000000>, r=1\n" +
				"pos=<-50000000001,50000000000,-50000000000>, r=1\n",
			want: "2",
		},
		{
			name:  "crlf and extra whitespace",
			input: "\r\n  pos=< 0, 0, 0 >, r= 4 \r\n\r\n\tpos=<4,0,0>, r=3\r\n  pos=<0,5,0>, r=3  \r\n",
			want:  "2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay23Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay23InRangeExtremeInt64(t *testing.T) {
	center := day23Bot{x: math.MaxInt64, y: 0, z: 0, r: math.MaxInt64}
	outOfRange := day23Bot{x: math.MinInt64, y: 0, z: 0, r: 0}
	if day23InRange(center, outOfRange) {
		t.Fatalf("expected MinInt64 vs MaxInt64 to exceed MaxInt64 radius")
	}

	inRange := day23Bot{x: 0, y: 0, z: 0, r: 0}
	if !day23InRange(center, inRange) {
		t.Fatalf("expected distance MaxInt64 to be within MaxInt64 radius")
	}
}

func TestSolveDay23Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay23Part1(ctx, day23Sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestSolveDay23Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n "},
		{name: "malformed line", input: "not a nanobot"},
		{name: "missing radius", input: "pos=<0,0,0>"},
		{name: "wrong coordinate count", input: "pos=<0,0>, r=4"},
		{name: "four coordinates", input: "pos=<0,0,0,0>, r=4"},
		{name: "non-numeric coordinate", input: "pos=<0,a,0>, r=4"},
		{name: "non-numeric radius", input: "pos=<0,0,0>, r=four"},
		{name: "negative radius", input: "pos=<0,0,0>, r=-1"},
		{name: "trailing garbage", input: "pos=<0,0,0>, r=4 extra"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for invalid input %q, got nil", tc.input)
			}
		})
	}
}
