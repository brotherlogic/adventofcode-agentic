package y2020

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day12SpecSample = `F10
N3
F7
R90
F11
`

func TestDay12Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 12, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 12, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 12, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: day12SpecSample,
			want:  "25",
		},
		{
			name:  "all_cardinals_and_cancellation",
			input: "N5\nS5\nE4\nW4\n",
			want:  "0",
		},
		{
			name:  "left_turns_all_multiples",
			input: "L90\nF5\nL180\nF2\nL270\nF4\nL360\nF1\nL450\nF3\n",
			want:  "5",
		},
		{
			name:  "right_turns_all_multiples",
			input: "R90\nF5\nR180\nF2\nR270\nF4\nR360\nF1\nR450\nF3\n",
			want:  "5",
		},
		{
			name:  "zero_value_moves_and_turns",
			input: "F0\nL0\nR0\nN0\nS0\nE0\nW0\n",
			want:  "0",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: func() string {
				var b strings.Builder
				b.WriteString("\r\n")
				for _, line := range strings.Split(strings.TrimSpace(day12SpecSample), "\n") {
					b.WriteString("  ")
					b.WriteString(line)
					b.WriteString("  \r\n\r\n")
				}
				return b.String()
			}(),
			want: "25",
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

func TestDay12Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 12, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "unknown_action", input: "X10\n"},
		{name: "missing_value", input: "F\n"},
		{name: "non_integer_value", input: "Fabc\n"},
		{name: "negative_forward_value", input: "F-5\n"},
		{name: "negative_turn_value", input: "R-90\n"},
		{name: "non_multiple_of_90_left", input: "L45\n"},
		{name: "non_multiple_of_90_right", input: "R135\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay12Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 12, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day12SpecSample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay12Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 12, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 12, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 12, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: day12SpecSample,
			want:  "286",
		},
		{
			name:  "waypoint_cardinals_and_forward",
			input: "N4\nS2\nE5\nW3\nF2\n",
			want:  "30",
		},
		{
			name:  "right_rotations_all_multiples",
			input: "R90\nF1\nR180\nF2\nR270\nF1\nR360\nF1\nR450\nF1\n",
			want:  "40",
		},
		{
			name:  "left_rotations_all_multiples",
			input: "L90\nF1\nL180\nF2\nL270\nF1\nL360\nF1\nL450\nF1\n",
			want:  "40",
		},
		{
			name:  "zero_value_moves_and_turns",
			input: "F0\nL0\nR0\nN0\nS0\nE0\nW0\n",
			want:  "0",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: func() string {
				var b strings.Builder
				b.WriteString("\r\n")
				for _, line := range strings.Split(strings.TrimSpace(day12SpecSample), "\n") {
					b.WriteString("  ")
					b.WriteString(line)
					b.WriteString("  \r\n\r\n")
				}
				return b.String()
			}(),
			want: "286",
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

func TestDay12Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 12, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "unknown_action", input: "X10\n"},
		{name: "missing_value", input: "F\n"},
		{name: "non_integer_value", input: "Fabc\n"},
		{name: "negative_forward_value", input: "F-5\n"},
		{name: "negative_turn_value", input: "R-90\n"},
		{name: "non_multiple_of_90_left", input: "L45\n"},
		{name: "non_multiple_of_90_right", input: "R135\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay12Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 12, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day12SpecSample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
