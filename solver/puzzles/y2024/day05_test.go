package y2024

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay05Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 5, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 5, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 5, 1) to be registered")
	}

	sampleRules := []string{
		"47|53",
		"97|13",
		"97|61",
		"97|47",
		"75|29",
		"61|13",
		"75|53",
		"29|13",
		"97|29",
		"53|29",
		"61|53",
		"97|53",
		"61|29",
		"47|13",
		"75|47",
		"97|75",
		"47|61",
		"75|61",
		"47|29",
		"75|13",
		"53|13",
	}

	sampleUpdates := []string{
		"75,47,61,53,29",
		"97,61,53,29,13",
		"75,29,13",
		"75,97,47,61,53",
		"61,13,29",
		"97,13,75,29,47",
	}

	sampleInput := strings.Join(sampleRules, "\n") + "\n\n" + strings.Join(sampleUpdates, "\n")

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "sample",
			input: sampleInput,
			want:  "143",
		},
		{
			name:  "single_valid_update_1",
			input: strings.Join(sampleRules, "\n") + "\n\n75,47,61,53,29",
			want:  "61",
		},
		{
			name:  "single_valid_update_2",
			input: strings.Join(sampleRules, "\n") + "\n\n97,61,53,29,13",
			want:  "53",
		},
		{
			name:  "single_valid_update_3",
			input: strings.Join(sampleRules, "\n") + "\n\n75,29,13",
			want:  "29",
		},
		{
			name:  "single_invalid_update_violates_97_75",
			input: strings.Join(sampleRules, "\n") + "\n\n75,97,47,61,53",
			want:  "0",
		},
		{
			name:  "single_invalid_update_violates_29_13",
			input: strings.Join(sampleRules, "\n") + "\n\n61,13,29",
			want:  "0",
		},
		{
			name:  "rules_with_missing_pages_ignored",
			input: "10|20\n30|40\n\n20,50,30",
			want:  "50",
		},
		{
			name:  "no_rules_all_updates_valid",
			input: "10,20,30\n40,50,60",
			want:  "70",
		},
		{
			name:  "single_page_update",
			input: "10|20\n\n42",
			want:  "42",
		},
		{
			name:  "all_updates_invalid",
			input: "1|2\n3|4\n\n2,1,5\n4,9,3",
			want:  "0",
		},
		{
			name:  "crlf_spaces_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(strings.Join(sampleRules, " \r\n"), "|", " | ") + "\r\n\r\n\r\n" + strings.ReplaceAll(strings.Join(sampleUpdates, "\r\n"), ",", " , ") + "\r\n\r\n",
			want:  "143",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t\r\n  ",
			want:  "0",
		},
		{
			name:    "malformed_rule_extra_pipe",
			input:   "47|53|61\n\n47,53,61",
			wantErr: true,
		},
		{
			name:    "malformed_rule_non_integer",
			input:   "47|abc\n\n47,53,61",
			wantErr: true,
		},
		{
			name:    "malformed_update_non_integer",
			input:   "47|53\n\n1,two,3",
			wantErr: true,
		},
		{
			name:    "malformed_update_empty_token",
			input:   "47|53\n\n1,,3",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay05Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 5, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "47|53\n\n47,53,61")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay05Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 5, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 5, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 5, 2) to be registered")
	}

	sampleRules := []string{
		"47|53",
		"97|13",
		"97|61",
		"97|47",
		"75|29",
		"61|13",
		"75|53",
		"29|13",
		"97|29",
		"53|29",
		"61|53",
		"97|53",
		"61|29",
		"47|13",
		"75|47",
		"97|75",
		"47|61",
		"75|61",
		"47|29",
		"75|13",
		"53|13",
	}

	sampleUpdates := []string{
		"75,47,61,53,29",
		"97,61,53,29,13",
		"75,29,13",
		"75,97,47,61,53",
		"61,13,29",
		"97,13,75,29,47",
	}

	rulesPrefix := strings.Join(sampleRules, "\n") + "\n\n"
	sampleInput := rulesPrefix + strings.Join(sampleUpdates, "\n")

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "sample",
			input: sampleInput,
			want:  "123",
		},
		{
			name:  "single_invalid_update_1",
			input: rulesPrefix + "75,97,47,61,53",
			want:  "47",
		},
		{
			name:  "single_invalid_update_2",
			input: rulesPrefix + "61,13,29",
			want:  "29",
		},
		{
			name:  "single_invalid_update_3",
			input: rulesPrefix + "97,13,75,29,47",
			want:  "47",
		},
		{
			name:  "sample_valid_updates_only",
			input: rulesPrefix + "75,47,61,53,29\n97,61,53,29,13\n75,29,13",
			want:  "0",
		},
		{
			name:  "transitive_ordering_rules",
			input: "10|20\n20|30\n\n30,20,10",
			want:  "20",
		},
		{
			name:  "unused_rules_with_cycle_ignored",
			input: "1|2\n2|1\n10|20\n20|30\n\n30,10,20",
			want:  "20",
		},
		{
			name:  "crlf_spaces_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(strings.Join(sampleRules, " \r\n"), "|", " | ") + "\r\n\r\n\r\n" + strings.ReplaceAll(strings.Join(sampleUpdates, "\r\n"), ",", " , ") + "\r\n\r\n",
			want:  "123",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t\r\n  ",
			want:  "0",
		},
		{
			name:    "cyclic_ordering_rules_in_invalid_update",
			input:   "1|2\n2|3\n3|1\n\n1,2,3",
			wantErr: true,
		},
		{
			name:    "malformed_rule_extra_pipe",
			input:   "47|53|61\n\n47,53,61",
			wantErr: true,
		},
		{
			name:    "malformed_rule_non_integer",
			input:   "47|abc\n\n47,53,61",
			wantErr: true,
		},
		{
			name:    "malformed_update_non_integer",
			input:   "47|53\n\n1,two,3",
			wantErr: true,
		},
		{
			name:    "malformed_update_empty_token",
			input:   "47|53\n\n1,,3",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay05Part2ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 5, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "47|53\n\n53,47,61")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
