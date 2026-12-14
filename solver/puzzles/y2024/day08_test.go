package y2024

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay08Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 8, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 8, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 8, 1) to be registered")
	}

	mainSample := strings.Join([]string{
		"............",
		"........0...",
		".....0......",
		".......0....",
		"....0.......",
		"......A.....",
		"............",
		"............",
		"........A...",
		".........A..",
		"............",
		"............",
	}, "\n")

	twoASample := strings.Join([]string{
		"..........",
		"..........",
		"..........",
		"....a.....",
		"..........",
		".....a....",
		"..........",
		"..........",
		"..........",
		"..........",
	}, "\n")

	threeASample := strings.Join([]string{
		"..........",
		"..........",
		"..........",
		"....a.....",
		"........a.",
		".....a....",
		"..........",
		"..........",
		"..........",
		"..........",
	}, "\n")

	threeAOneUpperASample := strings.Join([]string{
		"..........",
		"..........",
		"..........",
		"....a.....",
		"........a.",
		".....a....",
		"..........",
		"......A...",
		"..........",
		"..........",
	}, "\n")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "main_sample",
			input: mainSample,
			want:  "14",
		},
		{
			name:  "two_a_sample",
			input: twoASample,
			want:  "2",
		},
		{
			name:  "three_a_sample",
			input: threeASample,
			want:  "4",
		},
		{
			name:  "three_a_with_lone_uppercase_A_overlap",
			input: threeAOneUpperASample,
			want:  "4",
		},
		{
			name:  "case_sensitivity_no_cross_pair",
			input: "a..A\n....\n",
			want:  "0",
		},
		{
			name: "case_sensitivity_separate_pairs",
			input: strings.Join([]string{
				".......",
				"..a.a..",
				"..A.A..",
				".......",
			}, "\n"),
			want: "4",
		},
		{
			name: "digits_and_letters_alphanumeric",
			input: strings.Join([]string{
				".........",
				"..0.0....",
				"..9.9....",
				"..a.a....",
				"..z.z....",
				"..A.A....",
				"..Z.Z....",
				".........",
			}, "\n"),
			want: "12",
		},
		{
			name:  "single_antenna",
			input: "...\n.a.\n...\n",
			want:  "0",
		},
		{
			name:  "no_antennas",
			input: "...\n...\n...\n",
			want:  "0",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only_input",
			input: "   \n\t\n  \r\n",
			want:  "0",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(mainSample, "\n", "\r\n") + "\r\n\r\n",
			want:  "14",
		},
		{
			name:  "collinear_same_frequency_overlap",
			input: "a.a.a",
			want:  "2",
		},
		{
			name: "deduplicate_across_frequencies",
			input: strings.Join([]string{
				".....",
				"..a..",
				"..a..",
				"bb...",
				".....",
			}, "\n"),
			// 'a' at (1,2),(2,2) -> (0,2), (3,2)
			// 'b' at (3,0),(3,1) -> (3,-1)[oob], (3,2)
			want: "2",
		},
		{
			name:  "all_antinodes_out_of_bounds",
			input: "a.\n.a\n",
			want:  "0",
		},
		{
			name: "corner_antinodes_0_0_and_max_max",
			input: strings.Join([]string{
				"....",
				".a..",
				"..a.",
				"....",
			}, "\n"),
			want: "2",
		},
		{
			name: "corner_antinodes_0_max_and_max_0",
			input: strings.Join([]string{
				"....",
				"..b.",
				".b..",
				"....",
			}, "\n"),
			want: "2",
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

func TestDay08Part1InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "ragged_rows",
			input: "...\n..\n",
		},
		{
			name:  "invalid_hash_char",
			input: ".#.\n...\n",
		},
		{
			name:  "invalid_at_char",
			input: ".@.\n...\n",
		},
		{
			name:  "invalid_bang_char",
			input: ".!.\n...\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay08Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay08Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay08Part1(ctx, "...\n.a.\n...\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay08Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 8, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 8, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 8, 2) to be registered")
	}

	mainSample := strings.Join([]string{
		"............",
		"........0...",
		".....0......",
		".......0....",
		"....0.......",
		"......A.....",
		"............",
		"............",
		"........A...",
		".........A..",
		"............",
		"............",
	}, "\n")

	tAntennasSample := strings.Join([]string{
		"T.........",
		"...T......",
		".T........",
		"..........",
		"..........",
		"..........",
		"..........",
		"..........",
		"..........",
		"..........",
	}, "\n")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "main_sample",
			input: mainSample,
			want:  "34",
		},
		{
			name:  "t_antennas_sample",
			input: tAntennasSample,
			want:  "9",
		},
		{
			name:  "single_antenna",
			input: "...\n.a.\n...\n",
			want:  "0",
		},
		{
			name:  "multiple_distinct_single_antennas",
			input: "a.b\n.c.\nA.B\n",
			want:  "0",
		},
		{
			name:  "no_antennas",
			input: "...\n...\n...\n",
			want:  "0",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only_input",
			input: "   \n\t\n  \r\n",
			want:  "0",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(mainSample, "\n", "\r\n") + "\r\n\r\n",
			want:  "34",
		},
		{
			name:  "non_coprime_horizontal_step",
			input: "a...a",
			want:  "5",
		},
		{
			name: "non_coprime_diagonal_step",
			input: strings.Join([]string{
				"a....",
				".....",
				"....a",
				".....",
				".....",
			}, "\n"),
			want: "3",
		},
		{
			name:  "case_sensitivity_no_cross_pair",
			input: "a..A\n....\n",
			want:  "0",
		},
		{
			name: "deduplicate_across_frequencies_and_antennas",
			input: strings.Join([]string{
				"....b",
				".a...",
				"..a..",
				"...c.",
				"b....",
			}, "\n"),
			want: "9",
		},
		{
			name: "two_adjacent_antennas_full_diagonal",
			input: strings.Join([]string{
				"....",
				".a..",
				"..a.",
				"....",
			}, "\n"),
			want: "4",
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

func TestDay08Part2InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "ragged_rows",
			input: "...\n..\n",
		},
		{
			name:  "invalid_hash_char",
			input: ".#.\n...\n",
		},
		{
			name:  "invalid_at_char",
			input: ".@.\n...\n",
		},
		{
			name:  "invalid_bang_char",
			input: ".!.\n...\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay08Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay08Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay08Part2(ctx, "...\n.a.\n...\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
