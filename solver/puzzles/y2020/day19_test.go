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

func TestDay19Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 19, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 19, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func day19Part2ExampleRules() string {
	return "42: 9 14 | 10 1\n" +
		"9: 14 27 | 1 26\n" +
		"10: 23 14 | 28 1\n" +
		"1: \"a\"\n" +
		"11: 42 31\n" +
		"5: 1 14 | 15 1\n" +
		"19: 14 1 | 14 14\n" +
		"12: 24 14 | 19 1\n" +
		"16: 15 1 | 14 14\n" +
		"31: 14 17 | 1 13\n" +
		"6: 14 14 | 1 14\n" +
		"2: 1 24 | 14 4\n" +
		"0: 8 11\n" +
		"13: 14 3 | 1 12\n" +
		"15: 1 | 14\n" +
		"17: 14 2 | 1 7\n" +
		"23: 25 1 | 22 14\n" +
		"28: 16 1\n" +
		"4: 1 1\n" +
		"20: 14 14 | 1 15\n" +
		"3: 5 14 | 16 1\n" +
		"27: 1 6 | 14 18\n" +
		"14: \"b\"\n" +
		"21: 14 1 | 1 14\n" +
		"25: 1 1 | 1 14\n" +
		"22: 14 14\n" +
		"8: 42\n" +
		"26: 14 22 | 1 20\n" +
		"18: 15 15\n" +
		"7: 14 5 | 1 21\n" +
		"24: 14 1\n"
}

func TestDay19Part2SpecExample(t *testing.T) {
	fn1, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 19, Part: 1})
	if !ok || fn1 == nil {
		t.Fatalf("expected (2020, 19, 1) to be registered")
	}
	fn2, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 19, Part: 2})
	if !ok || fn2 == nil {
		t.Fatalf("expected (2020, 19, 2) to be registered")
	}

	rules := day19Part2ExampleRules()
	matching := []string{
		"bbabbbbaabaabba",
		"babbbbaabbbbbabbbbbbaabaaabaaa",
		"aaabbbbbbaaaabaababaabababbabaaabbababababaaa",
		"bbbbbbbaaaabbbbaaabbabaaa",
		"bbbababbbbaaaaaaaabbababaaababaabab",
		"ababaaaaaabaaab",
		"ababaaaaabbbaba",
		"baabbaaaabbaaaababbaababb",
		"abbbbabbbbaaaababbbbbbaaaababb",
		"aaaaabbaabaaaaababaa",
		"aaaabbaabbaaaaaaabbbabbbaaabbaabaaa",
		"aabbbbbaabbbaaaaaabbbbbababaaaaabbaaabba",
	}
	nonMatching := []string{
		"abbbbbabbbaaaababbaabbbbabababbbabbbbbbabaaaa",
		"aaaabbaaaabbaaa",
		"babaaabbbaaabaababbaabababaaab",
	}

	allMessages := "abbbbbabbbaaaababbaabbbbabababbbabbbbbbabaaaa\n" +
		"bbabbbbaabaabba\n" +
		"babbbbaabbbbbabbbbbbaabaaabaaa\n" +
		"aaabbbbbbaaaabaababaabababbabaaabbababababaaa\n" +
		"bbbbbbbaaaabbbbaaabbabaaa\n" +
		"bbbababbbbaaaaaaaabbababaaababaabab\n" +
		"ababaaaaaabaaab\n" +
		"ababaaaaabbbaba\n" +
		"baabbaaaabbaaaababbaababb\n" +
		"abbbbabbbbaaaababbbbbbaaaababb\n" +
		"aaaaabbaabaaaaababaa\n" +
		"aaaabbaaaabbaaa\n" +
		"aaaabbaabbaaaaaaabbbabbbaaabbaabaaa\n" +
		"babaaabbbaaabaababbaabababaaab\n" +
		"aabbbbbaabbbaaaaaabbbbbababaaaaabbaaabba\n"

	fullInput := rules + "\n" + allMessages

	got1, err := fn1(context.Background(), fullInput)
	if err != nil {
		t.Fatalf("part 1 unexpected error: %v", err)
	}
	if got1 != "3" {
		t.Fatalf("part 1 got %q, want %q", got1, "3")
	}

	got2, err := fn2(context.Background(), fullInput)
	if err != nil {
		t.Fatalf("part 2 unexpected error: %v", err)
	}
	if got2 != "12" {
		t.Fatalf("part 2 got %q, want %q", got2, "12")
	}

	for _, msg := range matching {
		t.Run("match_"+msg, func(t *testing.T) {
			got, err := fn2(context.Background(), rules+"\n"+msg+"\n")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "1" {
				t.Fatalf("message %q: got %q, want %q", msg, got, "1")
			}
		})
	}

	for _, msg := range nonMatching {
		t.Run("nomatch_"+msg, func(t *testing.T) {
			got, err := fn2(context.Background(), rules+"\n"+msg+"\n")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "0" {
				t.Fatalf("message %q: got %q, want %q", msg, got, "0")
			}
		})
	}
}

