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

	for _, part := range []int32{1, 2} {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 22, Part: part})
		if !ok || fn == nil {
			t.Fatalf("expected (2017, 22, %d) to be registered", part)
		}
	}
}

func TestDay22Part2Sample(t *testing.T) {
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
		{bursts: 1, want: 0},
		{bursts: 2, want: 0},
		{bursts: 5, want: 0},
		{bursts: 6, want: 0},
		{bursts: 7, want: 1},
		{bursts: 100, want: 26},
		{bursts: 10000000, want: 2511944},
	}

	for _, tc := range cases {
		got, err := solveDay22Part2Bursts(ctx, sample, tc.bursts)
		if err != nil {
			t.Fatalf("solveDay22Part2Bursts(%d) unexpected error: %v", tc.bursts, err)
		}
		if got != tc.want {
			t.Fatalf("solveDay22Part2Bursts(%d) = %d, want %d", tc.bursts, got, tc.want)
		}
	}

	got, err := solveDay22Part2(ctx, sample)
	if err != nil {
		t.Fatalf("solveDay22Part2 unexpected error: %v", err)
	}
	if got != "2511944" {
		t.Fatalf("solveDay22Part2 = %q, want %q", got, "2511944")
	}
}

func TestDay22Part2FormattingAndEdgeCases(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("CRLF and whitespace", func(t *testing.T) {
		t.Parallel()
		input := "\r\n  ..# \r\n\r\n#..\r\n  ...\r\n\r\n"
		got, err := solveDay22Part2Bursts(ctx, input, 100)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 26 {
			t.Fatalf("got %d, want 26", got)
		}
	})

	t.Run("single clean cell", func(t *testing.T) {
		t.Parallel()
		// Clean -> Weakened (L), Clean -> Weakened (L), Clean -> Weakened (L),
		// Clean -> Weakened (L) lands back on center (Weakened), Burst 5 infects it.
		for _, tc := range []struct {
			bursts int
			want   int
		}{
			{bursts: 1, want: 0},
			{bursts: 2, want: 0},
			{bursts: 3, want: 0},
			{bursts: 4, want: 0},
			{bursts: 5, want: 1},
			{bursts: 6, want: 1},
		} {
			got, err := solveDay22Part2Bursts(ctx, ".", tc.bursts)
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
		// Burst 1: (0,0)=I -> F, turn R (Right), move (0,1).
		// Burst 2-4: loop around clean cells (0,1)->(-1,1)->(-1,0)->(0,0), weakening (-1,0).
		// Burst 5: (0,0)=F -> C, reverse (Up), move (-1,0).
		// Burst 6: (-1,0)=W -> I (infects!), no turn (Up), move (-2,0).
		for _, tc := range []struct {
			bursts int
			want   int
		}{
			{bursts: 1, want: 0},
			{bursts: 2, want: 0},
			{bursts: 3, want: 0},
			{bursts: 4, want: 0},
			{bursts: 5, want: 0},
			{bursts: 6, want: 1},
		} {
			got, err := solveDay22Part2Bursts(ctx, "#", tc.bursts)
			if err != nil {
				t.Fatalf("bursts=%d unexpected error: %v", tc.bursts, err)
			}
			if got != tc.want {
				t.Fatalf("bursts=%d got %d, want %d", tc.bursts, got, tc.want)
			}
		}
	})

	t.Run("dense and sparse parity", func(t *testing.T) {
		t.Parallel()
		sample := "..#\n#..\n..."
		denseGot, err := solveDay22Part2Bursts(ctx, sample, 10000)
		if err != nil {
			t.Fatalf("dense unexpected error: %v", err)
		}

		infected, center, err := parseDay22Grid(ctx, sample)
		if err != nil {
			t.Fatalf("parseDay22Grid unexpected error: %v", err)
		}
		states := make(map[day22Pos]uint8, len(infected))
		for pos := range infected {
			states[pos] = day22StateInfected
		}
		sparseGot, err := solveDay22Part2Sparse(ctx, states, center, 0, 10000, 0)
		if err != nil {
			t.Fatalf("sparse unexpected error: %v", err)
		}
		if denseGot != sparseGot {
			t.Fatalf("dense (%d) != sparse (%d)", denseGot, sparseGot)
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		t.Parallel()
		cancelledCtx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := solveDay22Part2(cancelledCtx, "..#\n#..\n..."); !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})

	t.Run("negative bursts", func(t *testing.T) {
		t.Parallel()
		if _, err := solveDay22Part2Bursts(ctx, ".", -1); err == nil {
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
			if _, err := solveDay22Part2(ctx, tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
