package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay18Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 18, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 18, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 18, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "example_1",
			input: "1 + 2 * 3 + 4 * 5 + 6",
			want:  "71",
		},
		{
			name:  "example_2",
			input: "1 + (2 * 3) + (4 * (5 + 6))",
			want:  "51",
		},
		{
			name:  "example_3",
			input: "2 * 3 + (4 * 5)",
			want:  "26",
		},
		{
			name:  "example_4",
			input: "5 + (8 * 3 + 9 + 3 * 4 * 3)",
			want:  "437",
		},
		{
			name:  "example_5",
			input: "5 * 9 * (7 * 3 * 3 + 9 * 3 + (8 + 6 * 4))",
			want:  "12240",
		},
		{
			name:  "example_6",
			input: "((2 + 4 * 9) * (6 + 9 * 8 + 6) + 6) + 2 + 4 * 2",
			want:  "13632",
		},
		{
			name: "combined_multiline",
			input: "1 + 2 * 3 + 4 * 5 + 6\n" +
				"1 + (2 * 3) + (4 * (5 + 6))\n" +
				"2 * 3 + (4 * 5)\n" +
				"5 + (8 * 3 + 9 + 3 * 4 * 3)\n" +
				"5 * 9 * (7 * 3 * 3 + 9 * 3 + (8 + 6 * 4))\n" +
				"((2 + 4 * 9) * (6 + 9 * 8 + 6) + 6) + 2 + 4 * 2\n",
			want: "26457",
		},
		{
			name:  "crlf_blank_lines_and_whitespace",
			input: "  1 + 2 * 3 + 4 * 5 + 6  \r\n\r\n  1 + (2 * 3) + (4 * (5 + 6)) \r\n",
			want:  "122",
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

func TestDay18Part1EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 18, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_number",
			input: "42",
			want:  "42",
		},
		{
			name:  "multi_digit_numbers",
			input: "10 + 20 * 3",
			want:  "90",
		},
		{
			name:  "no_spaces",
			input: "(1+2)*3",
			want:  "9",
		},
		{
			name:  "deeply_nested_parens",
			input: "(((7)))",
			want:  "7",
		},
		{
			name:  "zero_value",
			input: "0 * (5 + 3)",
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

func TestDay18Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 18, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "invalid_minus", input: "1 - 2"},
		{name: "invalid_div", input: "1 / 2"},
		{name: "invalid_letter", input: "1 + a"},
		{name: "unmatched_open_paren", input: "(1 + 2"},
		{name: "unmatched_close_paren", input: "1 + 2)"},
		{name: "empty_parens", input: "()"},
		{name: "leading_operator", input: "+ 1"},
		{name: "trailing_operator", input: "1 +"},
		{name: "consecutive_operators", input: "1 + * 2"},
		{name: "adjacent_numbers", input: "1 2"},
		{name: "adjacent_parens", input: "(1)(2)"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay18Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 18, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1 + 2 * 3")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay18Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 18, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 18, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 18, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "example_1",
			input: "1 + 2 * 3 + 4 * 5 + 6",
			want:  "231",
		},
		{
			name:  "example_2",
			input: "1 + (2 * 3) + (4 * (5 + 6))",
			want:  "51",
		},
		{
			name:  "example_3",
			input: "2 * 3 + (4 * 5)",
			want:  "46",
		},
		{
			name:  "example_4",
			input: "5 + (8 * 3 + 9 + 3 * 4 * 3)",
			want:  "1445",
		},
		{
			name:  "example_5",
			input: "5 * 9 * (7 * 3 * 3 + 9 * 3 + (8 + 6 * 4))",
			want:  "669060",
		},
		{
			name:  "example_6",
			input: "((2 + 4 * 9) * (6 + 9 * 8 + 6) + 6) + 2 + 4 * 2",
			want:  "23340",
		},
		{
			name: "combined_multiline",
			input: "1 + 2 * 3 + 4 * 5 + 6\n" +
				"1 + (2 * 3) + (4 * (5 + 6))\n" +
				"2 * 3 + (4 * 5)\n" +
				"5 + (8 * 3 + 9 + 3 * 4 * 3)\n" +
				"5 * 9 * (7 * 3 * 3 + 9 * 3 + (8 + 6 * 4))\n" +
				"((2 + 4 * 9) * (6 + 9 * 8 + 6) + 6) + 2 + 4 * 2\n",
			want: "694173",
		},
		{
			name:  "crlf_blank_lines_and_whitespace",
			input: "  1 + 2 * 3 + 4 * 5 + 6  \r\n\r\n  1 + (2 * 3) + (4 * (5 + 6)) \r\n",
			want:  "282",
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

func TestDay18Part2EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 18, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_number",
			input: "42",
			want:  "42",
		},
		{
			name:  "precedence_contrast_1",
			input: "2 * 3 + 4",
			want:  "14",
		},
		{
			name:  "precedence_contrast_2",
			input: "10 * 20 + 3",
			want:  "230",
		},
		{
			name:  "precedence_contrast_3",
			input: "2 + 3 * 4 + 5",
			want:  "45",
		},
		{
			name:  "no_spaces_1",
			input: "2*3+4",
			want:  "14",
		},
		{
			name:  "no_spaces_2",
			input: "(1+2)*3+4",
			want:  "21",
		},
		{
			name:  "deeply_nested_parens",
			input: "(((7)))",
			want:  "7",
		},
		{
			name:  "zero_value_parens",
			input: "0 * (5 + 3)",
			want:  "0",
		},
		{
			name:  "zero_value_precedence",
			input: "0 * 5 + 3",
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

func TestDay18Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 18, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "invalid_minus", input: "1 - 2"},
		{name: "invalid_div", input: "1 / 2"},
		{name: "invalid_letter", input: "1 + a"},
		{name: "unmatched_open_paren", input: "(1 + 2"},
		{name: "unmatched_close_paren", input: "1 + 2)"},
		{name: "empty_parens", input: "()"},
		{name: "leading_operator", input: "+ 1"},
		{name: "trailing_operator", input: "1 +"},
		{name: "consecutive_operators", input: "1 + * 2"},
		{name: "adjacent_numbers", input: "1 2"},
		{name: "adjacent_parens", input: "(1)(2)"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay18Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 18, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1 + 2 * 3")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
