package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay15Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 15, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 15, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 15, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "spec_sample_0_3_6", input: "0,3,6\n", want: "436"},
		{name: "spec_sample_1_3_2", input: "1,3,2", want: "1"},
		{name: "spec_sample_2_1_3", input: "2,1,3", want: "10"},
		{name: "spec_sample_1_2_3", input: "1,2,3", want: "27"},
		{name: "spec_sample_2_3_1", input: "2,3,1", want: "78"},
		{name: "spec_sample_3_2_1", input: "3,2,1", want: "438"},
		{name: "spec_sample_3_1_2", input: "3,1,2", want: "1836"},
		{name: "whitespace_and_crlf", input: "  0, 3, 6 \r\n", want: "436"},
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

func TestDay15MemoryGameEdgeCases(t *testing.T) {
	// Turns 1..10 for starting numbers 0,3,6 from the puzzle specification.
	wantFirstTen := []int{0, 3, 6, 0, 3, 3, 1, 0, 4, 0}
	for i, want := range wantFirstTen {
		turn := i + 1
		got, err := playDay15MemoryGame(context.Background(), []int{0, 3, 6}, turn)
		if err != nil {
			t.Fatalf("turn %d unexpected error: %v", turn, err)
		}
		if got != want {
			t.Fatalf("turn %d: got %d, want %d", turn, got, want)
		}
	}

	tests := []struct {
		name       string
		starting   []int
		targetTurn int
		want       int
	}{
		{
			name:       "single_starting_number_turn_6",
			starting:   []int{0},
			targetTurn: 6,
			want:       0,
		},
		{
			name:       "single_starting_number_turn_5",
			starting:   []int{0},
			targetTurn: 5,
			want:       2,
		},
		{
			name:       "target_within_starting_numbers",
			starting:   []int{10, 20, 30},
			targetTurn: 2,
			want:       20,
		},
		{
			name:       "repeated_starting_numbers",
			starting:   []int{1, 1},
			targetTurn: 3,
			want:       1,
		},
		{
			name:       "starting_number_exceeds_target_turn_unique",
			starting:   []int{5000, 0},
			targetTurn: 3,
			want:       0,
		},
		{
			name:       "starting_number_exceeds_target_turn_repeated",
			starting:   []int{5000, 5000},
			targetTurn: 3,
			want:       1,
		},
		{
			name:       "starting_number_exceeds_target_turn_repeated_turn_4",
			starting:   []int{5000, 5000},
			targetTurn: 4,
			want:       0,
		},
		{
			name:       "starting_number_exceeds_target_turn_gap_turn_5",
			starting:   []int{5000, 2, 5000},
			targetTurn: 5,
			want:       2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := playDay15MemoryGame(context.Background(), tc.starting, tc.targetTurn)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestDay15Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 15, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "non_numeric", input: "0,a,6"},
		{name: "empty_middle_token", input: "0,,6"},
		{name: "trailing_comma", input: "0,3,"},
		{name: "leading_comma", input: ",0,3"},
		{name: "negative_number", input: "0,-1,6"},
		{name: "integer_overflow", input: "0,999999999999999999999999999999,6"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay15Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 15, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0,3,6")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay15Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 15, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 15, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 15, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "spec_sample_0_3_6", input: "0,3,6\n", want: "175594"},
		{name: "spec_sample_1_3_2", input: "1,3,2", want: "2578"},
		{name: "spec_sample_2_1_3", input: "2,1,3", want: "3544142"},
		{name: "spec_sample_1_2_3", input: "1,2,3", want: "261214"},
		{name: "spec_sample_2_3_1", input: "2,3,1", want: "6895259"},
		{name: "spec_sample_3_2_1", input: "3,2,1", want: "18"},
		{name: "spec_sample_3_1_2", input: "3,1,2", want: "362"},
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

func TestDay15Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 15, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "non_numeric", input: "0,a,6"},
		{name: "empty_middle_token", input: "0,,6"},
		{name: "trailing_comma", input: "0,3,"},
		{name: "leading_comma", input: ",0,3"},
		{name: "negative_number", input: "0,-1,6"},
		{name: "integer_overflow", input: "0,999999999999999999999999999999,6"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay15Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 15, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0,3,6")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
