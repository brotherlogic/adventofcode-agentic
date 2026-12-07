package y2015

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay11Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 11, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 11, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11IsValidPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{name: "contains_forbidden_i_and_l", password: "hijklmmn", want: false},
		{name: "missing_straight", password: "abbceffg", want: false},
		{name: "only_one_pair", password: "abbcegjk", want: false},
		{name: "valid_abcdffaa", password: "abcdffaa", want: true},
		{name: "valid_ghjaabcc", password: "ghjaabcc", want: true},
		{name: "same_letter_pairs_only", password: "aaaaabcd", want: false},
		{name: "overlapping_triple_and_second_pair", password: "abcaaabb", want: true},
		{name: "contains_forbidden_i", password: "abcieeff", want: false},
		{name: "contains_forbidden_o", password: "abcoeeff", want: false},
		{name: "contains_forbidden_l", password: "abcleeff", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := isValidDay11Password([]byte(tc.password))
			if got != tc.want {
				t.Fatalf("isValidDay11Password(%q) = %v, want %v", tc.password, got, tc.want)
			}
		})
	}
}

func TestDay11Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 11, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "abcdefgh", input: "abcdefgh", want: "abcdffaa"},
		{name: "ghijklmn", input: "ghijklmn", want: "ghjaabcc"},
		{name: "whitespace_and_crlf", input: "  abcdefgh\r\n", want: "abcdffaa"},
		{name: "already_valid_advances_to_next", input: "abcdffaa", want: "abcdffbb"},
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

func TestDay11Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 11, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "too_short", input: "abcdefg"},
		{name: "too_long", input: "abcdefghi"},
		{name: "uppercase", input: "Abcdefgh"},
		{name: "digits", input: "abcd1234"},
		{name: "internal_whitespace", input: "abcd efgh"},
		{name: "overflow_zzzzzzzz", input: "zzzzzzzz"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay11Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 11, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "abcdefgh")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay11Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 11, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 11, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 11, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "abcdefgh", input: "abcdefgh", want: "abcdffbb"},
		{name: "ghijklmn", input: "ghijklmn", want: "ghjbbcdd"},
		{name: "whitespace_and_crlf", input: "  abcdefgh\r\n", want: "abcdffbb"},
		{name: "already_valid_advances_twice", input: "abcdffaa", want: "abcdffcc"},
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

func TestDay11Part2InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 11, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "too_short", input: "abcdefg"},
		{name: "too_long", input: "abcdefghi"},
		{name: "uppercase", input: "Abcdefgh"},
		{name: "digits", input: "abcd1234"},
		{name: "internal_whitespace", input: "abcd efgh"},
		{name: "overflow_zzzzzzzz", input: "zzzzzzzz"},
		{name: "second_search_exhausted", input: "zzzzxxyy"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay11Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 11, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "abcdefgh")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
