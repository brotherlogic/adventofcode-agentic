package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay01Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 1, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 1, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 1, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample", input: "1721\n979\n366\n299\n675\n1456\n", want: "514579"},
		{name: "crlf_and_blank_lines", input: "  1721\r\n\r\n979\t366\n 299  \r\n675\n1456\r\n", want: "514579"},
		{name: "duplicate_1010_pair", input: "1010\n500\n1010\n", want: "1020100"},
		{name: "single_1010_not_self_paired", input: "1010\n1721\n299\n", want: "514579"},
		{name: "zero_and_2020", input: "0\n2020\n", want: "0"},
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

func TestDay01Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 1, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t "},
		{name: "single_2020", input: "2020"},
		{name: "single_1010", input: "1010"},
		{name: "single_1010_no_pair", input: "1010\n100\n200\n"},
		{name: "no_matching_pair", input: "1\n2\n3\n4\n"},
		{name: "non_numeric_token", input: "1721\nabc\n299\n"},
		{name: "decimal", input: "1721.5\n299\n"},
		{name: "overflow_int64", input: "99999999999999999999999999\n299\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay01Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 1, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1721\n979\n366\n299\n675\n1456\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay01Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 1, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 1, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 1, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample", input: "1721\n979\n366\n299\n675\n1456\n", want: "241861950"},
		{name: "crlf_and_blank_lines", input: "  1721\r\n\r\n979\t366\n 299  \r\n675\n1456\r\n", want: "241861950"},
		{name: "duplicate_entries", input: "673\n673\n674\n100\n", want: "305274146"},
		{name: "single_673_not_self_reused", input: "673\n674\n979\n366\n675\n", want: "241861950"},
		{name: "zero_in_triple", input: "0\n1010\n1010\n", want: "0"},
		{name: "negative_entry", input: "-10\n1000\n1030\n5\n", want: "-10300000"},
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

func TestDay01Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 1, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t "},
		{name: "single_entry", input: "2020"},
		{name: "two_entries_sum_2020", input: "1721\n299\n"},
		{name: "single_673_no_triple", input: "673\n674\n1\n"},
		{name: "duplicate_1010_without_zero", input: "1010\n1010\n5\n"},
		{name: "no_matching_triple", input: "1\n2\n3\n4\n"},
		{name: "non_numeric_token", input: "1721\nabc\n299\n"},
		{name: "decimal", input: "1721.5\n299\n1\n"},
		{name: "overflow_int64", input: "99999999999999999999999999\n299\n1\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay01Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 1, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1721\n979\n366\n299\n675\n1456\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
