package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay23Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 23, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 23, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay23Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 23, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample_100_moves",
			input: "389125467",
			want:  "67384529",
		},
		{
			name:  "crlf_and_surrounding_whitespace",
			input: "\r\n  389125467 \r\n",
			want:  "67384529",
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

func TestDay23Simulate10Moves(t *testing.T) {
	cups := []int{3, 8, 9, 1, 2, 5, 4, 6, 7}

	tests := []struct {
		name  string
		moves int
		want  string
	}{
		{name: "after_1_move", moves: 1, want: "54673289"},
		{name: "after_2_moves", moves: 2, want: "32546789"},
		{name: "after_10_moves", moves: 10, want: "92658374"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := simulateDay23Cups(context.Background(), cups, tc.moves)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay23Part1EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 23, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "four_cups_circle",
			input: "1234",
			want:  "234",
		},
		{
			name:  "five_cups_100_moves",
			input: "32415",
			want:  "5324",
		},
		{
			name:  "non_contiguous_labels",
			input: "1357",
			want:  "357",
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

	// Verify 1 move on "32415" yields "3524" clockwise after cup 1.
	gotOneMove, err := simulateDay23Cups(context.Background(), []int{3, 2, 4, 1, 5}, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotOneMove != "3524" {
		t.Fatalf("after 1 move on 32415: got %q, want %q", gotOneMove, "3524")
	}
}

func TestDay23Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 23, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n"},
		{name: "one_cup", input: "1"},
		{name: "three_cups", input: "123"},
		{name: "contains_zero", input: "01234"},
		{name: "non_digit", input: "389a25467"},
		{name: "internal_whitespace", input: "389 125467"},
		{name: "multiple_lines", input: "3891\n25467"},
		{name: "duplicate_label", input: "389125463"},
		{name: "missing_cup_one", input: "23456"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay23Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 23, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "389125467")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay23Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 23, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 23, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay23Part2Example(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 23, 2) to be registered")
	}

	got, err := fn(context.Background(), "\r\n  389125467 \r\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "149245887792" {
		t.Fatalf("got %q, want %q", got, "149245887792")
	}
}

func TestDay23Part2SmallExtension(t *testing.T) {
	initial := []int{5, 4, 3, 2, 1}

	tests := []struct {
		name      string
		totalCups int
		moves     int
		want1     int32
		want2     int32
		wantProd  int64
	}{
		{
			name:      "10_cups_1_move",
			totalCups: 10,
			moves:     1,
			want1:     4,
			want2:     3,
			wantProd:  12,
		},
		{
			name:      "10_cups_2_moves",
			totalCups: 10,
			moves:     2,
			want1:     6,
			want2:     7,
			wantProd:  42,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			next, err := playDay23CupsExtended(context.Background(), initial, tc.totalCups, tc.moves)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			c1 := next[1]
			c2 := next[c1]
			if c1 != tc.want1 || c2 != tc.want2 {
				t.Fatalf("cups after 1 = (%d, %d), want (%d, %d)", c1, c2, tc.want1, tc.want2)
			}
			if prod := day23Part2Product(next); prod != tc.wantProd {
				t.Fatalf("product = %d, want %d", prod, tc.wantProd)
			}
		})
	}
}

func TestDay23Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 23, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n"},
		{name: "one_cup", input: "1"},
		{name: "three_cups", input: "123"},
		{name: "contains_zero", input: "01234"},
		{name: "non_digit", input: "389a25467"},
		{name: "internal_whitespace", input: "389 125467"},
		{name: "multiple_lines", input: "3891\n25467"},
		{name: "duplicate_label", input: "389125463"},
		{name: "missing_cup_one", input: "23456"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay23Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 23, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "389125467")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
