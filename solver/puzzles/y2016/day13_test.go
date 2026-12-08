package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay13Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 13, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 13, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13GridLayout(t *testing.T) {
	expected := []string{
		".#.####.##",
		"..#..#...#",
		"#....##...",
		"###.#.###.",
		".##..#..#.",
		"..##....#.",
		"#...##.###",
	}

	for y, row := range expected {
		for x := 0; x < len(row); x++ {
			wantOpen := row[x] == '.'
			gotOpen := isDay13Open(x, y, 10)
			if gotOpen != wantOpen {
				t.Fatalf("isDay13Open(%d, %d, 10) = %v, want %v", x, y, gotOpen, wantOpen)
			}
		}
	}

	negatives := []day13Point{
		{x: -1, y: 0},
		{x: 0, y: -1},
		{x: -1, y: -1},
	}
	for _, pt := range negatives {
		if isDay13Open(pt.x, pt.y, 10) {
			t.Fatalf("isDay13Open(%d, %d, 10) = true, want false for negative coordinate", pt.x, pt.y)
		}
	}
}

func TestDay13ShortestPathSpecSample(t *testing.T) {
	got, err := day13ShortestPath(context.Background(), 10, day13Point{x: 1, y: 1}, day13Point{x: 7, y: 4})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 11 {
		t.Fatalf("got %d, want 11", got)
	}
}

func TestDay13ShortestPathEdgeCases(t *testing.T) {
	t.Run("start_equals_target", func(t *testing.T) {
		got, err := day13ShortestPath(context.Background(), 10, day13Point{x: 1, y: 1}, day13Point{x: 1, y: 1})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 0 {
			t.Fatalf("got %d, want 0", got)
		}
	})

	t.Run("start_is_wall", func(t *testing.T) {
		if _, err := day13ShortestPath(context.Background(), 10, day13Point{x: 1, y: 0}, day13Point{x: 7, y: 4}); err == nil {
			t.Fatalf("expected error when start is a wall, got nil")
		}
		if _, err := day13ShortestPath(context.Background(), 0, day13Point{x: 1, y: 1}, day13Point{x: 7, y: 4}); err == nil {
			t.Fatalf("expected error when start (1,1) is a wall for fav=0, got nil")
		}
	})

	t.Run("target_is_wall", func(t *testing.T) {
		if _, err := day13ShortestPath(context.Background(), 10, day13Point{x: 1, y: 1}, day13Point{x: 1, y: 0}); err == nil {
			t.Fatalf("expected error when target is a wall, got nil")
		}
	})

	t.Run("unreachable_enclosed_start", func(t *testing.T) {
		if _, err := day13ShortestPath(context.Background(), 10, day13Point{x: 5, y: 3}, day13Point{x: 7, y: 4}); err == nil {
			t.Fatalf("expected unreachable error from enclosed pocket (5,3), got nil")
		}
	})
}

func TestDay13Part1WhitespaceAndParseErrors(t *testing.T) {
	t.Run("whitespace_and_crlf", func(t *testing.T) {
		got, err := solveDay13Part1(context.Background(), "  31\r\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "74" {
			t.Fatalf("got %q, want %q", got, "74")
		}
	})

	invalidInputs := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n"},
		{name: "non_integer", input: "abc"},
		{name: "multi_token", input: "10 20"},
		{name: "negative", input: "-1"},
		{name: "overflow", input: "99999999999999999999999999999"},
	}

	for _, tc := range invalidInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay13Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay13Part1ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay13Part1(ctx, "31\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay13Part1Target31_39(t *testing.T) {
	t.Run("target_wall_returns_error", func(t *testing.T) {
		if _, err := solveDay13Part1(context.Background(), "10\n"); err == nil {
			t.Fatalf("expected error when (31,39) is a wall for fav=10, got nil")
		}
	})

	t.Run("synthetic_fav_31", func(t *testing.T) {
		got, err := solveDay13Part1(context.Background(), "31\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "74" {
			t.Fatalf("got %q, want %q", got, "74")
		}
	})
}

func TestDay13Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 13, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 13, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13ReachableCountSpecGrid(t *testing.T) {
	cases := []struct {
		maxSteps int
		want     int
	}{
		{maxSteps: 0, want: 1},
		{maxSteps: 1, want: 3},
		{maxSteps: 2, want: 5},
		{maxSteps: 3, want: 6},
		{maxSteps: 4, want: 9},
		{maxSteps: 5, want: 11},
	}

	for _, tc := range cases {
		got, err := day13ReachableCount(context.Background(), 10, day13Point{x: 1, y: 1}, tc.maxSteps)
		if err != nil {
			t.Fatalf("maxSteps=%d: unexpected error: %v", tc.maxSteps, err)
		}
		if got != tc.want {
			t.Fatalf("maxSteps=%d: got %d, want %d", tc.maxSteps, got, tc.want)
		}
	}
}

func TestDay13ReachableCountEdgeCases(t *testing.T) {
	t.Run("enclosed_pocket", func(t *testing.T) {
		got, err := day13ReachableCount(context.Background(), 10, day13Point{x: 5, y: 3}, 50)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 1 {
			t.Fatalf("got %d, want 1", got)
		}
	})

	t.Run("start_is_wall", func(t *testing.T) {
		if _, err := day13ReachableCount(context.Background(), 10, day13Point{x: 1, y: 0}, 5); err == nil {
			t.Fatalf("expected error when start (1,0) is a wall for fav=10, got nil")
		}
		if _, err := day13ReachableCount(context.Background(), 0, day13Point{x: 1, y: 1}, 50); err == nil {
			t.Fatalf("expected error when start (1,1) is a wall for fav=0, got nil")
		}
	})

	t.Run("negative_max_steps", func(t *testing.T) {
		if _, err := day13ReachableCount(context.Background(), 10, day13Point{x: 1, y: 1}, -1); err == nil {
			t.Fatalf("expected error for negative maxSteps, got nil")
		}
	})
}

func TestDay13Part2Solver(t *testing.T) {
	t.Run("whitespace_and_crlf_fav_10", func(t *testing.T) {
		got, err := solveDay13Part2(context.Background(), "  10\r\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "151" {
			t.Fatalf("got %q, want %q", got, "151")
		}
	})

	invalidInputs := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n"},
		{name: "non_integer", input: "abc"},
		{name: "multi_token", input: "10 20"},
		{name: "negative", input: "-1"},
		{name: "overflow", input: "99999999999999999999999999999"},
		{name: "start_is_wall", input: "0\n"},
	}

	for _, tc := range invalidInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay13Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}

	t.Run("context_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay13Part2(ctx, "10\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err %v, want context.Canceled", err)
		}
	})
}
