package y2019

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay02Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 2, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 2, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02RunIntcodeExamples(t *testing.T) {
	tests := []struct {
		name    string
		program []int64
		want    []int64
	}{
		{
			name:    "walkthrough",
			program: []int64{1, 9, 10, 3, 2, 3, 11, 0, 99, 30, 40, 50},
			want:    []int64{3500, 9, 10, 70, 2, 3, 11, 0, 99, 30, 40, 50},
		},
		{
			name:    "add_self",
			program: []int64{1, 0, 0, 0, 99},
			want:    []int64{2, 0, 0, 0, 99},
		},
		{
			name:    "mul_positions",
			program: []int64{2, 3, 0, 3, 99},
			want:    []int64{2, 3, 0, 6, 99},
		},
		{
			name:    "mul_99_squared",
			program: []int64{2, 4, 4, 5, 99, 0},
			want:    []int64{2, 4, 4, 5, 99, 9801},
		},
		{
			name:    "overwrite_halt_after_step",
			program: []int64{1, 1, 1, 4, 99, 5, 6, 0, 99},
			want:    []int64{30, 1, 1, 4, 2, 5, 6, 0, 99},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			orig := slices.Clone(tc.program)
			got, err := runIntcodeDay02(context.Background(), tc.program)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			if !slices.Equal(tc.program, orig) {
				t.Fatalf("input slice was mutated: got %v, want %v", tc.program, orig)
			}
		})
	}
}

func TestDay02Part1AlarmRestore(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "restore_12_and_2_chain",
			input: "1,99,99,3,2,3,11,0,99,30,40,50,70",
			want:  "3600",
		},
		{
			name:  "whitespace_and_crlf",
			input: "  1, 99, 99, 3, 2, 3, 11, 0, 99, 30, 40, 50, 70 \r\n",
			want:  "3600",
		},
		{
			name:  "minimal_13_element_add",
			input: "1,0,0,0,99,0,0,0,0,0,0,0,40",
			want:  "42",
		},
		{
			name:  "immediate_halt",
			input: "99,0,0",
			want:  "99",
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

func TestDay02Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 2, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t "},
		{name: "empty_token", input: "1,,2,99"},
		{name: "trailing_comma", input: "1,0,0,0,99,"},
		{name: "non_integer_token", input: "1,foo,0,0,99"},
		{name: "overflow_int64", input: "99999999999999999999999999,0,0,99"},
		{name: "shorter_than_3_one", input: "99"},
		{name: "shorter_than_3_two", input: "99,0"},
		{name: "unknown_opcode", input: "42,0,0,0,99"},
		{name: "truncated_instruction", input: "1,0,0"},
		{name: "negative_index", input: "1,0,0,-1,99"},
		{name: "oob_index", input: "1,0,0,99,99"},
		{name: "missing_halt", input: "1,0,0,0"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay02Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 2, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1,99,99,3,2,3,11,0,99,30,40,50,70")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay02Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 2, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 2, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part2Search(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 2, 2) to be registered")
	}

	padded99 := "1,0,0,19,2,1,17,19,1,19,2,19,1,19,18,0,99,100000,9790621,0" + strings.Repeat(",0", 80)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "noun_12_verb_2",
			input: "1,0,0,19,2,1,17,19,1,19,2,19,1,19,18,0,99,1000000,7690718,0",
			want:  "1202",
		},
		{
			name:  "whitespace_and_crlf",
			input: "  1, 0, 0, 19, 2, 1, 17, 19, 1, 19, 2, 19, 1, 19, 18, 0, 99, 1000000, 7690718, 0 \r\n",
			want:  "1202",
		},
		{
			name:  "boundary_0_0",
			input: "1,0,0,19,2,1,17,19,1,19,2,19,1,19,18,0,99,100000,19690720,0",
			want:  "0",
		},
		{
			name:  "boundary_99_99",
			input: padded99,
			want:  "9999",
		},
		{
			name:  "skips_failing_earlier_pairs",
			input: "2,0,0,4,99,17,18,0,99,0,0,0,0,0,0,0,0,1969072,10",
			want:  "100",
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

func TestDay02Part2InvalidAndUnreachable(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 2, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t "},
		{name: "non_integer_token", input: "1,foo,0,0,99"},
		{name: "shorter_than_3_one", input: "99"},
		{name: "shorter_than_3_two", input: "99,0"},
		{name: "unknown_opcode_all_pairs", input: "42,0,0,0,99"},
		{name: "missing_halt_all_pairs", input: "1,0,0,0"},
		{name: "unreachable_target", input: "99,0,0"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay02Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 2, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1,0,0,19,2,1,17,19,1,19,2,19,1,19,18,0,99,1000000,7690718,0")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
