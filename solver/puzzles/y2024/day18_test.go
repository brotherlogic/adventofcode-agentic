package y2024

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day18OfficialExample = "5,4\n" +
	"4,2\n" +
	"4,5\n" +
	"3,0\n" +
	"2,1\n" +
	"6,3\n" +
	"2,4\n" +
	"1,5\n" +
	"0,6\n" +
	"3,3\n" +
	"2,6\n" +
	"5,1\n" +
	"1,2\n" +
	"5,5\n" +
	"2,5\n" +
	"6,5\n" +
	"1,4\n" +
	"0,4\n" +
	"6,4\n" +
	"1,1\n" +
	"6,1\n" +
	"1,0\n" +
	"0,5\n" +
	"1,6\n" +
	"2,0\n"

func TestDay18Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 18, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 18, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18Part1OfficialExample(t *testing.T) {
	got, err := solveDay18Part1WithConfig(context.Background(), day18OfficialExample, 6, 12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "22" {
		t.Fatalf("got %q, want %q", got, "22")
	}
}

func TestDay18Part1EdgeCases(t *testing.T) {
	t.Run("zero_byte_limit", func(t *testing.T) {
		got, err := solveDay18Part1WithConfig(context.Background(), day18OfficialExample, 6, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12" {
			t.Fatalf("got %q, want %q", got, "12")
		}
	})

	t.Run("byte_limit_exceeds_input_length", func(t *testing.T) {
		got, err := solveDay18Part1WithConfig(context.Background(), "5,4\n4,2\n", 6, 100)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12" {
			t.Fatalf("got %q, want %q", got, "12")
		}
	})

	t.Run("duplicate_coordinates_within_limit", func(t *testing.T) {
		input := "1,0\n1,0\n1,0\n0,1\n"
		got, err := solveDay18Part1WithConfig(context.Background(), input, 2, 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "4" {
			t.Fatalf("got %q, want %q", got, "4")
		}
	})

	t.Run("crlf_whitespace_and_blank_lines", func(t *testing.T) {
		input := "\r\n  5,4  \r\n\r\n 4,2\r\n4,5 \r\n"
		got, err := solveDay18Part1WithConfig(context.Background(), input, 6, 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12" {
			t.Fatalf("got %q, want %q", got, "12")
		}
	})

	t.Run("bytes_after_limit_ignored", func(t *testing.T) {
		input := "1,0\n6,6\n0,0\n"
		got, err := solveDay18Part1WithConfig(context.Background(), input, 6, 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12" {
			t.Fatalf("got %q, want %q", got, "12")
		}
	})

	t.Run("zero_max_coord_with_zero_byte_limit", func(t *testing.T) {
		got, err := solveDay18Part1WithConfig(context.Background(), "0,0\n", 0, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("forced_detour_on_default_grid", func(t *testing.T) {
		var sb strings.Builder
		for x := 0; x <= 69; x++ {
			fmt.Fprintf(&sb, "%d,1\n", x)
		}
		for x := 1; x <= 70; x++ {
			fmt.Fprintf(&sb, "%d,3\n", x)
		}
		got, err := solveDay18Part1(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "280" {
			t.Fatalf("got %q, want %q", got, "280")
		}
	})
}

func TestDay18Part1Errors(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		maxCoord  int
		byteLimit int
	}{
		{name: "empty_input", input: "", maxCoord: 6, byteLimit: 12},
		{name: "whitespace_only", input: "  \n\r\n\t ", maxCoord: 6, byteLimit: 12},
		{name: "too_many_fields", input: "1,2,3\n", maxCoord: 6, byteLimit: 12},
		{name: "missing_comma", input: "12\n", maxCoord: 6, byteLimit: 12},
		{name: "non_numeric_x", input: "a,2\n", maxCoord: 6, byteLimit: 12},
		{name: "non_numeric_y", input: "1,b\n", maxCoord: 6, byteLimit: 12},
		{name: "negative_coord", input: "-1,0\n", maxCoord: 70, byteLimit: 1024},
		{name: "out_of_bounds_x_default", input: "71,0\n", maxCoord: 70, byteLimit: 1024},
		{name: "out_of_bounds_y_default", input: "0,71\n", maxCoord: 70, byteLimit: 1024},
		{name: "out_of_bounds_small_grid", input: "7,0\n", maxCoord: 6, byteLimit: 12},
		{name: "blocked_start", input: "0,0\n", maxCoord: 6, byteLimit: 1},
		{name: "blocked_exit", input: "6,6\n", maxCoord: 6, byteLimit: 1},
		{name: "blocked_path_simple", input: "1,0\n0,1\n", maxCoord: 2, byteLimit: 2},
		{name: "blocked_path_example_21_bytes", input: day18OfficialExample, maxCoord: 6, byteLimit: 21},
		{name: "negative_max_coord", input: "0,0\n", maxCoord: -1, byteLimit: 0},
		{name: "negative_byte_limit", input: "0,0\n", maxCoord: 6, byteLimit: -1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay18Part1WithConfig(context.Background(), tc.input, tc.maxCoord, tc.byteLimit); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay18Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay18Part1(ctx, day18OfficialExample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay18Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 18, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 18, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18Part2OfficialExample(t *testing.T) {
	got, err := solveDay18Part2WithConfig(context.Background(), day18OfficialExample, 6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6,1" {
		t.Fatalf("got %q, want %q", got, "6,1")
	}
}

func TestDay18Part2EdgeCases(t *testing.T) {
	t.Run("first_byte_blocks_start", func(t *testing.T) {
		got, err := solveDay18Part2WithConfig(context.Background(), "0,0\n1,0\n", 6)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0,0" {
			t.Fatalf("got %q, want %q", got, "0,0")
		}
	})

	t.Run("first_byte_blocks_exit", func(t *testing.T) {
		got, err := solveDay18Part2WithConfig(context.Background(), "6,6\n1,0\n", 6)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "6,6" {
			t.Fatalf("got %q, want %q", got, "6,6")
		}
	})

	t.Run("last_byte_blocks_path", func(t *testing.T) {
		got, err := solveDay18Part2WithConfig(context.Background(), "1,0\n0,1\n", 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0,1" {
			t.Fatalf("got %q, want %q", got, "0,1")
		}
	})

	t.Run("duplicate_coordinates_before_block", func(t *testing.T) {
		got, err := solveDay18Part2WithConfig(context.Background(), "1,0\n1,0\n0,1\n", 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0,1" {
			t.Fatalf("got %q, want %q", got, "0,1")
		}
	})

	t.Run("duplicate_coordinates_after_block", func(t *testing.T) {
		got, err := solveDay18Part2WithConfig(context.Background(), "1,0\n0,1\n1,0\n0,1\n", 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0,1" {
			t.Fatalf("got %q, want %q", got, "0,1")
		}
	})

	t.Run("zero_max_coord", func(t *testing.T) {
		got, err := solveDay18Part2WithConfig(context.Background(), "0,0\n", 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0,0" {
			t.Fatalf("got %q, want %q", got, "0,0")
		}
	})

	t.Run("crlf_whitespace_and_blank_lines", func(t *testing.T) {
		got, err := solveDay18Part2WithConfig(context.Background(), "\r\n 1,0 \r\n\r\n 0,1\r\n", 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0,1" {
			t.Fatalf("got %q, want %q", got, "0,1")
		}
	})

	t.Run("default_grid_wall_cut", func(t *testing.T) {
		var sb strings.Builder
		for x := 0; x <= 69; x++ {
			fmt.Fprintf(&sb, "%d,1\n", x)
		}
		sb.WriteString("70,1\n5,5\n6,6\n")
		got, err := solveDay18Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "70,1" {
			t.Fatalf("got %q, want %q", got, "70,1")
		}
	})
}

func TestDay18Part2Errors(t *testing.T) {
	first20 := strings.Join(strings.Split(strings.TrimSpace(day18OfficialExample), "\n")[:20], "\n")

	tests := []struct {
		name     string
		input    string
		maxCoord int
	}{
		{name: "empty_input", input: "", maxCoord: 6},
		{name: "whitespace_only", input: "  \n\r\n\t ", maxCoord: 6},
		{name: "malformed_line", input: "1,2,3\n", maxCoord: 6},
		{name: "negative_coord", input: "-1,0\n", maxCoord: 70},
		{name: "out_of_bounds_x", input: "71,0\n", maxCoord: 70},
		{name: "out_of_bounds_y", input: "0,71\n", maxCoord: 70},
		{name: "negative_max_coord", input: "0,0\n", maxCoord: -1},
		{name: "never_blocked_small_grid", input: "5,4\n4,2\n", maxCoord: 6},
		{name: "never_blocked_first_20_bytes_of_example", input: first20, maxCoord: 6},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay18Part2WithConfig(context.Background(), tc.input, tc.maxCoord); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay18Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay18Part2(ctx, day18OfficialExample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
