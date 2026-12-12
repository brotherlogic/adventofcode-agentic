package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day10SampleInput = `[({(<(())[]>[[{[]{<()<>>
[(()[<>])]({[<{<<[]>>(
{([(<{}[<>[]}>{[]{[(<()>
(((({<>}<{<{<>}{[]{[]{}
[[<[([]))<([[{}[[()]]]
[{[{({}]{}}([{[{{{}}([]
{<[[]]>}<{[{[{[]{()[[[]
[<(<(<(<{}))><([]([]()
<{([([[(<>()){}]>(<<{{
<{([{{}}[<[[[<>{}]]]>[]]
`

func TestDay10Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 10, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 10, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 10, 1) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day10SampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day10SampleInput,
			want:  "26397",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "26397",
		},
		{
			name:  "corrupted_line_brace",
			input: "{([(<{}[<>[]}>{[]{[(<()>\n",
			want:  "1197",
		},
		{
			name:  "corrupted_line_paren_1",
			input: "[[<[([]))<([[{}[[()]]]\n",
			want:  "3",
		},
		{
			name:  "corrupted_line_bracket",
			input: "[{[{({}]{}}([{[{{{}}([]\n",
			want:  "57",
		},
		{
			name:  "corrupted_line_paren_2",
			input: "[<(<(<(<{}))><([]([]()\n",
			want:  "3",
		},
		{
			name:  "corrupted_line_angle",
			input: "<{([([[(<>()){}]>(<<{{\n",
			want:  "25137",
		},
		{
			name:  "all_valid_complete_chunks",
			input: "()\n[]\n([])\n{()()()}\n<([{}])>\n[<>({}){}[([])<>]]\n(((((((((())))))))))\n",
			want:  "0",
		},
		{
			name: "incomplete_lines_only",
			input: "[({(<(())[]>[[{[]{<()<>>\n" +
				"[(()[<>])]({[<{<<[]>>(\n" +
				"(((({<>}<{<{<>}{[]{[]{}\n" +
				"{<[[]]>}<{[{[{[]{()[[[]\n" +
				"<{([{{}}[<[[[<>{}]]]>[]]\n",
			want: "0",
		},
		{
			name:  "simple_corrupted_chunks",
			input: "(]\n{()()()>\n(((()))}\n<([]){()}[{}])\n",
			want:  "26394",
		},
		{
			name:  "first_illegal_char_only",
			input: "(]>}\n",
			want:  "57",
		},
		{
			name:  "closing_on_empty_stack",
			input: ")\n]\n}\n>\n()}\n",
			want:  "27591",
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

func TestDay10Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 10, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "invalid_letter", input: "(a)"},
		{name: "space_inside_line", input: "() []"},
		{name: "invalid_char_after_corruption", input: "(]x"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 10, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day10SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay10Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 10, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 10, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 10, 2) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day10SampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day10SampleInput,
			want:  "288957",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "288957",
		},
		{
			name:  "incomplete_line_1",
			input: "[({(<(())[]>[[{[]{<()<>>\n",
			want:  "288957",
		},
		{
			name:  "incomplete_line_2",
			input: "[(()[<>])]({[<{<<[]>>(\n",
			want:  "5566",
		},
		{
			name:  "incomplete_line_3",
			input: "(((({<>}<{<{<>}{[]{[]{}\n",
			want:  "1480781",
		},
		{
			name:  "incomplete_line_4",
			input: "{<[[]]>}<{[{[{[]{()[[[]\n",
			want:  "995444",
		},
		{
			name:  "incomplete_line_5",
			input: "<{([{{}}[<[[[<>{}]]]>[]]\n",
			want:  "294",
		},
		{
			name:  "single_paren",
			input: "(\n",
			want:  "1",
		},
		{
			name:  "single_bracket",
			input: "[\n",
			want:  "2",
		},
		{
			name:  "single_brace",
			input: "{\n",
			want:  "3",
		},
		{
			name:  "single_angle",
			input: "<\n",
			want:  "4",
		},
		{
			name:  "mix_complete_corrupted_incomplete",
			input: "()\n(]\n(\n[\n<\n",
			want:  "2",
		},
		{
			name:  "deep_nesting_int64",
			input: strings.Repeat("<", 16) + "\n",
			want:  "152587890624",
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

func TestDay10Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 10, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "invalid_letter", input: "(a)"},
		{name: "space_inside_line", input: "() []"},
		{name: "invalid_char_after_corruption", input: "(]x"},
		{name: "all_corrupted", input: "(]\n{>\n"},
		{name: "all_complete", input: "()\n[]\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay10Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 10, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day10SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
