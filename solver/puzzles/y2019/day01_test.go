package y2019

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay01Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 1, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 1, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 1, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "mass_12", input: "12", want: "2"},
		{name: "mass_14", input: "14", want: "2"},
		{name: "mass_1969", input: "1969", want: "654"},
		{name: "mass_100756", input: "100756", want: "33583"},
		{name: "combined", input: "12\n14\n1969\n100756\n", want: "34241"},
		{name: "crlf_and_blank_lines", input: "  12\r\n\r\n14\t1969\n 100756  \r\n", want: "34241"},
		{name: "mass_6", input: "6", want: "0"},
		{name: "mass_8", input: "8", want: "0"},
		{name: "mass_9", input: "9", want: "1"},
		{name: "large_int64", input: "30000000000", want: "9999999998"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 1, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t "},
		{name: "non_numeric_token", input: "12\nabc\n"},
		{name: "decimal", input: "12.5"},
		{name: "negative_mass", input: "-12"},
		{name: "overflow_int64", input: "99999999999999999999999999"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 1, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "12\n14\n1969\n100756\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay01Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 1, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 1, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 1, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "mass_14", input: "14", want: "2"},
		{name: "mass_1969", input: "1969", want: "966"},
		{name: "mass_100756", input: "100756", want: "50346"},
		{name: "combined", input: "14\n1969\n100756\n", want: "51314"},
		{name: "crlf_and_blank_lines", input: "  14\r\n\r\n1969\t100756  \r\n", want: "51314"},
		{name: "mass_0", input: "0", want: "0"},
		{name: "mass_6", input: "6", want: "0"},
		{name: "mass_8", input: "8", want: "0"},
		{name: "mass_9", input: "9", want: "1"},
		{name: "mass_12", input: "12", want: "2"},
		{name: "mass_33", input: "33", want: "10"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 1, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t "},
		{name: "non_numeric_token", input: "14\nabc\n"},
		{name: "decimal", input: "14.5"},
		{name: "negative_mass", input: "-14"},
		{name: "overflow_int64", input: "99999999999999999999999999"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 1, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "14\n1969\n100756\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
