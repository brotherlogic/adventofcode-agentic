package y2016

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay11Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 11, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 11, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part1ExamplesAndEdges(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "spec_sample",
			input: "The first floor contains a hydrogen-compatible microchip and a lithium-compatible microchip.\n" +
				"The second floor contains a hydrogen generator.\n" +
				"The third floor contains a lithium generator.\n" +
				"The fourth floor contains nothing relevant.\n",
			want: "11",
		},
		{
			name: "already_on_fourth_floor",
			input: "The first floor contains nothing relevant.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains a hydrogen generator and a hydrogen-compatible microchip.\n",
			want: "0",
		},
		{
			name: "nothing_relevant_all_floors",
			input: "The first floor contains nothing relevant.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
			want: "0",
		},
		{
			name: "single_pair_first_floor",
			input: "The first floor contains a hydrogen generator and a hydrogen-compatible microchip.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
			want: "3",
		},
		{
			name: "two_pairs_first_floor",
			input: "The first floor contains an alpha generator, an alpha-compatible microchip, a beta generator, and a beta-compatible microchip.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
			want: "15",
		},
		{
			name: "no_oxford_comma_crlf_and_reordered_floors",
			input: "\r\n  The fourth floor contains nothing relevant.  \r\n" +
				"\r\n" +
				"  The second floor contains a hydrogen generator.\r\n" +
				"  The first floor contains a hydrogen-compatible microchip, a lithium-compatible microchip and a helium-compatible microchip.\r\n" +
				"  The third floor contains a lithium generator and a helium generator.\r\n",
			want: "19",
		},
		{
			name: "element_name_symmetry_invariance",
			input: "The first floor contains a cobalt-compatible microchip and a strontium-compatible microchip.\n" +
				"The second floor contains a cobalt generator.\n" +
				"The third floor contains a strontium generator.\n" +
				"The fourth floor contains nothing relevant.\n",
			want: "11",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay11Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay11Part1NoOxfordCommaMatchesOrdered(t *testing.T) {
	noOxford := "The fourth floor contains nothing relevant.\n" +
		"The first floor contains an alpha generator, a beta generator and an alpha-compatible microchip.\n" +
		"The third floor contains nothing relevant.\n" +
		"The second floor contains a beta-compatible microchip.\n"
	withOxford := "The first floor contains an alpha generator, an alpha-compatible microchip, and a beta generator.\n" +
		"The second floor contains a beta-compatible microchip.\n" +
		"The third floor contains nothing relevant.\n" +
		"The fourth floor contains nothing relevant.\n"

	got1, err := solveDay11Part1(context.Background(), noOxford)
	if err != nil {
		t.Fatalf("noOxford unexpected error: %v", err)
	}
	got2, err := solveDay11Part1(context.Background(), withOxford)
	if err != nil {
		t.Fatalf("withOxford unexpected error: %v", err)
	}
	if got1 != got2 {
		t.Fatalf("got %q vs %q, want equal", got1, got2)
	}
}

func TestDay11Part1FivePairPerformance(t *testing.T) {
	input := "The first floor contains an alpha generator, an alpha-compatible microchip, a beta generator, and a gamma generator.\n" +
		"The second floor contains a beta-compatible microchip and a gamma-compatible microchip.\n" +
		"The third floor contains a delta generator, a delta-compatible microchip, an epsilon generator, and an epsilon-compatible microchip.\n" +
		"The fourth floor contains nothing relevant.\n"

	start := time.Now()
	got, err := solveDay11Part1(context.Background(), input)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	steps, err := strconv.Atoi(got)
	if err != nil || steps <= 0 {
		t.Fatalf("expected positive integer answer, got %q (err=%v)", got, err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("5-pair solve took too long: %v", elapsed)
	}
}

func TestDay11Part1Errors(t *testing.T) {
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
			input: " \n\t\r\n ",
		},
		{
			name: "missing_floor",
			input: "The first floor contains a hydrogen generator and a hydrogen-compatible microchip.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n",
		},
		{
			name: "duplicate_floor",
			input: "The first floor contains a hydrogen generator.\n" +
				"The first floor contains a hydrogen-compatible microchip.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
		{
			name: "unknown_floor_ordinal",
			input: "The first floor contains nothing relevant.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fifth floor contains nothing relevant.\n",
		},
		{
			name: "malformed_line_prefix",
			input: "Floor 1 has nothing relevant.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
		{
			name: "malformed_item",
			input: "The first floor contains a hydrogen battery.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
		{
			name: "duplicate_generator_for_element",
			input: "The first floor contains a hydrogen generator and a hydrogen-compatible microchip.\n" +
				"The second floor contains a hydrogen generator.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
		{
			name: "duplicate_microchip_for_element",
			input: "The first floor contains a hydrogen generator and a hydrogen-compatible microchip.\n" +
				"The second floor contains a hydrogen-compatible microchip.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
		{
			name: "unmatched_generator",
			input: "The first floor contains a hydrogen generator.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
		{
			name: "unmatched_microchip",
			input: "The first floor contains a hydrogen-compatible microchip.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
		{
			name: "unsafe_initial_state",
			input: "The first floor contains a hydrogen generator and a lithium-compatible microchip.\n" +
				"The second floor contains a hydrogen-compatible microchip and a lithium generator.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
		{
			name: "unsolvable_elevator_stranded_on_empty_floor1",
			input: "The first floor contains nothing relevant.\n" +
				"The second floor contains a hydrogen generator and a hydrogen-compatible microchip.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay11Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay11Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	sample := "The first floor contains a hydrogen-compatible microchip and a lithium-compatible microchip.\n" +
		"The second floor contains a hydrogen generator.\n" +
		"The third floor contains a lithium generator.\n" +
		"The fourth floor contains nothing relevant.\n"
	_, err := solveDay11Part1(ctx, sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay11Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 11, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 11, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part2ExamplesAndEdges(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		explicitPart1  string
		expectedStatic string
	}{
		{
			name: "nothing_relevant_all_floors",
			input: "The first floor contains nothing relevant.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
			explicitPart1: "The first floor contains an elerium generator, an elerium-compatible microchip, a dilithium generator, and a dilithium-compatible microchip.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
			expectedStatic: "15",
		},
		{
			name: "single_pair_first_floor",
			input: "The first floor contains a hydrogen generator and a hydrogen-compatible microchip.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
			explicitPart1: "The first floor contains a hydrogen generator, a hydrogen-compatible microchip, an elerium generator, an elerium-compatible microchip, a dilithium generator, and a dilithium-compatible microchip.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
			expectedStatic: "27",
		},
		{
			name: "already_on_fourth_floor",
			input: "The first floor contains nothing relevant.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains a hydrogen generator and a hydrogen-compatible microchip.\n",
			explicitPart1: "The first floor contains an elerium generator, an elerium-compatible microchip, a dilithium generator, and a dilithium-compatible microchip.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains a hydrogen generator and a hydrogen-compatible microchip.\n",
			expectedStatic: "15",
		},
		{
			name: "no_oxford_comma_crlf_and_reordered_floors",
			input: "\r\n  The fourth floor contains nothing relevant.  \r\n" +
				"\r\n" +
				"  The second floor contains a hydrogen-compatible microchip.\r\n" +
				"  The first floor contains a hydrogen generator, a lithium generator and a lithium-compatible microchip.\r\n" +
				"  The third floor contains nothing relevant.\r\n",
			explicitPart1: "The first floor contains a hydrogen generator, a lithium generator, a lithium-compatible microchip, an elerium generator, an elerium-compatible microchip, a dilithium generator and a dilithium-compatible microchip.\n" +
				"The second floor contains a hydrogen-compatible microchip.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
			expectedStatic: "37",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay11Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			wantFromPart1, err := solveDay11Part1(context.Background(), tc.explicitPart1)
			if err != nil {
				t.Fatalf("explicit Part 1 error: %v", err)
			}
			if got != wantFromPart1 {
				t.Fatalf("solveDay11Part2 got %q, Part 1 equivalent got %q", got, wantFromPart1)
			}
			if got != tc.expectedStatic {
				t.Fatalf("got %q, want %q", got, tc.expectedStatic)
			}
		})
	}
}

func TestDay11Part2SevenPairPerformance(t *testing.T) {
	input := "The first floor contains an alpha generator, an alpha-compatible microchip, a beta generator, and a gamma generator.\n" +
		"The second floor contains a beta-compatible microchip and a gamma-compatible microchip.\n" +
		"The third floor contains a delta generator, a delta-compatible microchip, an epsilon generator, and an epsilon-compatible microchip.\n" +
		"The fourth floor contains nothing relevant.\n"

	explicitPart1 := "The first floor contains an alpha generator, an alpha-compatible microchip, a beta generator, a gamma generator, an elerium generator, an elerium-compatible microchip, a dilithium generator, and a dilithium-compatible microchip.\n" +
		"The second floor contains a beta-compatible microchip and a gamma-compatible microchip.\n" +
		"The third floor contains a delta generator, a delta-compatible microchip, an epsilon generator, and an epsilon-compatible microchip.\n" +
		"The fourth floor contains nothing relevant.\n"

	start := time.Now()
	got, err := solveDay11Part2(context.Background(), input)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	steps, err := strconv.Atoi(got)
	if err != nil || steps <= 0 {
		t.Fatalf("expected positive integer answer, got %q (err=%v)", got, err)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("7-pair solve took too long: %v", elapsed)
	}

	wantFromPart1, err := solveDay11Part1(context.Background(), explicitPart1)
	if err != nil {
		t.Fatalf("explicit Part 1 error: %v", err)
	}
	if got != wantFromPart1 {
		t.Fatalf("solveDay11Part2 got %q, Part 1 equivalent got %q", got, wantFromPart1)
	}
}

func TestDay11Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "",
		},
		{
			name: "missing_floor",
			input: "The first floor contains a hydrogen generator and a hydrogen-compatible microchip.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n",
		},
		{
			name: "malformed_item",
			input: "The first floor contains a hydrogen battery.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
		{
			name: "unmatched_generator",
			input: "The first floor contains a hydrogen generator.\n" +
				"The second floor contains nothing relevant.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
		{
			name: "unsafe_initial_state",
			input: "The first floor contains a hydrogen generator and a lithium-compatible microchip.\n" +
				"The second floor contains a hydrogen-compatible microchip and a lithium generator.\n" +
				"The third floor contains nothing relevant.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
		{
			name: "part1_sample_becomes_unsafe_on_floor1",
			input: "The first floor contains a hydrogen-compatible microchip and a lithium-compatible microchip.\n" +
				"The second floor contains a hydrogen generator.\n" +
				"The third floor contains a lithium generator.\n" +
				"The fourth floor contains nothing relevant.\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay11Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay11Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	sample := "The first floor contains nothing relevant.\n" +
		"The second floor contains nothing relevant.\n" +
		"The third floor contains nothing relevant.\n" +
		"The fourth floor contains nothing relevant.\n"
	_, err := solveDay11Part2(ctx, sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
