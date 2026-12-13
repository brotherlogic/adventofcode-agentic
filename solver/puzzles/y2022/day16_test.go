package y2022

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day16SampleInput = `Valve AA has flow rate=0; tunnels lead to valves DD, II, BB
Valve BB has flow rate=13; tunnels lead to valves CC, AA
Valve CC has flow rate=2; tunnels lead to valves DD, BB
Valve DD has flow rate=20; tunnels lead to valves CC, AA, EE
Valve EE has flow rate=3; tunnels lead to valves FF, DD
Valve FF has flow rate=0; tunnels lead to valves EE, GG
Valve GG has flow rate=0; tunnels lead to valves FF, HH
Valve HH has flow rate=22; tunnel leads to valve GG
Valve II has flow rate=0; tunnels lead to valves AA, JJ
Valve JJ has flow rate=21; tunnel leads to valve II`

func TestDay16Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 16, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 16, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16Part1Sample(t *testing.T) {
	got, err := solveDay16Part1(context.Background(), day16SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1651" {
		t.Fatalf("got %q, want %q", got, "1651")
	}
}

func TestDay16Part1EdgeCases(t *testing.T) {
	longChainLines := make([]string, 0, 30)
	longChainLines = append(longChainLines, "Valve AA has flow rate=0; tunnel leads to valve V01")
	for i := 1; i <= 28; i++ {
		prev := "AA"
		if i > 1 {
			prev = fmt.Sprintf("V%02d", i-1)
		}
		next := fmt.Sprintf("V%02d", i+1)
		longChainLines = append(longChainLines, fmt.Sprintf("Valve V%02d has flow rate=0; tunnels lead to valves %s, %s", i, prev, next))
	}
	longChainLines = append(longChainLines, "Valve V29 has flow rate=100; tunnel leads to valve V28")

	starLines := make([]string, 0, 16)
	starNeighbors := make([]string, 0, 15)
	for i := 1; i <= 15; i++ {
		name := fmt.Sprintf("V%02d", i)
		starNeighbors = append(starNeighbors, name)
	}
	starLines = append(starLines, fmt.Sprintf("Valve AA has flow rate=0; tunnels lead to valves %s", strings.Join(starNeighbors, ", ")))
	for i := 1; i <= 15; i++ {
		starLines = append(starLines, fmt.Sprintf("Valve V%02d has flow rate=%d; tunnel leads to valve AA", i, i))
	}

	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "CRLF line endings and blank lines",
			input: "\r\n" + strings.ReplaceAll(day16SampleInput, "\n", "\r\n\r\n") + "\r\n",
			want:  "1651",
		},
		{
			name: "all flow rates zero",
			input: strings.Join([]string{
				"Valve AA has flow rate=0; tunnel leads to valve BB",
				"Valve BB has flow rate=0; tunnel leads to valve AA",
			}, "\n"),
			want: "0",
		},
		{
			name: "positive-flow valve unreachable from AA",
			input: strings.Join([]string{
				"Valve AA has flow rate=0; tunnel leads to valve BB",
				"Valve BB has flow rate=0; tunnel leads to valve AA",
				"Valve CC has flow rate=50; tunnel leads to valve DD",
				"Valve DD has flow rate=40; tunnel leads to valve CC",
			}, "\n"),
			want: "0",
		},
		{
			name: "start valve AA has positive flow rate",
			input: strings.Join([]string{
				"Valve AA has flow rate=10; tunnel leads to valve BB",
				"Valve BB has flow rate=10; tunnel leads to valve AA",
			}, "\n"),
			want: "560",
		},
		{
			name: "single reachable positive-flow valve via singular tunnel clause",
			input: strings.Join([]string{
				"Valve AA has flow rate=0; tunnel leads to valve BB",
				"Valve BB has flow rate=5; tunnel leads to valve AA",
			}, "\n"),
			want: "140",
		},
		{
			name:  "valve at distance 29 yields zero remaining pressure",
			input: strings.Join(longChainLines, "\n"),
			want:  "0",
		},
		{
			name:  "larger 15-valve positive-flow star graph",
			input: strings.Join(starLines, "\n"),
			want:  "1770",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay16Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay16Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: " \n\t\r\n ",
		},
		{
			name:  "malformed prefix",
			input: "Pipe AA has flow rate=0; tunnel leads to valve BB",
		},
		{
			name:  "non-integer flow rate",
			input: "Valve AA has flow rate=abc; tunnel leads to valve AA",
		},
		{
			name:  "negative flow rate",
			input: "Valve AA has flow rate=-5; tunnel leads to valve AA",
		},
		{
			name:  "malformed tunnel clause",
			input: "Valve AA has flow rate=0; leads to BB",
		},
		{
			name: "duplicate valve name",
			input: strings.Join([]string{
				"Valve AA has flow rate=0; tunnel leads to valve BB",
				"Valve AA has flow rate=5; tunnel leads to valve BB",
				"Valve BB has flow rate=10; tunnel leads to valve AA",
			}, "\n"),
		},
		{
			name:  "unknown neighbor valve",
			input: "Valve AA has flow rate=0; tunnel leads to valve ZZ",
		},
		{
			name: "missing start valve AA",
			input: strings.Join([]string{
				"Valve BB has flow rate=10; tunnel leads to valve CC",
				"Valve CC has flow rate=20; tunnel leads to valve BB",
			}, "\n"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay16Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay16Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay16Part1(ctx, day16SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay16Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 16, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 16, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16Part2Sample(t *testing.T) {
	got, err := solveDay16Part2(context.Background(), day16SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1707" {
		t.Fatalf("got %q, want %q", got, "1707")
	}
}

func TestDay16Part2EdgeCases(t *testing.T) {
	makeChain := func(dist int) string {
		lines := make([]string, 0, dist+1)
		lines = append(lines, "Valve AA has flow rate=0; tunnel leads to valve V01")
		for i := 1; i < dist; i++ {
			prev := "AA"
			if i > 1 {
				prev = fmt.Sprintf("V%02d", i-1)
			}
			next := fmt.Sprintf("V%02d", i+1)
			lines = append(lines, fmt.Sprintf("Valve V%02d has flow rate=0; tunnels lead to valves %s, %s", i, prev, next))
		}
		prev := fmt.Sprintf("V%02d", dist-1)
		lines = append(lines, fmt.Sprintf("Valve V%02d has flow rate=100; tunnel leads to valve %s", dist, prev))
		return strings.Join(lines, "\n")
	}

	starLines := make([]string, 0, 16)
	starNeighbors := make([]string, 0, 15)
	for i := 1; i <= 15; i++ {
		name := fmt.Sprintf("V%02d", i)
		starNeighbors = append(starNeighbors, name)
	}
	starLines = append(starLines, fmt.Sprintf("Valve AA has flow rate=0; tunnels lead to valves %s", strings.Join(starNeighbors, ", ")))
	for i := 1; i <= 15; i++ {
		starLines = append(starLines, fmt.Sprintf("Valve V%02d has flow rate=%d; tunnel leads to valve AA", i, i))
	}

	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "CRLF line endings and blank lines",
			input: "\r\n" + strings.ReplaceAll(day16SampleInput, "\n", "\r\n\r\n") + "\r\n",
			want:  "1707",
		},
		{
			name: "all flow rates zero",
			input: strings.Join([]string{
				"Valve AA has flow rate=0; tunnel leads to valve BB",
				"Valve BB has flow rate=0; tunnel leads to valve AA",
			}, "\n"),
			want: "0",
		},
		{
			name: "positive-flow valve unreachable from AA",
			input: strings.Join([]string{
				"Valve AA has flow rate=0; tunnel leads to valve BB",
				"Valve BB has flow rate=0; tunnel leads to valve AA",
				"Valve CC has flow rate=50; tunnel leads to valve DD",
				"Valve DD has flow rate=40; tunnel leads to valve CC",
			}, "\n"),
			want: "0",
		},
		{
			name: "single reachable positive-flow valve",
			input: strings.Join([]string{
				"Valve AA has flow rate=0; tunnel leads to valve BB",
				"Valve BB has flow rate=5; tunnel leads to valve AA",
			}, "\n"),
			want: "120",
		},
		{
			name: "start valve AA has positive flow rate",
			input: strings.Join([]string{
				"Valve AA has flow rate=10; tunnel leads to valve BB",
				"Valve BB has flow rate=10; tunnel leads to valve AA",
			}, "\n"),
			want: "490",
		},
		{
			name: "symmetric two-branch graph",
			input: strings.Join([]string{
				"Valve AA has flow rate=0; tunnels lead to valves BB, CC",
				"Valve BB has flow rate=10; tunnel leads to valve AA",
				"Valve CC has flow rate=10; tunnel leads to valve AA",
			}, "\n"),
			want: "480",
		},
		{
			name:  "valve at distance 25 yields zero remaining pressure",
			input: makeChain(25),
			want:  "0",
		},
		{
			name:  "valve at distance 24 yields 1 minute of pressure",
			input: makeChain(24),
			want:  "100",
		},
		{
			name:  "larger 15-valve positive-flow star graph",
			input: strings.Join(starLines, "\n"),
			want:  "2124",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay16Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay16Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: " \n\t\r\n ",
		},
		{
			name:  "malformed prefix",
			input: "Pipe AA has flow rate=0; tunnel leads to valve BB",
		},
		{
			name:  "non-integer flow rate",
			input: "Valve AA has flow rate=abc; tunnel leads to valve AA",
		},
		{
			name:  "negative flow rate",
			input: "Valve AA has flow rate=-5; tunnel leads to valve AA",
		},
		{
			name:  "malformed tunnel clause",
			input: "Valve AA has flow rate=0; leads to BB",
		},
		{
			name: "duplicate valve name",
			input: strings.Join([]string{
				"Valve AA has flow rate=0; tunnel leads to valve BB",
				"Valve AA has flow rate=5; tunnel leads to valve BB",
				"Valve BB has flow rate=10; tunnel leads to valve AA",
			}, "\n"),
		},
		{
			name:  "unknown neighbor valve",
			input: "Valve AA has flow rate=0; tunnel leads to valve ZZ",
		},
		{
			name: "missing start valve AA",
			input: strings.Join([]string{
				"Valve BB has flow rate=10; tunnel leads to valve CC",
				"Valve CC has flow rate=20; tunnel leads to valve BB",
			}, "\n"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay16Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay16Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay16Part2(ctx, day16SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
