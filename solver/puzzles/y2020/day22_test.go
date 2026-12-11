package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay22Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 22, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 22, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay22Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 22, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample",
			input: "Player 1:\n9\n2\n6\n3\n1\n\n" +
				"Player 2:\n5\n8\n4\n7\n10\n",
			want: "306",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: "\r\n  Player 1:  \r\n\r\n  9 \r\n2\r\n 6\r\n3 \r\n1\r\n\r\n\r\n" +
				"  Player 2: \r\n\t5\r\n8\r\n4\r\n7\r\n 10 \r\n\r\n",
			want: "306",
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

func TestDay22Part1EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 22, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "player1_wins_one_round",
			input: "Player 1:\n10\n\nPlayer 2:\n3\n",
			want:  "23",
		},
		{
			name:  "player2_wins_one_round",
			input: "Player 1:\n2\n\nPlayer 2:\n7\n",
			want:  "16",
		},
		{
			name:  "unequal_deck_lengths",
			input: "Player 1:\n5\n1\n\nPlayer 2:\n4\n",
			want:  "17",
		},
		{
			name:  "multi_round_player1_wins",
			input: "Player 1:\n4\n8\n\nPlayer 2:\n5\n2\n",
			want:  "56",
		},
		{
			name:  "large_card_values_int64",
			input: "Player 1:\n2000000000\n1\n\nPlayer 2:\n2\n",
			want:  "4000000005",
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

func TestDay22Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 22, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_player1_header", input: "9\n2\nPlayer 2:\n5\n8\n"},
		{name: "missing_player2_header", input: "Player 1:\n9\n2\n"},
		{name: "player2_before_player1", input: "Player 2:\n5\n\nPlayer 1:\n9\n"},
		{name: "duplicate_player1_header", input: "Player 1:\n9\nPlayer 1:\n2\nPlayer 2:\n5\n"},
		{name: "duplicate_player2_header", input: "Player 1:\n9\nPlayer 2:\n5\nPlayer 2:\n8\n"},
		{name: "unexpected_player3_header", input: "Player 1:\n9\nPlayer 2:\n5\nPlayer 3:\n7\n"},
		{name: "empty_player1_deck", input: "Player 1:\n\nPlayer 2:\n5\n"},
		{name: "empty_player2_deck", input: "Player 1:\n9\n\nPlayer 2:\n"},
		{name: "card_before_header", input: "1\nPlayer 1:\n9\nPlayer 2:\n5\n"},
		{name: "non_integer_card", input: "Player 1:\nabc\nPlayer 2:\n5\n"},
		{name: "zero_card", input: "Player 1:\n0\nPlayer 2:\n5\n"},
		{name: "negative_card", input: "Player 1:\n-1\nPlayer 2:\n5\n"},
		{name: "duplicate_card_same_deck", input: "Player 1:\n9\n9\nPlayer 2:\n5\n"},
		{name: "duplicate_card_across_decks", input: "Player 1:\n9\n2\nPlayer 2:\n2\n8\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay22Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 22, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Player 1:\n9\n\nPlayer 2:\n5\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
