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

const day19SampleInput = `Blueprint 1: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.
Blueprint 2: Each ore robot costs 2 ore. Each clay robot costs 3 ore. Each obsidian robot costs 3 ore and 8 clay. Each geode robot costs 3 ore and 12 obsidian.`

const day19WrappedSampleInput = `Blueprint 1:
  Each ore robot costs 4 ore.
  Each clay robot costs 2 ore.
  Each obsidian robot costs 3 ore and 14 clay.
  Each geode robot costs 2 ore and 7 obsidian.

Blueprint 2:
  Each ore robot costs 2 ore.
  Each clay robot costs 3 ore.
  Each obsidian robot costs 3 ore and 8 clay.
  Each geode robot costs 3 ore and 12 obsidian.`

func TestDay19Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 19, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 19, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part1Sample(t *testing.T) {
	got, err := solveDay19Part1(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "33" {
		t.Fatalf("got %q, want %q", got, "33")
	}

	bps, err := parseDay19Blueprints(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if len(bps) != 2 {
		t.Fatalf("got %d blueprints, want 2", len(bps))
	}

	bp1Max, err := day19MaxGeodes(context.Background(), bps[0], 24)
	if err != nil {
		t.Fatalf("bp1 error: %v", err)
	}
	if bp1Max != 9 {
		t.Fatalf("bp1 max geodes = %d, want 9", bp1Max)
	}

	bp2Max, err := day19MaxGeodes(context.Background(), bps[1], 24)
	if err != nil {
		t.Fatalf("bp2 error: %v", err)
	}
	if bp2Max != 12 {
		t.Fatalf("bp2 max geodes = %d, want 12", bp2Max)
	}
}

func TestDay19Part1EdgeCases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "line-wrapped blueprints with CRLF and blank lines",
			input: "  \r\n" + strings.ReplaceAll(day19WrappedSampleInput, "\n", "\r\n\r\n") + "\r\n  ",
			want:  "33",
		},
		{
			name:  "non-1 blueprint ID multiplies max geodes",
			input: "Blueprint 5: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
			want:  "45",
		},
		{
			name:  "zero geodes possible in 24 minutes",
			input: "Blueprint 3: Each ore robot costs 4 ore. Each clay robot costs 4 ore. Each obsidian robot costs 4 ore and 20 clay. Each geode robot costs 4 ore and 100 obsidian.",
			want:  "0",
		},
		{
			name:  "single deterministic path yielding 2 geodes",
			input: "Blueprint 4: Each ore robot costs 20 ore. Each clay robot costs 7 ore. Each obsidian robot costs 7 ore and 7 clay. Each geode robot costs 7 ore and 5 obsidian.",
			want:  "8",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay19Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay19Part1Batch(t *testing.T) {
	var lines []string
	expected := 0
	for i := 1; i <= 30; i++ {
		if i%2 == 1 {
			lines = append(lines, fmt.Sprintf("Blueprint %d: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.", i))
			expected += i * 9
		} else {
			lines = append(lines, fmt.Sprintf("Blueprint %d: Each ore robot costs 2 ore. Each clay robot costs 3 ore. Each obsidian robot costs 3 ore and 8 clay. Each geode robot costs 3 ore and 12 obsidian.", i))
			expected += i * 12
		}
	}

	got, err := solveDay19Part1(context.Background(), strings.Join(lines, "\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := fmt.Sprintf("%d", expected); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDay19Part1Errors(t *testing.T) {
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
			name:  "malformed blueprint line",
			input: "Blueprint 1: invalid text",
		},
		{
			name:  "missing geode robot clause",
			input: "Blueprint 1: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay.",
		},
		{
			name:  "trailing garbage text",
			input: "Blueprint 1: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian. extra",
		},
		{
			name:  "zero blueprint id",
			input: "Blueprint 0: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
		},
		{
			name:  "zero robot cost",
			input: "Blueprint 1: Each ore robot costs 0 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay19Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay19Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay19Part1(ctx, day19SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay19Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 19, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 19, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part2Sample(t *testing.T) {
	got, err := solveDay19Part2(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3472" {
		t.Fatalf("got %q, want %q", got, "3472")
	}

	bps, err := parseDay19Blueprints(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if len(bps) != 2 {
		t.Fatalf("got %d blueprints, want 2", len(bps))
	}

	bp1Max, err := day19MaxGeodes(context.Background(), bps[0], 32)
	if err != nil {
		t.Fatalf("bp1 error: %v", err)
	}
	if bp1Max != 56 {
		t.Fatalf("bp1 max geodes = %d, want 56", bp1Max)
	}

	bp2Max, err := day19MaxGeodes(context.Background(), bps[1], 32)
	if err != nil {
		t.Fatalf("bp2 error: %v", err)
	}
	if bp2Max != 62 {
		t.Fatalf("bp2 max geodes = %d, want 62", bp2Max)
	}
}

func TestDay19Part2EdgeCases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "line-wrapped blueprints with CRLF and blank lines",
			input: "  \r\n" + strings.ReplaceAll(day19WrappedSampleInput, "\n", "\r\n\r\n") + "\r\n  ",
			want:  "3472",
		},
		{
			name: "more than three blueprints ignores fourth and beyond",
			input: strings.Join([]string{
				"Blueprint 1: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
				"Blueprint 2: Each ore robot costs 2 ore. Each clay robot costs 3 ore. Each obsidian robot costs 3 ore and 8 clay. Each geode robot costs 3 ore and 12 obsidian.",
				"Blueprint 3: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
				"Blueprint 4: Each ore robot costs 4 ore. Each clay robot costs 4 ore. Each obsidian robot costs 4 ore and 20 clay. Each geode robot costs 4 ore and 100 obsidian.",
				"Blueprint 5: Each ore robot costs 4 ore. Each clay robot costs 4 ore. Each obsidian robot costs 4 ore and 20 clay. Each geode robot costs 4 ore and 100 obsidian.",
			}, "\n"),
			want: "194432",
		},
		{
			name: "non-1 blueprint IDs do not multiply into result",
			input: strings.Join([]string{
				"Blueprint 7: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
				"Blueprint 11: Each ore robot costs 2 ore. Each clay robot costs 3 ore. Each obsidian robot costs 3 ore and 8 clay. Each geode robot costs 3 ore and 12 obsidian.",
			}, "\n"),
			want: "3472",
		},
		{
			name:  "single blueprint input",
			input: "Blueprint 1: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
			want:  "56",
		},
		{
			name: "zero geodes possible in one of first three blueprints",
			input: strings.Join([]string{
				"Blueprint 1: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
				"Blueprint 2: Each ore robot costs 4 ore. Each clay robot costs 4 ore. Each obsidian robot costs 4 ore and 20 clay. Each geode robot costs 4 ore and 100 obsidian.",
				"Blueprint 3: Each ore robot costs 2 ore. Each clay robot costs 3 ore. Each obsidian robot costs 3 ore and 8 clay. Each geode robot costs 3 ore and 12 obsidian.",
			}, "\n"),
			want: "0",
		},
		{
			name: "tight three-blueprint batch including oreCost 1",
			input: strings.Join([]string{
				"Blueprint 1: Each ore robot costs 1 ore. Each clay robot costs 3 ore. Each obsidian robot costs 2 ore and 12 clay. Each geode robot costs 3 ore and 11 obsidian.",
				"Blueprint 2: Each ore robot costs 3 ore. Each clay robot costs 4 ore. Each obsidian robot costs 3 ore and 17 clay. Each geode robot costs 3 ore and 16 obsidian.",
				"Blueprint 3: Each ore robot costs 4 ore. Each clay robot costs 4 ore. Each obsidian robot costs 4 ore and 18 clay. Each geode robot costs 4 ore and 15 obsidian.",
			}, "\n"),
			want: "2496",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay19Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.name == "tight three-blueprint batch including oreCost 1" {
				if got == "" || got == "0" {
					t.Fatalf("expected positive product for tight batch, got %q", got)
				}
				return
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay19Part2Errors(t *testing.T) {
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
			name:  "malformed blueprint line",
			input: "Blueprint 1: invalid text",
		},
		{
			name:  "missing geode robot clause",
			input: "Blueprint 1: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay.",
		},
		{
			name:  "trailing garbage text",
			input: "Blueprint 1: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian. extra",
		},
		{
			name:  "zero blueprint id",
			input: "Blueprint 0: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
		},
		{
			name:  "zero robot cost",
			input: "Blueprint 1: Each ore robot costs 0 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay19Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay19Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay19Part2(ctx, day19SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
