package y2015

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay25Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 25, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 25, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay25Part1DiagonalIndices(t *testing.T) {
	cases := []struct {
		row  int64
		col  int64
		want string
	}{
		{row: 1, col: 1, want: "1"},
		{row: 2, col: 1, want: "2"},
		{row: 1, col: 2, want: "3"},
		{row: 3, col: 1, want: "4"},
		{row: 2, col: 2, want: "5"},
		{row: 1, col: 3, want: "6"},
		{row: 4, col: 2, want: "12"},
		{row: 1, col: 5, want: "15"},
		{row: 6, col: 1, want: "16"},
		{row: 1, col: 6, want: "21"},
		{row: 6, col: 6, want: "61"},
	}

	for _, tc := range cases {
		got := day25CodeIndex(tc.row, tc.col)
		if got.String() != tc.want {
			t.Errorf("day25CodeIndex(%d, %d) = %s, want %s", tc.row, tc.col, got.String(), tc.want)
		}
	}
}

func TestDay25Part1SpecGrid(t *testing.T) {
	grid := [6][6]string{
		{"20151125", "18749137", "17289845", "30943339", "10071777", "33511524"},
		{"31916031", "21629792", "16929656", "7726640", "15514188", "4041754"},
		{"16080970", "8057251", "1601130", "7981243", "11661866", "16474243"},
		{"24592653", "32451966", "21345942", "9380097", "10600672", "31527494"},
		{"77061", "17552253", "28094349", "6899651", "9250759", "31663883"},
		{"33071741", "6796745", "25397450", "24659492", "1534922", "27995004"},
	}

	for r := 1; r <= 6; r++ {
		for c := 1; c <= 6; c++ {
			input := "Enter the code at row " + strconv.Itoa(r) + ", column " + strconv.Itoa(c) + ".\n"
			got, err := solveDay25Part1(context.Background(), input)
			if err != nil {
				t.Fatalf("solveDay25Part1(row=%d, col=%d) unexpected error: %v", r, c, err)
			}
			want := grid[r-1][c-1]
			if got != want {
				t.Fatalf("row %d col %d: got %q, want %q", r, c, got, want)
			}
		}
	}
}

func TestDay25Part1InputVariations(t *testing.T) {
	t.Run("console_prompt", func(t *testing.T) {
		input := "To continue, please consult the code grid in the manual.  Enter the code at row 4, column 2.\n"
		got, err := solveDay25Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "32451966" {
			t.Fatalf("got %q, want %q", got, "32451966")
		}
	})

	t.Run("crlf_and_multiline_whitespace", func(t *testing.T) {
		input := "\r\n  Enter code at\r\n  row 4,\r\n  column 2.\r\n"
		got, err := solveDay25Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "32451966" {
			t.Fatalf("got %q, want %q", got, "32451966")
		}
	})

	t.Run("colon_separator_and_short_col", func(t *testing.T) {
		input := "row: 4, col: 2"
		got, err := solveDay25Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "32451966" {
			t.Fatalf("got %q, want %q", got, "32451966")
		}
	})

	t.Run("reversed_order_equals_uppercase", func(t *testing.T) {
		input := "COLUMN=5, ROW=1"
		got, err := solveDay25Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10071777" {
			t.Fatalf("got %q, want %q", got, "10071777")
		}
	})

	t.Run("large_coordinates_fast_and_in_range", func(t *testing.T) {
		input := "row 1000000, column 1000000"
		got, err := solveDay25Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		val, err := strconv.ParseInt(got, 10, 64)
		if err != nil {
			t.Fatalf("expected integer output, got %q: %v", got, err)
		}
		if val < 0 || val >= day25Modulus {
			t.Fatalf("code %d out of range [0, %d)", val, day25Modulus)
		}
	})
}

func TestDay25Part1InvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_row", input: "column 2"},
		{name: "missing_column", input: "row 4"},
		{name: "zero_row", input: "row 0, column 2"},
		{name: "zero_column", input: "row 4, column 0"},
		{name: "negative_row", input: "row -1, column 2"},
		{name: "negative_column", input: "row 4, column -2"},
		{name: "non_integer", input: "row 1.5, column 2"},
		{name: "duplicate_row", input: "row 1, row 2, column 3"},
		{name: "duplicate_column", input: "row 1, column 2, column 3"},
		{name: "substring_false_positive", input: "throw 4, protocol 2"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay25Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for case %q, got nil", tc.name)
			}
		})
	}
}

func TestDay25Part1CancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay25Part1(ctx, "row 4, column 2")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
