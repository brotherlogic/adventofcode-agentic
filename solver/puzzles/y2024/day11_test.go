package y2024

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func simulateDay11Blinks(stones []uint64, blinks int) []uint64 {
	cur := slices.Clone(stones)
	for b := 0; b < blinks; b++ {
		next := make([]uint64, 0, len(cur)*2)
		for _, s := range cur {
			if s == 0 {
				next = append(next, 1)
				continue
			}
			if left, right, ok := splitEvenDigits(s); ok {
				next = append(next, left, right)
				continue
			}
			next = append(next, s*2024)
		}
		cur = next
	}
	return cur
}

func TestDay11Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 11, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 11, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part1SimulationAndCrossCheck(t *testing.T) {
	gotFive := simulateDay11Blinks([]uint64{0, 1, 10, 99, 999}, 1)
	wantFive := []uint64{1, 2024, 1, 0, 9, 9, 2021976}
	if !slices.Equal(gotFive, wantFive) {
		t.Fatalf("after 1 blink of [0 1 10 99 999]: got %v, want %v", gotFive, wantFive)
	}

	blinkExpectations := []struct {
		blinks int
		want   []uint64
	}{
		{blinks: 1, want: []uint64{253000, 1, 7}},
		{blinks: 2, want: []uint64{253, 0, 2024, 14168}},
		{blinks: 3, want: []uint64{512072, 1, 20, 24, 28676032}},
		{blinks: 4, want: []uint64{512, 72, 2024, 2, 0, 2, 4, 2867, 6032}},
		{blinks: 5, want: []uint64{1036288, 7, 2, 20, 24, 4048, 1, 4048, 8096, 28, 67, 60, 32}},
		{blinks: 6, want: []uint64{2097446912, 14168, 4048, 2, 0, 2, 4, 40, 48, 2024, 40, 48, 80, 96, 2, 8, 6, 7, 6, 0, 3, 2}},
	}
	for _, tc := range blinkExpectations {
		got := simulateDay11Blinks([]uint64{125, 17}, tc.blinks)
		if !slices.Equal(got, tc.want) {
			t.Fatalf("after %d blinks of [125 17]: got %v, want %v", tc.blinks, got, tc.want)
		}
	}

	crossCheckInputs := [][]uint64{
		{125, 17},
		{0, 1, 10, 99, 999},
		{0, 0, 1000, 1000},
		{100000, 253000, 9},
	}
	for _, stones := range crossCheckInputs {
		for blinks := 0; blinks <= 10; blinks++ {
			want := uint64(len(simulateDay11Blinks(stones, blinks)))
			got, err := countDay11Stones(context.Background(), stones, blinks)
			if err != nil {
				t.Fatalf("countDay11Stones(%v, %d) unexpected error: %v", stones, blinks, err)
			}
			if got != want {
				t.Fatalf("countDay11Stones(%v, %d) = %d, want %d", stones, blinks, got, want)
			}
		}
	}
}

func TestDay11Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 11, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_example",
			input: "125 17",
			want:  "55312",
		},
		{
			name:  "whitespace_and_newlines",
			input: "  125\r\n\t17  \n",
			want:  "55312",
		},
		{
			name:  "duplicate_stones",
			input: "125 17 125 17",
			want:  "110624",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "  \t\r\n ",
			want:  "0",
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

	t.Run("zero_stone", func(t *testing.T) {
		got, err := fn(context.Background(), "0")
		if err != nil {
			t.Fatalf("unexpected error for \"0\": %v", err)
		}
		wantCount, err := countDay11Stones(context.Background(), []uint64{0}, 25)
		if err != nil {
			t.Fatalf("countDay11Stones error: %v", err)
		}
		if got != strconv.FormatUint(wantCount, 10) {
			t.Fatalf("got %q, want %q", got, strconv.FormatUint(wantCount, 10))
		}
	})

	t.Run("linearity_of_stones", func(t *testing.T) {
		c125, err := countDay11Stones(context.Background(), []uint64{125}, 25)
		if err != nil {
			t.Fatalf("countDay11Stones(125) error: %v", err)
		}
		c17, err := countDay11Stones(context.Background(), []uint64{17}, 25)
		if err != nil {
			t.Fatalf("countDay11Stones(17) error: %v", err)
		}
		if c125+c17 != 55312 {
			t.Fatalf("got %d + %d = %d, want 55312", c125, c17, c125+c17)
		}
	})
}

