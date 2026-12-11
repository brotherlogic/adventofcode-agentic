package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay05Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 5, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 5, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDecodeDay05Seat(t *testing.T) {
	tests := []struct {
		pass   string
		row    int
		col    int
		seatID int
	}{
		{pass: "FBFBBFFRLR", row: 44, col: 5, seatID: 357},
		{pass: "BFFFBBFRRR", row: 70, col: 7, seatID: 567},
		{pass: "FFFBBBFRRR", row: 14, col: 7, seatID: 119},
		{pass: "BBFFBBFRLL", row: 102, col: 4, seatID: 820},
		{pass: "FFFFFFFLLL", row: 0, col: 0, seatID: 0},
		{pass: "BBBBBBBRRR", row: 127, col: 7, seatID: 1023},
	}

	for _, tc := range tests {
		t.Run(tc.pass, func(t *testing.T) {
			row, col, seatID, err := decodeDay05Seat(tc.pass)
			if err != nil {
				t.Fatalf("decodeDay05Seat(%q) unexpected error: %v", tc.pass, err)
			}
			if row != tc.row || col != tc.col || seatID != tc.seatID {
				t.Fatalf("decodeDay05Seat(%q) = (%d, %d, %d), want (%d, %d, %d)",
					tc.pass, row, col, seatID, tc.row, tc.col, tc.seatID)
			}
		})
	}
}

func TestDay05Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 5, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_pass",
			input: "FBFBBFFRLR\n",
			want:  "357",
		},
		{
			name:  "multi_pass_sample",
			input: "FBFBBFFRLR\nBFFFBBFRRR\nFFFBBBFRRR\nBBFFBBFRLL\n",
			want:  "820",
		},
		{
			name:  "crlf_spaces_blank_lines_no_trailing_newline",
			input: "\r\n  FBFBBFFRLR  \r\n\r\n  BFFFBBFRRR\t\r\nFFFBBBFRRR\r\n\r\n  BBFFBBFRLL",
			want:  "820",
		},
		{
			name:  "minimum_seat_id_only",
			input: "FFFFFFFLLL\n",
			want:  "0",
		},
		{
			name:  "maximum_seat_id",
			input: "FBFBBFFRLR\nBBBBBBBRRR\n",
			want:  "1023",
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

func TestDay05Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 5, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n\n"},
		{name: "too_short", input: "FBFBBFFRL\n"},
		{name: "too_long", input: "FBFBBFFRLRR\n"},
		{name: "invalid_row_char_X", input: "XBFBBFFRLR\n"},
		{name: "invalid_row_char_L", input: "LBFBBFFRLR\n"},
		{name: "invalid_row_lowercase", input: "fbfbbffrlr\n"},
		{name: "invalid_col_char_F", input: "FBFBBFFFLR\n"},
		{name: "invalid_col_char_X", input: "FBFBBFFRLX\n"},
		{name: "invalid_col_lowercase", input: "FBFBBFFrlr\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay05Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 5, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "FBFBBFFRLR\nBFFFBBFRRR\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
