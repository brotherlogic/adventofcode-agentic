package y2022

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay01Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 1, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 1, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 1, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "1000\n2000\n3000\n\n4000\n\n5000\n6000\n\n7000\n8000\n9000\n\n10000\n",
			want:  "24000",
		},
		{
			name:  "crlf_and_extra_blank_lines",
			input: "\r\n  1000 \r\n2000\r\n3000\r\n\r\n\r\n4000\r\n\r\n5000\r\n6000\r\n\r\n7000\r\n8000\r\n9000\r\n\r\n10000\r\n\r\n",
			want:  "24000",
		},
		{
			name:  "single_elf_single_item",
			input: "42\n",
			want:  "42",
		},
		{
			name:  "single_elf_multiple_items",
			input: "10\n20\n30\n",
			want:  "60",
		},
		{
			name:  "first_elf_max",
			input: "500\n\n100\n200\n\n50\n",
			want:  "500",
		},
		{
			name:  "last_elf_max",
			input: "100\n\n200\n\n300\n400\n",
			want:  "700",
		},
		{
			name:  "tied_max_elves",
			input: "100\n200\n\n300\n\n50\n",
			want:  "300",
		},
		{
			name:  "zero_calories",
			input: "0\n\n0\n0\n",
			want:  "0",
		},
		{
			name:  "large_int64_values",
			input: "3000000000\n4000000000\n\n5000000000\n",
			want:  "7000000000",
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

func TestDay01Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 1, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "non_numeric_line", input: "1000\nabc\n2000\n"},
		{name: "multiple_numbers_on_line", input: "1000 2000\n"},
		{name: "decimal", input: "1000.5\n"},
		{name: "parse_overflow", input: "99999999999999999999999999\n"},
		{name: "sum_overflow", input: "9223372036854775807\n1\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 1, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1000\n2000\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay01Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 1, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 1, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 1, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "1000\n2000\n3000\n\n4000\n\n5000\n6000\n\n7000\n8000\n9000\n\n10000\n",
			want:  "45000",
		},
		{
			name:  "crlf_and_extra_blank_lines",
			input: "\r\n  1000 \r\n2000\r\n3000\r\n\r\n\r\n4000\r\n\r\n5000\r\n6000\r\n\r\n7000\r\n8000\r\n9000\r\n\r\n10000\r\n\r\n",
			want:  "45000",
		},
		{
			name:  "exactly_three_elves",
			input: "10\n20\n\n5\n\n100\n",
			want:  "135",
		},
		{
			name:  "tied_top_elves",
			input: "300\n\n300\n\n300\n\n300\n\n50\n",
			want:  "900",
		},
		{
			name:  "tied_third_place",
			input: "500\n\n400\n\n200\n\n200\n\n100\n",
			want:  "1100",
		},
		{
			name:  "zero_calories",
			input: "0\n\n0\n0\n\n0\n",
			want:  "0",
		},
		{
			name:  "large_int64_values",
			input: "3000000000\n\n4000000000\n\n5000000000\n\n1000000000\n",
			want:  "12000000000",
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

func TestDay01Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 1, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "one_elf", input: "1000\n2000\n"},
		{name: "two_elves", input: "1000\n\n2000\n"},
		{name: "non_numeric_line", input: "1000\n\n2000\n\nabc\n"},
		{name: "top_three_sum_overflow", input: "9223372036854775807\n\n1\n\n1\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 1, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1000\n\n2000\n\n3000\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