func TestDay11Part1InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "negative_number",
			input: "-1",
		},
		{
			name:  "plus_sign",
			input: "+1",
		},
		{
			name:  "alpha_token",
			input: "125 abc",
		},
		{
			name:  "decimal_number",
			input: "12.5",
		},
		{
			name:  "uint64_overflow",
			input: "999999999999999999999999999999",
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

func TestDay11Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay11Part1(ctx, "125 17")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

type day11MemoKey struct {
	stone  uint64
	blinks int
}

func memoCountDay11Stone(stone uint64, blinks int, memo map[day11MemoKey]uint64) uint64 {
	if blinks == 0 {
		return 1
	}
	key := day11MemoKey{stone: stone, blinks: blinks}
	if v, ok := memo[key]; ok {
		return v
	}

	var res uint64
	if stone == 0 {
		res = memoCountDay11Stone(1, blinks-1, memo)
	} else {
		s := strconv.FormatUint(stone, 10)
		if len(s)%2 == 0 {
			mid := len(s) / 2
			left, err := strconv.ParseUint(s[:mid], 10, 64)
			if err != nil {
				panic(err)
			}
			right, err := strconv.ParseUint(s[mid:], 10, 64)
			if err != nil {
				panic(err)
			}
			res = memoCountDay11Stone(left, blinks-1, memo) + memoCountDay11Stone(right, blinks-1, memo)
		} else {
			res = memoCountDay11Stone(stone*2024, blinks-1, memo)
		}
	}

	memo[key] = res
	return res
}

func memoCountDay11Stones(stones []uint64, blinks int) uint64 {
	memo := make(map[day11MemoKey]uint64)
	var total uint64
	for _, s := range stones {
		total += memoCountDay11Stone(s, blinks, memo)
	}
	return total
}

func TestDay11Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 11, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 11, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part2MemoCrossCheck(t *testing.T) {
	inputs := [][]uint64{
		{125, 17},
		{0},
		{1},
		{0, 1, 10, 99, 999},
		{100000, 253000, 9},
	}
	blinkCounts := []int{0, 1, 6, 25, 50, 75}

	for _, stones := range inputs {
		for _, blinks := range blinkCounts {
			want := memoCountDay11Stones(stones, blinks)
			got, err := countDay11Stones(context.Background(), stones, blinks)
			if err != nil {
				t.Fatalf("countDay11Stones(%v, %d) unexpected error: %v", stones, blinks, err)
			}
			if got != want {
				t.Fatalf("countDay11Stones(%v, %d) = %d, want %d", stones, blinks, got, want)
			}
		}
	}
}

func TestDay11Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 11, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_example",
			input: "125 17",
			want:  "65601038650482",
		},
		{
			name:  "whitespace_and_newlines",
			input: "  125\r\n\t17  \n",
			want:  "65601038650482",
		},
		{
			name:  "duplicate_stones",
			input: "125 17 125 17",
			want:  "131202077300964",
		},
		{
			name:  "zero_stone",
			input: "0",
			want:  "22938365706844",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "  \t\r\n ",
			want:  "0",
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

	t.Run("linearity_of_stones", func(t *testing.T) {
		c125, err := countDay11Stones(context.Background(), []uint64{125}, 75)
		if err != nil {
			t.Fatalf("countDay11Stones(125) error: %v", err)
		}
		c17, err := countDay11Stones(context.Background(), []uint64{17}, 75)
		if err != nil {
			t.Fatalf("countDay11Stones(17) error: %v", err)
		}
		if c125 != 22840618691206 || c17 != 42760419959276 || c125+c17 != 65601038650482 {
			t.Fatalf("got %d + %d = %d, want 22840618691206 + 42760419959276 = 65601038650482", c125, c17, c125+c17)
		}
	})
}

func TestDay11Part2InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "negative_number",
			input: "-1",
		},
		{
			name:  "plus_sign",
			input: "+1",
		},
		{
			name:  "alpha_token",
			input: "125 abc",
		},
		{
			name:  "decimal_number",
			input: "12.5",
		},
		{
			name:  "uint64_overflow",
			input: "999999999999999999999999999999",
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

func TestDay11Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay11Part2(ctx, "125 17")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
