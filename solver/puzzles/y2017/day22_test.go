package y2017

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay22Part1Sample(t *testing.T) {
	t.Parallel()

	sample := strings.Join([]string{
		"..#",
		"#..",
		"...",
	}, "\n")

	ctx := context.Background()

	cases := []struct {
		bursts int
		want   int
	}{
		{bursts: 0, want: 0},
		{bursts: 1, want: 1},
		{bursts: 2, want: 1},
		{bursts: 7, want: 5},
		{bursts: 70, want: 41},
		{bursts: 10000, want: 5587},
	}

	for _, tc := range cases {
		got, err := solveDay22Part1Bursts(ctx, sample, tc.bursts)
		if err != nil {
			t.Fatalf("solveDay22Part1Bursts(%d) unexpected error: %v", tc.bursts, err)
		}
		if got != tc.want {
			t.Fatalf("solveDay22Part1Bursts(%d) = %d, want %d", tc.bursts, got, tc.want)
		}
	}

	got, err := solveDay22Part1(ctx, sample)
	if err != nil {
		t.Fatalf("solveDay22Part1 unexpected error: %v", err)
	}
	if got != "5587" {
		t.Fatalf("solveDay22Part1 = %q, want %q", got, "5587")
	}
}

func TestDay22Part1FormattingAndEdgeCases(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("CRLF and whitespace", func(t *testing.T) {
		t.Parallel()
		input := "\r\n  ..# \r\n\r\n#..\r\n  ...\r\n\r\n"
		got, err := solveDay22Part1(ctx, input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "5587" {
			t.Fatalf("got %q, want %q", got, "5587")
		}
	})

	t.Run("single clean cell", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			bursts int
			want   int
		}{
			{bursts: 1, want: 1},
			{bursts: 2, want: 2},
			{bursts: 3, want: 3},
			{bursts: 4, want: 4},
			{bursts: 5, want: 4},
		} {
			got, err := solveDay22Part1Bursts(ctx, ".", tc.bursts)
			if err != nil {
				t.Fatalf("bursts=%d unexpected error: %v", tc.bursts, err)
			}
			if got != tc.want {
				t.Fatalf("bursts=%d got %d, want %d", tc.bursts, got, tc.want)
			}
		}
	})

	t.Run("single infected cell does not count initial infection", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			bursts int
			want   int
		}{
			{bursts: 1, want: 0},
			{bursts: 2, want: 1},
			{bursts: 3, want: 2},
			{bursts: 4, want: 3},
			{bursts: 5, want: 4},
		} {
			got, err := solveDay22Part1Bursts(ctx, "#", tc.bursts)
			if err != nil {
				t.Fatalf("bursts=%d unexpected error: %v", tc.bursts, err)
			}
			if got != tc.want {
				t.Fatalf("bursts=%d got %d, want %d", tc.bursts, got, tc.want)
			}
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		t.Parallel()
		cancelledCtx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := solveDay22Part1(cancelledCtx, "..#\n#..\n..."); !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})

	t.Run("negative bursts", func(t *testing.T) {
		t.Parallel()
		if _, err := solveDay22Part1Bursts(ctx, ".", -1); err == nil {
			t.Fatalf("expected error for negative bursts, got nil")
		}
	})

	errorCases := []struct {
		name  string
		input string
	}{
		{name: "empty input", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n "},
		{name: "jagged rows", input: "..#\n#.\n..."},
		{name: "even height", input: "..#\n#.."},
		{name: "even width", input: "..\n#.\n.."},
		{name: "invalid character", input: "..#\n#x.\n..."},
	}

	for _, tc := range errorCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := solveDay22Part1(ctx, tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay22Registered(t *testing.T) {
	t.Parallel()

	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 22, 1) to be registered")
	}
}
