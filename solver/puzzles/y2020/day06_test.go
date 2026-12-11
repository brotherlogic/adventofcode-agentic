package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay06Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 6, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 6, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 6, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_group_sample",
			input: "abcx\nabcy\nabcz\n",
			want:  "6",
		},
		{
			name:  "five_group_sample",
			input: "abc\n\na\nb\nc\n\nab\nac\n\na\na\na\na\n\nb\n",
			want:  "11",
		},
		{
			name:  "single_person_single_answer",
			input: "z\n",
			want:  "1",
		},
		{
			name:  "duplicate_answers_within_person",
			input: "aabbcc\nabc\n",
			want:  "3",
		},
		{
			name:  "all_26_questions",
			input: "abcdefghijklmnopqrstuvwxyz\n",
			want:  "26",
		},
		{
			name:  "crlf_extra_blank_lines_spaces_no_trailing_newline",
			input: "\r\n\r\n  abc  \r\n\r\n\r\n a \r\n b\t\r\n c \r\n\r\n ab\r\nac\r\n\r\na\r\na\r\na\r\na\r\n\r\nb",
			want:  "11",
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

func TestDay06Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 6, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n\n"},
		{name: "uppercase_char", input: "Abc\n"},
		{name: "digit_char", input: "ab1\n"},
		{name: "symbol_char", input: "ab!\n"},
		{name: "internal_space", input: "a b\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay06Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 6, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "abc\n\na\nb\nc\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay06Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 6, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 6, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 6, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "five_group_sample",
			input: "abc\n\na\nb\nc\n\nab\nac\n\na\na\na\na\n\nb\n",
			want:  "6",
		},
		{
			name:  "single_group_partial_overlap",
			input: "abcx\nabcy\nabcz\n",
			want:  "3",
		},
		{
			name:  "single_person_single_answer",
			input: "z\n",
			want:  "1",
		},
		{
			name:  "no_common_answers_across_group",
			input: "ab\ncd\nef\n",
			want:  "0",
		},
		{
			name:  "duplicate_answers_within_person",
			input: "aabbcc\nabbc\n",
			want:  "3",
		},
		{
			name:  "all_26_questions_unanimous",
			input: "abcdefghijklmnopqrstuvwxyz\nzyxwvutsrqponmlkjihgfedcba\n",
			want:  "26",
		},
		{
			name:  "crlf_extra_blank_lines_spaces_no_trailing_newline",
			input: "\r\n\r\n  abc  \r\n\r\n\r\n a \r\n b\t\r\n c \r\n\r\n ab\r\nac\r\n\r\na\r\na\r\na\r\na\r\n\r\nb",
			want:  "6",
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

func TestDay06Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 6, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n\n"},
		{name: "uppercase_char", input: "Abc\n"},
		{name: "digit_char", input: "ab1\n"},
		{name: "symbol_char", input: "ab!\n"},
		{name: "internal_space", input: "a b\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay06Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 6, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "abc\n\na\nb\nc\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
