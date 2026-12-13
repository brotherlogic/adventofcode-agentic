package y2023

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay04Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2023, Day: 4, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 4, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 4, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample",
			input: "" +
				"Card 1: 41 48 83 86 17 | 83 86  6 31 17  9 48 53\n" +
				"Card 2: 13 32 20 16 61 | 61 30 68 82 17 32 24 19\n" +
				"Card 3:  1 21 53 59 44 | 69 82 63 72 16 21 14  1\n" +
				"Card 4: 41 92 73 84 69 | 59 84 76 51 58  5 54 83\n" +
				"Card 5: 87 83 26 28 32 | 88 30 70 12 93 22 82 36\n" +
				"Card 6: 31 18 13 56 72 | 74 77 10 23 35 67 36 11\n",
			want: "13",
		},
		{
			name:  "single_card_zero_matches",
			input: "Card 1: 1 2 3 | 4 5 6\n",
			want:  "0",
		},
		{
			name:  "single_card_one_match",
			input: "Card 1: 1 2 3 | 3 4 5\n",
			want:  "1",
		},
		{
			name:  "single_card_many_matches",
			input: "Card 1: 1 2 3 4 5 6 7 8 9 10 | 10 9 8 7 6 5 4 3 2 1\n",
			want:  "512",
		},
		{
			name:  "extra_whitespace_and_wide_card_id",
			input: "Card   12:  1  2  3 |  3   2  99\n",
			want:  "2",
		},
		{
			name:  "duplicate_winning_numbers_deduplicated",
			input: "Card 1: 7 7 7 | 7 8\n",
			want:  "1",
		},
		{
			name:  "crlf_and_leading_trailing_blank_lines",
			input: "\r\n  \r\nCard 1: 1 2 3 | 1 2\r\n\r\nCard 2: 4 5 | 4",
			want:  "3",
		},
		{
			name:  "zero_valued_card_numbers",
			input: "Card 1: 0 5 | 0 9\n",
			want:  "1",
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

func makeDay04MatchCard(id, count int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Card %d:", id)
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&b, " %d", i)
	}
	b.WriteString(" |")
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&b, " %d", i)
	}
	b.WriteByte('\n')
	return b.String()
}

func TestDay04Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 4, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "missing_colon", input: "Card 1 1 2 | 1 2\n"},
		{name: "wrong_header_prefix", input: "Game 1: 1 2 | 1 2\n"},
		{name: "non_numeric_card_id", input: "Card abc: 1 2 | 1 2\n"},
		{name: "zero_card_id", input: "Card 0: 1 2 | 1 2\n"},
		{name: "negative_card_id", input: "Card -1: 1 2 | 1 2\n"},
		{name: "missing_pipe", input: "Card 1: 1 2 3 4\n"},
		{name: "multiple_pipes", input: "Card 1: 1 2 | 3 | 4\n"},
		{name: "empty_winning_list", input: "Card 1:   | 1 2\n"},
		{name: "empty_owned_list", input: "Card 1: 1 2 |  \n"},
		{name: "non_numeric_winning", input: "Card 1: 1 x | 1 2\n"},
		{name: "non_numeric_owned", input: "Card 1: 1 2 | 1 y\n"},
		{name: "negative_winning", input: "Card 1: -1 2 | 2\n"},
		{name: "negative_owned", input: "Card 1: 1 2 | -2\n"},
		{name: "card_points_overflow", input: makeDay04MatchCard(1, 64)},
		{name: "total_points_sum_overflow", input: makeDay04MatchCard(1, 63) + makeDay04MatchCard(2, 63)},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 4, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Card 1: 41 48 83 86 17 | 83 86 6 31 17 9 48 53\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay04Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2023, Day: 4, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 4, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 4, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample",
			input: "" +
				"Card 1: 41 48 83 86 17 | 83 86  6 31 17  9 48 53\n" +
				"Card 2: 13 32 20 16 61 | 61 30 68 82 17 32 24 19\n" +
				"Card 3:  1 21 53 59 44 | 69 82 63 72 16 21 14  1\n" +
				"Card 4: 41 92 73 84 69 | 59 84 76 51 58  5 54 83\n" +
				"Card 5: 87 83 26 28 32 | 88 30 70 12 93 22 82 36\n" +
				"Card 6: 31 18 13 56 72 | 74 77 10 23 35 67 36 11\n",
			want: "30",
		},
		{
			name:  "single_card_zero_matches",
			input: "Card 1: 1 2 3 | 4 5 6\n",
			want:  "1",
		},
		{
			name:  "single_card_matches_past_end",
			input: "Card 1: 1 2 3 | 1 2 3\n",
			want:  "1",
		},
		{
			name:  "two_cards_first_matches_past_end",
			input: "Card 1: 1 2 3 | 1 2 3\nCard 2: 4 5 | 6 7\n",
			want:  "3",
		},
		{
			name:  "all_zero_matches",
			input: "Card 1: 1 | 2\nCard 2: 3 | 4\nCard 3: 5 | 6\n",
			want:  "3",
		},
		{
			name: "chain_cascade",
			input: "" +
				"Card 1: 1 | 1\n" +
				"Card 2: 2 | 2\n" +
				"Card 3: 3 | 3\n" +
				"Card 4: 4 | 5\n",
			want: "10",
		},
		{
			name:  "extra_whitespace_crlf_and_blank_lines",
			input: "\r\n  \r\nCard   1:  1  2  3 |  1  2\r\n\r\nCard   2: 4 5 | 6\r\nCard 3: 7 8 | 7\r\n",
			want:  "5",
		},
		{
			name:  "duplicate_winning_numbers_deduplicated",
			input: "Card 1: 7 7 7 | 7 8\nCard 2: 1 | 2\nCard 3: 1 | 2\n",
			want:  "4",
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

func makeDay04OverflowCascade() string {
	var b strings.Builder
	for id := 1; id <= 66; id++ {
		b.WriteString(makeDay04MatchCard(id, 65))
	}
	return b.String()
}

func TestDay04Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 4, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "missing_colon", input: "Card 1 1 2 | 1 2\n"},
		{name: "wrong_header_prefix", input: "Game 1: 1 2 | 1 2\n"},
		{name: "non_numeric_card_id", input: "Card abc: 1 2 | 1 2\n"},
		{name: "zero_card_id", input: "Card 0: 1 2 | 1 2\n"},
		{name: "negative_card_id", input: "Card -1: 1 2 | 1 2\n"},
		{name: "missing_pipe", input: "Card 1: 1 2 3 4\n"},
		{name: "multiple_pipes", input: "Card 1: 1 2 | 3 | 4\n"},
		{name: "empty_winning_list", input: "Card 1:   | 1 2\n"},
		{name: "empty_owned_list", input: "Card 1: 1 2 |  \n"},
		{name: "non_numeric_winning", input: "Card 1: 1 x | 1 2\n"},
		{name: "non_numeric_owned", input: "Card 1: 1 2 | 1 y\n"},
		{name: "negative_winning", input: "Card 1: -1 2 | 2\n"},
		{name: "negative_owned", input: "Card 1: 1 2 | -2\n"},
		{name: "card_copy_overflow", input: makeDay04OverflowCascade()},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 4, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Card 1: 41 48 83 86 17 | 83 86 6 31 17 9 48 53\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
