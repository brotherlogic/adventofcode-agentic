package y2022

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day12SampleInput = `Sabqponm
abcryxxl
accszExk
acctuvwj
abdefghi`

func TestDay12Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 12, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 12, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part1Sample(t *testing.T) {
	got, err := solveDay12Part1(context.Background(), day12SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "31" {
		t.Fatalf("got %q, want %q", got, "31")
	}
}

func TestDay12Part1EdgeCases(t *testing.T) {
	t.Run("CRLF and leading/trailing blank lines", func(t *testing.T) {
		input := "\r\n\r\n" + strings.ReplaceAll(day12SampleInput, "\n", "\r\n") + "\r\n\r\n"
		got, err := solveDay12Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "31" {
			t.Fatalf("got %q, want %q", got, "31")
		}
	})

	t.Run("direct 1D monotonic climb", func(t *testing.T) {
		got, err := solveDay12Part1(context.Background(), "SbcdefghijklmnopqrstuvwxyE")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "25" {
			t.Fatalf("got %q, want %q", got, "25")
		}
	})

	t.Run("steep drop allowed", func(t *testing.T) {
		got, err := solveDay12Part1(context.Background(), "Sbcda"+"bcdefghijklmnopqrstuvwxyE")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "29" {
			t.Fatalf("got %q, want %q", got, "29")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay12Part1(ctx, day12SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})

	errorCases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "   \n\t\n",
		},
		{
			name:  "unreachable E adjacent to S",
			input: "SE",
		},
		{
			name:  "S walled off by elevation c",
			input: "Sc\ncE",
		},
		{
			name:  "missing S",
			input: "abc\ndef\ngEz",
		},
		{
			name:  "missing E",
			input: "Sbc\ndef\nghz",
		},
		{
			name:  "duplicate S",
			input: "SSa\nabc\ndeE",
		},
		{
			name:  "duplicate E",
			input: "Saa\nabc\ndEE",
		},
		{
			name:  "ragged rows",
			input: "Sabc\ndef\nghiE",
		},
		{
			name:  "invalid character",
			input: "Sbc\nd1f\nghE",
		},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay12Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay12Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 12, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 12, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part2Sample(t *testing.T) {
	got, err := solveDay12Part2(context.Background(), day12SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "29" {
		t.Fatalf("got %q, want %q", got, "29")
	}
}

func TestDay12Part2EdgeCases(t *testing.T) {
	t.Run("CRLF and leading/trailing blank lines", func(t *testing.T) {
		input := "\r\n\r\n" + strings.ReplaceAll(day12SampleInput, "\n", "\r\n") + "\r\n\r\n"
		got, err := solveDay12Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "29" {
			t.Fatalf("got %q, want %q", got, "29")
		}
	})

	t.Run("S trapped while another a reaches E", func(t *testing.T) {
		input := strings.Join([]string{
			"Szcccccccccccccccccccccccc",
			"zzcccccccccccccccccccccccc",
			"abcdefghijklmnopqrstuvwxyE",
		}, "\n")
		got, err := solveDay12Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "25" {
			t.Fatalf("got %q, want %q", got, "25")
		}
	})

	t.Run("S itself is optimal start", func(t *testing.T) {
		got, err := solveDay12Part2(context.Background(), "SbcdefghijklmnopqrstuvwxyE")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "25" {
			t.Fatalf("got %q, want %q", got, "25")
		}
	})

	t.Run("later a along path yields shorter trail", func(t *testing.T) {
		got, err := solveDay12Part2(context.Background(), "Sbcda"+"bcdefghijklmnopqrstuvwxyE")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "25" {
			t.Fatalf("got %q, want %q", got, "25")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay12Part2(ctx, day12SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})

	errorCases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "   \n\t\n",
		},
		{
			name:  "no elevation a can reach E",
			input: "Sac\nccE",
		},
		{
			name:  "missing S",
			input: "abc\ndef\ngEz",
		},
		{
			name:  "missing E",
			input: "Sbc\ndef\nghz",
		},
		{
			name:  "ragged rows",
			input: "Sabc\ndef\nghiE",
		},
		{
			name:  "invalid character",
			input: "Sbc\nd1f\nghE",
		},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay12Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
