package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay01Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 1, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 1, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 1, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "r2_l3", input: "R2, L3", want: "5"},
		{name: "r2_r2_r2", input: "R2, R2, R2", want: "2"},
		{name: "r5_l5_r5_r3", input: "R5, L5, R5, R3", want: "12"},
		{name: "multi_digit", input: "R10, L20, R15", want: "45"},
		{name: "return_to_origin", input: "R3, R3, R3, R3", want: "0"},
		{name: "left_wraparound", input: "L4, L2, L1", want: "5"},
		{name: "zero_blocks", input: "R0, L0", want: "0"},
		{name: "whitespace_and_crlf", input: "  R2,\r\n  L3 \n", want: "5"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 1, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t  "},
		{name: "empty_middle_token", input: "R2, , L3"},
		{name: "trailing_comma", input: "R2,"},
		{name: "invalid_turn", input: "U2"},
		{name: "missing_distance", input: "R"},
		{name: "negative_distance", input: "R-2"},
		{name: "plus_distance", input: "R+2"},
		{name: "non_digit_suffix", input: "R2x"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 1, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "R2, L3")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay01Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 1, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 1, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 1, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample", input: "R8, R4, R4, R8", want: "4"},
		{name: "revisit_origin", input: "R2, R2, R2, R2", want: "0"},
		{name: "left_turn_crossing", input: "L3, L2, L2, L4", want: "1"},
		{name: "zero_block_turn_reverse", input: "R3, R0, R2", want: "2"},
		{name: "stops_at_first_revisit", input: "R8, R4, R4, R8, R4, R4", want: "4"},
		{name: "whitespace_and_crlf", input: "  R8,\r\n  R4, R4, R8 \n", want: "4"},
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

func TestDay01Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 1, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t  "},
		{name: "empty_middle_token", input: "R2, , L3"},
		{name: "trailing_comma", input: "R2,"},
		{name: "invalid_turn", input: "U2"},
		{name: "missing_distance", input: "R"},
		{name: "negative_distance", input: "R-2"},
		{name: "plus_distance", input: "R+2"},
		{name: "non_digit_suffix", input: "R2x"},
		{name: "no_revisit", input: "R2, L3"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 1, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "R8, R4, R4, R8")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
