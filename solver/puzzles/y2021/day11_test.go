package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day11SampleInput = `5483143223
2745854711
5264556173
6141336146
6357385478
4167524645
2176841721
6882881134
4846848554
5283751526
`

const day11SmallSampleInput = `11111
19991
19191
19991
11111
`

func day11FormatGrid(grid [][]uint8) string {
	var sb strings.Builder
	for _, row := range grid {
		for _, v := range row {
			sb.WriteByte('0' + v)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func TestDay11Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 11, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 11, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11SimulateStepsExamples(t *testing.T) {
	ctx := context.Background()

	smallGrid, err := parseDay11Grid(ctx, day11SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	flashes, err := day11SimulateSteps(ctx, smallGrid, 1)
	if err != nil {
		t.Fatalf("unexpected step 1 error: %v", err)
	}
	if flashes != 9 {
		t.Fatalf("after 1 step: got %d flashes, want 9", flashes)
	}
	wantStep1 := "34543\n40004\n50005\n40004\n34543\n"
	if got := day11FormatGrid(smallGrid); got != wantStep1 {
		t.Fatalf("after 1 step: got grid:\n%s\nwant:\n%s", got, wantStep1)
	}

	flashes, err = day11SimulateSteps(ctx, smallGrid, 1)
	if err != nil {
		t.Fatalf("unexpected step 2 error: %v", err)
	}
	if flashes != 0 {
		t.Fatalf("after 2 steps: got %d flashes, want 0", flashes)
	}
	wantStep2 := "45654\n51115\n61116\n51115\n45654\n"
	if got := day11FormatGrid(smallGrid); got != wantStep2 {
		t.Fatalf("after 2 steps: got grid:\n%s\nwant:\n%s", got, wantStep2)
	}

	sampleGrid, err := parseDay11Grid(ctx, day11SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	flashes, err = day11SimulateSteps(ctx, sampleGrid, 10)
	if err != nil {
		t.Fatalf("unexpected 10 steps error: %v", err)
	}
	if flashes != 204 {
		t.Fatalf("after 10 steps: got %d flashes, want 204", flashes)
	}

	diagGrid, err := parseDay11Grid(ctx, "900\n080\n008\n")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	flashes, err = day11SimulateSteps(ctx, diagGrid, 1)
	if err != nil {
		t.Fatalf("unexpected diag step error: %v", err)
	}
	if flashes != 3 {
		t.Fatalf("diagonal chain: got %d flashes, want 3", flashes)
	}
}

func TestDay11Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 11, 1) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day11SampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day11SampleInput,
			want:  "1656",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "1656",
		},
		{
			name:  "single_cell_0",
			input: "0\n",
			want:  "10",
		},
		{
			name:  "single_cell_9",
			input: "9\n",
			want:  "10",
		},
		{
			name:  "two_by_two_all_9",
			input: "99\n99\n",
			want:  "40",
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

func TestDay11Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 11, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "jagged_rows", input: "123\n12\n"},
		{name: "invalid_letter", input: "12a\n345\n"},
		{name: "space_inside_line", input: "12 3\n4567\n"},
		{name: "negative_sign", input: "-12\n345\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay11Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 11, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day11SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay11Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 11, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 11, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 11, 2) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day11SampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day11SampleInput,
			want:  "195",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "195",
		},
		{
			name:  "single_cell_0",
			input: "0\n",
			want:  "10",
		},
		{
			name:  "single_cell_9",
			input: "9\n",
			want:  "1",
		},
		{
			name:  "two_by_two_all_9",
			input: "99\n99\n",
			want:  "1",
		},
		{
			name:  "two_by_two_cascade",
			input: "98\n88\n",
			want:  "1",
		},
		{
			name:  "two_by_two_all_0",
			input: "00\n00\n",
			want:  "10",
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

func TestDay11Part2SynchronizedGridState(t *testing.T) {
	ctx := context.Background()

	grid, err := parseDay11Grid(ctx, day11SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	if _, err := day11SimulateSteps(ctx, grid, 193); err != nil {
		t.Fatalf("unexpected error simulating 193 steps: %v", err)
	}
	wantStep193 := "5877777777\n8877777777\n" + strings.Repeat("7777777777\n", 8)
	if got := day11FormatGrid(grid); got != wantStep193 {
		t.Fatalf("after 193 steps: got grid:\n%s\nwant:\n%s", got, wantStep193)
	}

	if _, err := day11SimulateSteps(ctx, grid, 1); err != nil {
		t.Fatalf("unexpected error simulating step 194: %v", err)
	}
	wantStep194 := "6988888888\n9988888888\n" + strings.Repeat("8888888888\n", 8)
	if got := day11FormatGrid(grid); got != wantStep194 {
		t.Fatalf("after 194 steps: got grid:\n%s\nwant:\n%s", got, wantStep194)
	}

	flashes, err := day11SimulateSteps(ctx, grid, 1)
	if err != nil {
		t.Fatalf("unexpected error simulating step 195: %v", err)
	}
	if flashes != 100 {
		t.Fatalf("step 195 flashes: got %d, want 100", flashes)
	}
	wantStep195 := strings.Repeat("0000000000\n", 10)
	if got := day11FormatGrid(grid); got != wantStep195 {
		t.Fatalf("after 195 steps: got grid:\n%s\nwant:\n%s", got, wantStep195)
	}
}

func TestDay11Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 11, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "jagged_rows", input: "123\n12\n"},
		{name: "invalid_letter", input: "12a\n345\n"},
		{name: "space_inside_line", input: "12 3\n4567\n"},
		{name: "negative_sign", input: "-12\n345\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay11Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 11, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day11SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
