package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay15Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 15, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 15, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15ParseDiscs(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []day15Disc
	}{
		{
			name: "sample",
			input: "Disc #1 has 5 positions; at time=0, it is at position 4.\n" +
				"Disc #2 has 2 positions; at time=0, it is at position 1.\n",
			want: []day15Disc{
				{id: 1, positions: 5, time0: 0, startPos: 4},
				{id: 2, positions: 2, time0: 0, startPos: 1},
			},
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n  Disc #1 has 5 positions; at time=0, it is at position 4.  \r\n\r\n" +
				"Disc #2 has 2 positions; at time=0, it is at position 1.\r\n\r\n",
			want: []day15Disc{
				{id: 1, positions: 5, time0: 0, startPos: 4},
				{id: 2, positions: 2, time0: 0, startPos: 1},
			},
		},
		{
			name:  "nonzero_time_and_multidigit",
			input: "Disc #12 has 37 positions; at time=15, it is at position 29.\n",
			want: []day15Disc{
				{id: 12, positions: 37, time0: 15, startPos: 29},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDay15Discs(tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestDay15Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 15, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "spec_sample",
			input: "Disc #1 has 5 positions; at time=0, it is at position 4.\n" +
				"Disc #2 has 2 positions; at time=0, it is at position 1.\n",
			want: "5",
		},
		{
			name:  "single_disc_immediate_t0",
			input: "Disc #1 has 5 positions; at time=0, it is at position 4.\n",
			want:  "0",
		},
		{
			name: "coprime_three_discs",
			input: "Disc #1 has 3 positions; at time=0, it is at position 1.\n" +
				"Disc #2 has 5 positions; at time=0, it is at position 2.\n" +
				"Disc #3 has 7 positions; at time=0, it is at position 3.\n",
			// t+2 ≡ 0 (mod 3) => t ≡ 1 (mod 3)
			// t+4 ≡ 0 (mod 5) => t ≡ 1 (mod 5)
			// t+6 ≡ 0 (mod 7) => t ≡ 1 (mod 7)
			// => t = 1
			want: "1",
		},
		{
			name: "coprime_three_discs_nontrivial",
			input: "Disc #1 has 3 positions; at time=0, it is at position 0.\n" +
				"Disc #2 has 5 positions; at time=0, it is at position 1.\n" +
				"Disc #3 has 7 positions; at time=0, it is at position 2.\n",
			// t+1 ≡ 0 (mod 3) => t ≡ 2 (mod 3)
			// t+3 ≡ 0 (mod 5) => t ≡ 2 (mod 5)
			// t+5 ≡ 0 (mod 7) => t ≡ 2 (mod 7)
			// => t = 2
			want: "2",
		},
		{
			name: "coprime_four_discs_distinct_residues",
			input: "Disc #1 has 3 positions; at time=0, it is at position 0.\n" +
				"Disc #2 has 5 positions; at time=0, it is at position 0.\n" +
				"Disc #3 has 7 positions; at time=0, it is at position 0.\n" +
				"Disc #4 has 11 positions; at time=0, it is at position 0.\n",
			// t ≡ 2 (mod 3), t ≡ 3 (mod 5), t ≡ 4 (mod 7), t ≡ 7 (mod 11)
			// t=53: 53%3=2, 53%5=3, 53%7=4, 53%11=9 (no)
			// Let's check t=368: 368%3=2, 368%5=3, 368%7=4, 368%11=5 (no)
			// 3*5*7=105: 53 + 105*k ≡ 7 (mod 11) => 9 + 6k ≡ 7 => 6k ≡ 9 => k=7 => 53 + 735 = 788
			// 788%3=2, 788%5=3, 788%7=4, 788%11=7
			want: "788",
		},
		{
			name: "non_coprime_consistent_moduli",
			input: "Disc #1 has 4 positions; at time=0, it is at position 2.\n" +
				"Disc #2 has 6 positions; at time=0, it is at position 1.\n",
			// t ≡ 1 (mod 4), t ≡ 3 (mod 6) => t = 9
			want: "9",
		},
		{
			name: "nonzero_time0",
			input: "Disc #1 has 5 positions; at time=2, it is at position 3.\n" +
				"Disc #2 has 3 positions; at time=4, it is at position 1.\n",
			// Disc 1: (3 + t + 1 - 2) % 5 == 0 => t ≡ 3 (mod 5)
			// Disc 2: (1 + t + 2 - 4) % 3 == 0 => t - 1 ≡ 0 => t ≡ 1 (mod 3)
			// t = 13: 13%5=3, 13%3=1
			want: "13",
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

func TestDay15Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 15, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "malformed_line", input: "Disc #1 has 5 slots at position 4."},
		{name: "zero_positions", input: "Disc #1 has 0 positions; at time=0, it is at position 0."},
		{name: "zero_disc_id", input: "Disc #0 has 5 positions; at time=0, it is at position 1."},
		{
			name: "duplicate_disc_id",
			input: "Disc #1 has 5 positions; at time=0, it is at position 4.\n" +
				"Disc #1 has 2 positions; at time=0, it is at position 1.\n",
		},
		{name: "start_pos_equal_positions", input: "Disc #1 has 5 positions; at time=0, it is at position 5."},
		{name: "start_pos_greater_than_positions", input: "Disc #1 has 5 positions; at time=0, it is at position 7."},
		{
			name: "inconsistent_non_coprime_discs",
			input: "Disc #1 has 4 positions; at time=0, it is at position 2.\n" +
				"Disc #2 has 6 positions; at time=0, it is at position 2.\n",
		},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay15Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 15, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Disc #1 has 5 positions; at time=0, it is at position 4.\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay15Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 15, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 15, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 15, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "spec_sample",
			input: "Disc #1 has 5 positions; at time=0, it is at position 4.\n" +
				"Disc #2 has 2 positions; at time=0, it is at position 1.\n",
			want: "85",
		},
		{
			name:  "single_disc",
			input: "Disc #1 has 5 positions; at time=0, it is at position 4.\n",
			want:  "20",
		},
		{
			name: "unordered_noncontiguous_bottom_disc",
			input: "Disc #3 has 2 positions; at time=0, it is at position 1.\n" +
				"Disc #1 has 5 positions; at time=0, it is at position 4.\n",
			want: "40",
		},
		{
			name:  "non_coprime_consistent_with_extra_disc",
			input: "Disc #1 has 11 positions; at time=0, it is at position 1.\n",
			want:  "9",
		},
		{
			name: "nonzero_time0",
			input: "Disc #1 has 5 positions; at time=2, it is at position 3.\n" +
				"Disc #2 has 3 positions; at time=4, it is at position 1.\n",
			want: "118",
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

func TestDay15Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 15, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "malformed_line", input: "Disc #1 has 5 slots at position 4."},
		{
			name: "duplicate_disc_id",
			input: "Disc #1 has 5 positions; at time=0, it is at position 4.\n" +
				"Disc #1 has 2 positions; at time=0, it is at position 1.\n",
		},
		{
			name:  "inconsistent_with_extra_disc",
			input: "Disc #1 has 11 positions; at time=0, it is at position 0.\n",
		},
		{
			name:  "max_int64_disc_id_overflow",
			input: "Disc #9223372036854775807 has 5 positions; at time=0, it is at position 0.\n",
		},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay15Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 15, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Disc #1 has 5 positions; at time=0, it is at position 4.\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
