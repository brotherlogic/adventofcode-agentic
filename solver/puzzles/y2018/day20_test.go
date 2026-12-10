package y2018

import (
	"context"
	"errors"
	"slices"
	"strings"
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

func TestDay20Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 20, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 20, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay20CountRoomsAtLeast(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		minDoors int
		want     int
	}{
		{name: "example1 min0", input: "^WNE$", minDoors: 0, want: 4},
		{name: "example1 min1", input: "^WNE$", minDoors: 1, want: 3},
		{name: "example1 min2", input: "^WNE$", minDoors: 2, want: 2},
		{name: "example1 min3", input: "^WNE$", minDoors: 3, want: 1},
		{name: "example1 min4", input: "^WNE$", minDoors: 4, want: 0},
		{name: "example2 min0", input: "^ENWWW(NEEE|SSE(EE|N))$", minDoors: 0, want: 16},
		{name: "example2 min6", input: "^ENWWW(NEEE|SSE(EE|N))$", minDoors: 6, want: 10},
		{name: "example2 min8", input: "^ENWWW(NEEE|SSE(EE|N))$", minDoors: 8, want: 6},
		{name: "example2 min9", input: "^ENWWW(NEEE|SSE(EE|N))$", minDoors: 9, want: 4},
		{name: "example2 min10", input: "^ENWWW(NEEE|SSE(EE|N))$", minDoors: 10, want: 1},
		{name: "example2 min11", input: "^ENWWW(NEEE|SSE(EE|N))$", minDoors: 11, want: 0},
		{name: "empty route min0", input: "^$", minDoors: 0, want: 1},
		{name: "empty route min1", input: "^$", minDoors: 1, want: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := countDay20RoomsAtLeast(context.Background(), tc.input, tc.minDoors)
			if err != nil {
				t.Fatalf("unexpected error for %q (minDoors=%d): %v", tc.input, tc.minDoors, err)
			}
			if got != tc.want {
				t.Fatalf("countDay20RoomsAtLeast(%q, %d) = %d, want %d", tc.input, tc.minDoors, got, tc.want)
			}
		})
	}
}

func TestDay20Part2(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "example1",
			input: "^WNE$",
			want:  "0",
		},
		{
			name:  "example2",
			input: "^ENWWW(NEEE|SSE(EE|N))$",
			want:  "0",
		},
		{
			name:  "example3",
			input: "^ENNWSWW(NEWS|)SSSEEN(WNSE|)EE(SWEN|)NNN$",
			want:  "0",
		},
		{
			name:  "example4",
			input: "^ESSWWN(E|NNENN(EESS(WNSE|)SSS|WWWSSSSE(SW|NNNE)))$",
			want:  "0",
		},
		{
			name:  "example5",
			input: "^WSSEESWWWNW(S|NENNEEEENN(ESSSSW(NWSW|SSEN)|WSWWN(E|WWS(E|SS))))$",
			want:  "0",
		},
		{
			name:  "below threshold 999",
			input: "^" + strings.Repeat("E", 999) + "$",
			want:  "0",
		},
		{
			name:  "exact threshold 1000",
			input: "^" + strings.Repeat("E", 1000) + "$",
			want:  "1",
		},
		{
			name:  "linear 1005",
			input: "^" + strings.Repeat("E", 1005) + "$",
			want:  "6",
		},
		{
			name:  "branching at 999",
			input: "^" + strings.Repeat("E", 999) + "(N|E|S)$",
			want:  "3",
		},
		{
			name:  "shortcut cycle under threshold",
			input: "^(E|" + strings.Repeat("N", 500) + "E" + strings.Repeat("S", 500) + ")$",
			want:  "0",
		},
		{
			name:  "shortcut cycle crossing threshold",
			input: "^(E|" + strings.Repeat("N", 1000) + "E" + strings.Repeat("S", 1000) + ")$",
			want:  "3",
		},
		{
			name:  "surrounding whitespace and CRLF",
			input: "  \r\n^" + strings.Repeat("E", 1000) + "$\r\n  ",
			want:  "1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay20Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("solveDay20Part2() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay20Part2InvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "missing start anchor", input: "WNE$"},
		{name: "missing end anchor", input: "^WNE"},
		{name: "unclosed paren", input: "^N(E|W$"},
		{name: "invalid direction char", input: "^WNX$"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay20Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for invalid input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay20Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay20Part2(ctx, "^WNE$")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
