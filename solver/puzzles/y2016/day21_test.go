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

func TestDay21Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 21, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 21, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay21Part2RoundTripAllOps(t *testing.T) {
	cases := []struct {
		name string
		line string
	}{
		{name: "swap_position", line: "swap position 2 with position 6"},
		{name: "swap_position_same", line: "swap position 3 with position 3"},
		{name: "swap_letter", line: "swap letter b with letter g"},
		{name: "swap_letter_same", line: "swap letter d with letter d"},
		{name: "rotate_left_0", line: "rotate left 0 steps"},
		{name: "rotate_left_wrap", line: "rotate left 11 steps"},
		{name: "rotate_right_1", line: "rotate right 1 step"},
		{name: "rotate_right_wrap", line: "rotate right 13 steps"},
		{name: "reverse", line: "reverse positions 1 through 6"},
		{name: "move_forward", line: "move position 1 to position 6"},
		{name: "move_backward", line: "move position 6 to position 2"},
		{name: "move_same", line: "move position 4 to position 4"},
		{name: "rotate_based_a_idx0", line: "rotate based on position of letter a"},
		{name: "rotate_based_b_idx1", line: "rotate based on position of letter b"},
		{name: "rotate_based_c_idx2", line: "rotate based on position of letter c"},
		{name: "rotate_based_d_idx3", line: "rotate based on position of letter d"},
		{name: "rotate_based_e_idx4", line: "rotate based on position of letter e"},
		{name: "rotate_based_f_idx5", line: "rotate based on position of letter f"},
		{name: "rotate_based_g_idx6", line: "rotate based on position of letter g"},
		{name: "rotate_based_h_idx7", line: "rotate based on position of letter h"},
	}

	const start = "abcdefgh"
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, err := parseDay21Ops(tc.line)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}

			scrambled, err := scrambleDay21(context.Background(), start, ops)
			if err != nil {
				t.Fatalf("scramble error: %v", err)
			}
			recovered, err := unscrambleDay21(context.Background(), scrambled, ops)
			if err != nil {
				t.Fatalf("unscramble error: %v", err)
			}
			if recovered != start {
				t.Fatalf("scramble->unscramble got %q, want %q (scrambled=%q)", recovered, start, scrambled)
			}

			unscrambled, err := unscrambleDay21(context.Background(), start, ops)
			if err != nil {
				t.Fatalf("unscramble from start error: %v", err)
			}
			rescrambled, err := scrambleDay21(context.Background(), unscrambled, ops)
			if err != nil {
				t.Fatalf("rescramble error: %v", err)
			}
			if rescrambled != start {
				t.Fatalf("unscramble->scramble got %q, want %q (unscrambled=%q)", rescrambled, start, unscrambled)
			}
		})
	}
}

func TestDay21Part2UnscrambleSampleAndCases(t *testing.T) {
	fullSample := "swap position 4 with position 0\n" +
		"swap letter d with letter b\n" +
		"reverse positions 0 through 4\n" +
		"rotate left 1 step\n" +
		"move position 1 to position 4\n" +
		"move position 3 to position 0\n" +
		"rotate based on position of letter b\n" +
		"rotate based on position of letter d\n"

	sampleOps, err := parseDay21Ops(fullSample)
	if err != nil {
		t.Fatalf("parse full sample error: %v", err)
	}

	gotFromPart1, err := unscrambleDay21(context.Background(), "fbdecgha", sampleOps)
	if err != nil {
		t.Fatalf("unscramble part1 output error: %v", err)
	}
	if gotFromPart1 != "abcdefgh" {
		t.Fatalf("unscramble fbdecgha: got %q, want %q", gotFromPart1, "abcdefgh")
	}

	gotPart2, err := solveDay21Part2(context.Background(), fullSample)
	if err != nil {
		t.Fatalf("solveDay21Part2 error: %v", err)
	}
	if gotPart2 != "efghdabc" {
		t.Fatalf("solveDay21Part2: got %q, want %q", gotPart2, "efghdabc")
	}
	rescrambled, err := scrambleDay21(context.Background(), gotPart2, sampleOps)
	if err != nil {
		t.Fatalf("rescramble error: %v", err)
	}
	if rescrambled != "fbgdceah" {
		t.Fatalf("rescramble of %q: got %q, want %q", gotPart2, rescrambled, "fbgdceah")
	}

	crlfSample := "\r\n  swap position 4 with position 0 \r\n\r\n" +
		"\tswap letter d with letter b\t\r\n" +
		"reverse positions 0 through 4\r\n" +
		"rotate left 1 step\r\n" +
		"move position 1 to position 4\r\n" +
		"move position 3 to position 0\r\n" +
		"rotate based on position of letter b\r\n" +
		"rotate based on position of letter d\r\n\r\n"
	gotCRLF, err := solveDay21Part2(context.Background(), crlfSample)
	if err != nil {
		t.Fatalf("solveDay21Part2 CRLF error: %v", err)
	}
	if gotCRLF != "efghdabc" {
		t.Fatalf("solveDay21Part2 CRLF: got %q, want %q", gotCRLF, "efghdabc")
	}

	allSevenOpsInput := "swap position 0 with position 7\n" +
		"swap letter a with letter h\n" +
		"rotate left 3 steps\n" +
		"rotate right 5 steps\n" +
		"rotate based on position of letter c\n" +
		"rotate based on position of letter g\n" +
		"reverse positions 2 through 6\n" +
		"move position 1 to position 5\n" +
		"move position 7 to position 2\n"
	allOps, err := parseDay21Ops(allSevenOpsInput)
	if err != nil {
		t.Fatalf("parse allSevenOpsInput error: %v", err)
	}
	gotAllOps, err := solveDay21Part2(context.Background(), allSevenOpsInput)
	if err != nil {
		t.Fatalf("solveDay21Part2 allSevenOpsInput error: %v", err)
	}
	checkAllOps, err := scrambleDay21(context.Background(), gotAllOps, allOps)
	if err != nil {
		t.Fatalf("scrambleDay21 allSevenOpsInput error: %v", err)
	}
	if checkAllOps != "fbgdceah" {
		t.Fatalf("round-trip allSevenOpsInput: got %q, want %q", checkAllOps, "fbgdceah")
	}
}

func TestDay21Part2Errors(t *testing.T) {
	t.Run("invalid_inputs", func(t *testing.T) {
		inputs := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace_only", input: "  \n\t "},
			{name: "unknown_instruction", input: "xor position 0 with position 1"},
			{name: "out_of_range_swap_index", input: "swap position 0 with position 8"},
			{name: "missing_letter_in_password_swap", input: "swap letter a with letter z"},
			{name: "missing_letter_in_rotate_based", input: "rotate based on position of letter z"},
			{name: "reverse_out_of_range", input: "reverse positions 0 through 8"},
			{name: "move_out_of_range", input: "move position 0 to position 8"},
		}

		for _, tc := range inputs {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := solveDay21Part2(context.Background(), tc.input); err == nil {
					t.Fatalf("expected error for input %q, got nil", tc.input)
				}
			})
		}
	})

	t.Run("ambiguous_rotate_based_length_5", func(t *testing.T) {
		ops, err := parseDay21Ops("rotate based on position of letter d\n")
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		if _, err := unscrambleDay21(context.Background(), "decab", ops); err == nil {
			t.Fatalf("expected ambiguous inverse error for length-5 rotate based, got nil")
		}
	})

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay21Part2(ctx, "swap position 0 with position 1\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
