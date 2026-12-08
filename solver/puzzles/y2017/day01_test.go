package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay01Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 1, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 1, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 1, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "1122", input: "1122", want: "3"},
		{name: "1111", input: "1111", want: "4"},
		{name: "1234", input: "1234", want: "0"},
		{name: "91212129", input: "91212129", want: "9"},
		{name: "single_digit_nonzero", input: "5", want: "5"},
		{name: "single_digit_zero", input: "0", want: "0"},
		{name: "whitespace_and_crlf", input: "  1122\r\n", want: "3"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 1, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t "},
		{name: "non_digit_letter", input: "11a2"},
		{name: "internal_space", input: "11 22"},
		{name: "sign", input: "-1122"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 1, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1122")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay01Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 1, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 1, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 1, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "1212", input: "1212", want: "6"},
		{name: "1221", input: "1221", want: "0"},
		{name: "123425", input: "123425", want: "4"},
		{name: "123123", input: "123123", want: "12"},
		{name: "12131415", input: "12131415", want: "4"},
		{name: "00", input: "00", want: "0"},
		{name: "99", input: "99", want: "18"},
		{name: "whitespace_and_crlf", input: "  1212\r\n", want: "6"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 1, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t "},
		{name: "non_digit_letter", input: "11a2"},
		{name: "internal_space", input: "11 22"},
		{name: "sign", input: "-1122"},
		{name: "odd_length_one", input: "5"},
		{name: "odd_length_three", input: "123"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 1, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1212")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
