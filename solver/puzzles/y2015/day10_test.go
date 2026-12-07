package y2015

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay10Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 10, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 10, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10LookAndSayStep(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single_one", input: "1", want: "11"},
		{name: "two_ones", input: "11", want: "21"},
		{name: "two_then_one", input: "21", want: "1211"},
		{name: "one_two_one_one", input: "1211", want: "111221"},
		{name: "three_ones_two_twos_one_one", input: "111221", want: "312211"},
		{name: "two_one_one", input: "211", want: "1221"},
		{name: "zero_digit", input: "0", want: "10"},
		{name: "two_nines", input: "99", want: "29"},
		{name: "ten_ones_multidigit_count", input: "1111111111", want: "101"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := lookAndSayStep(context.Background(), []byte(tc.input), nil)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if string(got) != tc.want {
				t.Fatalf("got %q, want %q", string(got), tc.want)
			}
		})
	}
}

func TestDay10LookAndSayLength(t *testing.T) {
	tests := []struct {
		name       string
		seed       string
		iterations int
		want       int
	}{
		{name: "zero_iterations", seed: "1", iterations: 0, want: 1},
		{name: "one_iteration", seed: "1", iterations: 1, want: 2},
		{name: "two_iterations", seed: "1", iterations: 2, want: 2},
		{name: "three_iterations", seed: "1", iterations: 3, want: 4},
		{name: "four_iterations", seed: "1", iterations: 4, want: 6},
		{name: "five_iterations", seed: "1", iterations: 5, want: 6},
		{name: "forty_iterations", seed: "1", iterations: 40, want: 82350},
		{name: "fifty_iterations", seed: "1", iterations: 50, want: 1166642},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := lookAndSayLength(context.Background(), []byte(tc.seed), tc.iterations)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestDay10Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 10, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "seed_1", input: "1", want: "82350"},
		{name: "seed_211", input: "211", want: "86710"},
		{name: "seed_111221", input: "111221", want: "237746"},
		{name: "whitespace_and_crlf", input: "  1\r\n", want: "82350"},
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

func TestDay10Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 10, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "letters_in_input", input: "12a3"},
		{name: "internal_space", input: "12 34"},
		{name: "internal_newline", input: "12\n34"},
		{name: "negative_sign", input: "-123"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay10Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 10, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay10Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 10, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 10, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 10, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "seed_1", input: "1", want: "1166642"},
		{name: "seed_211", input: "211", want: "1227900"},
		{name: "seed_111221", input: "111221", want: "3369156"},
		{name: "whitespace_and_crlf", input: "  1\r\n", want: "1166642"},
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

func TestDay10Part2InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 10, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "letters_in_input", input: "12a3"},
		{name: "internal_space", input: "12 34"},
		{name: "internal_newline", input: "12\n34"},
		{name: "negative_sign", input: "-123"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay10Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 10, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
