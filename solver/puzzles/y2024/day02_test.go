package y2024

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay02Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 2, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 2, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "7 6 4 2 1\n1 2 7 8 9\n9 7 6 2 1\n1 3 2 4 5\n8 6 4 4 1\n1 3 6 7 9\n",
			want:  "2",
		},
		{
			name:  "strictly_decreasing_safe",
			input: "7 6 4 2 1\n",
			want:  "1",
		},
		{
			name:  "strictly_increasing_safe",
			input: "1 3 6 7 9\n",
			want:  "1",
		},
		{
			name:  "jump_gt_3_increasing",
			input: "1 2 7 8 9\n",
			want:  "0",
		},
		{
			name:  "drop_gt_3_decreasing",
			input: "9 7 6 2 1\n",
			want:  "0",
		},
		{
			name:  "direction_reversal_inc_then_dec",
			input: "1 3 2 4 5\n",
			want:  "0",
		},
		{
			name:  "direction_reversal_dec_then_inc",
			input: "5 3 4 2 1\n",
			want:  "0",
		},
		{
			name:  "equal_adjacent_levels",
			input: "8 6 4 4 1\n",
			want:  "0",
		},
		{
			name:  "boundary_steps_1_and_3",
			input: "1 2 5 6 9\n10 7 6 3 2\n1 5\n5 1\n",
			want:  "2",
		},
		{
			name:  "two_level_reports",
			input: "1 4\n4 1\n1 1\n1 5\n",
			want:  "2",
		},
		{
			name:  "single_level_report",
			input: "42\n",
			want:  "1",
		},
		{
			name:  "negative_and_large_int64_levels",
			input: "-10 -8 -5\n-5 -2 0\n9223372036854775804 9223372036854775807\n-9223372036854775808 9223372036854775807\n",
			want:  "3",
		},
		{
			name:  "crlf_tabs_blank_lines_no_trailing_newline",
			input: "\r\n  7\t6  4 2 1 \r\n\r\n1 2 7 8 9\r\n1 3 6 7 9",
			want:  "2",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 2, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "non_integer_token", input: "1 2 abc 4\n"},
		{name: "mixed_valid_and_invalid", input: "1 2 3\n4 x 6\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 2, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "7 6 4 2 1\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay02Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 2, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 2, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 2, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "7 6 4 2 1\n1 2 7 8 9\n9 7 6 2 1\n1 3 2 4 5\n8 6 4 4 1\n1 3 6 7 9\n",
			want:  "4",
		},
		{
			name:  "already_safe_decreasing",
			input: "7 6 4 2 1\n",
			want:  "1",
		},
		{
			name:  "already_safe_increasing",
			input: "1 3 6 7 9\n",
			want:  "1",
		},
		{
			name:  "unsafe_jump_gt_3_even_with_dampener",
			input: "1 2 7 8 9\n",
			want:  "0",
		},
		{
			name:  "unsafe_drop_gt_3_even_with_dampener",
			input: "9 7 6 2 1\n",
			want:  "0",
		},
		{
			name:  "safe_by_removing_middle_reversal",
			input: "1 3 2 4 5\n",
			want:  "1",
		},
		{
			name:  "safe_by_removing_duplicate",
			input: "8 6 4 4 1\n",
			want:  "1",
		},
		{
			name:  "safe_by_removing_first_level_wrong_direction",
			input: "10 7 8 9 10\n4 2 3 4 5\n2 5 4 3 2\n",
			want:  "3",
		},
		{
			name:  "safe_by_removing_first_level_large_jump",
			input: "1 5 6 7 8\n",
			want:  "1",
		},
		{
			name:  "safe_by_removing_last_level",
			input: "1 2 3 4 10\n1 2 3 4 3\n",
			want:  "2",
		},
		{
			name:  "safe_by_removing_previous_level_at_conflict",
			input: "1 4 3 4 5\n1 2 5 3 4\n",
			want:  "2",
		},
		{
			name:  "unsafe_multiple_defects",
			input: "1 1 1\n1 2 3 8 9\n1 5 2 6 3\n",
			want:  "0",
		},
		{
			name:  "safe_triple_with_one_duplicate",
			input: "1 1 2\n",
			want:  "1",
		},
		{
			name:  "two_level_reports_always_safe_with_dampener",
			input: "1 4\n4 1\n1 1\n1 10\n",
			want:  "4",
		},
		{
			name:  "single_level_report",
			input: "42\n",
			want:  "1",
		},
		{
			name:  "negative_and_extreme_int64_levels",
			input: "-9223372036854775808 1 2 3\n9223372036854775804 9223372036854775807 0\n-10 -8 -5 -5 -3\n",
			want:  "3",
		},
		{
			name:  "crlf_tabs_blank_lines_no_trailing_newline",
			input: "\r\n  7\t6  4 2 1 \r\n\r\n1 3 2 4 5\r\n1 2 7 8 9",
			want:  "2",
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

func TestDay02Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 2, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "non_integer_token", input: "1 2 abc 4\n"},
		{name: "mixed_valid_and_invalid", input: "1 2 3\n4 x 6\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 2, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "7 6 4 2 1\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