func TestDay19Part2EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 19, 2) to be registered")
	}

	ambiguousRules := "0: 8 11\n" +
		"8: 42\n" +
		"11: 42 31\n" +
		"42: 1 | 1 1\n" +
		"31: 1 | 2\n" +
		"1: \"a\"\n" +
		"2: \"b\"\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "ambiguous_variable_length_and_overlapping",
			input: ambiguousRules + "\n" +
				"a\n" +
				"aa\n" +
				"aaa\n" +
				"aab\n" +
				"aaab\n" +
				"aaaaaabbb\n" +
				"aaaaabbb\n" +
				"aaabbb\n" +
				"ba\n",
			want: "5",
		},
		{
			name: "already_recursive_rules_8_and_11",
			input: "0: 8 11\n" +
				"8: 42 | 42 8\n" +
				"11: 42 31 | 42 11 31\n" +
				"42: \"a\"\n" +
				"31: \"b\"\n\n" +
				"aab\n" +
				"aaab\n" +
				"aaaabb\n" +
				"aaabbb\n" +
				"ab\n" +
				"abb\n",
			want: "3",
		},
		{
			name: "crlf_and_whitespace",
			input: "\r\n  0: 8 11  \r\n" +
				"8: 42\r\n" +
				"11: 42 31\r\n" +
				"42: \"a\"\r\n" +
				"31: \"b\"\r\n" +
				"\r\n\r\n" +
				"  aab  \r\n" +
				"aaaabb\r\n" +
				"ab\r\n\r\n",
			want: "2",
		},
		{
			name: "zero_matches",
			input: "0: 8 11\n" +
				"8: 42\n" +
				"11: 42 31\n" +
				"42: \"a\"\n" +
				"31: \"b\"\n\n" +
				"a\nab\naabb\n",
			want: "0",
		},
		{
			name: "long_repeating_memoized",
			input: "0: 8 11\n" +
				"8: 42\n" +
				"11: 42 31\n" +
				"42: \"ab\"\n" +
				"31: \"cd\"\n\n" +
				strings.Repeat("ab", 20) + strings.Repeat("cd", 10) + "\n" +
				strings.Repeat("ab", 10) + strings.Repeat("cd", 10) + "\n" +
				strings.Repeat("ab", 11) + strings.Repeat("cd", 10) + "\n",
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

func TestDay19Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 19, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_messages", input: "0: 8 11\n8: 42\n11: 42 31\n42: \"a\"\n31: \"b\"\n\n"},
		{name: "missing_rule_0", input: "8: 42\n11: 42 31\n42: \"a\"\n31: \"b\"\n\naab\n"},
		{name: "missing_rule_8", input: "0: 11\n11: 42 31\n42: \"a\"\n31: \"b\"\n\nab\n"},
		{name: "missing_rule_11", input: "0: 8\n8: 42\n42: \"a\"\n31: \"b\"\n\na\n"},
		{name: "missing_rule_42", input: "0: 8 11\n8: 31\n11: 31\n31: \"b\"\n\nbbb\n"},
		{name: "missing_rule_31", input: "0: 8 11\n8: 42\n11: 42\n42: \"a\"\n\naa\n"},
		{name: "cyclic_42_to_8", input: "0: 8 11\n8: 42\n11: 42 31\n42: 8\n31: \"b\"\n\naab\n"},
		{name: "cyclic_31_to_11", input: "0: 8 11\n8: 42\n11: 42 31\n42: \"a\"\n31: 11\n\naab\n"},
		{name: "unrelated_cycle", input: "0: 8 11\n8: 42\n11: 42 31\n42: \"a\"\n31: \"b\"\n1: 2\n2: 1\n\naab\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay19Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 19, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "0: 8 11\n8: 42\n11: 42 31\n42: \"a\"\n31: \"b\"\n\naab\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
