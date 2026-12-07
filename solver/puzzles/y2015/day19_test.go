package y2015

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day19SampleRules = "" +
	"H => HO\n" +
	"H => OH\n" +
	"O => HH\n"

func TestDay19Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 19, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_hoh",
			input: day19SampleRules + "\nHOH\n",
			want:  "4",
		},
		{
			name:  "spec_hohoho",
			input: day19SampleRules + "\nHOHOHO\n",
			want:  "7",
		},
		{
			name:  "spec_h2o_ignores_surrounding",
			input: "H => OO\n\nH2O\n",
			want:  "1",
		},
		{
			name:  "overlapping_matches",
			input: "AA => B\n\nAAA\n",
			want:  "2",
		},
		{
			name:  "multi_char_symbols",
			input: "Ca => CaCa\nCa => PB\n\nCaCa\n",
			want:  "3",
		},
		{
			name:  "duplicate_rules_deduplicated",
			input: "H => HO\nH => HO\nO => HH\n\nHOH\n",
			want:  "3",
		},
		{
			name:  "no_matching_rules",
			input: "X => Y\n\nHOH\n",
			want:  "0",
		},
		{
			name:  "crlf_and_extra_blank_lines",
			input: "\r\n  H => HO  \r\n\r\nH => OH\t\r\nO => HH\r\n\r\n  HOH  \r\n\r\n",
			want:  "4",
		},
		{
			name:  "no_blank_line_between_rules_and_molecule",
			input: day19SampleRules + "HOH\n",
			want:  "4",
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

func TestDay19Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "missing_molecule", input: "H => HO\nO => HH\n"},
		{name: "missing_rules", input: "HOH\n"},
		{name: "multiple_molecules", input: "H => HO\n\nHOH\nHOHO\n"},
		{name: "rule_after_molecule", input: "H => HO\n\nHOH\nO => HH\n"},
		{name: "empty_lhs", input: " => HO\n\nHOH\n"},
		{name: "empty_rhs", input: "H => \n\nHOH\n"},
		{name: "multiple_arrows", input: "H => HO => OH\n\nHOH\n"},
		{name: "whitespace_in_lhs", input: "H X => HO\n\nHOH\n"},
		{name: "whitespace_in_rhs", input: "H => H O\n\nHOH\n"},
		{name: "whitespace_in_molecule", input: "H => HO\n\nH OH\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay19Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, day19SampleRules+"\nHOH\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
