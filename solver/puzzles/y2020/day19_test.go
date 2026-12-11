package y2020

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay19Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 19, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 19, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 19, 1) to be registered")
	}

	mainRules := "0: 4 1 5\n" +
		"1: 2 3 | 3 2\n" +
		"2: 4 4 | 5 5\n" +
		"3: 4 5 | 5 4\n" +
		"4: \"a\"\n" +
		"5: \"b\"\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "simple_grammar",
			input: "0: 1 2\n" +
				"1: \"a\"\n" +
				"2: 1 3 | 3 1\n" +
				"3: \"b\"\n\n" +
				"aab\naba\nabb\naaba\na\n",
			want: "2",
		},
		{
			name: "spec_main_example",
			input: mainRules + "\n" +
				"ababbb\nbababa\nabbbab\naaabbb\naaaabbb\n",
			want: "2",
		},
		{
			name: "spec_all_eight_valid",
			input: mainRules + "\n" +
				"aaaabb\naaabab\nabbabb\nabbbab\n" +
				"aabaab\naabbbb\nabaaab\nababbb\n",
			want: "8",
		},
		{
			name: "crlf_and_whitespace",
			input: "\r\n  0: 4 1 5  \r\n" +
				"1: 2 3 | 3 2\r\n" +
				"2: 4 4 | 5 5\r\n" +
				"3: 4 5 | 5 4\r\n" +
				"4: \"a\"\r\n" +
				"5: \"b\"\r\n" +
				"\r\n\r\n" +
				"  ababbb  \r\n" +
				"bababa\r\n" +
				"abbbab\r\n" +
				"aaabbb\r\n" +
				"aaaabbb\r\n\r\n",
			want: "2",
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

func TestDay19Part1EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 19, 1) to be registered")
	}

	var dagBuilder strings.Builder
	for k := 0; k < 20; k++ {
		fmt.Fprintf(&dagBuilder, "%d: %d | %d %d\n", k, k+1, k+1, k+1)
	}
	dagBuilder.WriteString("20: \"a\"\n\n")
	dagBuilder.WriteString(strings.Repeat("a", 30))
	dagBuilder.WriteByte('\n')
	dagBuilder.WriteString(strings.Repeat("a", 29))
	dagBuilder.WriteString("b\n")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "ambiguous_variable_length_alternatives",
			input: "0: 1 2\n" +
				"1: 3 | 3 3\n" +
				"2: 4\n" +
				"3: \"a\"\n" +
				"4: \"ab\"\n\n" +
				"aab\naaab\nab\naaaab\n",
			want: "2",
		},
		{
			name: "non_contiguous_rule_ids",
			input: "10: \"a\"\n" +
				"0: 10 20\n" +
				"20: \"b\"\n\n" +
				"ab\nba\n",
			want: "1",
		},
		{
			name: "direct_literal_rule_0",
			input: "0: \"a\"\n\n" +
				"a\naa\nb\n",
			want: "1",
		},
		{
			name: "zero_matches",
			input: "0: 1 2\n" +
				"1: \"a\"\n" +
				"2: \"b\"\n\n" +
				"aa\nbb\nba\n",
			want: "0",
		},
		{
			name:  "deep_shared_dag_memoized",
			input: dagBuilder.String(),
			want:  "1",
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

func TestDay19Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 19, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_messages", input: "0: \"a\"\n\n"},
		{name: "missing_rule_0", input: "1: \"a\"\n\na\n"},
		{name: "missing_colon", input: "0 \"a\"\n\na\n"},
		{name: "non_integer_rule_id", input: "abc: \"a\"\n\na\n"},
		{name: "negative_rule_id", input: "-1: \"a\"\n0: -1\n\na\n"},
		{name: "duplicate_rule_id", input: "0: \"a\"\n0: \"b\"\n\na\n"},
		{name: "empty_rule_body", input: "0:\n\na\n"},
		{name: "malformed_literal_unclosed", input: "0: \"a\n\na\n"},
		{name: "empty_literal", input: "0: \"\"\n\na\n"},
		{name: "empty_pipe_branch", input: "0: 1 | \n1: \"a\"\n\na\n"},
		{name: "invalid_subrule_id", input: "0: 1 x\n1: \"a\"\n\na\n"},
		{name: "undefined_rule_ref", input: "0: 99\n\na\n"},
		{name: "cyclic_rule_ref", input: "0: 1\n1: 0\n\na\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay19Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 19, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0: \"a\"\n\na\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
