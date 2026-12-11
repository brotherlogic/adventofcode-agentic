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

func TestDay16Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 16, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 16, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16FieldOrderSpecSample(t *testing.T) {
	input := `class: 0-1 or 4-19
row: 0-5 or 8-19
seat: 0-13 or 16-19

your ticket:
11,12,13

nearby tickets:
3,9,18
15,1,5
5,14,9
`
	notes, err := parseDay16Input(input)
	if err != nil {
		t.Fatalf("parseDay16Input failed: %v", err)
	}

	positions, err := determineDay16FieldPositions(context.Background(), notes)
	if err != nil {
		t.Fatalf("determineDay16FieldPositions failed: %v", err)
	}

	got := make(map[string]int, len(notes.rules))
	for i, rule := range notes.rules {
		got[rule.name] = notes.yourTicket[positions[i]]
	}

	want := map[string]int{
		"row":   11,
		"class": 12,
		"seat":  13,
	}
	for field, wantVal := range want {
		if got[field] != wantVal {
			t.Fatalf("field %q: got %d, want %d (all=%v)", field, got[field], wantVal, got)
		}
	}
}

func TestDay16Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 16, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "adapted_spec_sample",
			input: `departure class: 0-1 or 4-19
departure row: 0-5 or 8-19
seat: 0-13 or 16-19

your ticket:
11,12,13

nearby tickets:
3,9,18
15,1,5
5,14,9
`,
			want: "132",
		},
		{
			name: "discards_invalid_nearby_tickets_including_zero",
			input: `departure class: 1-2 or 4-19
departure row: 1-5 or 8-19
seat: 1-13 or 16-19

your ticket:
11,12,13

nearby tickets:
0,12,13
3,9,18
15,1,5
5,14,9
99,1,2
`,
			want: "132",
		},
		{
			name: "six_departure_fields_large_product",
			input: `departure location: 1000-1000
departure station: 2000-2000
departure platform: 3000-3000
departure track: 4000-4000
departure date: 5000-5000
departure time: 6000-6000
arrival location: 1-10

your ticket:
6000,5000,4000,3000,2000,1000,5

nearby tickets:
6000,5000,4000,3000,2000,1000,7
`,
			want: "720000000000000000000",
		},
		{
			name: "departure_word_boundary",
			input: `departure: 5-7 or 40-44
departures: 1-3 or 6-11
departure gate: 13-40 or 45-50

your ticket:
7,1,14

nearby tickets:
7,3,47
`,
			want: "98",
		},
		{
			name: "crlf_and_extra_whitespace",
			input: "\r\n  departure class: 0-1 or 4-19  \r\n" +
				"  departure row: 0-5 or 8-19  \r\n" +
				"  seat: 0-13 or 16-19  \r\n\r\n" +
				"  your ticket:  \r\n" +
				"  11, 12, 13  \r\n\r\n" +
				"  nearby tickets:  \r\n" +
				"  3, 9, 18  \r\n" +
				"  15, 1, 5  \r\n" +
				"  5, 14, 9  \r\n\r\n",
			want: "132",
		},
		{
			name: "non_triangular_backtracking_resolution",
			input: `departure alpha: 1-2 or 5-6
departure beta: 1-2 or 5-6
gamma: 10-11

your ticket:
2,5,10

nearby tickets:
1,6,11
5,2,10
`,
			want: "10",
		},
		{
			name: "valid_zero_value_on_departure_field",
			input: `departure zone: 0-1
arrival zone: 5-6

your ticket:
0,5

nearby tickets:
1,6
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

func TestDay16Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 16, 2) to be registered")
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
			name: "your_ticket_length_mismatch",
			input: `departure a: 1-3
b: 4-6

your ticket:
1

nearby tickets:
1,4
`,
		},
		{
			name: "nearby_ticket_length_mismatch",
			input: `departure a: 1-3
b: 4-6

your ticket:
1,4

nearby tickets:
1
`,
		},
		{
			name: "your_ticket_invalid_value",
			input: `departure a: 1-3
b: 4-6

your ticket:
1,99

nearby tickets:
2,5
`,
		},
		{
			name: "no_valid_assignment",
			input: `departure a: 1-2
b: 1-2
c: 5-6

your ticket:
1,5,6

nearby tickets:
2,5,6
`,
		},
		{
			name: "no_departure_fields",
			input: `class: 1-3
row: 4-6

your ticket:
2,5

nearby tickets:
1,4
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

func TestDay16Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 16, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, `departure class: 1-3 or 5-7

your ticket:
1

nearby tickets:
1
`)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
