package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day04SampleInput = `7,4,9,5,11,17,23,2,0,14,21,24,10,16,13,6,15,25,12,22,18,20,8,19,3,26,1

22 13 17 11  0
 8  2 23  4 24
21  9 14 16  7
 6 10  3 18  5
 1 12 20 15 19

 3 15  0  2 22
 9 18 13 17  5
19  8  7 25 23
20 11 10 24  4
14 21 16 12  6

14 21 17 24  4
10 16 15  9 19
18  8 23 26 20
22 11 13  6  5
 2  0 12  3  7
`

func TestDay04Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 4, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 4, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 4, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day04SampleInput,
			want:  "4512",
		},
		{
			name:  "crlf_and_extra_blank_lines",
			input: "\r\n\r\n" + strings.ReplaceAll(strings.ReplaceAll(day04SampleInput, "\n\n", "\n\n\n"), "\n", "\r\n") + "\r\n  \r\n",
			want:  "4512",
		},
		{
			name: "column_win",
			input: `2,7,12,17,22

 1  2  3  4  5
 6  7  8  9 10
11 12 13 14 15
16 17 18 19 20
21 22 23 24 25
`,
			want: "5830",
		},
		{
			name: "diagonal_does_not_win",
			input: `1,7,13,19,25,5,9,17,21,2,3,4

 1  2  3  4  5
 6  7  8  9 10
11 12 13 14 15
16 17 18 19 20
21 22 23 24 25
`,
			want: "796",
		},
		{
			name: "duplicate_drawn_numbers",
			input: `1,1,2,2,3,4,5

 1  2  3  4  5
 6  7  8  9 10
11 12 13 14 15
16 17 18 19 20
21 22 23 24 25
`,
			want: "1550",
		},
		{
			name: "zero_as_winning_draw",
			input: `1,2,3,4,0

 1  2  3  4  0
 6  7  8  9 10
11 12 13 14 15
16 17 18 19 20
21 22 23 24 25
`,
			want: "0",
		},
		{
			name: "duplicate_value_on_board",
			input: `3,4,5,10

10 10  3  4  5
 6  7  8  9 10
11 12 13 14 15
16 17 18 19 20
21 22 23 24 25
`,
			want: "3000",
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

func TestDay04Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 4, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n "},
		{name: "draws_only_no_boards", input: "1,2,3,4,5\n"},
		{name: "invalid_draw_integer", input: "1,foo,3\n\n1 2 3 4 5\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n21 22 23 24 25\n"},
		{name: "empty_draw_token", input: "1,,2\n\n1 2 3 4 5\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n21 22 23 24 25\n"},
		{name: "board_wrong_row_count", input: "1,2,3,4,5\n\n1 2 3 4 5\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n"},
		{name: "board_wrong_col_count", input: "1,2,3,4,5\n\n1 2 3 4\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n21 22 23 24 25\n"},
		{name: "non_integer_board_cell", input: "1,2,3,4,5\n\n1 2 x 4 5\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n21 22 23 24 25\n"},
		{name: "no_winning_board", input: "1,2,3,4\n\n1 2 3 4 5\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n21 22 23 24 25\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay04Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 4, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day04SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay04Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 4, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 4, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 4, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day04SampleInput,
			want:  "1924",
		},
		{
			name:  "crlf_and_extra_blank_lines",
			input: "\r\n\r\n" + strings.ReplaceAll(strings.ReplaceAll(day04SampleInput, "\n\n", "\n\n\n"), "\n", "\r\n") + "\r\n  \r\n",
			want:  "1924",
		},
		{
			name: "already_won_board_ignored_on_later_draws",
			input: `1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20

 1  2  3  4  5
 6  7  8  9 10
11 12 13 14 15
16 17 18 19 20
21 22 23 24 25

11 12 13 14 15
26 27 28 29 30
31 32 33 34 35
36 37 38 39 40
41 42 43 44 45
`,
			want: "10650",
		},
		{
			name: "subset_of_boards_win",
			input: `1,2,3,4,5

 1  2  3  4  5
 6  7  8  9 10
11 12 13 14 15
16 17 18 19 20
21 22 23 24 25

26 27 28 29 30
31 32 33 34 35
36 37 38 39 40
41 42 43 44 45
46 47 48 49 50
`,
			want: "1550",
		},
		{
			name: "zero_as_last_winning_draw",
			input: `1,2,3,4,5,6,7,8,9,0

 1  2  3  4  5
 6  7  8  9 10
11 12 13 14 15
16 17 18 19 20
21 22 23 24 25

 6  7  8  9  0
26 27 28 29 30
31 32 33 34 35
36 37 38 39 40
41 42 43 44 45
`,
			want: "0",
		},
		{
			name: "single_board_column_win",
			input: `2,7,12,17,22

 1  2  3  4  5
 6  7  8  9 10
11 12 13 14 15
16 17 18 19 20
21 22 23 24 25
`,
			want: "5830",
		},
		{
			name: "diagonal_does_not_win",
			input: `1,7,13,19,25,5,9,17,21,2,3,4

 1  2  3  4  5
 6  7  8  9 10
11 12 13 14 15
16 17 18 19 20
21 22 23 24 25
`,
			want: "796",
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

func TestDay04Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 4, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n "},
		{name: "draws_only_no_boards", input: "1,2,3,4,5\n"},
		{name: "invalid_draw_integer", input: "1,foo,3\n\n1 2 3 4 5\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n21 22 23 24 25\n"},
		{name: "empty_draw_token", input: "1,,2\n\n1 2 3 4 5\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n21 22 23 24 25\n"},
		{name: "board_wrong_row_count", input: "1,2,3,4,5\n\n1 2 3 4 5\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n"},
		{name: "board_wrong_col_count", input: "1,2,3,4,5\n\n1 2 3 4\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n21 22 23 24 25\n"},
		{name: "non_integer_board_cell", input: "1,2,3,4,5\n\n1 2 x 4 5\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n21 22 23 24 25\n"},
		{name: "no_winning_board", input: "1,2,3,4\n\n1 2 3 4 5\n6 7 8 9 10\n11 12 13 14 15\n16 17 18 19 20\n21 22 23 24 25\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay04Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 4, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day04SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
