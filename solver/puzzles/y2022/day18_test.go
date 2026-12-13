package y2022

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day18SampleInput = `2,2,2
1,2,2
3,2,2
2,1,2
2,3,2
2,2,1
2,2,3
2,2,4
2,2,6
1,2,5
3,2,5
2,1,5
2,3,5`

func TestDay18Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 18, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 18, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18Part1Sample(t *testing.T) {
	got, err := solveDay18Part1(context.Background(), day18SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "64" {
		t.Fatalf("got %q, want %q", got, "64")
	}
}

func TestDay18Part1EdgeCases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "two adjacent cubes",
			input: "1,1,1\n2,1,1",
			want:  "10",
		},
		{
			name:  "single cube",
			input: "0,0,0",
			want:  "6",
		},
		{
			name:  "two separated cubes",
			input: "0,0,0\n2,0,0",
			want:  "12",
		},
		{
			name:  "negative coordinates",
			input: "-1,-2,-3\n-1,-2,-2",
			want:  "10",
		},
		{
			name:  "surrounding whitespace, blank lines, and CRLF",
			input: "  \r\n" + strings.ReplaceAll(day18SampleInput, "\n", "\r\n\r\n") + "\r\n  ",
			want:  "64",
		},
		{
			name:  "duplicate cube coordinates",
			input: "1,1,1\n1,1,1\n2,1,1",
			want:  "10",
		},
		{
			name:  "2x2x2 solid block",
			input: "0,0,0\n1,0,0\n0,1,0\n1,1,0\n0,0,1\n1,0,1\n0,1,1\n1,1,1",
			want:  "24",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay18Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay18Part1Errors(t *testing.T) {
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
			name:  "too few coordinates",
			input: "1,2",
		},
		{
			name:  "too many coordinates",
			input: "1,2,3,4",
		},
		{
			name:  "non-integer coordinate",
			input: "1,x,3",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay18Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay18Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay18Part1(ctx, day18SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
