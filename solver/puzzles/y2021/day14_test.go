package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day14SampleInput = `NNCB

CH -> B
HH -> N
CB -> H
NH -> C
HB -> C
HC -> B
HN -> C
NN -> C
BH -> H
NC -> B
NB -> B
BN -> B
BB -> N
BC -> B
CC -> N
CN -> C
`

func TestDay14Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 14, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 14, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14StepCounts(t *testing.T) {
	parsed, err := parseDay14Input(context.Background(), day14SampleInput)
	if err != nil {
		t.Fatalf("parseDay14Input() unexpected error: %v", err)
	}

	totalLen := func(counts map[byte]int64) int64 {
		var sum int64
		for _, c := range counts {
			sum += c
		}
		return sum
	}

	step1, err := runDay14Polymerization(context.Background(), parsed, 1)
	if err != nil {
		t.Fatalf("step 1 error: %v", err)
	}
	if got := totalLen(step1); got != 7 {
		t.Fatalf("step 1 length = %d, want 7", got)
	}
	wantStep1 := map[byte]int64{'B': 2, 'C': 2, 'H': 1, 'N': 2}
	for k, want := range wantStep1 {
		if step1[k] != want {
			t.Fatalf("step 1 count[%c] = %d, want %d", k, step1[k], want)
		}
	}

	step2, err := runDay14Polymerization(context.Background(), parsed, 2)
	if err != nil {
		t.Fatalf("step 2 error: %v", err)
	}
	if got := totalLen(step2); got != 13 {
		t.Fatalf("step 2 length = %d, want 13", got)
	}
	wantStep2 := map[byte]int64{'B': 6, 'C': 4, 'H': 1, 'N': 2}
	for k, want := range wantStep2 {
		if step2[k] != want {
			t.Fatalf("step 2 count[%c] = %d, want %d", k, step2[k], want)
		}
	}

	step5, err := runDay14Polymerization(context.Background(), parsed, 5)
	if err != nil {
		t.Fatalf("step 5 error: %v", err)
	}
	if got := totalLen(step5); got != 97 {
		t.Fatalf("step 5 length = %d, want 97", got)
	}

	step10, err := runDay14Polymerization(context.Background(), parsed, 10)
	if err != nil {
		t.Fatalf("step 10 error: %v", err)
	}
	if got := totalLen(step10); got != 3073 {
		t.Fatalf("step 10 length = %d, want 3073", got)
	}
	wantStep10 := map[byte]int64{'B': 1749, 'C': 298, 'H': 161, 'N': 865}
	for k, want := range wantStep10 {
		if step10[k] != want {
			t.Fatalf("step 10 count[%c] = %d, want %d", k, step10[k], want)
		}
	}
}

func TestDay14Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 14, 1) to be registered")
	}

	crlfSample := "\r\n  " + strings.ReplaceAll(strings.TrimSpace(day14SampleInput), "\n", "\r\n\r\n  ") + "\r\n  \r\n"
	duplicateRuleSample := day14SampleInput + "NN -> C\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official_sample",
			input: day14SampleInput,
			want:  "1588",
		},
		{
			name:  "crlf_and_extra_whitespace",
			input: crlfSample,
			want:  "1588",
		},
		{
			name:  "single_character_template",
			input: "A\n\nAB -> C\n",
			want:  "0",
		},
		{
			name:  "unmatched_pair_preserved_equal_counts",
			input: "XZ\n\nAB -> C\n",
			want:  "0",
		},
		{
			name:  "unmatched_pair_preserved_unequal_counts",
			input: "XXZ\n\nAB -> C\n",
			want:  "1",
		},
		{
			name:  "duplicate_identical_rule",
			input: duplicateRuleSample,
			want:  "1588",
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

func TestDay14Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 14, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t\r\n",
		},
		{
			name:  "missing_rules",
			input: "NNCB\n\n",
		},
		{
			name:  "lowercase_template",
			input: "nncb\n\nNN -> C\n",
		},
		{
			name:  "rule_as_first_line",
			input: "NN -> C\nCH -> B\n",
		},
		{
			name:  "missing_arrow",
			input: "NNCB\n\nNN C\n",
		},
		{
			name:  "multiple_arrows",
			input: "NNCB\n\nNN -> C -> B\n",
		},
		{
			name:  "lhs_too_short",
			input: "NNCB\n\nN -> C\n",
		},
		{
			name:  "lhs_too_long",
			input: "NNCB\n\nNNC -> C\n",
		},
		{
			name:  "rhs_too_long",
			input: "NNCB\n\nNN -> CB\n",
		},
		{
			name:  "rhs_empty",
			input: "NNCB\n\nNN -> \n",
		},
		{
			name:  "non_uppercase_in_rule",
			input: "NNCB\n\nNn -> C\n",
		},
		{
			name:  "conflicting_duplicate_rule",
			input: "NNCB\n\nNN -> C\nNN -> B\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay14Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 14, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day14SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
