package y2022

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day14SampleInput = `498,4 -> 498,6 -> 496,6
503,4 -> 502,4 -> 502,9 -> 494,9`

func TestDay14Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 14, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 14, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14Part1Sample(t *testing.T) {
	got, err := solveDay14Part1(context.Background(), day14SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "24" {
		t.Fatalf("got %q, want %q", got, "24")
	}
}

func TestDay14Part1EdgeCases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "reversed segments CRLF and blank lines",
			input: "\r\n496,6 -> 498,6 -> 498,4\r\n\r\n494,9 -> 502,9 -> 502,4 -> 503,4\r\n",
			want:  "24",
		},
		{
			name:  "small horizontal shelf 3 wide",
			input: "499,2 -> 501,2",
			want:  "1",
		},
		{
			name:  "horizontal shelf 5 wide pyramid",
			input: "498,3 -> 502,3",
			want:  "4",
		},
		{
			name:  "source immediately blocked by rock",
			input: "500,0 -> 500,2",
			want:  "0",
		},
		{
			name:  "sand misses all rock",
			input: "400,5 -> 410,5",
			want:  "0",
		},
		{
			name:  "single tile rock directly below source",
			input: "500,2",
			want:  "0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay14Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay14Part1Errors(t *testing.T) {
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
			name:  "missing comma",
			input: "500 -> 501,2",
		},
		{
			name:  "non-integer coordinate",
			input: "500,abc -> 501,2",
		},
		{
			name:  "empty path segment",
			input: "500,2 -> ",
		},
		{
			name:  "diagonal segment",
			input: "498,4 -> 499,5",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay14Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay14Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay14Part1(ctx, day14SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay14Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 14, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 14, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14Part2Sample(t *testing.T) {
	got, err := solveDay14Part2(context.Background(), day14SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "93" {
		t.Fatalf("got %q, want %q", got, "93")
	}
}

func TestDay14Part2EdgeCases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "reversed segments CRLF and blank lines",
			input: "\r\n496,6 -> 498,6 -> 498,4\r\n\r\n494,9 -> 502,9 -> 502,4 -> 503,4\r\n",
			want:  "93",
		},
		{
			name:  "source immediately blocked by rock",
			input: "500,0 -> 500,2",
			want:  "0",
		},
		{
			name:  "rock directly below blocks all downward paths",
			input: "499,1 -> 501,1",
			want:  "1",
		},
		{
			name:  "rock far away yields full pyramid",
			input: "400,1",
			want:  "9",
		},
		{
			name:  "small horizontal shelf 3 wide",
			input: "499,2 -> 501,2",
			want:  "12",
		},
		{
			name:  "single tile rock directly below source",
			input: "500,1",
			want:  "8",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay14Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay14Part2Errors(t *testing.T) {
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
			name:  "missing comma",
			input: "500 -> 501,2",
		},
		{
			name:  "non-integer coordinate",
			input: "500,abc -> 501,2",
		},
		{
			name:  "empty path segment",
			input: "500,2 -> ",
		},
		{
			name:  "diagonal segment",
			input: "498,4 -> 499,5",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay14Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay14Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay14Part2(ctx, day14SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
