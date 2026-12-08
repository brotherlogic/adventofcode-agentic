package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay09Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 9, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 9, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 9, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_group",
			input: "{}",
			want:  "1",
		},
		{
			name:  "nested_three_groups",
			input: "{{{}}}",
			want:  "6",
		},
		{
			name:  "sibling_groups",
			input: "{{},{}}",
			want:  "5",
		},
		{
			name:  "mixed_nested_groups",
			input: "{{{},{},{{}}}}",
			want:  "16",
		},
		{
			name:  "group_containing_garbage_items",
			input: "{<a>,<a>,<a>,<a>}",
			want:  "1",
		},
		{
			name:  "four_nested_groups_with_garbage",
			input: "{{<ab>},{<ab>},{<ab>},{<ab>}}",
			want:  "9",
		},
		{
			name:  "canceled_bangs_in_garbage",
			input: "{{<!!>},{<!!>},{<!!>},{<!!>}}",
			want:  "9",
		},
		{
			name:  "canceled_closing_angle_brackets",
			input: "{{<a!>},{<a!>},{<a!>},{<ab>}}",
			want:  "3",
		},
		{
			name:  "braces_ignored_inside_garbage",
			input: "{<{},{},{{}}>}",
			want:  "1",
		},
		{
			name:  "merged_garbage_across_canceled_brackets",
			input: "{{<!>},{<!>},{<!>},{<a>}}",
			want:  "3",
		},
		{
			name:  "empty_garbage_in_group",
			input: "{<>}",
			want:  "1",
		},
		{
			name:  "random_characters_in_garbage",
			input: "{<random characters>}",
			want:  "1",
		},
		{
			name:  "extra_open_angles_in_garbage",
			input: "{<<<<>}",
			want:  "1",
		},
		{
			name:  "canceled_close_angle_then_close",
			input: "{<{!>}>}",
			want:  "1",
		},
		{
			name:  "double_bang_in_group",
			input: "{<!!>}",
			want:  "1",
		},
		{
			name:  "triple_bang_double_close_angle",
			input: "{<!!!>>}",
			want:  "1",
		},
		{
			name:  "mixed_punctuation_and_cancel_in_garbage",
			input: "{<{o\"i!a,<{i<a>}",
			want:  "1",
		},
		{
			name:  "crlf_and_outer_whitespace",
			input: "\r\n  {{{},{},{{}}}}  \r\n",
			want:  "16",
		},
		{
			name:  "standalone_garbage",
			input: "<>",
			want:  "0",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 9, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "unclosed_group", input: "{{}"},
		{name: "unmatched_closing_brace", input: "{}}"},
		{name: "unclosed_garbage", input: "{<abc}"},
		{name: "canceled_closing_angle_leaves_unclosed", input: "{<!>}"},
		{name: "trailing_escape_in_garbage", input: "{<!"},
		{name: "unexpected_char_outside_garbage", input: "{x}"},
		{name: "stray_close_angle_outside_garbage", input: ">"},
		{name: "stray_comma_outside_group", input: ","},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 9, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "{}")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay09Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 9, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 9, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 9, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "empty_garbage",
			input: "<>",
			want:  "0",
		},
		{
			name:  "random_characters",
			input: "<random characters>",
			want:  "17",
		},
		{
			name:  "extra_open_angles",
			input: "<<<<>",
			want:  "3",
		},
		{
			name:  "canceled_close_angle",
			input: "<{!>}>",
			want:  "2",
		},
		{
			name:  "double_bang",
			input: "<!!>",
			want:  "0",
		},
		{
			name:  "triple_bang_double_close_angle",
			input: "<!!!>>",
			want:  "0",
		},
		{
			name:  "mixed_punctuation_and_cancel",
			input: `<{o"i!a,<{i<a>`,
			want:  "10",
		},
		{
			name:  "empty_group",
			input: "{}",
			want:  "0",
		},
		{
			name:  "group_with_single_char_garbage_items",
			input: "{<a>,<a>,<a>,<a>}",
			want:  "4",
		},
		{
			name:  "nested_groups_with_garbage",
			input: "{{<ab>},{<ab>},{<ab>},{<ab>}}",
			want:  "8",
		},
		{
			name:  "nested_groups_with_canceled_bangs",
			input: "{{<!!>},{<!!>},{<!!>},{<!!>}}",
			want:  "0",
		},
		{
			name:  "merged_garbage_across_canceled_brackets",
			input: "{{<a!>},{<a!>},{<a!>},{<ab>}}",
			want:  "17",
		},
		{
			name:  "crlf_and_outer_whitespace",
			input: "\r\n  <{o\"i!a,<{i<a>  \r\n",
			want:  "10",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 9, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "unclosed_group", input: "{{}"},
		{name: "unmatched_closing_brace", input: "{}}"},
		{name: "unclosed_garbage", input: "{<abc}"},
		{name: "canceled_closing_angle_leaves_unclosed", input: "{<!>}"},
		{name: "trailing_escape_in_garbage", input: "{<!"},
		{name: "unexpected_char_outside_garbage", input: "{x}"},
		{name: "stray_close_angle_outside_garbage", input: ">"},
		{name: "stray_comma_outside_group", input: ","},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 9, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "{}")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
