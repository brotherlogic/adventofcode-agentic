package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay03Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 3, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 3, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 3, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "00100\n11110\n10110\n10111\n10101\n01111\n00111\n11100\n10000\n11001\n00010\n01010\n",
			want:  "198",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "  00100\r\n\r\n11110\r\n10110\n10111\r\n10101\n01111\n00111\n11100\n10000\n11001\n00010\n  01010  \r\n",
			want:  "198",
		},
		{
			name:  "single_row",
			input: "10101\n",
			want:  "210",
		},
		{
			name:  "all_ones",
			input: "111\n111\n",
			want:  "0",
		},
		{
			name:  "all_zeros",
			input: "000\n000\n",
			want:  "0",
		},
		{
			name:  "single_bit",
			input: "1\n1\n0\n",
			want:  "0",
		},
		{
			name:  "wide_binary_over_64_bits",
			input: "1" + strings.Repeat("0", 64) + "\n",
			want:  "340282366920938463444927863358058659840",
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

func TestDay03Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 3, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n "},
		{name: "invalid_character", input: "01201\n"},
		{name: "embedded_whitespace", input: "01 01\n"},
		{name: "inconsistent_width", input: "0101\n010\n"},
		{name: "tied_bit_column", input: "10\n01\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 3, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "00100\n11110\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay03Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 3, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 3, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 3, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "00100\n11110\n10110\n10111\n10101\n01111\n00111\n11100\n10000\n11001\n00010\n01010\n",
			want:  "230",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "  00100\r\n\r\n11110\r\n10110\n10111\r\n10101\n01111\n00111\n11100\n10000\n11001\n00010\n  01010  \r\n",
			want:  "230",
		},
		{
			name:  "single_row",
			input: "10101\n",
			want:  "441",
		},
		{
			name:  "all_ones",
			input: "111\n111\n",
			want:  "49",
		},
		{
			name:  "all_zeros",
			input: "000\n000\n",
			want:  "0",
		},
		{
			name:  "tied_at_first_bit",
			input: "10\n01\n",
			want:  "2",
		},
		{
			name:  "unanimous_zero_bit_for_co2",
			input: "0000\n0001\n1000\n1001\n1010\n",
			want:  "0",
		},
		{
			name:  "unanimous_one_bit_for_co2",
			input: "0110\n0111\n1000\n1001\n1010\n",
			want:  "54",
		},
		{
			name:  "wide_binary_over_64_bits",
			input: "1" + strings.Repeat("0", 64) + "\n" + "0" + strings.Repeat("1", 64) + "\n",
			want:  "340282366920938463444927863358058659840",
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

func TestDay03Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 3, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n "},
		{name: "invalid_character", input: "01201\n"},
		{name: "embedded_whitespace", input: "01 01\n"},
		{name: "inconsistent_width", input: "0101\n010\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 3, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "00100\n11110\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
