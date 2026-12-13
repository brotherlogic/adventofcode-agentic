package y2022

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay10Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 10, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

const day10SmallExample = `noop
addx 3
addx -5`

const day10LargerExample = `addx 15
addx -11
addx 6
addx -3
addx 5
addx -1
addx -8
addx 13
addx 4
noop
addx -1
addx 5
addx -1
addx 5
addx -1
addx 5
addx -1
addx 5
addx -1
addx -35
addx 1
addx 24
addx -19
addx 1
addx 16
addx -11
noop
noop
addx 21
addx -15
noop
noop
addx -3
addx 9
addx 1
addx -3
addx 8
addx 1
addx 5
noop
noop
noop
noop
noop
addx -36
noop
addx 1
addx 7
noop
noop
noop
addx 2
addx 6
noop
noop
noop
noop
noop
addx 1
noop
noop
addx 7
addx 1
noop
addx -13
addx 13
addx 7
noop
addx 1
addx -33
noop
noop
noop
addx 2
noop
noop
noop
addx 8
noop
addx -1
addx 2
addx 1
noop
addx 17
addx -9
addx 1
addx 1
addx -3
addx 11
noop
noop
addx 1
noop
addx 1
noop
noop
addx -13
addx -19
addx 1
addx 3
addx 26
addx -30
addx 12
addx -1
addx 3
addx 1
noop
noop
noop
addx -9
addx 18
addx 1
addx 2
noop
noop
addx 9
noop
noop
noop
addx -1
addx 2
addx -37
addx 1
addx 3
noop
addx 15
addx -21
addx 22
addx -6
addx 1
noop
addx 2
addx 1
noop
addx -10
noop
noop
addx 20
addx 1
addx 2
addx 2
addx -6
addx -11
noop
noop
noop`

func TestDay10TraceSmallExample(t *testing.T) {
	instrs, err := parseDay10Instructions(context.Background(), day10SmallExample)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	xDuring, finalX, err := traceDay10RegisterX(context.Background(), instrs)
	if err != nil {
		t.Fatalf("unexpected trace error: %v", err)
	}

	wantDuring := []int{1, 1, 1, 4, 4}
	if !slices.Equal(xDuring, wantDuring) {
		t.Fatalf("xDuring = %v, want %v", xDuring, wantDuring)
	}
	if finalX != -1 {
		t.Fatalf("finalX = %d, want -1", finalX)
	}
}

func TestDay10Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 1) to be registered")
	}

	crlfLarger := "\r\n  " + strings.ReplaceAll(day10LargerExample, "\n", " \r\n\r\n") + "\r\n\r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_larger_example",
			input: day10LargerExample,
			want:  "13140",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfLarger,
			want:  "13140",
		},
		{
			name:  "short_program_under_20_cycles",
			input: day10SmallExample,
			want:  "0",
		},
		{
			name:  "exactly_20_cycles_addx_boundary",
			input: strings.Repeat("addx 1\n", 9) + "addx 5",
			want:  "200",
		},
		{
			name:  "program_longer_than_260_cycles_ignores_after_220",
			input: strings.Repeat("noop\n", 265),
			want:  "720",
		},
		{
			name:  "negative_register_values",
			input: strings.Repeat("addx -1\n", 10),
			want:  "-160",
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

func TestDay10LargerExampleSignalCycles(t *testing.T) {
	instrs, err := parseDay10Instructions(context.Background(), day10LargerExample)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	xDuring, _, err := traceDay10RegisterX(context.Background(), instrs)
	if err != nil {
		t.Fatalf("unexpected trace error: %v", err)
	}

	expected := map[int]int{
		20:  21,
		60:  19,
		100: 18,
		140: 21,
		180: 16,
		220: 18,
	}
	for cycle, wantX := range expected {
		if cycle > len(xDuring) {
			t.Fatalf("expected at least %d cycles, got %d", cycle, len(xDuring))
		}
		if got := xDuring[cycle-1]; got != wantX {
			t.Fatalf("cycle %d: got X=%d, want %d", cycle, got, wantX)
		}
	}
}

func TestDay10Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \r\n\t  "},
		{name: "unknown_opcode", input: "subx 3"},
		{name: "uppercase_opcode", input: "NOOP"},
		{name: "noop_with_argument", input: "noop 1"},
		{name: "addx_missing_value", input: "addx"},
		{name: "addx_extra_tokens", input: "addx 1 2"},
		{name: "addx_non_numeric", input: "addx abc"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay10Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day10LargerExample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
