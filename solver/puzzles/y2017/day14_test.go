package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay14Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 14, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 14, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14GridTopLeftSample(t *testing.T) {
	grid, err := buildDay14Grid(context.Background(), "flqrgnkx")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantRows := []string{
		"##.#.#..",
		".#.#.#.#",
		"....#.#.",
		"#.#.##.#",
		".##.#...",
		"##..#..#",
		".#...#..",
		"##.#.##.",
	}

	for r, want := range wantRows {
		for c := 0; c < len(want); c++ {
			bit := (grid[r][c/8] >> (7 - c%8)) & 1
			gotChar := byte('.')
			if bit == 1 {
				gotChar = '#'
			}
			if gotChar != want[c] {
				t.Fatalf("row %d col %d: got %c, want %c", r, c, gotChar, want[c])
			}
		}
	}
}

func TestDay14Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 14, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official_sample",
			input: "flqrgnkx",
			want:  "8108",
		},
		{
			name:  "surrounding_whitespace_and_crlf",
			input: " \tflqrgnkx\r\n",
			want:  "8108",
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

func TestDay14Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 14, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "multiple_tokens_space", input: "flqrgnkx extra"},
		{name: "multiple_lines", input: "flqrgnkx\nextra"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay14Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 14, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "flqrgnkx")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
