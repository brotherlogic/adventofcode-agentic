package y2023

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day06SampleInput = "" +
	"Time:      7  15   30\n" +
	"Distance:  9  40  200\n"

func TestDay06Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 6, 1) solver to be registered")
	}
}

func TestSolveDay06Part1Sample(t *testing.T) {
	got, err := solveDay06Part1(context.Background(), day06SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "288" {
		t.Fatalf("got %q, want %q", got, "288")
	}
}

func TestSolveDay06Part1IndividualAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample race 1",
			input: "Time: 7\nDistance: 9\n",
			want:  "4",
		},
		{
			name:  "sample race 2",
			input: "Time: 15\nDistance: 40\n",
			want:  "8",
		},
		{
			name:  "sample race 3",
			input: "Time: 30\nDistance: 200\n",
			want:  "9",
		},
		{
			name:  "tie at peak even time",
			input: "Time: 4\nDistance: 4\n",
			want:  "0",
		},
		{
			name:  "one below peak even time",
			input: "Time: 4\nDistance: 3\n",
			want:  "1",
		},
		{
			name:  "tie at peak odd time",
			input: "Time: 5\nDistance: 6\n",
			want:  "0",
		},
		{
			name:  "one below peak odd time",
			input: "Time: 5\nDistance: 5\n",
			want:  "2",
		},
		{
			name:  "time 2 zero record",
			input: "Time: 2\nDistance: 0\n",
			want:  "1",
		},
		{
			name:  "time 1 zero record",
			input: "Time: 1\nDistance: 0\n",
			want:  "0",
		},
		{
			name:  "time 0 zero record",
			input: "Time: 0\nDistance: 0\n",
			want:  "0",
		},
		{
			name:  "unwinnable race paired with huge race yields zero",
			input: "Time: 1000000000000 4\nDistance: 0 4\n",
			want:  "0",
		},
		{
			name:  "combined sample numbers",
			input: "Time: 71530\nDistance: 940200\n",
			want:  "71503",
		},
		{
			name:  "large time beyond float64 integer precision",
			input: "Time: 100000000000000000\nDistance: 0\n",
			want:  "99999999999999999",
		},
		{
			name:  "max int64 time zero record",
			input: fmt.Sprintf("Time: %d\nDistance: 0\n", int64(math.MaxInt64)),
			want:  strconv.FormatInt(math.MaxInt64-1, 10),
		},
		{
			name:  "crlf tabs and extra blank lines",
			input: "\r\n  Time:\t 7 \t 15 \t 30  \r\n\r\n  Distance:\t 9 \t 40 \t 200 \r\n\r\n",
			want:  "288",
		},
	}

	for _, tc := range cases {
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

func TestDay06CountWaysMatchesBruteForce(t *testing.T) {
	for totalTime := int64(0); totalTime <= 40; totalTime++ {
		maxDist := (totalTime / 2) * (totalTime - totalTime/2)
		for record := int64(0); record <= maxDist+2; record++ {
			var want int64
			for hold := int64(0); hold <= totalTime; hold++ {
				if hold*(totalTime-hold) > record {
					want++
				}
			}
			got := day06CountWays(totalTime, record)
			if got != want {
				t.Fatalf("day06CountWays(%d, %d) = %d, want %d", totalTime, record, got, want)
			}
		}
	}
}

func TestSolveDay06Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "   \n\t\r\n",
		},
		{
			name:  "missing distance line",
			input: "Time: 7 15 30\n",
		},
		{
			name:  "missing time line",
			input: "Distance: 9 40 200\n",
		},
		{
			name:  "swapped headers",
			input: "Distance: 9 40 200\nTime: 7 15 30\n",
		},
		{
			name:  "malformed header",
			input: "Times: 7 15 30\nDistance: 9 40 200\n",
		},
		{
			name:  "extra non-empty line",
			input: "Time: 7 15 30\nDistance: 9 40 200\nExtra: 1 2 3\n",
		},
		{
			name:  "empty value list",
			input: "Time:\nDistance:\n",
		},
		{
			name:  "mismatched counts",
			input: "Time: 7 15 30\nDistance: 9 40\n",
		},
		{
			name:  "negative time",
			input: "Time: -7\nDistance: 9\n",
		},
		{
			name:  "negative distance",
			input: "Time: 7\nDistance: -9\n",
		},
		{
			name:  "non-numeric token",
			input: "Time: 7 abc\nDistance: 9 40\n",
		},
		{
			name:  "parsed int64 overflow",
			input: "Time: 9223372036854775808\nDistance: 0\n",
		},
		{
			name:  "product overflow across huge races",
			input: "Time: 10000000000 10000000000\nDistance: 0 0\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay06Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay06Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay06Part1(ctx, day06SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay06Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 6, 2) solver to be registered")
	}
}

