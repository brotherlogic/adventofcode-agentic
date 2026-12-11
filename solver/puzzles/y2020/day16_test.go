package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay16Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 16, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 16, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 16, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "spec_sample",
			input: `class: 1-3 or 5-7
row: 6-11 or 33-44
seat: 13-40 or 45-50

your ticket:
7,1,14

nearby tickets:
7,3,47
40,4,50
55,2,20
38,6,12
`,
			want: "71",
		},
		{
			name: "crlf_and_extra_whitespace",
			input: "\r\n  class: 1-3 or 5-7  \r\n" +
				"  row: 6-11 or 33-44  \r\n" +
				"  seat: 13-40 or 45-50  \r\n\r\n" +
				"  your ticket:  \r\n" +
				"  7, 1, 14  \r\n\r\n" +
				"  nearby tickets:  \r\n" +
				"  7, 3, 47  \r\n" +
				"  40, 4, 50  \r\n" +
				"  55, 2, 20  \r\n" +
				"  38, 6, 12  \r\n\r\n",
			want: "71",
		},
		{
			name: "all_nearby_tickets_valid",
			input: `class: 1-3 or 5-7
row: 6-11 or 33-44
seat: 13-40 or 45-50

your ticket:
7,1,14

nearby tickets:
7,3,47
6,11,33
1,5,50
`,
			want: "0",
		},
		{
			name: "single_ticket_with_multiple_invalid_values",
			input: `class: 1-3 or 5-7
row: 6-11 or 33-44
seat: 13-40 or 45-50

your ticket:
7,1,14

nearby tickets:
4,55,12
`,
			want: "71",
		},
		{
			name: "boundary_values_inclusive_and_zero",
			input: `a: 0-3 or 10-12

your ticket:
0

nearby tickets:
0
3
4
9
10
12
13
`,
			want: "26",
		},
		{
			name: "multi_word_field_names",
			input: `departure location: 1-3 or 5-7
arrival track: 10-20 or 30-40

your ticket:
2,15

nearby tickets:
1,25
4,35
`,
			want: "29",
		},
		{
			name: "invalid_value_on_your_ticket_ignored",
			input: `class: 1-3 or 5-7

your ticket:
999

nearby tickets:
1
7
`,
			want: "0",
		},
		{
			name: "no_nearby_tickets",
			input: `class: 1-3 or 5-7

your ticket:
1

nearby tickets:
`,
			want: "0",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 16, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{
			name:  "empty",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: " \n\t\r\n",
		},
		{
			name: "missing_rules",
			input: `your ticket:
7,1,14

nearby tickets:
7,3,47
`,
		},
		{
			name: "rule_missing_colon",
			input: `class 1-3 or 5-7

your ticket:
1

nearby tickets:
1
`,
		},
		{
			name: "rule_empty_field_name",
			input: `: 1-3 or 5-7

your ticket:
1

nearby tickets:
1
`,
		},
		{
			name: "rule_missing_range",
			input: `class:

your ticket:
1

nearby tickets:
1
`,
		},
		{
			name: "rule_reversed_range",
			input: `class: 7-5 or 10-12

your ticket:
10

nearby tickets:
10
`,
		},
		{
			name: "rule_non_numeric_bound",
			input: `class: 1-x or 5-7

your ticket:
1

nearby tickets:
1
`,
		},
		{
			name: "rule_negative_bound",
			input: `class: -1-3 or 5-7

your ticket:
1

nearby tickets:
1
`,
		},
		{
			name: "missing_your_ticket_section",
			input: `class: 1-3 or 5-7

nearby tickets:
1
`,
		},
		{
			name: "empty_your_ticket_section",
			input: `class: 1-3 or 5-7

your ticket:

nearby tickets:
1
`,
		},
		{
			name: "multiple_your_tickets",
			input: `class: 1-3 or 5-7

your ticket:
1
2

nearby tickets:
1
`,
		},
		{
			name: "missing_nearby_tickets_section",
			input: `class: 1-3 or 5-7

your ticket:
1
`,
		},
		{
			name: "nearby_ticket_non_numeric",
			input: `class: 1-3 or 5-7

your ticket:
1

nearby tickets:
1,a,3
`,
		},
		{
			name: "nearby_ticket_empty_token",
			input: `class: 1-3 or 5-7

your ticket:
1

nearby tickets:
1,,3
`,
		},
		{
			name: "nearby_ticket_trailing_comma",
			input: `class: 1-3 or 5-7

your ticket:
1

nearby tickets:
1,2,
`,
		},
		{
			name: "nearby_ticket_negative_value",
			input: `class: 1-3 or 5-7

your ticket:
1

nearby tickets:
-1
`,
		},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got %q", tc.name, got)
			}
		})
	}
}

func TestDay16Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 16, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, `class: 1-3 or 5-7

your ticket:
1

nearby tickets:
1
`)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
