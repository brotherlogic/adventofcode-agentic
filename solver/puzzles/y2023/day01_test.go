package y2023

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay01Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2023, Day: 1, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 1, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 1, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "1abc2\npqr3stu8vwx\na1b2c3d4e5f\ntreb7uchet\n",
			want:  "142",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n  1abc2 \r\n\r\npqr3stu8vwx\r\n",
			want:  "50",
		},
		{
			name:  "single_digit",
			input: "treb7uchet",
			want:  "77",
		},
		{
			name:  "only_digits",
			input: "9081",
			want:  "91",
		},
		{
			name:  "leading_zero_digit",
			input: "a0b5c",
			want:  "5",
		},
		{
			name:  "single_zero_digit",
			input: "a0b",
			want:  "0",
		},
		{
			name:  "trailing_zero_digit",
			input: "a5b0c",
			want:  "50",
		},
		{
			name:  "multiple_identical_digits",
			input: "x4y4z4",
			want:  "44",
		},
		{
			name:  "adjacent_digits",
			input: "abc12def",
			want:  "12",
		},
		{
			name:  "no_trailing_newline",
			input: "1abc2\npqr3stu8vwx",
			want:  "50",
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

func TestDay01Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 1, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "no_digits", input: "abcdef\n"},
		{name: "mixed_valid_and_no_digits", input: "1abc2\nnodigits\n3def4\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay01Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 1, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1abc2\npqr3stu8vwx\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay01Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2023, Day: 1, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 1, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 1, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "two1nine\neightwothree\nabcone2threexyz\nxtwone3four\n4nineeightseven2\nzoneight234\n7pqrstsixteen\n",
			want:  "281",
		},
		{
			name:  "overlapping_twone",
			input: "twone",
			want:  "21",
		},
		{
			name:  "overlapping_oneight",
			input: "oneight",
			want:  "18",
		},
		{
			name:  "overlapping_eightwo",
			input: "eightwo",
			want:  "82",
		},
		{
			name:  "overlapping_eighthree",
			input: "eighthree",
			want:  "83",
		},
		{
			name:  "overlapping_sevenine",
			input: "sevenine",
			want:  "79",
		},
		{
			name:  "overlapping_fiveight",
			input: "fiveight",
			want:  "58",
		},
		{
			name:  "overlapping_nineight",
			input: "nineight",
			want:  "98",
		},
		{
			name:  "overlapping_threeight",
			input: "threeight",
			want:  "38",
		},
		{
			name:  "single_spelled_digit",
			input: "abcone",
			want:  "11",
		},
		{
			name:  "single_numeric_digit",
			input: "treb7uchet",
			want:  "77",
		},
		{
			name:  "zero_word_ignored_with_digits",
			input: "zero1zero\ntwzero3\n",
			want:  "44",
		},
		{
			name:  "all_spelled_digits_individually",
			input: "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\n",
			want:  "495",
		},
		{
			name:  "all_spelled_digits_combined",
			input: "onetwothreefourfivesixseveneightnine",
			want:  "19",
		},
		{
			name:  "crlf_whitespace_blank_lines_no_trailing_newline",
			input: "\r\n  two1nine \r\n\r\n  7pqrstsixteen",
			want:  "105",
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

func TestDay01Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 1, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "no_digits", input: "abcdef\n"},
		{name: "spelled_zero_only", input: "zero\n"},
		{name: "mixed_valid_and_no_digits", input: "two1nine\nnodigits\n3four\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay01Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 1, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "two1nine\neightwothree\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
