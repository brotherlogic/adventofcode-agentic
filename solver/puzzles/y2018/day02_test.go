package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay02Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 2, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "full_sample",
			input: "abcdef\nbababc\nabbcde\nabcccd\naabcdd\nabcdee\nababab\n",
			want:  "12",
		},
		{
			name:  "single_neither",
			input: "abcdef",
			want:  "0",
		},
		{
			name:  "single_both_two_and_three",
			input: "bababc",
			want:  "1",
		},
		{
			name:  "single_multiple_twos_only",
			input: "aabcdd",
			want:  "0",
		},
		{
			name:  "single_multiple_threes_only",
			input: "ababab",
			want:  "0",
		},
		{
			name:  "four_of_a_kind_not_counted",
			input: "aaaabbbb",
			want:  "0",
		},
		{
			name:  "combined_multiple_twos_and_threes",
			input: "aabcdd\nababab\n",
			want:  "1",
		},
		{
			name:  "blank_lines_and_crlf",
			input: "  bababc\r\n\r\nabbcde\n  abcccd  \r\n",
			want:  "4",
		},
		{
			name:  "single_char_ids",
			input: "a\nb\n",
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

func TestDay02Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "abcdef\nbababc\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay02Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 2, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "full_sample",
			input: "abcde\nfghij\nklmno\npqrst\nfguij\naxcye\nwvxyz\n",
			want:  "fgij",
		},
		{
			name:  "diff_first_char",
			input: "xbcde\nybcde\n",
			want:  "bcde",
		},
		{
			name:  "diff_last_char",
			input: "abcdx\nabcdy\n",
			want:  "abcd",
		},
		{
			name:  "ignores_duplicate_ids",
			input: "abcde\nabcde\nfghij\nfguij\n",
			want:  "fgij",
		},
		{
			name:  "ignores_different_lengths",
			input: "abcd\nabcde\nabcdf\n",
			want:  "abcd",
		},
		{
			name:  "blank_lines_and_crlf",
			input: "  fghij\r\n\r\nabcde\n  fguij  \r\n",
			want:  "fgij",
		},
		{
			name:  "single_char_ids",
			input: "a\nb\n",
			want:  "",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "single_id", input: "abcdef\n"},
		{name: "identical_ids_only", input: "abcdef\nabcdef\n"},
		{name: "no_pair_differing_by_one", input: "abcde\naxcye\nwvxyz\n"},
		{name: "differing_lengths_only", input: "abc\nabcd\nabcde\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 2, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "fghij\nfguij\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
