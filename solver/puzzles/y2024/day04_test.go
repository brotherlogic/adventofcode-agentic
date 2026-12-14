package y2024

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay04Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 4, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 4, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 4, 1) to be registered")
	}

	sample10x10 := strings.Join([]string{
		"MMMSXXMASM",
		"MSAMXMSMSA",
		"AMXSXMAAMM",
		"MSAMASMSMX",
		"XMASAMXAMM",
		"XXAMMXXAMA",
		"SMSMSASXSS",
		"SAXAMASAAA",
		"MAMMMXMMMM",
		"MXMXAXMASX",
	}, "\n")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample_10x10",
			input: sample10x10,
			want:  "18",
		},
		{
			name: "small_sample",
			input: strings.Join([]string{
				"..X...",
				".SAMX.",
				".A..A.",
				"XMAS.S",
				".X....",
			}, "\n"),
			want: "4",
		},
		{
			name:  "horizontal_forward",
			input: "XMAS",
			want:  "1",
		},
		{
			name:  "horizontal_backward",
			input: "SAMX",
			want:  "1",
		},
		{
			name:  "vertical_down",
			input: "X\nM\nA\nS",
			want:  "1",
		},
		{
			name:  "vertical_up",
			input: "S\nA\nM\nX",
			want:  "1",
		},
		{
			name:  "diagonal_down_right",
			input: "X...\n.M..\n..A.\n...S",
			want:  "1",
		},
		{
			name:  "diagonal_down_left",
			input: "...X\n..M.\n.A..\nS...",
			want:  "1",
		},
		{
			name:  "diagonal_up_right",
			input: "...S\n..A.\n.M..\nX...",
			want:  "1",
		},
		{
			name:  "diagonal_up_left",
			input: "S...\n.A..\n..M.\n...X",
			want:  "1",
		},
		{
			name:  "overlapping_horizontal",
			input: "XMASAMX",
			want:  "2",
		},
		{
			name: "starburst_all_8_directions",
			input: strings.Join([]string{
				"S..S..S",
				".A.A.A.",
				"..MMM..",
				"SAMXMAS",
				"..MMM..",
				".A.A.A.",
				"S..S..S",
			}, "\n"),
			want: "8",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(sample10x10, "\n", "\r\n") + "\r\n\r\n",
			want:  "18",
		},
		{
			name:  "ragged_rows",
			input: "XMAS\nMM\nA.A\nS..S",
			want:  "3",
		},
		{
			name:  "too_small",
			input: "XMA",
			want:  "0",
		},
		{
			name:  "no_matches",
			input: "AAAA\nBBBB\nCCCC\nDDDD",
			want:  "0",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t\n",
			want:  "0",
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

func TestDay04Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 4, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "XMAS")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay04Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 4, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 4, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 4, 2) to be registered")
	}

	sample10x10 := strings.Join([]string{
		"MMMSXXMASM",
		"MSAMXMSMSA",
		"AMXSXMAAMM",
		"MSAMASMSMX",
		"XMASAMXAMM",
		"XXAMMXXAMA",
		"SMSMSASXSS",
		"SAXAMASAAA",
		"MAMMMXMMMM",
		"MXMXAXMASX",
	}, "\n")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample_10x10",
			input: sample10x10,
			want:  "9",
		},
		{
			name:  "orientation_ms_ms",
			input: "M.S\n.A.\nM.S",
			want:  "1",
		},
		{
			name:  "orientation_mm_ss",
			input: "M.M\n.A.\nS.S",
			want:  "1",
		},
		{
			name:  "orientation_sm_sm",
			input: "S.M\n.A.\nS.M",
			want:  "1",
		},
		{
			name:  "orientation_ss_mm",
			input: "S.S\n.A.\nM.M",
			want:  "1",
		},
		{
			name:  "invalid_opposite_corners_mam_sas",
			input: "M.S\n.A.\nS.M",
			want:  "0",
		},
		{
			name:  "invalid_opposite_corners_sas_mam",
			input: "S.M\n.A.\nM.S",
			want:  "0",
		},
		{
			name:  "orthogonal_plus_not_x",
			input: ".M.\nMAS\n.S.",
			want:  "0",
		},
		{
			name:  "overlapping_xmas",
			input: "M.S.M\n.A.A.\nM.S.M",
			want:  "2",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(sample10x10, "\n", "\r\n") + "\r\n\r\n",
			want:  "9",
		},
		{
			name:  "ragged_rows_valid",
			input: "M.S\n.A.A\nM.S",
			want:  "1",
		},
		{
			name:  "ragged_rows_short_neighbor",
			input: "M.\n.A.\nM.S",
			want:  "0",
		},
		{
			name:  "too_small",
			input: "M.S\n.A.",
			want:  "0",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t\n",
			want:  "0",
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

func TestDay04Part2ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 4, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "M.S\n.A.\nM.S")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
