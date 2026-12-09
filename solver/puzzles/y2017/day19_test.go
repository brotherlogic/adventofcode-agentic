package y2017

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day19SampleDiagram = "" +
	"     |          \n" +
	"     |  +--+    \n" +
	"     A  |  C    \n" +
	" F---|----E|--+ \n" +
	"     |  |  |  D \n" +
	"     +B-+  +--+ \n"

func lookupDay19Part1(t *testing.T) registry.SolveFunc {
	t.Helper()
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 19, 1) to be registered in default registry")
	}
	return fn
}

func TestDay19Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 19, Part: 1}
	lookupDay19Part1(t)

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part1Sample(t *testing.T) {
	fn := lookupDay19Part1(t)

	crlfSample := strings.ReplaceAll(day19SampleDiagram, "\n", "\r\n")

	rawLines := strings.Split(strings.TrimSuffix(day19SampleDiagram, "\n"), "\n")
	for i, line := range rawLines {
		rawLines[i] = strings.TrimRight(line, " ")
	}
	raggedSample := strings.Join(rawLines, "\n") + "\n"

	leadingBlankSample := "\n   \n" + day19SampleDiagram

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample", input: day19SampleDiagram, want: "ABCDEF"},
		{name: "sample_crlf", input: crlfSample, want: "ABCDEF"},
		{name: "sample_ragged_lines", input: raggedSample, want: "ABCDEF"},
		{name: "sample_leading_blank_lines", input: leadingBlankSample, want: "ABCDEF"},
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

func TestDay19Part1EdgeCases(t *testing.T) {
	fn := lookupDay19Part1(t)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "vertical_line_no_letters",
			input: " |\n |\n |\n",
			want:  "",
		},
		{
			name:  "adjacent_plus_uturn",
			input: "|B\n||\n++\n",
			want:  "B",
		},
		{
			name:  "turn_directly_onto_letter",
			input: "|\n+A\n",
			want:  "A",
		},
		{
			name:  "turn_horizontally_onto_crossing_pipe",
			input: "|  \n| |\n+|A\n | \n",
			want:  "A",
		},
		{
			name:  "parallel_track_disambiguation_horizontal_turn",
			input: " |  \n||  \n|+-A\n|   \n",
			want:  "A",
		},
		{
			name:  "parallel_track_disambiguation_vertical_turn",
			input: "| -  \n+-+  \n  |  \n  A  \n",
			want:  "A",
		},
		{
			name:  "end_at_col_zero",
			input: " |\nA+\n",
			want:  "A",
		},
		{
			name:  "end_at_last_col_without_trailing_newline",
			input: "|\n+A",
			want:  "A",
		},
		{
			name:  "end_at_row_zero",
			input: "|A\n++",
			want:  "A",
		},
		{
			name:  "end_at_last_row",
			input: "|\n|\nA",
			want:  "A",
		},
		{
			name:  "dead_end_plus",
			input: "|\nA\n+\n",
			want:  "A",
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

func TestDay19Part1Errors(t *testing.T) {
	fn := lookupDay19Part1(t)

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "no_starting_pipe", input: "  +  \n  A  \n"},
		{name: "multiple_starting_pipes", input: " | | \n | | \n"},
		{name: "unexpected_character", input: "|\n?\n"},
		{name: "infinite_loop", input: "|  \n+-+\n| |\n+-+\n"},
		{name: "ambiguous_turn", input: " | \n-+-\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("cancelled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := fn(ctx, day19SampleDiagram)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

const day19Part2SampleDiagram = "" +
	"     |          \n" +
	"     |  +--+    \n" +
	"     A  |  C    \n" +
	" F---|--|-E---+ \n" +
	"     |  |  |  D \n" +
	"     +B-+  +--+ \n"

func lookupDay19Part2(t *testing.T) registry.SolveFunc {
	t.Helper()
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 19, 2) to be registered in default registry")
	}
	return fn
}

func TestDay19Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 19, Part: 2}
	lookupDay19Part2(t)

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part2Sample(t *testing.T) {
	fn := lookupDay19Part2(t)

	crlfSample := strings.ReplaceAll(day19Part2SampleDiagram, "\n", "\r\n")

	rawLines := strings.Split(strings.TrimSuffix(day19Part2SampleDiagram, "\n"), "\n")
	for i, line := range rawLines {
		rawLines[i] = strings.TrimRight(line, " ")
	}
	raggedSample := strings.Join(rawLines, "\n") + "\n"

	leadingBlankSample := "\n   \n" + day19Part2SampleDiagram

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "part1_sample", input: day19SampleDiagram, want: "38"},
		{name: "part2_sample", input: day19Part2SampleDiagram, want: "38"},
		{name: "sample_crlf", input: crlfSample, want: "38"},
		{name: "sample_ragged_lines", input: raggedSample, want: "38"},
		{name: "sample_leading_blank_lines", input: leadingBlankSample, want: "38"},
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

func TestDay19Part2EdgeCases(t *testing.T) {
	fn := lookupDay19Part2(t)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_cell",
			input: "|",
			want:  "1",
		},
		{
			name:  "vertical_line_no_letters",
			input: " |\n |\n |\n",
			want:  "3",
		},
		{
			name:  "adjacent_plus_uturn",
			input: "|B\n||\n++\n",
			want:  "6",
		},
		{
			name:  "turn_directly_onto_letter",
			input: "|\n+A\n",
			want:  "3",
		},
		{
			name:  "turn_horizontally_onto_crossing_pipe",
			input: "|  \n| |\n+|A\n | \n",
			want:  "5",
		},
		{
			name:  "parallel_track_disambiguation_horizontal_turn",
			input: " |  \n||  \n|+-A\n|   \n",
			want:  "5",
		},
		{
			name:  "parallel_track_disambiguation_vertical_turn",
			input: "| -  \n+-+  \n  |  \n  A  \n",
			want:  "6",
		},
		{
			name:  "end_at_col_zero",
			input: " |\nA+\n",
			want:  "3",
		},
		{
			name:  "end_at_last_col_without_trailing_newline",
			input: "|\n+A",
			want:  "3",
		},
		{
			name:  "end_at_row_zero",
			input: "|A\n++",
			want:  "4",
		},
		{
			name:  "end_at_last_row",
			input: "|\n|\nA",
			want:  "3",
		},
		{
			name:  "dead_end_plus",
			input: "|\nA\n+\n",
			want:  "3",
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

func TestDay19Part2Errors(t *testing.T) {
	fn := lookupDay19Part2(t)

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "no_starting_pipe", input: "  +  \n  A  \n"},
		{name: "multiple_starting_pipes", input: " | | \n | | \n"},
		{name: "unexpected_character", input: "|\n?\n"},
		{name: "infinite_loop", input: "|  \n+-+\n| |\n+-+\n"},
		{name: "ambiguous_turn", input: " | \n-+-\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("cancelled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := fn(ctx, day19Part2SampleDiagram)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
