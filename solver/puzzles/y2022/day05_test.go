package y2022

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay05Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 5, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 5, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 5, 1) to be registered")
	}

	sample := "    [D]    \n" +
		"[N] [C]    \n" +
		"[Z] [M] [P]\n" +
		" 1   2   3 \n" +
		"\n" +
		"move 1 from 2 to 1\n" +
		"move 3 from 1 to 3\n" +
		"move 2 from 2 to 1\n" +
		"move 1 from 1 to 2\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: sample,
			want:  "CMZ",
		},
		{
			name: "sample_trimmed_trailing_spaces",
			input: "    [D]\n" +
				"[N] [C]\n" +
				"[Z] [M] [P]\n" +
				" 1   2   3\n" +
				"\n" +
				"move 1 from 2 to 1\n" +
				"move 3 from 1 to 3\n" +
				"move 2 from 2 to 1\n" +
				"move 1 from 1 to 2\n",
			want: "CMZ",
		},
		{
			name: "crlf_and_extra_blank_lines",
			input: "\r\n    [D]    \r\n" +
				"[N] [C]    \r\n" +
				"[Z] [M] [P]\r\n" +
				" 1   2   3 \r\n" +
				"\r\n\r\n" +
				"move 1 from 2 to 1\r\n" +
				"move 3 from 1 to 3\r\n\r\n" +
				"move 2 from 2 to 1\r\n" +
				"move 1 from 1 to 2\r\n\r\n",
			want: "CMZ",
		},
		{
			name: "multi_crate_reverses_order",
			input: "[A]    \n" +
				"[B]    \n" +
				"[C] [X]\n" +
				" 1   2 \n" +
				"\n" +
				"move 3 from 1 to 2\n",
			want: "C",
		},
		{
			name: "zero_moves_after_separator",
			input: "    [D]    \n" +
				"[N] [C]    \n" +
				"[Z] [M] [P]\n" +
				" 1   2   3 \n" +
				"\n",
			want: "NDP",
		},
		{
			name: "initially_empty_stack_and_emptied_stack",
			input: "[A]        \n" +
				"[B]     [C]\n" +
				" 1   2   3 \n" +
				"\n" +
				"move 2 from 1 to 2\n" +
				"move 1 from 3 to 1\n" +
				"move 1 from 2 to 3\n",
			want: "CAB",
		},
		{
			name: "self_move_and_zero_count",
			input: "[A] [B]\n" +
				"[C] [D]\n" +
				" 1   2 \n" +
				"\n" +
				"move 2 from 1 to 1\n" +
				"move 0 from 1 to 2\n",
			want: "AB",
		},
		{
			name: "ten_stacks_multi_digit_id",
			input: "[A] [B] [C] [D] [E] [F] [G] [H] [I] [J]\n" +
				" 1   2   3   4   5   6   7   8   9   10\n" +
				"\n" +
				"move 1 from 1 to 10\n" +
				"move 1 from 10 to 2\n",
			want: "ACDEFGHIJ",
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

func TestDay05Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 5, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{
			name: "missing_blank_separator",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"move 1 from 1 to 2\n",
		},
		{
			name: "malformed_stack_label_non_int",
			input: "[A] [B]\n" +
				" 1   x \n" +
				"\n" +
				"move 1 from 1 to 2\n",
		},
		{
			name: "duplicate_stack_label",
			input: "[A] [B]\n" +
				" 1   1 \n" +
				"\n" +
				"move 1 from 1 to 1\n",
		},
		{
			name: "malformed_crate_syntax",
			input: "(A) [B]\n" +
				" 1   2 \n" +
				"\n" +
				"move 1 from 1 to 2\n",
		},
		{
			name: "crate_beyond_declared_stacks",
			input: "[A] [B] [C]\n" +
				" 1   2 \n" +
				"\n" +
				"move 1 from 1 to 2\n",
		},
		{
			name: "floating_crate_above_empty_slot",
			input: "[A] [B]\n" +
				"    [C]\n" +
				" 1   2 \n" +
				"\n" +
				"move 1 from 1 to 2\n",
		},
		{
			name: "malformed_move_line",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"\n" +
				"shift 1 from 1 to 2\n",
		},
		{
			name: "negative_move_count",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"\n" +
				"move -1 from 1 to 2\n",
		},
		{
			name: "unknown_source_stack",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"\n" +
				"move 1 from 9 to 2\n",
		},
		{
			name: "unknown_dest_stack",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"\n" +
				"move 1 from 1 to 9\n",
		},
		{
			name: "move_more_crates_than_available",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"\n" +
				"move 2 from 1 to 2\n",
		},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay05Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 5, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	sample := "[A] [B]\n 1   2 \n\nmove 1 from 1 to 2\n"
	_, err := fn(ctx, sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay05Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 5, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 5, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 5, 2) to be registered")
	}

	sample := "    [D]    \n" +
		"[N] [C]    \n" +
		"[Z] [M] [P]\n" +
		" 1   2   3 \n" +
		"\n" +
		"move 1 from 2 to 1\n" +
		"move 3 from 1 to 3\n" +
		"move 2 from 2 to 1\n" +
		"move 1 from 1 to 2\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: sample,
			want:  "MCD",
		},
		{
			name: "sample_trimmed_trailing_spaces",
			input: "    [D]\n" +
				"[N] [C]\n" +
				"[Z] [M] [P]\n" +
				" 1   2   3\n" +
				"\n" +
				"move 1 from 2 to 1\n" +
				"move 3 from 1 to 3\n" +
				"move 2 from 2 to 1\n" +
				"move 1 from 1 to 2\n",
			want: "MCD",
		},
		{
			name: "crlf_and_extra_blank_lines",
			input: "\r\n    [D]    \r\n" +
				"[N] [C]    \r\n" +
				"[Z] [M] [P]\r\n" +
				" 1   2   3 \r\n" +
				"\r\n\r\n" +
				"move 1 from 2 to 1\r\n" +
				"move 3 from 1 to 3\r\n\r\n" +
				"move 2 from 2 to 1\r\n" +
				"move 1 from 1 to 2\r\n\r\n",
			want: "MCD",
		},
		{
			name: "multi_crate_preserves_order",
			input: "[A]    \n" +
				"[B]    \n" +
				"[C] [X]\n" +
				" 1   2 \n" +
				"\n" +
				"move 3 from 1 to 2\n",
			want: "A",
		},
		{
			name: "zero_moves_after_separator",
			input: "    [D]    \n" +
				"[N] [C]    \n" +
				"[Z] [M] [P]\n" +
				" 1   2   3 \n" +
				"\n",
			want: "NDP",
		},
		{
			name: "initially_empty_stack_and_emptied_stack",
			input: "[A]        \n" +
				"[B]     [C]\n" +
				" 1   2   3 \n" +
				"\n" +
				"move 2 from 1 to 2\n" +
				"move 1 from 3 to 1\n" +
				"move 1 from 2 to 3\n",
			want: "CBA",
		},
		{
			name: "self_move_and_zero_count",
			input: "[A] [B]\n" +
				"[C] [D]\n" +
				" 1   2 \n" +
				"\n" +
				"move 2 from 1 to 1\n" +
				"move 0 from 1 to 2\n",
			want: "AB",
		},
		{
			name: "ten_stacks_multi_digit_id",
			input: "[A] [B] [C] [D] [E] [F] [G] [H] [I] [J]\n" +
				" 1   2   3   4   5   6   7   8   9   10\n" +
				"\n" +
				"move 1 from 1 to 10\n" +
				"move 2 from 10 to 2\n",
			want: "ACDEFGHI",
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

func TestDay05Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 5, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{
			name: "missing_blank_separator",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"move 1 from 1 to 2\n",
		},
		{
			name: "malformed_move_line",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"\n" +
				"shift 1 from 1 to 2\n",
		},
		{
			name: "negative_move_count",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"\n" +
				"move -1 from 1 to 2\n",
		},
		{
			name: "unknown_source_stack",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"\n" +
				"move 1 from 9 to 2\n",
		},
		{
			name: "unknown_dest_stack",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"\n" +
				"move 1 from 1 to 9\n",
		},
		{
			name: "move_more_crates_than_available",
			input: "[A] [B]\n" +
				" 1   2 \n" +
				"\n" +
				"move 2 from 1 to 2\n",
		},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay05Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 5, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	sample := "[A] [B]\n 1   2 \n\nmove 1 from 1 to 2\n"
	_, err := fn(ctx, sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
