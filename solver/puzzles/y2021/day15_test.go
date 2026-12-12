package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day15SampleInput = `1163751742
1381373672
2136511328
3694931569
7463417111
1319128137
1359912421
3125421639
1293138521
2311944581
`

func TestDay15Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 15, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 1) to be registered")
	}

	crlfSample := "\r\n  " + strings.ReplaceAll(strings.TrimSpace(day15SampleInput), "\n", "\r\n\r\n  ") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official_sample",
			input: day15SampleInput,
			want:  "40",
		},
		{
			name:  "crlf_and_extra_whitespace",
			input: crlfSample,
			want:  "40",
		},
		{
			name:  "single_cell",
			input: "9\n",
			want:  "0",
		},
		{
			name:  "single_row",
			input: "9123\n",
			want:  "6",
		},
		{
			name:  "single_column",
			input: "9\n1\n2\n3\n",
			want:  "6",
		},
		{
			name: "requires_leftward_detour",
			input: "11199\n" +
				"99199\n" +
				"11199\n" +
				"19999\n" +
				"11111\n",
			want: "12",
		},
		{
			name: "requires_upward_detour",
			input: "19111\n" +
				"19191\n" +
				"11191\n",
			want: "10",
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

func TestDay15Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t\r\n",
		},
		{
			name:  "ragged_rows",
			input: "123\n12\n",
		},
		{
			name:  "non_digit_character",
			input: "12\n3a\n",
		},
		{
			name:  "internal_space",
			input: "1 2\n3 4\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay15Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day15SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay15Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 15, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestExpandDay15Grid(t *testing.T) {
	t.Run("single_cell_eight_5x5", func(t *testing.T) {
		expanded, err := expandDay15Grid(context.Background(), [][]uint8{{8}}, 5)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		wantRows := []string{
			"89123",
			"91234",
			"12345",
			"23456",
			"34567",
		}
		if len(expanded) != len(wantRows) {
			t.Fatalf("got %d rows, want %d", len(expanded), len(wantRows))
		}
		for r, want := range wantRows {
			if len(expanded[r]) != len(want) {
				t.Fatalf("row %d: got %d cols, want %d", r, len(expanded[r]), len(want))
			}
			var b strings.Builder
			for _, v := range expanded[r] {
				b.WriteByte('0' + v)
			}
			if b.String() != want {
				t.Fatalf("row %d: got %q, want %q", r, b.String(), want)
			}
		}
	})

	t.Run("official_sample_50x50", func(t *testing.T) {
		base, err := parseDay15Grid(context.Background(), day15SampleInput)
		if err != nil {
			t.Fatalf("parseDay15Grid unexpected error: %v", err)
		}
		expanded, err := expandDay15Grid(context.Background(), base, 5)
		if err != nil {
			t.Fatalf("expandDay15Grid unexpected error: %v", err)
		}
		if len(expanded) != 50 || len(expanded[0]) != 50 {
			t.Fatalf("got dimensions %dx%d, want 50x50", len(expanded), len(expanded[0]))
		}

		rowStr := func(r int) string {
			var b strings.Builder
			for _, v := range expanded[r] {
				b.WriteByte('0' + v)
			}
			return b.String()
		}

		row0 := rowStr(0)
		if !strings.HasPrefix(row0, "11637517422274862853") {
			t.Fatalf("row 0 prefix = %q, want prefix 11637517422274862853", row0)
		}
		if !strings.HasSuffix(row0, "5517295286") {
			t.Fatalf("row 0 suffix = %q, want suffix 5517295286", row0)
		}

		row49 := rowStr(49)
		if !strings.HasSuffix(row49, "1299833479") {
			t.Fatalf("row 49 suffix = %q, want suffix 1299833479", row49)
		}
	})
}

func TestDay15Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 2) to be registered")
	}

	crlfSample := "\r\n  " + strings.ReplaceAll(strings.TrimSpace(day15SampleInput), "\n", "\r\n\r\n  ") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official_sample",
			input: day15SampleInput,
			want:  "315",
		},
		{
			name:  "crlf_and_extra_whitespace",
			input: crlfSample,
			want:  "315",
		},
		{
			name:  "single_cell_eight",
			input: "8\n",
			want:  "37",
		},
		{
			name:  "single_cell_one",
			input: "1\n",
			want:  "44",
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

func TestDay15Part2InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t\r\n",
		},
		{
			name:  "ragged_rows",
			input: "123\n12\n",
		},
		{
			name:  "non_digit_character",
			input: "12\n3a\n",
		},
		{
			name:  "internal_space",
			input: "1 2\n3 4\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay15Part2ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 15, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day15SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
