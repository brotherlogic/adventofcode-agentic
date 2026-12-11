package y2019

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay05Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 5, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 5, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05RunIntcodeExamples(t *testing.T) {
	tests := []struct {
		name        string
		program     []int64
		inputs      []int64
		wantMem     []int64
		wantOutputs []int64
	}{
		{
			name:        "echo_input_1",
			program:     []int64{3, 0, 4, 0, 99},
			inputs:      []int64{1},
			wantMem:     []int64{1, 0, 4, 0, 99},
			wantOutputs: []int64{1},
		},
		{
			name:        "echo_input_42",
			program:     []int64{3, 0, 4, 0, 99},
			inputs:      []int64{42},
			wantMem:     []int64{42, 0, 4, 0, 99},
			wantOutputs: []int64{42},
		},
		{
			name:        "parameter_mode_multiply",
			program:     []int64{1002, 4, 3, 4, 33},
			inputs:      nil,
			wantMem:     []int64{1002, 4, 3, 4, 99},
			wantOutputs: nil,
		},
		{
			name:        "negative_integer_add",
			program:     []int64{1101, 100, -1, 4, 0},
			inputs:      nil,
			wantMem:     []int64{1101, 100, -1, 4, 99},
			wantOutputs: nil,
		},
		{
			name:        "add_pos_pos",
			program:     []int64{1, 5, 6, 7, 99, 12, 30, 0},
			inputs:      nil,
			wantMem:     []int64{1, 5, 6, 7, 99, 12, 30, 42},
			wantOutputs: nil,
		},
		{
			name:        "add_imm_pos",
			program:     []int64{101, 12, 5, 6, 99, 30, 0},
			inputs:      nil,
			wantMem:     []int64{101, 12, 5, 6, 99, 30, 42},
			wantOutputs: nil,
		},
		{
			name:        "add_pos_imm",
			program:     []int64{1001, 5, 30, 6, 99, 12, 0},
			inputs:      nil,
			wantMem:     []int64{1001, 5, 30, 6, 99, 12, 42},
			wantOutputs: nil,
		},
		{
			name:        "add_imm_imm",
			program:     []int64{1101, 12, 30, 5, 99, 0},
			inputs:      nil,
			wantMem:     []int64{1101, 12, 30, 5, 99, 42},
			wantOutputs: nil,
		},
		{
			name:        "mul_pos_pos",
			program:     []int64{2, 5, 6, 7, 99, 6, 7, 0},
			inputs:      nil,
			wantMem:     []int64{2, 5, 6, 7, 99, 6, 7, 42},
			wantOutputs: nil,
		},
		{
			name:        "mul_imm_pos",
			program:     []int64{102, 6, 5, 6, 99, 7, 0},
			inputs:      nil,
			wantMem:     []int64{102, 6, 5, 6, 99, 7, 42},
			wantOutputs: nil,
		},
		{
			name:        "mul_pos_imm",
			program:     []int64{1002, 5, 7, 6, 99, 6, 0},
			inputs:      nil,
			wantMem:     []int64{1002, 5, 7, 6, 99, 6, 42},
			wantOutputs: nil,
		},
		{
			name:        "mul_imm_imm",
			program:     []int64{1102, 6, 7, 5, 99, 0},
			inputs:      nil,
			wantMem:     []int64{1102, 6, 7, 5, 99, 42},
			wantOutputs: nil,
		},
		{
			name:        "immediate_output",
			program:     []int64{104, 9876, 99},
			inputs:      nil,
			wantMem:     []int64{104, 9876, 99},
			wantOutputs: []int64{9876},
		},
		{
			name:        "self_modifying_negative_mul_immediate_output",
			program:     []int64{1102, -6, 7, 5, 104, 0, 99},
			inputs:      nil,
			wantMem:     []int64{1102, -6, 7, 5, 104, -42, 99},
			wantOutputs: []int64{-42},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			orig := slices.Clone(tc.program)
			gotMem, gotOutputs, err := runIntcodeDay05(context.Background(), tc.program, tc.inputs)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(gotMem, tc.wantMem) {
				t.Fatalf("mem got %v, want %v", gotMem, tc.wantMem)
			}
			if !slices.Equal(gotOutputs, tc.wantOutputs) {
				t.Fatalf("outputs got %v, want %v", gotOutputs, tc.wantOutputs)
			}
			if !slices.Equal(tc.program, orig) {
				t.Fatalf("input slice was mutated: got %v, want %v", tc.program, orig)
			}
		})
	}
}

