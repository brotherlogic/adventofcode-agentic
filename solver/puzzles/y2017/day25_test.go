package y2017

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day25SampleBlueprint = `Begin in state A.
Perform a diagnostic checksum after 6 steps.

In state A:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state B.
  If the current value is 1:
    - Write the value 0.
    - Move one slot to the left.
    - Continue with state B.

In state B:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the left.
    - Continue with state A.
  If the current value is 1:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state A.
`

func lookupDay25Part1(t *testing.T) registry.SolveFunc {
	t.Helper()
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 25, 1) to be registered in default registry")
	}
	return fn
}

func TestDay25Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 25, Part: 1}
	fn := lookupDay25Part1(t)

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}

	got, err := fn(context.Background(), day25SampleBlueprint)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestDay25Part1SampleAndStepCounts(t *testing.T) {
	fn := lookupDay25Part1(t)

	cases := []struct {
		steps int
		want  string
	}{
		{steps: 0, want: "0"},
		{steps: 1, want: "1"},
		{steps: 2, want: "2"},
		{steps: 3, want: "1"},
		{steps: 4, want: "2"},
		{steps: 5, want: "3"},
		{steps: 6, want: "3"},
	}

	for _, tc := range cases {
		t.Run(fmt.Sprintf("steps_%d", tc.steps), func(t *testing.T) {
			input := strings.Replace(
				day25SampleBlueprint,
				"after 6 steps.",
				fmt.Sprintf("after %d steps.", tc.steps),
				1,
			)
			got, err := fn(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay25Part1FormattingAndOrderVariations(t *testing.T) {
	fn := lookupDay25Part1(t)

	t.Run("crlf_whitespace_reversed_branches", func(t *testing.T) {
		input := strings.Join([]string{
			"",
			"   Begin in state A.   ",
			"  Perform a diagnostic checksum after 6 steps.  ",
			"",
			"  In state B:  ",
			"    If the current value is 1: ",
			"      - Continue with state A. ",
			"      - Move one slot to the right. ",
			"      - Write the value 1. ",
			"    If the current value is 0: ",
			"      - Move one slot to the left. ",
			"      - Write the value 1. ",
			"      - Continue with state A. ",
			"",
			"  In state A: ",
			"    If the current value is 1: ",
			"      - Write the value 0. ",
			"      - Move one slot to the left. ",
			"      - Continue with state B. ",
			"    If the current value is 0: ",
			"      - Write the value 1. ",
			"      - Move one slot to the right. ",
			"      - Continue with state B. ",
			"",
		}, "\r\n")

		got, err := fn(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3" {
			t.Fatalf("got %q, want %q", got, "3")
		}
	})

	t.Run("singular_step_phrase", func(t *testing.T) {
		input := strings.Replace(day25SampleBlueprint, "after 6 steps.", "after 1 step.", 1)
		got, err := fn(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1" {
			t.Fatalf("got %q, want %q", got, "1")
		}
	})
}

func TestDay25Part1TapeGrowthBothDirections(t *testing.T) {
	fn := lookupDay25Part1(t)

	t.Run("grow_left", func(t *testing.T) {
		input := `Begin in state A.
Perform a diagnostic checksum after 2500 steps.

In state A:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the left.
    - Continue with state A.
  If the current value is 1:
    - Write the value 1.
    - Move one slot to the left.
    - Continue with state A.
`
		got, err := fn(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2500" {
			t.Fatalf("got %q, want %q", got, "2500")
		}
	})

	t.Run("grow_right", func(t *testing.T) {
		input := `Begin in state A.
Perform a diagnostic checksum after 2500 steps.

In state A:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state A.
  If the current value is 1:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state A.
`
		got, err := fn(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2500" {
			t.Fatalf("got %q, want %q", got, "2500")
		}
	})

	t.Run("write_then_overwrite_zero", func(t *testing.T) {
		input := `Begin in state A.
Perform a diagnostic checksum after 4 steps.

In state A:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state B.
  If the current value is 1:
    - Write the value 0.
    - Move one slot to the right.
    - Continue with state A.

In state B:
  If the current value is 0:
    - Write the value 0.
    - Move one slot to the left.
    - Continue with state A.
  If the current value is 1:
    - Write the value 0.
    - Move one slot to the left.
    - Continue with state A.
`
		// Step 1 (A, pos 0=0): write 1, right->1, state B
		// Step 2 (B, pos 1=0): write 0, left->0, state A
		// Step 3 (A, pos 0=1): write 0, right->1, state A
		// Step 4 (A, pos 1=0): write 1, right->2, state B
		// Tape has 1 only at pos 1 -> checksum 1.
		got, err := fn(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1" {
			t.Fatalf("got %q, want %q", got, "1")
		}
	})
}

func TestDay25Part1MultiStateLargerStepCount(t *testing.T) {
	fn := lookupDay25Part1(t)

	// 3-state machine:
	// State A writes 1, moves right, goes to B (on 0 or 1).
	// State B writes 0, moves right, goes to C (on 0 or 1).
	// State C writes 1, moves right, goes to A (on 0 or 1).
	// Over 500,000 steps on fresh cells, pattern of written bits is 1,0,1 repeating (period 3).
	// 500000 = 3 * 166666 + 2 -> 166666*2 + 1 = 333333 ones.
	input := `Begin in state A.
Perform a diagnostic checksum after 500000 steps.

In state A:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state B.
  If the current value is 1:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state B.

In state B:
  If the current value is 0:
    - Write the value 0.
    - Move one slot to the right.
    - Continue with state C.
  If the current value is 1:
    - Write the value 0.
    - Move one slot to the right.
    - Continue with state C.

In state C:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state A.
  If the current value is 1:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state A.
`
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "333333" {
		t.Fatalf("got %q, want %q", got, "333333")
	}
}

func TestDay25Part1MalformedInputs(t *testing.T) {
	fn := lookupDay25Part1(t)

	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t\r\n  ",
		},
		{
			name: "missing_initial_state_header",
			input: `Perform a diagnostic checksum after 1 steps.

In state A:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state A.
  If the current value is 1:
    - Write the value 0.
    - Move one slot to the left.
    - Continue with state A.
`,
		},
		{
			name: "missing_checksum_steps_header",
			input: `Begin in state A.

In state A:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state A.
  If the current value is 1:
    - Write the value 0.
    - Move one slot to the left.
    - Continue with state A.
`,
		},
		{
			name: "negative_steps",
			input: strings.Replace(
				day25SampleBlueprint,
				"after 6 steps.",
				"after -1 steps.",
				1,
			),
		},
		{
			name: "duplicate_state_block",
			input: day25SampleBlueprint + `
In state A:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state B.
  If the current value is 1:
    - Write the value 0.
    - Move one slot to the left.
    - Continue with state B.
`,
		},
		{
			name: "duplicate_value_branch",
			input: `Begin in state A.
Perform a diagnostic checksum after 6 steps.

In state A:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state A.
  If the current value is 0:
    - Write the value 0.
    - Move one slot to the left.
    - Continue with state A.
`,
		},
		{
			name: "missing_value_branch",
			input: `Begin in state A.
Perform a diagnostic checksum after 6 steps.

In state A:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the right.
    - Continue with state A.
`,
		},
		{
			name: "invalid_write_value",
			input: strings.Replace(
				day25SampleBlueprint,
				"Write the value 1.",
				"Write the value 2.",
				1,
			),
		},
		{
			name: "invalid_direction",
			input: strings.Replace(
				day25SampleBlueprint,
				"to the right.",
				"to the up.",
				1,
			),
		},
		{
			name: "missing_directive_in_branch",
			input: `Begin in state A.
Perform a diagnostic checksum after 6 steps.

In state A:
  If the current value is 0:
    - Write the value 1.
    - Move one slot to the right.
  If the current value is 1:
    - Write the value 0.
    - Move one slot to the left.
    - Continue with state A.
`,
		},
		{
			name: "undefined_initial_state",
			input: strings.Replace(
				day25SampleBlueprint,
				"Begin in state A.",
				"Begin in state Z.",
				1,
			),
		},
		{
			name: "undefined_next_state",
			input: strings.Replace(
				day25SampleBlueprint,
				"Continue with state B.",
				"Continue with state Z.",
				1,
			),
		},
		{
			name:  "garbage_line",
			input: day25SampleBlueprint + "\nunexpected trailing line\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for malformed input %q, got nil", tc.name)
			}
		})
	}
}

func TestDay25Part1ContextCanceled(t *testing.T) {
	fn := lookupDay25Part1(t)

	t.Run("precanceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := fn(ctx, day25SampleBlueprint)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err %v, want context.Canceled", err)
		}
	})
}
