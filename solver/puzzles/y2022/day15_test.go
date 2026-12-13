package y2022

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day15SampleInput = `Sensor at x=2, y=18: closest beacon is at x=-2, y=15
Sensor at x=9, y=16: closest beacon is at x=10, y=16
Sensor at x=13, y=2: closest beacon is at x=15, y=3
Sensor at x=12, y=14: closest beacon is at x=10, y=16
Sensor at x=10, y=20: closest beacon is at x=10, y=16
Sensor at x=14, y=17: closest beacon is at x=10, y=16
Sensor at x=8, y=7: closest beacon is at x=2, y=10
Sensor at x=2, y=0: closest beacon is at x=2, y=10
Sensor at x=0, y=11: closest beacon is at x=2, y=10
Sensor at x=20, y=14: closest beacon is at x=25, y=17
Sensor at x=17, y=20: closest beacon is at x=21, y=22
Sensor at x=16, y=7: closest beacon is at x=15, y=3
Sensor at x=14, y=3: closest beacon is at x=15, y=3
Sensor at x=20, y=1: closest beacon is at x=15, y=3`

func TestDay15Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 15, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 15, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part1Sample(t *testing.T) {
	got, err := solveDay15Part1AtRow(context.Background(), day15SampleInput, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "26" {
		t.Fatalf("got %q, want %q", got, "26")
	}
}

func TestDay15Part1DefaultTargetRow(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single sensor covering default row",
			input: "Sensor at x=0, y=2000000: closest beacon is at x=0, y=2000005",
			want:  "11",
		},
		{
			name: "overlapping sensors with beacon on default row",
			input: strings.Join([]string{
				"Sensor at x=0, y=2000000: closest beacon is at x=3, y=2000000",
				"Sensor at x=4, y=2000002: closest beacon is at x=4, y=2000006",
			}, "\n"),
			want: "9",
		},
		{
			name:  "no sensor reaches default row",
			input: "Sensor at x=0, y=0: closest beacon is at x=10, y=0",
			want:  "0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay15Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay15Part1EdgeCases(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		targetY int64
		want    string
	}{
		{
			name:    "CRLF line endings and blank lines",
			input:   "\r\n" + strings.ReplaceAll(day15SampleInput, "\n", "\r\n\r\n") + "\r\n",
			targetY: 10,
			want:    "26",
		},
		{
			name: "disjoint intervals on target row",
			input: strings.Join([]string{
				"Sensor at x=0, y=10: closest beacon is at x=0, y=12",
				"Sensor at x=10, y=8: closest beacon is at x=10, y=11",
			}, "\n"),
			targetY: 10,
			want:    "8",
		},
		{
			name: "overlapping and adjacent intervals",
			input: strings.Join([]string{
				"Sensor at x=0, y=10: closest beacon is at x=0, y=12",
				"Sensor at x=4, y=10: closest beacon is at x=4, y=11",
				"Sensor at x=6, y=9: closest beacon is at x=6, y=12",
			}, "\n"),
			targetY: 10,
			want:    "11",
		},
		{
			name: "multiple sensors sharing same beacon on target row",
			input: strings.Join([]string{
				"Sensor at x=0, y=10: closest beacon is at x=2, y=10",
				"Sensor at x=4, y=10: closest beacon is at x=2, y=10",
			}, "\n"),
			targetY: 10,
			want:    "8",
		},
		{
			name: "two distinct beacons on target row",
			input: strings.Join([]string{
				"Sensor at x=0, y=10: closest beacon is at x=-2, y=10",
				"Sensor at x=5, y=10: closest beacon is at x=7, y=10",
			}, "\n"),
			targetY: 10,
			want:    "8",
		},
		{
			name:    "sensor located directly on target row",
			input:   "Sensor at x=5, y=10: closest beacon is at x=6, y=10",
			targetY: 10,
			want:    "2",
		},
		{
			name:    "no sensor reaches target row",
			input:   "Sensor at x=0, y=0: closest beacon is at x=0, y=5",
			targetY: 10,
			want:    "0",
		},
		{
			name: "large negative and positive int64 coordinates",
			input: strings.Join([]string{
				"Sensor at x=-1000000000000, y=10: closest beacon is at x=-1000000000005, y=10",
				"Sensor at x=1000000000000, y=5: closest beacon is at x=1000000000000, y=12",
			}, "\n"),
			targetY: 10,
			want:    "15",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay15Part1AtRow(context.Background(), tc.input, tc.targetY)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay15Part1Errors(t *testing.T) {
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
			input: " \n\t\r\n ",
		},
		{
			name:  "malformed prefix",
			input: "Beacon at x=1, y=2: closest beacon is at x=3, y=4",
		},
		{
			name:  "missing beacon clause",
			input: "Sensor at x=1, y=2",
		},
		{
			name:  "non-integer coordinate",
			input: "Sensor at x=abc, y=2: closest beacon is at x=3, y=4",
		},
		{
			name:  "extra trailing garbage",
			input: "Sensor at x=1, y=2: closest beacon is at x=3, y=4 extra",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay15Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay15Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay15Part1(ctx, day15SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
