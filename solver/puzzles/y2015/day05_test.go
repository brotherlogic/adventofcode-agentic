package y2015

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay05Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 5, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 5, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 5, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "nice_example_1", input: "ugknbfddgicrmopn", want: "1"},
		{name: "nice_overlapping_aaa", input: "aaa", want: "1"},
		{name: "naughty_no_double", input: "jchzalrnumimnmhp", want: "0"},
		{name: "naughty_contains_xy", input: "haegwjzuvuyypxyu", want: "0"},
		{name: "naughty_one_vowel", input: "dvszwmarrgswjxmb", want: "0"},
		{
			name:  "combined_examples",
			input: "ugknbfddgicrmopn\naaa\njchzalrnumimnmhp\nhaegwjzuvuyypxyu\ndvszwmarrgswjxmb\n",
			want:  "2",
		},
		{name: "disallowed_ab", input: "aaab", want: "0"},
		{name: "disallowed_cd", input: "aaacd", want: "0"},
		{name: "disallowed_pq", input: "aaapq", want: "0"},
		{name: "disallowed_xy", input: "aaaxy", want: "0"},
		{name: "y_not_a_vowel", input: "ayyeyy", want: "0"},
		{name: "empty", input: "", want: "0"},
		{name: "whitespace_only", input: " \t\r\n ", want: "0"},
		{name: "crlf_and_blank_lines", input: "ugknbfddgicrmopn\r\n\r\naaa\r\n", want: "2"},
		{name: "single_char", input: "a", want: "0"},
		{name: "three_vowels_double_at_end", input: "aeibcc", want: "1"},
		{name: "two_vowels_with_double", input: "aebcc", want: "0"},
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

func TestDay05Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 5, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "ugknbfddgicrmopn")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay05Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 5, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 5, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 5, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "nice_example_1", input: "qjhvhtzxzqqjkmpb", want: "1"},
		{name: "nice_overlapping_rules", input: "xxyxx", want: "1"},
		{name: "naughty_no_repeat_between", input: "uurcxstgmygtbstg", want: "0"},
		{name: "naughty_no_pair_twice", input: "ieodomkazucvgmuy", want: "0"},
		{
			name:  "combined_examples",
			input: "qjhvhtzxzqqjkmpb\nxxyxx\nuurcxstgmygtbstg\nieodomkazucvgmuy\n",
			want:  "2",
		},
		{name: "naughty_overlapping_aaa", input: "aaa", want: "0"},
		{name: "nice_four_same_letters", input: "aaaa", want: "1"},
		{name: "nice_pair_and_repeat_xyxy", input: "xyxy", want: "1"},
		{name: "naughty_pair_only_xyabxy", input: "xyabxy", want: "0"},
		{name: "naughty_pair_only_aabcdefgaa", input: "aabcdefgaa", want: "0"},
		{name: "naughty_repeat_only_xyx", input: "xyx", want: "0"},
		{name: "nice_aaabaa", input: "aaabaa", want: "1"},
		{name: "nice_ababa", input: "ababa", want: "1"},
		{name: "empty", input: "", want: "0"},
		{name: "whitespace_only", input: " \t\r\n ", want: "0"},
		{name: "single_char", input: "a", want: "0"},
		{name: "crlf_and_blank_lines", input: "qjhvhtzxzqqjkmpb\r\n\r\nxxyxx\r\n", want: "2"},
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

func TestDay05Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 5, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "qjhvhtzxzqqjkmpb")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
