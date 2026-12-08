package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay06Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 6, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 6, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 6, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample_message",
			input: "eedadn\n" +
				"drvtee\n" +
				"eandsr\n" +
				"raavrd\n" +
				"atevrs\n" +
				"tsrnev\n" +
				"sdttsa\n" +
				"rasrtv\n" +
				"nssdts\n" +
				"ntnada\n" +
				"svetve\n" +
				"tesnvt\n" +
				"vntsnd\n" +
				"vrdear\n" +
				"dvrsen\n" +
				"enarar\n",
			want: "easter",
		},
		{
			name:  "single_line",
			input: "abcde",
			want:  "abcde",
		},
		{
			name:  "mixed_whitespace_crlf_blank_lines",
			input: "  abc \r\n\n\t abd\r\n  xbd \n\n",
			want:  "abd",
		},
		{
			name:  "deterministic_tie_breaking_lowest_rune",
			input: "ba\nab\n",
			want:  "aa",
		},
		{
			name:  "single_character_width",
			input: "z\na\nz\n",
			want:  "z",
		},
		{
			name:  "eight_character_width",
			input: "abcdefgh\nabcdefgh\nxxxxxxxx\n",
			want:  "abcdefgh",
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

func TestDay06Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 6, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n  "},
		{name: "shorter_subsequent_line", input: "abc\nab\n"},
		{name: "longer_subsequent_line", input: "ab\nabc\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay06Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 6, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "eedadn\ndrvtee\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay06Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 6, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 6, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 6, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample_message",
			input: "eedadn\n" +
				"drvtee\n" +
				"eandsr\n" +
				"raavrd\n" +
				"atevrs\n" +
				"tsrnev\n" +
				"sdttsa\n" +
				"rasrtv\n" +
				"nssdts\n" +
				"ntnada\n" +
				"svetve\n" +
				"tesnvt\n" +
				"vntsnd\n" +
				"vrdear\n" +
				"dvrsen\n" +
				"enarar\n",
			want: "advent",
		},
		{
			name:  "single_line",
			input: "abcde",
			want:  "abcde",
		},
		{
			name:  "mixed_whitespace_crlf_blank_lines",
			input: "  abc \r\n\n\t abd\r\n  xbd \n\n",
			want:  "xbc",
		},
		{
			name:  "deterministic_tie_breaking_lowest_rune",
			input: "ba\nab\n",
			want:  "aa",
		},
		{
			name:  "single_character_width",
			input: "z\na\nz\n",
			want:  "a",
		},
		{
			name:  "eight_character_width",
			input: "abcdefgh\nabcdefgh\nxxxxxxxx\n",
			want:  "xxxxxxxx",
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

func TestDay06Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 6, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n  "},
		{name: "shorter_subsequent_line", input: "abc\nab\n"},
		{name: "longer_subsequent_line", input: "ab\nabc\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay06Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 6, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "eedadn\ndrvtee\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