func TestDay05Part1Solver(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 5, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "echo_1",
			input: "3,0,4,0,99",
			want:  "1",
		},
		{
			name:  "multi_output_zero_checks_then_diagnostic",
			input: "3,21,1002,21,1,21,104,0,4,22,1001,21,41,21,4,21,99,0,0,0,0,0,0",
			want:  "42",
		},
		{
			name:  "whitespace_and_crlf",
			input: "  3, 21, 1002, 21, 1, 21, 104, 0, 4, 22, 1001, 21, 41, 21, 4, 21, 99, 0, 0, 0, 0, 0, 0 \r\n",
			want:  "42",
		},
		{
			name:  "zero_diagnostic_code_after_zero_checks",
			input: "3,7,104,0,104,0,99,0",
			want:  "0",
		},
		{
			name:  "negative_diagnostic_code",
			input: "3,9,1102,-6,7,7,104,0,99,0",
			want:  "-42",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 5, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t "},
		{name: "empty_token", input: "1,,2,99"},
		{name: "trailing_comma", input: "104,1,99,"},
		{name: "non_integer_token", input: "1,foo,0,0,99"},
		{name: "overflow_int64", input: "99999999999999999999999999,0,0,99"},
		{name: "unknown_opcode", input: "42,99"},
		{name: "negative_instruction", input: "-1,0,0,0,99"},
		{name: "halt_with_mode_digits", input: "199"},
		{name: "invalid_mode_201", input: "201,1,2,3,99"},
		{name: "invalid_mode_204", input: "204,0,99"},
		{name: "write_in_immediate_mode_add", input: "10001,1,2,3,99"},
		{name: "write_in_immediate_mode_input", input: "103,0,99"},
		{name: "extra_high_mode_digits", input: "100001,1,2,3,99"},
		{name: "truncated_opcode_1", input: "1,0,0"},
		{name: "truncated_opcode_2", input: "2,0"},
		{name: "truncated_opcode_3", input: "3"},
		{name: "truncated_opcode_4", input: "4"},
		{name: "missing_halt", input: "104,1"},
		{name: "oob_negative_read", input: "1,-1,0,0,99"},
		{name: "oob_high_read", input: "1,99,0,0,99"},
		{name: "oob_negative_write", input: "1101,1,2,-1,99"},
		{name: "oob_high_write", input: "1101,1,2,99,99"},
		{name: "exhausted_input_queue", input: "3,0,3,0,4,0,99"},
		{name: "no_outputs_immediate_halt", input: "99"},
		{name: "no_outputs_after_compute", input: "1002,4,3,4,33"},
		{name: "nonzero_diagnostic_check", input: "3,9,104,7,104,42,99,0,0,0"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 5, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "3,0,4,0,99")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay05Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 5, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 5, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part2RunIntcodeExamples(t *testing.T) {
	largerProgram := []int64{
		3, 21, 1008, 21, 8, 20, 1005, 20, 22, 107, 8, 21, 20, 1006, 20, 31,
		1106, 0, 36, 98, 0, 0, 1002, 21, 125, 20, 4, 20, 1105, 1, 46, 104,
		999, 1105, 1, 46, 1101, 1000, 1, 20, 4, 20, 1105, 1, 46, 98, 99,
	}

	tests := []struct {
		name        string
		program     []int64
		inputs      []int64
		wantOutputs []int64
	}{
		{
			name:        "eq_pos_below_8",
			program:     []int64{3, 9, 8, 9, 10, 9, 4, 9, 99, -1, 8},
			inputs:      []int64{7},
			wantOutputs: []int64{0},
		},
		{
			name:        "eq_pos_equal_8",
			program:     []int64{3, 9, 8, 9, 10, 9, 4, 9, 99, -1, 8},
			inputs:      []int64{8},
			wantOutputs: []int64{1},
		},
		{
			name:        "eq_pos_above_8",
			program:     []int64{3, 9, 8, 9, 10, 9, 4, 9, 99, -1, 8},
			inputs:      []int64{9},
			wantOutputs: []int64{0},
		},
		{
			name:        "lt_pos_below_8",
			program:     []int64{3, 9, 7, 9, 10, 9, 4, 9, 99, -1, 8},
			inputs:      []int64{7},
			wantOutputs: []int64{1},
		},
		{
			name:        "lt_pos_equal_8",
			program:     []int64{3, 9, 7, 9, 10, 9, 4, 9, 99, -1, 8},
			inputs:      []int64{8},
			wantOutputs: []int64{0},
		},
		{
			name:        "lt_pos_above_8",
			program:     []int64{3, 9, 7, 9, 10, 9, 4, 9, 99, -1, 8},
			inputs:      []int64{9},
			wantOutputs: []int64{0},
		},
		{
			name:        "eq_imm_below_8",
			program:     []int64{3, 3, 1108, -1, 8, 3, 4, 3, 99},
			inputs:      []int64{7},
			wantOutputs: []int64{0},
		},
		{
			name:        "eq_imm_equal_8",
			program:     []int64{3, 3, 1108, -1, 8, 3, 4, 3, 99},
			inputs:      []int64{8},
			wantOutputs: []int64{1},
		},
		{
			name:        "eq_imm_above_8",
			program:     []int64{3, 3, 1108, -1, 8, 3, 4, 3, 99},
			inputs:      []int64{9},
			wantOutputs: []int64{0},
		},
		{
			name:        "lt_imm_below_8",
			program:     []int64{3, 3, 1107, -1, 8, 3, 4, 3, 99},
			inputs:      []int64{7},
			wantOutputs: []int64{1},
		},
		{
			name:        "lt_imm_equal_8",
			program:     []int64{3, 3, 1107, -1, 8, 3, 4, 3, 99},
			inputs:      []int64{8},
			wantOutputs: []int64{0},
		},
		{
			name:        "lt_imm_above_8",
			program:     []int64{3, 3, 1107, -1, 8, 3, 4, 3, 99},
			inputs:      []int64{9},
			wantOutputs: []int64{0},
		},
		{
			name:        "jump_pos_zero",
			program:     []int64{3, 12, 6, 12, 15, 1, 13, 14, 13, 4, 13, 99, -1, 0, 1, 9},
			inputs:      []int64{0},
			wantOutputs: []int64{0},
		},
		{
			name:        "jump_pos_nonzero_pos",
			program:     []int64{3, 12, 6, 12, 15, 1, 13, 14, 13, 4, 13, 99, -1, 0, 1, 9},
			inputs:      []int64{5},
			wantOutputs: []int64{1},
		},
		{
			name:        "jump_pos_nonzero_neg",
			program:     []int64{3, 12, 6, 12, 15, 1, 13, 14, 13, 4, 13, 99, -1, 0, 1, 9},
			inputs:      []int64{-3},
			wantOutputs: []int64{1},
		},
		{
			name:        "jump_imm_zero",
			program:     []int64{3, 3, 1105, -1, 9, 1101, 0, 0, 12, 4, 12, 99, 1},
			inputs:      []int64{0},
			wantOutputs: []int64{0},
		},
		{
			name:        "jump_imm_nonzero_pos",
			program:     []int64{3, 3, 1105, -1, 9, 1101, 0, 0, 12, 4, 12, 99, 1},
			inputs:      []int64{5},
			wantOutputs: []int64{1},
		},
		{
			name:        "jump_imm_nonzero_neg",
			program:     []int64{3, 3, 1105, -1, 9, 1101, 0, 0, 12, 4, 12, 99, 1},
			inputs:      []int64{-3},
			wantOutputs: []int64{1},
		},
		{
			name:        "larger_input_5",
			program:     largerProgram,
			inputs:      []int64{5},
			wantOutputs: []int64{999},
		},
		{
			name:        "larger_input_7",
			program:     largerProgram,
			inputs:      []int64{7},
			wantOutputs: []int64{999},
		},
		{
			name:        "larger_input_8",
			program:     largerProgram,
			inputs:      []int64{8},
			wantOutputs: []int64{1000},
		},
		{
			name:        "larger_input_9",
			program:     largerProgram,
			inputs:      []int64{9},
			wantOutputs: []int64{1001},
		},
		{
			name:        "mixed_modes_105_1005",
			program:     []int64{105, 0, 7, 1005, 8, 6, 104, 1, 99, 0},
			inputs:      nil,
			wantOutputs: []int64{1},
		},
		{
			name:        "mixed_modes_106_1006",
			program:     []int64{106, 1, 7, 1006, 8, 6, 104, 2, 99, 0},
			inputs:      nil,
			wantOutputs: []int64{2},
		},
		{
			name:        "mixed_modes_107_1007_negative",
			program:     []int64{107, -5, 15, 13, 1007, 16, -1, 14, 4, 13, 4, 14, 99, 0, 0, -3, -2},
			inputs:      nil,
			wantOutputs: []int64{1, 1},
		},
		{
			name:        "mixed_modes_108_1008_negative",
			program:     []int64{108, -3, 15, 13, 1008, 16, -2, 14, 4, 13, 4, 14, 99, 0, 0, -2, -2},
			inputs:      nil,
			wantOutputs: []int64{0, 1},
		},
		{
			name:        "opcode5_taken_via_1005",
			program:     []int64{1005, 6, 4, 99, 104, 77, 99},
			inputs:      nil,
			wantOutputs: []int64{77},
		},
		{
			name:        "opcode6_taken_via_1006",
			program:     []int64{1006, 7, 4, 99, 104, 88, 99, 0},
			inputs:      nil,
			wantOutputs: []int64{88},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			orig := slices.Clone(tc.program)
			_, gotOutputs, err := runIntcodeDay05(context.Background(), tc.program, tc.inputs)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(gotOutputs, tc.wantOutputs) {
				t.Fatalf("outputs got %v, want %v", gotOutputs, tc.wantOutputs)
			}
			if !slices.Equal(tc.program, orig) {
				t.Fatalf("input slice was mutated: got %v, want %v", tc.program, orig)
			}
		})
	}
}

