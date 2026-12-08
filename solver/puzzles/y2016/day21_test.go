package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay21Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 21, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 21, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay21Part1SampleStepByStep(t *testing.T) {
	steps := []struct {
		line string
		want string
	}{
		{"swap position 4 with position 0", "ebcda"},
		{"swap letter d with letter b", "edcba"},
		{"reverse positions 0 through 4", "abcde"},
		{"rotate left 1 step", "bcdea"},
		{"move position 1 to position 4", "bdeac"},
		{"move position 3 to position 0", "abdec"},
		{"rotate based on position of letter b", "ecabd"},
		{"rotate based on position of letter d", "decab"},
	}

	cur := "abcde"
	for i, step := range steps {
		ops, err := parseDay21Ops(step.line)
		if err != nil {
			t.Fatalf("step %d (%q) parse error: %v", i+1, step.line, err)
		}
		cur, err = scrambleDay21(context.Background(), cur, ops)
		if err != nil {
			t.Fatalf("step %d (%q) scramble error: %v", i+1, step.line, err)
		}
		if cur != step.want {
			t.Fatalf("step %d (%q): got %q, want %q", i+1, step.line, cur, step.want)
		}
	}

	fullSample := "swap position 4 with position 0\n" +
		"swap letter d with letter b\n" +
		"reverse positions 0 through 4\n" +
		"rotate left 1 step\n" +
		"move position 1 to position 4\n" +
		"move position 3 to position 0\n" +
		"rotate based on position of letter b\n" +
		"rotate based on position of letter d\n"

	ops, err := parseDay21Ops(fullSample)
	if err != nil {
		t.Fatalf("full sample parse error: %v", err)
	}
	got, err := scrambleDay21(context.Background(), "abcde", ops)
	if err != nil {
		t.Fatalf("full sample scramble error: %v", err)
	}
	if got != "decab" {
		t.Fatalf("full sample: got %q, want %q", got, "decab")
	}
}

func TestDay21Part1OperationsAndEdgeCases(t *testing.T) {
	fullSample := "swap position 4 with position 0\n" +
		"swap letter d with letter b\n" +
		"reverse positions 0 through 4\n" +
		"rotate left 1 step\n" +
		"move position 1 to position 4\n" +
		"move position 3 to position 0\n" +
		"rotate based on position of letter b\n" +
		"rotate based on position of letter d\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "full_sample_on_abcdefgh",
			input: fullSample,
			want:  "fbdecgha",
		},
		{
			name: "crlf_whitespace_blank_lines",
			input: "\r\n  swap position 4 with position 0 \r\n\r\n" +
				"\tswap letter d with letter b\t\r\n" +
				"reverse positions 0 through 4\r\n" +
				"rotate left 1 step\r\n" +
				"move position 1 to position 4\r\n" +
				"move position 3 to position 0\r\n" +
				"rotate based on position of letter b\r\n" +
				"rotate based on position of letter d\r\n\r\n",
			want: "fbdecgha",
		},
		{
			name:  "swap_position_same_and_reversed_order",
			input: "swap position 2 with position 2\nswap position 7 with position 0\n",
			want:  "hbcdefga",
		},
		{
			name:  "swap_letter_same",
			input: "swap letter c with letter c\n",
			want:  "abcdefgh",
		},
		{
			name:  "rotate_left_zero_one_and_wrap",
			input: "rotate left 0 steps\nrotate left 1 step\nrotate left 10 steps\n",
			want:  "defghabc",
		},
		{
			name:  "rotate_right_zero_one_and_wrap",
			input: "rotate right 0 step\nrotate right 1 step\nrotate right 8 steps\nrotate right 10 steps\n",
			want:  "fghabcde",
		},
		{
			name:  "rotate_based_index_0",
			input: "rotate based on position of letter a\n",
			want:  "habcdefg",
		},
		{
			name:  "rotate_based_index_3",
			input: "rotate based on position of letter d\n",
			want:  "efghabcd",
		},
		{
			name:  "rotate_based_index_4_extra_rotation",
			input: "rotate based on position of letter e\n",
			want:  "cdefghab",
		},
		{
			name:  "rotate_based_index_7_wraps_past_len",
			input: "rotate based on position of letter h\n",
			want:  "habcdefg",
		},
		{
			name:  "reverse_single_and_full_span",
			input: "reverse positions 3 through 3\nreverse positions 0 through 7\n",
			want:  "hgfedcba",
		},
		{
			name:  "move_forward_backward_and_same",
			input: "move position 1 to position 5\nmove position 6 to position 2\nmove position 4 to position 4\n",
			want:  "acgdefbh",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay21Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay21Part1Errors(t *testing.T) {
	t.Run("invalid_inputs", func(t *testing.T) {
		inputs := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace_only", input: "  \n\t "},
			{name: "unknown_instruction", input: "xor position 0 with position 1"},
			{name: "wrong_token_count_swap", input: "swap position 0 with 1"},
			{name: "negative_swap_index", input: "swap position -1 with position 2"},
			{name: "out_of_range_swap_index", input: "swap position 0 with position 8"},
			{name: "multi_char_swap_letter", input: "swap letter ab with letter c"},
			{name: "missing_letter_in_password_swap", input: "swap letter a with letter z"},
			{name: "invalid_rotate_direction", input: "rotate up 1 step"},
			{name: "negative_rotate_steps", input: "rotate left -2 steps"},
			{name: "invalid_rotate_unit", input: "rotate left 2 hops"},
			{name: "multi_char_rotate_based_letter", input: "rotate based on position of letter ab"},
			{name: "missing_letter_in_rotate_based", input: "rotate based on position of letter z"},
			{name: "reverse_start_gt_end", input: "reverse positions 5 through 2"},
			{name: "reverse_out_of_range", input: "reverse positions 0 through 8"},
			{name: "move_out_of_range", input: "move position 0 to position 8"},
		}

		for _, tc := range inputs {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := solveDay21Part1(context.Background(), tc.input); err == nil {
					t.Fatalf("expected error for input %q, got nil", tc.input)
				}
			})
		}
	})

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay21Part1(ctx, "swap position 0 with position 1\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
