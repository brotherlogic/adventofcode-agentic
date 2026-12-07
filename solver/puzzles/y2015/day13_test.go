package y2015

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day13SampleInput = `Alice would gain 54 happiness units by sitting next to Bob.
Alice would lose 79 happiness units by sitting next to Carol.
Alice would lose 2 happiness units by sitting next to David.
Bob would gain 83 happiness units by sitting next to Alice.
Bob would lose 7 happiness units by sitting next to Carol.
Bob would lose 63 happiness units by sitting next to David.
Carol would lose 62 happiness units by sitting next to Alice.
Carol would gain 60 happiness units by sitting next to Bob.
Carol would gain 55 happiness units by sitting next to David.
David would gain 46 happiness units by sitting next to Alice.
David would lose 7 happiness units by sitting next to Bob.
David would gain 41 happiness units by sitting next to Carol.`

func TestDay13Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 13, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 13, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 13, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_four_guest_sample",
			input: day13SampleInput,
			want:  "330",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(day13SampleInput, "\n", "\r\n\r\n") + "\r\n",
			want:  "330",
		},
		{
			name: "three_guests_circle",
			input: strings.Join([]string{
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Bob would gain 5 happiness units by sitting next to Alice.",
				"Bob would gain 20 happiness units by sitting next to Carol.",
				"Carol would lose 3 happiness units by sitting next to Bob.",
				"Carol would gain 8 happiness units by sitting next to Alice.",
				"Alice would gain 2 happiness units by sitting next to Carol.",
			}, "\n"),
			want: "42",
		},
		{
			name: "three_guests_all_negative",
			input: strings.Join([]string{
				"Alice would lose 10 happiness units by sitting next to Bob.",
				"Bob would lose 5 happiness units by sitting next to Alice.",
				"Bob would lose 20 happiness units by sitting next to Carol.",
				"Carol would lose 3 happiness units by sitting next to Bob.",
				"Carol would lose 8 happiness units by sitting next to Alice.",
				"Alice would lose 2 happiness units by sitting next to Carol.",
			}, "\n"),
			want: "-48",
		},
		{
			name: "four_guests_all_negative",
			input: strings.Join([]string{
				"Alice would lose 1 happiness units by sitting next to Bob.",
				"Bob would gain 0 happiness units by sitting next to Alice.",
				"Bob would lose 1 happiness units by sitting next to Carol.",
				"Carol would gain 0 happiness units by sitting next to Bob.",
				"Carol would lose 1 happiness units by sitting next to David.",
				"David would gain 0 happiness units by sitting next to Carol.",
				"David would lose 1 happiness units by sitting next to Alice.",
				"Alice would gain 0 happiness units by sitting next to David.",
				"Alice would lose 50 happiness units by sitting next to Carol.",
				"Carol would lose 50 happiness units by sitting next to Alice.",
				"Bob would lose 50 happiness units by sitting next to David.",
				"David would lose 50 happiness units by sitting next to Bob.",
			}, "\n"),
			want: "-4",
		},
		{
			name: "zero_change_guests",
			input: strings.Join([]string{
				"Alice would gain 0 happiness units by sitting next to Bob.",
				"Bob would lose 0 happiness units by sitting next to Alice.",
				"Bob would gain 0 happiness units by sitting next to Carol.",
				"Carol would gain 0 happiness units by sitting next to Bob.",
				"Carol would gain 0 happiness units by sitting next to Alice.",
				"Alice would lose 0 happiness units by sitting next to Carol.",
			}, "\n"),
			want: "0",
		},
		{
			name: "four_guests_non_trivial_order",
			input: strings.Join([]string{
				"Alice would gain 6 happiness units by sitting next to Bob.",
				"Bob would gain 4 happiness units by sitting next to Alice.",
				"Bob would gain 12 happiness units by sitting next to Carol.",
				"Carol would gain 8 happiness units by sitting next to Bob.",
				"Carol would gain 15 happiness units by sitting next to David.",
				"David would gain 15 happiness units by sitting next to Carol.",
				"David would gain 25 happiness units by sitting next to Alice.",
				"Alice would gain 15 happiness units by sitting next to David.",
				"Alice would gain 30 happiness units by sitting next to Carol.",
				"Carol would gain 20 happiness units by sitting next to Alice.",
				"Bob would gain 2 happiness units by sitting next to David.",
				"David would gain 3 happiness units by sitting next to Bob.",
			}, "\n"),
			want: "115",
		},
		{
			name: "identical_duplicate_directed_edge_allowed",
			input: strings.Join([]string{
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Bob would gain 5 happiness units by sitting next to Alice.",
				"Bob would gain 20 happiness units by sitting next to Carol.",
				"Carol would lose 3 happiness units by sitting next to Bob.",
				"Carol would gain 8 happiness units by sitting next to Alice.",
				"Alice would gain 2 happiness units by sitting next to Carol.",
			}, "\n"),
			want: "42",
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

func TestDay13Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 13, 1) to be registered")
	}

	var tooManyLines strings.Builder
	for i := range maxDay13Guests + 1 {
		next := (i + 1) % (maxDay13Guests + 1)
		fmt.Fprintf(&tooManyLines, "G%d would gain 1 happiness units by sitting next to G%d.\n", i, next)
		fmt.Fprintf(&tooManyLines, "G%d would gain 1 happiness units by sitting next to G%d.\n", next, i)
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_would", input: "Alice gains 10 happiness units by sitting next to Bob."},
		{name: "missing_middle_phrase", input: "Alice would gain 10 units next to Bob."},
		{name: "missing_trailing_period", input: "Alice would gain 10 happiness units by sitting next to Bob"},
		{name: "invalid_verb", input: "Alice would keep 10 happiness units by sitting next to Bob."},
		{name: "non_numeric_amount", input: "Alice would gain ten happiness units by sitting next to Bob."},
		{name: "negative_amount", input: "Alice would gain -10 happiness units by sitting next to Bob."},
		{name: "extra_change_tokens", input: "Alice would gain 10 extra happiness units by sitting next to Bob."},
		{name: "empty_person_name", input: " would gain 10 happiness units by sitting next to Bob."},
		{name: "self_edge", input: "Alice would gain 10 happiness units by sitting next to Alice."},
		{
			name: "conflicting_duplicate_edge",
			input: strings.Join([]string{
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Alice would gain 20 happiness units by sitting next to Bob.",
				"Bob would gain 5 happiness units by sitting next to Alice.",
				"Bob would gain 1 happiness units by sitting next to Carol.",
				"Carol would gain 1 happiness units by sitting next to Bob.",
				"Carol would gain 1 happiness units by sitting next to Alice.",
				"Alice would gain 1 happiness units by sitting next to Carol.",
			}, "\n"),
		},
		{
			name: "fewer_than_three_guests",
			input: strings.Join([]string{
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Bob would gain 10 happiness units by sitting next to Alice.",
			}, "\n"),
		},
		{
			name: "missing_reverse_direction",
			input: strings.Join([]string{
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Bob would gain 20 happiness units by sitting next to Carol.",
				"Carol would gain 5 happiness units by sitting next to Bob.",
				"Carol would gain 8 happiness units by sitting next to Alice.",
				"Alice would gain 2 happiness units by sitting next to Carol.",
			}, "\n"),
		},
		{
			name: "incomplete_graph_no_cycle",
			input: strings.Join([]string{
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Bob would gain 10 happiness units by sitting next to Alice.",
				"Alice would gain 10 happiness units by sitting next to Carol.",
				"Carol would gain 10 happiness units by sitting next to Alice.",
				"Alice would gain 10 happiness units by sitting next to David.",
				"David would gain 10 happiness units by sitting next to Alice.",
			}, "\n"),
		},
		{
			name:  "too_many_guests",
			input: tooManyLines.String(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay13Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 13, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day13SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay13Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 13, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 13, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 13, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_four_guest_sample",
			input: day13SampleInput,
			want:  "286",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(day13SampleInput, "\n", "\r\n\r\n") + "\r\n",
			want:  "286",
		},
		{
			name: "three_guests_circle",
			input: strings.Join([]string{
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Bob would gain 5 happiness units by sitting next to Alice.",
				"Bob would gain 20 happiness units by sitting next to Carol.",
				"Carol would lose 3 happiness units by sitting next to Bob.",
				"Carol would gain 8 happiness units by sitting next to Alice.",
				"Alice would gain 2 happiness units by sitting next to Carol.",
			}, "\n"),
			want: "32",
		},
		{
			name: "three_guests_all_negative",
			input: strings.Join([]string{
				"Alice would lose 10 happiness units by sitting next to Bob.",
				"Bob would lose 5 happiness units by sitting next to Alice.",
				"Bob would lose 20 happiness units by sitting next to Carol.",
				"Carol would lose 3 happiness units by sitting next to Bob.",
				"Carol would lose 8 happiness units by sitting next to Alice.",
				"Alice would lose 2 happiness units by sitting next to Carol.",
			}, "\n"),
			want: "-25",
		},
		{
			name: "four_guests_all_negative",
			input: strings.Join([]string{
				"Alice would lose 1 happiness units by sitting next to Bob.",
				"Bob would gain 0 happiness units by sitting next to Alice.",
				"Bob would lose 1 happiness units by sitting next to Carol.",
				"Carol would gain 0 happiness units by sitting next to Bob.",
				"Carol would lose 1 happiness units by sitting next to David.",
				"David would gain 0 happiness units by sitting next to Carol.",
				"David would lose 1 happiness units by sitting next to Alice.",
				"Alice would gain 0 happiness units by sitting next to David.",
				"Alice would lose 50 happiness units by sitting next to Carol.",
				"Carol would lose 50 happiness units by sitting next to Alice.",
				"Bob would lose 50 happiness units by sitting next to David.",
				"David would lose 50 happiness units by sitting next to Bob.",
			}, "\n"),
			want: "-3",
		},
		{
			name: "two_guests_with_self",
			input: strings.Join([]string{
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Bob would gain 5 happiness units by sitting next to Alice.",
			}, "\n"),
			want: "15",
		},
		{
			name: "part2_exceeds_part1_by_rerouting",
			input: strings.Join([]string{
				"Alice would gain 50 happiness units by sitting next to Bob.",
				"Bob would gain 50 happiness units by sitting next to Alice.",
				"Bob would gain 50 happiness units by sitting next to Carol.",
				"Carol would gain 50 happiness units by sitting next to Bob.",
				"Carol would gain 50 happiness units by sitting next to David.",
				"David would gain 50 happiness units by sitting next to Carol.",
				"David would lose 500 happiness units by sitting next to Alice.",
				"Alice would lose 500 happiness units by sitting next to David.",
				"Alice would gain 5 happiness units by sitting next to Carol.",
				"Carol would gain 5 happiness units by sitting next to Alice.",
				"Bob would gain 5 happiness units by sitting next to David.",
				"David would gain 5 happiness units by sitting next to Bob.",
			}, "\n"),
			want: "300",
		},
		{
			name: "open_path_without_part1_cycle",
			input: strings.Join([]string{
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Bob would gain 0 happiness units by sitting next to Alice.",
				"Bob would gain 20 happiness units by sitting next to Carol.",
				"Carol would gain 0 happiness units by sitting next to Bob.",
				"Carol would gain 30 happiness units by sitting next to David.",
				"David would gain 0 happiness units by sitting next to Carol.",
			}, "\n"),
			want: "60",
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

func TestDay13Part2InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 13, 2) to be registered")
	}

	var tooManyLines strings.Builder
	for i := range maxDay13Guests + 1 {
		next := (i + 1) % (maxDay13Guests + 1)
		fmt.Fprintf(&tooManyLines, "G%d would gain 1 happiness units by sitting next to G%d.\n", i, next)
		fmt.Fprintf(&tooManyLines, "G%d would gain 1 happiness units by sitting next to G%d.\n", next, i)
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_would", input: "Alice gains 10 happiness units by sitting next to Bob."},
		{name: "missing_middle_phrase", input: "Alice would gain 10 units next to Bob."},
		{name: "missing_trailing_period", input: "Alice would gain 10 happiness units by sitting next to Bob"},
		{name: "invalid_verb", input: "Alice would keep 10 happiness units by sitting next to Bob."},
		{name: "non_numeric_amount", input: "Alice would gain ten happiness units by sitting next to Bob."},
		{name: "negative_amount", input: "Alice would gain -10 happiness units by sitting next to Bob."},
		{name: "extra_change_tokens", input: "Alice would gain 10 extra happiness units by sitting next to Bob."},
		{name: "empty_person_name", input: " would gain 10 happiness units by sitting next to Bob."},
		{name: "self_edge", input: "Alice would gain 10 happiness units by sitting next to Alice."},
		{
			name: "conflicting_duplicate_edge",
			input: strings.Join([]string{
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Alice would gain 20 happiness units by sitting next to Bob.",
				"Bob would gain 5 happiness units by sitting next to Alice.",
				"Bob would gain 1 happiness units by sitting next to Carol.",
				"Carol would gain 1 happiness units by sitting next to Bob.",
				"Carol would gain 1 happiness units by sitting next to Alice.",
				"Alice would gain 1 happiness units by sitting next to Carol.",
			}, "\n"),
		},
		{
			name: "incomplete_graph_no_hamiltonian_path",
			input: strings.Join([]string{
				"Alice would gain 10 happiness units by sitting next to Bob.",
				"Bob would gain 10 happiness units by sitting next to Alice.",
				"Alice would gain 10 happiness units by sitting next to Carol.",
				"Carol would gain 10 happiness units by sitting next to Alice.",
				"Alice would gain 10 happiness units by sitting next to David.",
				"David would gain 10 happiness units by sitting next to Alice.",
			}, "\n"),
		},
		{
			name:  "too_many_guests",
			input: tooManyLines.String(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay13Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 13, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day13SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
