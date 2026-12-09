package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay16Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 16, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16DanceFiveProgramsExample(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "spin_three", input: "s3", want: "cdeab"},
		{name: "spin_one", input: "s1", want: "eabcd"},
		{name: "spin_and_exchange", input: "s1,x3/4", want: "eabdc"},
		{name: "full_sample", input: "s1,x3/4,pe/b", want: "baedc"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			moves, err := parseDay16Moves(tc.input, 5)
			if err != nil {
				t.Fatalf("parseDay16Moves(%q) unexpected error: %v", tc.input, err)
			}
			got, err := danceDay16(context.Background(), 5, moves)
			if err != nil {
				t.Fatalf("danceDay16(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay16Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample_moves_on_sixteen_programs",
			input: "s1,x3/4,pe/b\n",
			want:  "paedcbfghijklmno",
		},
		{
			name:  "crlf_and_extra_whitespace",
			input: "  s1 , x3/4 , pe/b \r\n",
			want:  "paedcbfghijklmno",
		},
		{
			name:  "identity_spin_zero",
			input: "s0",
			want:  "abcdefghijklmnop",
		},
		{
			name:  "identity_spin_full",
			input: "s16",
			want:  "abcdefghijklmnop",
		},
		{
			name:  "multi_digit_spin_and_exchange",
			input: "s10,x10/15,pa/p",
			want:  "ghijklmnoafbcdep",
		},
		{
			name:  "self_swaps",
			input: "x5/5,pa/a",
			want:  "abcdefghijklmnop",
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

func TestDay16Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "unknown_move", input: "z1"},
		{name: "trailing_comma", input: "s1,"},
		{name: "empty_move_segment", input: "s1,,x0/1"},
		{name: "negative_spin", input: "s-1"},
		{name: "out_of_range_spin", input: "s17"},
		{name: "non_numeric_spin", input: "sa"},
		{name: "exchange_missing_slash", input: "x1"},
		{name: "exchange_too_many_slashes", input: "x1/2/3"},
		{name: "exchange_negative_index", input: "x-1/2"},
		{name: "exchange_out_of_range_index", input: "x0/16"},
		{name: "exchange_non_numeric", input: "x0/a"},
		{name: "partner_missing_slash", input: "pa"},
		{name: "partner_too_many_slashes", input: "pa/b/c"},
		{name: "partner_multi_char_name", input: "pab/c"},
		{name: "partner_out_of_range_name", input: "pa/q"},
		{name: "partner_uppercase_name", input: "pA/b"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay16Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "s1,x3/4,pe/b\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
