package y2024

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay12Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 12, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 12, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 12, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "small_4x4_example",
			input: "AAAA\nBBCD\nBBCC\nEEEC\n",
			want:  "140",
		},
		{
			name:  "enclosed_xo_example",
			input: "OOOOO\nOXOXO\nOOOOO\nOXOXO\nOOOOO\n",
			want:  "772",
		},
		{
			name:  "larger_10x10_example",
			input: "RRRRIICCFF\nRRRRIICCCF\nVVRRRCCFFF\nVVRCCCJFFF\nVVVVCJJCFE\nVVIVCCJJEE\nVVIIICJJEE\nMIIIIIJJEE\nMIIISIJEEE\nMMMISSJEEE\n",
			want:  "1930",
		},
		{
			name:  "single_cell",
			input: "A",
			want:  "4",
		},
		{
			name:  "single_row",
			input: "AAAA",
			want:  "40",
		},
		{
			name:  "diagonal_same_plant_checkerboard",
			input: "AB\nBA\n",
			want:  "16",
		},
		{
			name:  "nested_concentric_rings",
			input: "AAAAA\nABBBA\nABABA\nABBBA\nAAAAA\n",
			want:  "644",
		},
		{
			name:  "separate_regions_same_plant",
			input: "ABA\nBBB\nABA\n",
			want:  "76",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "  \r\n\t ",
			want:  "0",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\nAAAA\r\nBBCD\r\n\r\nBBCC\r\nEEEC\r\n\r\n",
			want:  "140",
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

func TestDay12Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "ragged_rows",
			input: "AAA\nAA\n",
		},
		{
			name:  "digits",
			input: "123\n456\n",
		},
		{
			name:  "punctuation",
			input: "A.A\nAAA\n",
		},
		{
			name:  "internal_space",
			input: "A A\nAAA\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay12Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay12Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay12Part1(ctx, "AAAA\nBBCD\nBBCC\nEEEC\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay12Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 12, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 12, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 12, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "small_4x4_example",
			input: "AAAA\nBBCD\nBBCC\nEEEC\n",
			want:  "80",
		},
		{
			name:  "enclosed_xo_example",
			input: "OOOOO\nOXOXO\nOOOOO\nOXOXO\nOOOOO\n",
			want:  "436",
		},
		{
			name:  "e_shape_example",
			input: "EEEEE\nEXXXX\nEEEEE\nEXXXX\nEEEEE\n",
			want:  "236",
		},
		{
			name:  "diagonal_touching_holes_example",
			input: "AAAAAA\nAAABBA\nAAABBA\nABBAAA\nABBAAA\nAAAAAA\n",
			want:  "368",
		},
		{
			name:  "larger_10x10_example",
			input: "RRRRIICCFF\nRRRRIICCCF\nVVRRRCCFFF\nVVRCCCJFFF\nVVVVCJJCFE\nVVIVCCJJEE\nVVIIICJJEE\nMIIIIIJJEE\nMIIISIJEEE\nMMMISSJEEE\n",
			want:  "1206",
		},
		{
			name:  "single_cell",
			input: "A",
			want:  "4",
		},
		{
			name:  "single_row",
			input: "AAAA",
			want:  "16",
		},
		{
			name:  "diagonal_same_plant_checkerboard",
			input: "AB\nBA\n",
			want:  "16",
		},
		{
			name:  "nested_concentric_rings",
			input: "AAAAA\nABBBA\nABABA\nABBBA\nAAAAA\n",
			want:  "196",
		},
		{
			name:  "separate_regions_same_plant",
			input: "ABA\nBBB\nABA\n",
			want:  "76",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "  \r\n\t ",
			want:  "0",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\nAAAA\r\nBBCD\r\n\r\nBBCC\r\nEEEC\r\n\r\n",
			want:  "80",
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

func TestDay12Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "ragged_rows",
			input: "AAA\nAA\n",
		},
		{
			name:  "digits",
			input: "123\n456\n",
		},
		{
			name:  "punctuation",
			input: "A.A\nAAA\n",
		},
		{
			name:  "internal_space",
			input: "A A\nAAA\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay12Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay12Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay12Part2(ctx, "AAAA\nBBCD\nBBCC\nEEEC\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
