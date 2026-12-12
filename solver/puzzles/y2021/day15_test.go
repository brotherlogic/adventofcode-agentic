package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day15SampleInput = `1163751742
1381373672
2136511328
3694931569
7463417111
1319128137
1359912421
3125421639
1293138521
2311944581
`

func TestDay15Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 15, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 1) to be registered")
	}

	crlfSample := "\r\n  " + strings.ReplaceAll(strings.TrimSpace(day15SampleInput), "\n", "\r\n\r\n  ") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official_sample",
			input: day15SampleInput,
			want:  "40",
		},
		{
			name:  "crlf_and_extra_whitespace",
			input: crlfSample,
			want:  "40",
		},
		{
			name:  "single_cell",
			input: "9\n",
			want:  "0",
		},
		{
			name:  "single_row",
			input: "9123\n",
			want:  "6",
		},
		{
			name:  "single_column",
			input: "9\n1\n2\n3\n",
			want:  "6",
		},
		{
			name: "requires_leftward_detour",
			input: "11199\n" +
				"99199\n" +
				"11199\n" +
				"19999\n" +
				"11111\n",
			want: "12",
		},
		{
			name: "requires_upward_detour",
			input: "19111\n" +
				"19191\n" +
				"11191\n",
			want: "10",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay15Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t\r\n",
		},
		{
			name:  "ragged_rows",
			input: "123\n12\n",
		},
		{
			name:  "non_digit_character",
			input: "12\n3a\n",
		},
		{
			name:  "internal_space",
			input: "1 2\n3 4\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay15Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day15SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
