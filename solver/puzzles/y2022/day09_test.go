package y2022

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay09Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 9, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 9, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

const day09SpecExample = `R 4
U 4
L 3
D 1
R 4
D 1
L 5
R 2`

func TestDay09Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 9, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_example",
			input: day09SpecExample,
			want:  "13",
		},
		{
			name:  "single_step_touching",
			input: "R 1",
			want:  "1",
		},
		{
			name:  "zero_steps",
			input: "R 0",
			want:  "1",
		},
		{
			name:  "straight_line_right",
			input: "R 5",
			want:  "5",
		},
		{
			name:  "straight_line_back_and_forth",
			input: "R 4\nL 4",
			want:  "4",
		},
		{
			name:  "diagonal_pull_all_directions",
			input: "R 1\nU 2\nL 2\nD 2",
			want:  "4",
		},
		{
			name:  "square_orbit_around_origin",
			input: "U 1\nR 1\nD 2\nL 2\nU 2\nR 1",
			want:  "1",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "  R 4 \r\n\r\nU 4\r\nL 3\r\nD 1\r\nR 4\r\nD 1\r\nL 5\r\nR 2\r\n\r\n",
			want:  "13",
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

func TestDay09Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 9, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \r\n\t  "},
		{name: "unknown_direction", input: "X 3"},
		{name: "lowercase_direction", input: "r 3"},
		{name: "missing_steps", input: "R"},
		{name: "extra_tokens", input: "R 3 extra"},
		{name: "non_numeric_steps", input: "R abc"},
		{name: "negative_steps", input: "R -2"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay09Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 9, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day09SpecExample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay09Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 9, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 9, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

const day09Part2LargerExample = `R 5
U 8
L 8
D 3
R 17
D 10
L 25
U 20`

func TestDay09Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 9, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "small_spec_example",
			input: day09SpecExample,
			want:  "1",
		},
		{
			name:  "larger_spec_example",
			input: day09Part2LargerExample,
			want:  "36",
		},
		{
			name:  "zero_steps",
			input: "R 0",
			want:  "1",
		},
		{
			name:  "short_straight_no_tail_move",
			input: "R 9",
			want:  "1",
		},
		{
			name:  "straight_line_moves_tail",
			input: "R 12",
			want:  "4",
		},
		{
			name:  "straight_line_back_and_forth",
			input: "R 12\nL 12",
			want:  "4",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "  R 5 \r\n\r\nU 8\r\nL 8\r\nD 3\r\nR 17\r\nD 10\r\nL 25\r\nU 20\r\n\r\n",
			want:  "36",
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

func TestDay09Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 9, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \r\n\t  "},
		{name: "unknown_direction", input: "X 3"},
		{name: "lowercase_direction", input: "r 3"},
		{name: "missing_steps", input: "R"},
		{name: "extra_tokens", input: "R 3 extra"},
		{name: "non_numeric_steps", input: "R abc"},
		{name: "negative_steps", input: "R -2"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay09Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 9, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day09Part2LargerExample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
