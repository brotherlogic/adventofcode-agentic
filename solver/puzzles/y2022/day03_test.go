package y2022

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay03Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 3, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 3, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 3, 1) to be registered")
	}

	sample := "vJrwpWtwJgWrhcsFMMfFFhFp\n" +
		"jqHRNqRjqzjGDLGLrsFMfFZSrLrFZsSL\n" +
		"PmmdzqPrVvPwwTWBwg\n" +
		"wMqvLMZHhHMvwLHjbvcjnnSBnvTQFn\n" +
		"ttgJtRGJQctTZtZT\n" +
		"CrZsJsPPZsGzwwsLwLmpwMDw\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: sample,
			want:  "157",
		},
		{
			name:  "rucksack_1_p",
			input: "vJrwpWtwJgWrhcsFMMfFFhFp\n",
			want:  "16",
		},
		{
			name:  "rucksack_2_L",
			input: "jqHRNqRjqzjGDLGLrsFMfFZSrLrFZsSL\n",
			want:  "38",
		},
		{
			name:  "rucksack_3_P",
			input: "PmmdzqPrVvPwwTWBwg\n",
			want:  "42",
		},
		{
			name:  "rucksack_4_v",
			input: "wMqvLMZHhHMvwLHjbvcjnnSBnvTQFn\n",
			want:  "22",
		},
		{
			name:  "rucksack_5_t",
			input: "ttgJtRGJQctTZtZT\n",
			want:  "20",
		},
		{
			name:  "rucksack_6_s",
			input: "CrZsJsPPZsGzwwsLwLmpwMDw\n",
			want:  "19",
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n  vJrwpWtwJgWrhcsFMMfFFhFp \r\n\r\n" +
				"jqHRNqRjqzjGDLGLrsFMfFZSrLrFZsSL\r\n" +
				"\tPmmdzqPrVvPwwTWBwg\t\r\n" +
				"wMqvLMZHhHMvwLHjbvcjnnSBnvTQFn\r\n" +
				"ttgJtRGJQctTZtZT\r\n\r\n" +
				"CrZsJsPPZsGzwwsLwLmpwMDw\r\n\r\n",
			want: "157",
		},
		{name: "min_lowercase_a", input: "aa\n", want: "1"},
		{name: "max_lowercase_z", input: "zz\n", want: "26"},
		{name: "min_uppercase_A", input: "AA\n", want: "27"},
		{name: "max_uppercase_Z", input: "ZZ\n", want: "52"},
		{name: "duplicate_common_item", input: "ppcpdp\n", want: "16"},
		{name: "case_sensitive_A_only", input: "aAbA\n", want: "27"},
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

func TestDay03Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 3, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "odd_length", input: "abc\n"},
		{name: "invalid_digit", input: "a1b1\n"},
		{name: "invalid_symbol", input: "a-a-\n"},
		{name: "no_common_item", input: "abCD\n"},
		{name: "case_mismatch_no_common", input: "aA\n"},
		{name: "multiple_common_items", input: "abccba\n"},
		{name: "multiple_common_items_2", input: "abABab\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 3, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "vJrwpWtwJgWrhcsFMMfFFhFp\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
