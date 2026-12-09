package y2018

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func buildSymmetricPolymer(pairs int) string {
	var sb strings.Builder
	sb.Grow(pairs * 2)
	for i := 0; i < pairs; i++ {
		sb.WriteByte('a' + byte(i%26))
	}
	for i := pairs - 1; i >= 0; i-- {
		sb.WriteByte('A' + byte(i%26))
	}
	return sb.String()
}

func TestDay05Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 5, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 5, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 5, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_pair",
			input: "aA",
			want:  "0",
		},
		{
			name:  "uppercase_before_lowercase",
			input: "Aa",
			want:  "0",
		},
		{
			name:  "chain_reaction",
			input: "abBA",
			want:  "0",
		},
		{
			name:  "no_reaction_alternating",
			input: "abAB",
			want:  "4",
		},
		{
			name:  "no_reaction_same_polarity",
			input: "aabAAB",
			want:  "6",
		},
		{
			name:  "larger_sample",
			input: "dabAcCaCBAcCcaDA",
			want:  "10",
		},
		{
			name:  "larger_sample_with_whitespace",
			input: "  dabAcCaCBAcCcaDA\r\n",
			want:  "10",
		},
		{
			name:  "single_unit",
			input: "z",
			want:  "1",
		},
		{
			name:  "multiple_cascades_empty",
			input: "aAbBcCdD",
			want:  "0",
		},
		{
			name:  "multiple_cascades_remaining",
			input: "xabBAy",
			want:  "2",
		},
		{
			name:  "deep_nested_cascade",
			input: buildSymmetricPolymer(5000),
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

func TestDay05Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 5, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "digits", input: "ab12"},
		{name: "internal_whitespace", input: "dabA cC"},
		{name: "punctuation", input: "aA!"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay05Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 5, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "dabAcCaCBAcCcaDA\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