func TestSolveDay06Part2Sample(t *testing.T) {
	got, err := solveDay06Part2(context.Background(), day06SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "71503" {
		t.Fatalf("got %q, want %q", got, "71503")
	}
}

func TestSolveDay06Part2Boundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single token per line",
			input: "Time: 71530\nDistance: 940200\n",
			want:  "71503",
		},
		{
			name:  "crlf tabs and extra blank lines",
			input: "\r\n  Time:\t 7 \t 15 \t 30  \r\n\r\n  Distance:\t 9 \t 40 \t 200 \r\n\r\n",
			want:  "71503",
		},
		{
			name:  "different token counts per line",
			input: "Time: 7 15 30\nDistance: 94 0200\n",
			want:  "71503",
		},
		{
			name:  "leading zeros in split chunks",
			input: "Time: 00 7 15 30\nDistance: 09 40 200\n",
			want:  "71503",
		},
		{
			name:  "tie at peak even time",
			input: "Time: 4\nDistance: 4\n",
			want:  "0",
		},
		{
			name:  "one below peak even time",
			input: "Time: 4\nDistance: 3\n",
			want:  "1",
		},
		{
			name:  "tie at peak odd time",
			input: "Time: 5\nDistance: 6\n",
			want:  "0",
		},
		{
			name:  "one below peak odd time",
			input: "Time: 5\nDistance: 5\n",
			want:  "2",
		},
		{
			name:  "time 2 zero record",
			input: "Time: 2\nDistance: 0\n",
			want:  "1",
		},
		{
			name:  "time 1 zero record",
			input: "Time: 1\nDistance: 0\n",
			want:  "0",
		},
		{
			name:  "time 0 zero record",
			input: "Time: 0\nDistance: 0\n",
			want:  "0",
		},
		{
			name:  "exact 8-digit time and 14-digit distance",
			input: "Time: 10 00 00 00\nDistance: 16 00 00 00 00 00 00\n",
			want:  "5999999",
		},
		{
			name:  "large kerning beyond float64 integer precision",
			input: "Time: 100000 000000 000000\nDistance: 0 0 0\n",
			want:  "99999999999999999",
		},
		{
			name:  "max int64 time split across chunks",
			input: "Time: 922337 203685 4775807\nDistance: 0\n",
			want:  strconv.FormatInt(math.MaxInt64-1, 10),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay06Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay06Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "   \n\t\r\n",
		},
		{
			name:  "missing distance line",
			input: "Time: 7 15 30\n",
		},
		{
			name:  "missing time line",
			input: "Distance: 9 40 200\n",
		},
		{
			name:  "swapped headers",
			input: "Distance: 9 40 200\nTime: 7 15 30\n",
		},
		{
			name:  "malformed header",
			input: "Times: 7 15 30\nDistance: 9 40 200\n",
		},
		{
			name:  "extra non-empty line",
			input: "Time: 7 15 30\nDistance: 9 40 200\nExtra: 1 2 3\n",
		},
		{
			name:  "empty value list",
			input: "Time:\nDistance:\n",
		},
		{
			name:  "negative first token",
			input: "Time: -7 15\nDistance: 9 40\n",
		},
		{
			name:  "negative subsequent token",
			input: "Time: 7 -15\nDistance: 9 40\n",
		},
		{
			name:  "plus-signed token",
			input: "Time: +7 15\nDistance: 9 40\n",
		},
		{
			name:  "non-numeric token",
			input: "Time: 7 abc\nDistance: 9 40\n",
		},
		{
			name:  "concatenated time int64 overflow",
			input: "Time: 922337 203685 4775808\nDistance: 0\n",
		},
		{
			name:  "concatenated distance int64 overflow",
			input: "Time: 10\nDistance: 922337 203685 4775808\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay06Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay06Part2CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay06Part2(ctx, day06SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
