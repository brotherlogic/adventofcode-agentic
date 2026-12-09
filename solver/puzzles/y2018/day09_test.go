package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay09Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 9, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 9, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 9, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample_9_25",
			input: "9 players; last marble is worth 25 points",
			want:  "32",
		},
		{
			name:  "sample_9_25_crlf_whitespace",
			input: "\r\n  9 players; last marble is worth 25 points  \r\n",
			want:  "32",
		},
		{
			name:  "sample_10_1618",
			input: "10 players; last marble is worth 1618 points",
			want:  "8317",
		},
		{
			name:  "sample_13_7999",
			input: "13 players; last marble is worth 7999 points",
			want:  "146373",
		},
		{
			name:  "sample_17_1104",
			input: "17 players; last marble is worth 1104 points",
			want:  "2764",
		},
		{
			name:  "sample_21_6111",
			input: "21 players; last marble is worth 6111 points",
			want:  "54718",
		},
		{
			name:  "sample_30_5807",
			input: "30 players; last marble is worth 5807 points",
			want:  "37305",
		},
		{
			name:  "edge_zero_marbles",
			input: "5 players; last marble is worth 0 points",
			want:  "0",
		},
		{
			name:  "edge_below_23_marbles",
			input: "5 players; last marble is worth 22 points",
			want:  "0",
		},
		{
			name:  "edge_single_player_23_marbles",
			input: "1 players; last marble is worth 23 points",
			want:  "32",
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

func TestDay09Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 9, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n  "},
		{name: "zero_players", input: "0 players; last marble is worth 25 points"},
		{name: "negative_players", input: "-1 players; last marble is worth 25 points"},
		{name: "negative_last_marble", input: "9 players; last marble is worth -25 points"},
		{name: "malformed_text", input: "9 players; last marble 25"},
		{name: "extra_trailing_text", input: "9 players; last marble is worth 25 points extra"},
		{name: "extra_line", input: "9 players; last marble is worth 25 points\n10 players; last marble is worth 1618 points"},
		{name: "huge_last_marble", input: "9 players; last marble is worth 999999999999 points"},
		{name: "huge_player_count", input: "999999999999 players; last marble is worth 25 points"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay09Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 9, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "10 players; last marble is worth 1618 points")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
