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

func TestDay09Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 9, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 9, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 9, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "edge_zero_marbles",
			input: "9 players; last marble is worth 0 points",
			want:  "0",
		},
		{
			name:  "edge_one_marble_scaled_to_100",
			input: "9 players; last marble is worth 1 points",
			want:  "107",
		},
		{
			name:  "sample_9_25",
			input: "9 players; last marble is worth 25 points",
			want:  "22563",
		},
		{
			name:  "sample_9_25_crlf_whitespace",
			input: "\r\n  9 players; last marble is worth 25 points  \r\n",
			want:  "22563",
		},
		{
			name:  "sample_10_1618",
			input: "10 players; last marble is worth 1618 points",
			want:  "74765078",
		},
		{
			name:  "sample_13_7999",
			input: "13 players; last marble is worth 7999 points",
			want:  "1406506154",
		},
		{
			name:  "sample_17_1104",
			input: "17 players; last marble is worth 1104 points",
			want:  "20548882",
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

func TestDay09Part2MatchesScaledPart1(t *testing.T) {
	fn1, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 9, Part: 1})
	if !ok || fn1 == nil {
		t.Fatalf("expected (2018, 9, 1) to be registered")
	}
	fn2, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 9, Part: 2})
	if !ok || fn2 == nil {
		t.Fatalf("expected (2018, 9, 2) to be registered")
	}

	tests := []struct {
		name       string
		inputPart2 string
		inputPart1 string
	}{
		{
			name:       "9_players_25",
			inputPart2: "9 players; last marble is worth 25 points",
			inputPart1: "9 players; last marble is worth 2500 points",
		},
		{
			name:       "10_players_1618",
			inputPart2: "10 players; last marble is worth 1618 points",
			inputPart1: "10 players; last marble is worth 161800 points",
		},
		{
			name:       "30_players_58",
			inputPart2: "30 players; last marble is worth 58 points",
			inputPart1: "30 players; last marble is worth 5800 points",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got1, err := fn1(context.Background(), tc.inputPart1)
			if err != nil {
				t.Fatalf("part 1 unexpected error: %v", err)
			}
			got2, err := fn2(context.Background(), tc.inputPart2)
			if err != nil {
				t.Fatalf("part 2 unexpected error: %v", err)
			}
			if got2 != got1 {
				t.Fatalf("part 2 got %q, part 1 (100x) got %q", got2, got1)
			}
		})
	}
}

func TestDay09Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 9, 2) to be registered")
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
		{name: "scaled_last_marble_overflow", input: "9 players; last marble is worth 500001 points"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay09Part2ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 9, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "10 players; last marble is worth 1618 points")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
