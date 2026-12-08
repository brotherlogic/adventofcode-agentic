package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay18Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 18, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 18, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18NextRow(t *testing.T) {
	t.Run("small_example_sequence", func(t *testing.T) {
		wantRows := []string{
			"..^^.",
			".^^^^",
			"^^..^",
		}

		cur, err := parseDay18FirstRow(wantRows[0])
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if got := day18FormatRow(cur); got != wantRows[0] {
			t.Fatalf("row 0: got %q, want %q", got, wantRows[0])
		}

		next := make([]bool, len(cur))
		for i := 1; i < len(wantRows); i++ {
			day18NextRow(cur, next)
			cur, next = next, cur
			if got := day18FormatRow(cur); got != wantRows[i] {
				t.Fatalf("row %d: got %q, want %q", i, got, wantRows[i])
			}
		}
	})

	t.Run("ten_row_example_sequence", func(t *testing.T) {
		wantRows := []string{
			".^^.^.^^^^",
			"^^^...^..^",
			"^.^^.^.^^.",
			"..^^...^^^",
			".^^^^.^^.^",
			"^^..^.^^..",
			"^^^^..^^^.",
			"^..^^^^.^^",
			".^^^..^.^^",
			"^^.^^^..^^",
		}

		cur, err := parseDay18FirstRow(wantRows[0])
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		next := make([]bool, len(cur))
		for i := 1; i < len(wantRows); i++ {
			day18NextRow(cur, next)
			cur, next = next, cur
			if got := day18FormatRow(cur); got != wantRows[i] {
				t.Fatalf("row %d: got %q, want %q", i, got, wantRows[i])
			}
		}
	})

	t.Run("single_tile_rows", func(t *testing.T) {
		tests := []struct {
			name string
			row  string
			want string
		}{
			{name: "single_safe", row: ".", want: "."},
			{name: "single_trap", row: "^", want: "."},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				cur, err := parseDay18FirstRow(tc.row)
				if err != nil {
					t.Fatalf("unexpected parse error: %v", err)
				}
				next := make([]bool, len(cur))
				day18NextRow(cur, next)
				if got := day18FormatRow(next); got != tc.want {
					t.Fatalf("got %q, want %q", got, tc.want)
				}
			})
		}
	})
}

func TestDay18CountSafeTiles(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		totalRows int
		want      int
	}{
		{name: "small_3_rows", input: "..^^.", totalRows: 3, want: 6},
		{name: "larger_10_rows", input: ".^^.^.^^^^", totalRows: 10, want: 38},
		{name: "small_40_rows", input: "..^^.", totalRows: 40, want: 61},
		{name: "larger_40_rows", input: ".^^.^.^^^^", totalRows: 40, want: 185},
		{name: "single_safe_40_rows", input: ".", totalRows: 40, want: 40},
		{name: "single_trap_40_rows", input: "^", totalRows: 40, want: 39},
		{name: "small_1_row", input: "..^^.", totalRows: 1, want: 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := countDay18SafeTiles(context.Background(), tc.input, tc.totalRows)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}

	t.Run("invalid_total_rows", func(t *testing.T) {
		for _, totalRows := range []int{0, -1, -40} {
			if _, err := countDay18SafeTiles(context.Background(), "..^^.", totalRows); err == nil {
				t.Fatalf("expected error for totalRows=%d", totalRows)
			}
		}
	})
}

func TestDay18Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 18, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "small_example", input: "..^^.", want: "61"},
		{name: "larger_newline", input: ".^^.^.^^^^\n", want: "185"},
		{name: "larger_whitespace_crlf", input: "  .^^.^.^^^^\r\n", want: "185"},
		{name: "single_safe", input: ".", want: "40"},
		{name: "single_trap", input: "^", want: "39"},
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

func TestDay18Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 18, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t"},
		{name: "internal_space", input: "..^^. ..^^."},
		{name: "multiple_lines", input: "..^^.\n.^^^^"},
		{name: "invalid_character", input: "..^x."},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q", tc.input)
			}
		})
	}
}

func TestDay18Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 18, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := fn(ctx, "..^^."); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay18Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 18, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 18, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18CountSafeTilesMatchesRowSimulation(t *testing.T) {
	widths := []int{1, 2, 5, 10, 63, 64, 65, 100, 127, 128, 129}
	const totalRows = 50

	for _, width := range widths {
		buf := make([]byte, width)
		for i := range buf {
			if (i*7+3)%5 < 2 {
				buf[i] = '^'
			} else {
				buf[i] = '.'
			}
		}
		input := string(buf)

		cur, err := parseDay18FirstRow(input)
		if err != nil {
			t.Fatalf("width %d: unexpected parse error: %v", width, err)
		}
		next := make([]bool, len(cur))
		want := 0
		for r := 0; r < totalRows; r++ {
			for _, trap := range cur {
				if !trap {
					want++
				}
			}
			if r+1 < totalRows {
				day18NextRow(cur, next)
				cur, next = next, cur
			}
		}

		got, err := countDay18SafeTiles(context.Background(), input, totalRows)
		if err != nil {
			t.Fatalf("width %d: unexpected error: %v", width, err)
		}
		if got != want {
			t.Fatalf("width %d: got %d, want %d", width, got, want)
		}
	}
}

func TestDay18Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 18, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "small_example", input: "..^^.", want: "600001"},
		{name: "larger_newline", input: ".^^.^.^^^^\n", want: "1935478"},
		{name: "larger_whitespace_crlf", input: "  .^^.^.^^^^\r\n", want: "1935478"},
		{name: "single_safe", input: ".", want: "400000"},
		{name: "single_trap", input: "^", want: "399999"},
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

func TestDay18Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 18, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t"},
		{name: "internal_space", input: "..^^. ..^^."},
		{name: "multiple_lines", input: "..^^.\n.^^^^"},
		{name: "invalid_character", input: "..^x."},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q", tc.input)
			}
		})
	}
}

func TestDay18Part2ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 18, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := fn(ctx, "..^^."); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
