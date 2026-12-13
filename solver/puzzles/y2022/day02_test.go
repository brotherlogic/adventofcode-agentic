package y2022

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay02Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 2, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 2, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "A Y\nB X\nC Z\n",
			want:  "15",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n  A   Y \r\n\r\nB\tX\r\nC Z\r\n\r\n",
			want:  "15",
		},
		{name: "rock_vs_rock", input: "A X\n", want: "4"},
		{name: "rock_vs_paper", input: "A Y\n", want: "8"},
		{name: "rock_vs_scissors", input: "A Z\n", want: "3"},
		{name: "paper_vs_rock", input: "B X\n", want: "1"},
		{name: "paper_vs_paper", input: "B Y\n", want: "5"},
		{name: "paper_vs_scissors", input: "B Z\n", want: "9"},
		{name: "scissors_vs_rock", input: "C X\n", want: "7"},
		{name: "scissors_vs_paper", input: "C Y\n", want: "2"},
		{name: "scissors_vs_scissors", input: "C Z\n", want: "6"},
		{
			name:  "all_nine_rounds",
			input: "A X\nA Y\nA Z\nB X\nB Y\nB Z\nC X\nC Y\nC Z\n",
			want:  "45",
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

func TestDay02Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 2, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_second_column", input: "A\n"},
		{name: "extra_column", input: "A Y Z\n"},
		{name: "invalid_opponent", input: "D X\n"},
		{name: "lowercase_opponent", input: "a X\n"},
		{name: "invalid_response", input: "A W\n"},
		{name: "lowercase_response", input: "A x\n"},
		{name: "multi_char_opponent", input: "AA X\n"},
		{name: "multi_char_response", input: "A XX\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay02Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 2, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "A Y\nB X\nC Z\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay02Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 2, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 2, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 2, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "A Y\nB X\nC Z\n",
			want:  "12",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n  A   Y \r\n\r\nB\tX\r\nC Z\r\n\r\n",
			want:  "12",
		},
		{name: "rock_lose", input: "A X\n", want: "3"},
		{name: "rock_draw", input: "A Y\n", want: "4"},
		{name: "rock_win", input: "A Z\n", want: "8"},
		{name: "paper_lose", input: "B X\n", want: "1"},
		{name: "paper_draw", input: "B Y\n", want: "5"},
		{name: "paper_win", input: "B Z\n", want: "9"},
		{name: "scissors_lose", input: "C X\n", want: "2"},
		{name: "scissors_draw", input: "C Y\n", want: "6"},
		{name: "scissors_win", input: "C Z\n", want: "7"},
		{
			name:  "all_nine_rounds",
			input: "A X\nA Y\nA Z\nB X\nB Y\nB Z\nC X\nC Y\nC Z\n",
			want:  "45",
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

func TestDay02Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 2, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_second_column", input: "A\n"},
		{name: "extra_column", input: "A Y Z\n"},
		{name: "invalid_opponent", input: "D X\n"},
		{name: "lowercase_opponent", input: "a X\n"},
		{name: "invalid_response", input: "A W\n"},
		{name: "lowercase_response", input: "A x\n"},
		{name: "multi_char_opponent", input: "AA X\n"},
		{name: "multi_char_response", input: "A XX\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay02Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 2, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "A Y\nB X\nC Z\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
