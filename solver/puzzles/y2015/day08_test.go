package y2015

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay08Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 8, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 8, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 8, 1) to be registered")
	}

	combinedSample := strings.Join([]string{
		`""`,
		`"abc"`,
		`"aaa\"aaa"`,
		`"\x27"`,
	}, "\n")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty_string_literal", input: `""`, want: "2"},
		{name: "plain_abc", input: `"abc"`, want: "2"},
		{name: "escaped_quote", input: `"aaa\"aaa"`, want: "3"},
		{name: "hex_escape", input: `"\x27"`, want: "5"},
		{name: "combined_sample", input: combinedSample, want: "12"},
		{name: "empty_input", input: "", want: "0"},
		{name: "whitespace_only", input: " \t\r\n ", want: "0"},
		{
			name:  "crlf_and_blank_lines",
			input: "  \"\"  \r\n\r\n  \"abc\" \r\n \"\\x27\"\r\n",
			want:  "9",
		},
		{name: "single_escaped_backslash", input: `"\\"`, want: "3"},
		{name: "single_escaped_quote", input: `"\""`, want: "3"},
		{name: "escaped_backslash_before_x27", input: `"\\x27"`, want: "3"},
		{name: "escaped_backslash_then_escaped_quote", input: `"\\\"a"`, want: "4"},
		{name: "multiple_mixed_case_hex_escapes", input: `"\x00\xab\xCD\x9f"`, want: "14"},
		{name: "consecutive_backslashes", input: `"\\\\"`, want: "4"},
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

func TestDay08Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 8, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "missing_quotes", input: `abc`},
		{name: "single_quote", input: `"`},
		{name: "missing_closing_quote", input: `"abc`},
		{name: "missing_opening_quote", input: `abc"`},
		{name: "unescaped_interior_quote", input: `"a"b"`},
		{name: "trailing_dangling_backslash_only", input: `"\"`},
		{name: "trailing_dangling_backslash_after_chars", input: `"abc\"`},
		{name: "unknown_escape_n", input: `"\n"`},
		{name: "unknown_escape_a", input: `"\a"`},
		{name: "incomplete_hex_escape_none", input: `"\x"`},
		{name: "incomplete_hex_escape_one", input: `"\x2"`},
		{name: "non_hex_digit_second", input: `"\x2g"`},
		{name: "non_hex_digits_both", input: `"\xzz"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay08Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 8, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, `"abc"`)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay08Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 8, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 8, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 8, 2) to be registered")
	}

	combinedSample := strings.Join([]string{
		`""`,
		`"abc"`,
		`"aaa\"aaa"`,
		`"\x27"`,
	}, "\n")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty_string_literal", input: `""`, want: "4"},
		{name: "plain_abc", input: `"abc"`, want: "4"},
		{name: "escaped_quote", input: `"aaa\"aaa"`, want: "6"},
		{name: "hex_escape", input: `"\x27"`, want: "5"},
		{name: "combined_sample", input: combinedSample, want: "19"},
		{name: "empty_input", input: "", want: "0"},
		{name: "whitespace_only", input: " \t\r\n ", want: "0"},
		{
			name:  "crlf_and_blank_lines",
			input: "  \"\"  \r\n\r\n  \"abc\" \r\n \"\\x27\"\r\n",
			want:  "13",
		},
		{name: "single_escaped_backslash", input: `"\\"`, want: "6"},
		{name: "single_escaped_quote", input: `"\""`, want: "6"},
		{name: "escaped_backslash_before_x27", input: `"\\x27"`, want: "6"},
		{name: "escaped_backslash_then_escaped_quote", input: `"\\\"a"`, want: "8"},
		{name: "multiple_mixed_case_hex_escapes", input: `"\x00\xab\xCD\x9f"`, want: "8"},
		{name: "consecutive_backslashes", input: `"\\\\"`, want: "8"},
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

func TestDay08Part2InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 8, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "missing_quotes", input: `abc`},
		{name: "single_quote", input: `"`},
		{name: "missing_closing_quote", input: `"abc`},
		{name: "missing_opening_quote", input: `abc"`},
		{name: "unescaped_interior_quote", input: `"a"b"`},
		{name: "trailing_dangling_backslash_only", input: `"\"`},
		{name: "trailing_dangling_backslash_after_chars", input: `"abc\"`},
		{name: "unknown_escape_n", input: `"\n"`},
		{name: "unknown_escape_a", input: `"\a"`},
		{name: "incomplete_hex_escape_none", input: `"\x"`},
		{name: "incomplete_hex_escape_one", input: `"\x2"`},
		{name: "non_hex_digit_second", input: `"\x2g"`},
		{name: "non_hex_digits_both", input: `"\xzz"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay08Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 8, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, `"abc"`)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
