package y2023

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay03Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2023, Day: 3, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 3, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 3, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample",
			input: "" +
				"467..114..\n" +
				"...*......\n" +
				"..35..633.\n" +
				"......#...\n" +
				"617*......\n" +
				".....+.58.\n" +
				"..592.....\n" +
				"......755.\n" +
				"...$.*....\n" +
				".664.598..\n",
			want: "4361",
		},
		{
			name:  "adjacent_to_multiple_symbols_counted_once",
			input: "***\n*42*\n***\n",
			want:  "42",
		},
		{
			name:  "minus_is_symbol_not_negative_sign",
			input: "-123.\n12-34\n",
			want:  "169",
		},
		{
			name: "all_eight_directions_and_corners",
			input: "" +
				"1...2\n" +
				".*.*.\n" +
				"3...4\n" +
				"5*6..\n" +
				"..*..\n" +
				"..7..\n" +
				"..8..\n" +
				"..*..\n" +
				"..9..99\n",
			want: "45",
		},
		{
			name:  "number_at_end_of_row_no_trailing_newline",
			input: "...*5\n10..2",
			want:  "7",
		},
		{
			name:  "no_symbols_returns_zero",
			input: "123..456\n...789..\n",
			want:  "0",
		},
		{
			name:  "no_numbers_returns_zero",
			input: "..*..\n.#.$+\n",
			want:  "0",
		},
		{
			name:  "duplicate_numbers_counted_separately",
			input: "12*12\n",
			want:  "24",
		},
		{
			name: "various_symbols",
			input: "" +
				"1@2#3\n" +
				"4$5%6\n" +
				"7&8*9\n" +
				"10+11\n" +
				"12-13\n" +
				"14/15\n" +
				"16=17\n",
			want: "153",
		},
		{
			name:  "crlf_and_leading_trailing_blank_lines",
			input: "\r\n  \r\n467..114..\r\n...*......\r\n\r\n",
			want:  "467",
		},
		{
			name:  "ragged_rows",
			input: "..12\n....*\n34\n",
			want:  "12",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 3, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "number_overflow", input: "99999999999999999999*\n"},
		{name: "sum_overflow", input: "9223372036854775807*\n1*\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 3, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "467..114..\n...*......\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay03Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2023, Day: 3, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 3, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 3, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample",
			input: "" +
				"467..114..\n" +
				"...*......\n" +
				"..35..633.\n" +
				"......#...\n" +
				"617*......\n" +
				".....+.58.\n" +
				"..592.....\n" +
				"......755.\n" +
				"...$.*....\n" +
				".664.598..\n",
			want: "467835",
		},
		{
			name:  "star_with_one_number_not_a_gear",
			input: "617*......\n",
			want:  "0",
		},
		{
			name:  "star_with_three_numbers_not_a_gear",
			input: "1.2\n.*.\n.3.\n",
			want:  "0",
		},
		{
			name: "non_star_symbols_ignored",
			input: "" +
				"12#34\n" +
				"56+78\n" +
				"90$11\n" +
				"12-34\n",
			want: "0",
		},
		{
			name:  "same_number_shared_by_two_gears",
			input: "2*3*4\n",
			want:  "18",
		},
		{
			name:  "duplicate_part_numbers_around_gear",
			input: "12*12\n",
			want:  "144",
		},
		{
			name:  "multi_digit_number_touching_star_at_multiple_digits",
			input: "12345\n..*..\n..6..\n",
			want:  "74070",
		},
		{
			name: "diagonal_and_vertical_gears",
			input: "" +
				"10...\n" +
				"..*..\n" +
				"...20\n" +
				".....\n" +
				".30..\n" +
				"..*..\n" +
				"..40.\n",
			want: "1400",
		},
		{
			name:  "zero_part_number_ratio",
			input: "0*42\n",
			want:  "0",
		},
		{
			name:  "no_stars_returns_zero",
			input: "123..456\n...789..\n",
			want:  "0",
		},
		{
			name:  "crlf_and_leading_trailing_blank_lines",
			input: "\r\n  \r\n467..114..\r\n...*......\r\n..35..633.\r\n\r\n",
			want:  "16345",
		},
		{
			name:  "ragged_rows",
			input: "12\n..*\n...34\n",
			want:  "408",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 3, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "number_overflow", input: "99999999999999999999*2\n"},
		{name: "gear_ratio_overflow", input: "9223372036854775807*2\n"},
		{name: "gear_ratio_sum_overflow", input: "9223372036854775807*1\n.....\n1*1\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 3, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "467..114..\n...*......\n..35..633.\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
