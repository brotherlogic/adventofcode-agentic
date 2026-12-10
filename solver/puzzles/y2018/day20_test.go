package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay20Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 20, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 20, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay20Part1Samples(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "example1",
			input: "^WNE$",
			want:  "3",
		},
		{
			name:  "example2",
			input: "^ENWWW(NEEE|SSE(EE|N))$",
			want:  "10",
		},
		{
			name:  "example3",
			input: "^ENNWSWW(NEWS|)SSSEEN(WNSE|)EE(SWEN|)NNN$",
			want:  "18",
		},
		{
			name:  "example4",
			input: "^ESSWWN(E|NNENN(EESS(WNSE|)SSS|WWWSSSSE(SW|NNNE)))$",
			want:  "23",
		},
		{
			name:  "example5",
			input: "^WSSEESWWWNW(S|NENNEEEENN(ESSSSW(NWSW|SSEN)|WSWWN(E|WWS(E|SS))))$",
			want:  "31",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay20Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("solveDay20Part1(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestDay20Part1BranchingAndShortcuts(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "non-returning symmetric branch",
			input: "^N(E|W)N$",
			want:  "3",
		},
		{
			name:  "non-returning asymmetric branch",
			input: "^N(EE|W)N$",
			want:  "4",
		},
		{
			name:  "optional branch with continuation",
			input: "^(E|)N$",
			want:  "2",
		},
		{
			name:  "shortcut cycle",
			input: "^(E|NNEESSW)$",
			want:  "4",
		},
		{
			name:  "empty route",
			input: "^$",
			want:  "0",
		},
		{
			name:  "surrounding whitespace and CRLF",
			input: "  \r\n^WNE$\r\n  ",
			want:  "3",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay20Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("solveDay20Part1(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestDay20Part1InvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t  "},
		{name: "missing start anchor", input: "WNE$"},
		{name: "missing end anchor", input: "^WNE"},
		{name: "stray caret inside body", input: "^WN^E$"},
		{name: "stray dollar inside body", input: "^WN$E$"},
		{name: "unclosed paren", input: "^N(E|W$"},
		{name: "unmatched close paren", input: "^NE|W)$"},
		{name: "top-level pipe", input: "^N|E$"},
		{name: "invalid direction char", input: "^WNX$"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay20Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for invalid input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay20Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay20Part1(ctx, "^WNE$")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