func TestDay05Part2Solver(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 5, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "echo_5",
			input: "3,0,4,0,99",
			want:  "5",
		},
		{
			name: "larger_example_whitespace_crlf",
			input: "  3,21,1008,21,8,20,1005,20,22,107,8,21,20,1006,20,31,\r\n" +
				"1106,0,36,98,0,0,1002,21,125,20,4,20,1105,1,46,104,\r\n" +
				"999,1105,1,46,1101,1000,1,20,4,20,1105,1,46,98,99 \r\n",
			want: "999",
		},
		{
			name:  "lt_pos_8",
			input: "3,9,7,9,10,9,4,9,99,-1,8",
			want:  "1",
		},
		{
			name:  "eq_imm_8",
			input: "3,3,1108,-1,8,3,4,3,99",
			want:  "0",
		},
		{
			name:  "jump_pos_nonzero",
			input: "3,12,6,12,15,1,13,14,13,4,13,99,-1,0,1,9",
			want:  "1",
		},
		{
			name:  "eq_imm_5",
			input: "3,3,1108,-1,5,3,4,3,99",
			want:  "1",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 5, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "truncated_opcode_5", input: "5,1"},
		{name: "truncated_opcode_6", input: "6,0"},
		{name: "truncated_opcode_7", input: "7,1,2"},
		{name: "truncated_opcode_8", input: "8,1,2"},
		{name: "invalid_mode_205", input: "205,1,0,99"},
		{name: "invalid_mode_2006", input: "2006,0,0,99"},
		{name: "invalid_mode_207", input: "207,1,2,3,99"},
		{name: "invalid_mode_2008", input: "2008,1,2,3,99"},
		{name: "extra_high_mode_10005", input: "10005,1,0,99"},
		{name: "extra_high_mode_10006", input: "10006,0,0,99"},
		{name: "extra_high_mode_100007", input: "100007,1,2,3,99"},
		{name: "extra_high_mode_100008", input: "100008,1,2,3,99"},
		{name: "write_in_immediate_mode_7", input: "10007,1,2,3,99"},
		{name: "write_in_immediate_mode_8", input: "10008,1,2,3,99"},
		{name: "oob_jump_target_5_negative", input: "1105,1,-1,99"},
		{name: "oob_jump_target_5_high", input: "1105,1,99,99"},
		{name: "oob_jump_target_6_negative", input: "1106,0,-1,99"},
		{name: "oob_jump_target_6_high", input: "1106,0,99,99"},
		{name: "oob_read_opcode_7", input: "7,99,0,0,99"},
		{name: "oob_write_opcode_8", input: "1108,1,1,99,99"},
		{name: "no_outputs", input: "99"},
		{name: "multiple_outputs", input: "3,7,104,0,104,42,99,0"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 5, 2) to be registered")
	}

	t.Run("already_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := fn(ctx, "3,0,4,0,99")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})

	t.Run("infinite_jump_loop_deadline", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := fn(ctx, "1105,1,0")
		if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want DeadlineExceeded or Canceled", err)
		}
	})
}
