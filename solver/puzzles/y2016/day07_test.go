package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay07Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 7, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 7, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 7, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "abba_outside_brackets",
			input: "abba[mnop]qrst\n",
			want:  "1",
		},
		{
			name:  "abba_inside_brackets_rejected",
			input: "abcd[bddb]xyyx\n",
			want:  "0",
		},
		{
			name:  "identical_four_chars_not_abba",
			input: "aaaa[qwer]tyui\n",
			want:  "0",
		},
		{
			name:  "abba_embedded_in_larger_supernet",
			input: "ioxxoj[asdfgh]zxcvbn\n",
			want:  "1",
		},
		{
			name: "combined_examples",
			input: "abba[mnop]qrst\n" +
				"abcd[bddb]xyyx\n" +
				"aaaa[qwer]tyui\n" +
				"ioxxoj[asdfgh]zxcvbn\n",
			want: "2",
		},
		{
			name:  "multiple_hypernets_middle_supernet_abba",
			input: "abcd[efgh]ijji[klmn]opqr\n",
			want:  "1",
		},
		{
			name:  "multiple_hypernets_later_hypernet_abba",
			input: "abba[efgh]ijkl[mnnm]opqr\n",
			want:  "0",
		},
		{
			name:  "boundary_across_brackets_does_not_form_abba",
			input: "ab[ba]cd\na[bb]a\n",
			want:  "0",
		},
		{
			name: "leading_trailing_adjacent_hypernets",
			input: "[mnop]abba\n" +
				"abba[mnop]\n" +
				"abba[mnop][qrst]\n" +
				"abba[mnop][qrrq]\n",
			want: "3",
		},
		{
			name:  "no_hypernets",
			input: "abba\n",
			want:  "1",
		},
		{
			name:  "overlapping_chars_with_repeated_prefix",
			input: "aaaabba[mnop]qrst\n",
			want:  "1",
		},
		{
			name:  "mixed_whitespace_crlf_blank_lines",
			input: "  abba[mnop]qrst \r\n\n\t abcd[bddb]xyyx\r\n  ioxxoj[asdfgh]zxcvbn \n\n",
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

func TestDay07Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 7, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n  "},
		{name: "unclosed_bracket", input: "abba[mnop"},
		{name: "unmatched_closing_bracket", input: "abba]mnop"},
		{name: "nested_bracket", input: "abba[mn[op]]"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay07Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 7, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "abba[mnop]qrst\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay07Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 7, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 7, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 7, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "aba_with_matching_bab",
			input: "aba[bab]xyz\n",
			want:  "1",
		},
		{
			name:  "xyx_without_yxy_in_hypernet",
			input: "xyx[xyx]xyx\n",
			want:  "0",
		},
		{
			name:  "overlapping_eke_with_kek_ignoring_aaa",
			input: "aaa[kek]eke\n",
			want:  "1",
		},
		{
			name:  "overlapping_zaz_and_zbz_matches_bzb",
			input: "zazbz[bzb]cdb\n",
			want:  "1",
		},
		{
			name: "combined_examples",
			input: "aba[bab]xyz\n" +
				"xyx[xyx]xyx\n" +
				"aaa[kek]eke\n" +
				"zazbz[bzb]cdb\n",
			want: "3",
		},
		{
			name:  "multiple_supernets_and_hypernets_cross_match",
			input: "abcd[bab]efgh[xyz]aba\n",
			want:  "1",
		},
		{
			name:  "overlapping_bab_inside_hypernet",
			input: "aba[zbab]xyz\n",
			want:  "1",
		},
		{
			name:  "boundary_across_brackets_does_not_form_aba_or_bab",
			input: "ab[a]b[ab]\na[ba]b[ab]\n",
			want:  "0",
		},
		{
			name:  "identical_three_chars_not_aba_or_bab",
			input: "aaa[aaa]bbb\naaa[bab]ccc\n",
			want:  "0",
		},
		{
			name: "leading_trailing_adjacent_hypernets",
			input: "[bab]aba\n" +
				"aba[bab]\n" +
				"aba[xyz][bab]\n",
			want: "3",
		},
		{
			name:  "missing_hypernet_or_supernet",
			input: "aba\n[bab]\n",
			want:  "0",
		},
		{
			name:  "mixed_whitespace_crlf_blank_lines",
			input: "  aba[bab]xyz \r\n\n\t xyx[xyx]xyx\r\n  zazbz[bzb]cdb \n\n",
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

func TestDay07Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 7, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n  "},
		{name: "unclosed_bracket", input: "aba[bab"},
		{name: "unmatched_closing_bracket", input: "aba]bab"},
		{name: "nested_bracket", input: "aba[ba[b]]"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay07Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 7, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "aba[bab]xyz\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
