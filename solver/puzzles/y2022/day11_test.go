package y2022

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day11SampleInput = `Monkey 0:
  Starting items: 79, 98
  Operation: new = old * 19
  Test: divisible by 23
    If true: throw to monkey 2
    If false: throw to monkey 3

Monkey 1:
  Starting items: 54, 65, 75, 74
  Operation: new = old + 6
  Test: divisible by 19
    If true: throw to monkey 2
    If false: throw to monkey 0

Monkey 2:
  Starting items: 79, 60, 97
  Operation: new = old * old
  Test: divisible by 13
    If true: throw to monkey 1
    If false: throw to monkey 3

Monkey 3:
  Starting items: 74
  Operation: new = old + 3
  Test: divisible by 17
    If true: throw to monkey 0
    If false: throw to monkey 1`

func TestDay11Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 11, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 11, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part1Sample(t *testing.T) {
	got, err := solveDay11Part1(context.Background(), day11SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10605" {
		t.Fatalf("got %q, want %q", got, "10605")
	}
}

func TestDay11Part1RoundSnapshots(t *testing.T) {
	t.Run("after 1 round", func(t *testing.T) {
		monkeys, err := parseDay11Monkeys(context.Background(), day11SampleInput)
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		if _, err := simulateDay11(context.Background(), monkeys, 1, 3); err != nil {
			t.Fatalf("simulate error: %v", err)
		}

		wantItems := [][]int64{
			{20, 23, 27, 26},
			{2080, 25, 167, 207, 401, 1046},
			{},
			{},
		}
		for i, want := range wantItems {
			if !slices.Equal(monkeys[i].items, want) {
				t.Fatalf("monkey %d items = %v, want %v", i, monkeys[i].items, want)
			}
		}
	})

	t.Run("after 20 rounds", func(t *testing.T) {
		monkeys, err := parseDay11Monkeys(context.Background(), day11SampleInput)
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		mb, err := simulateDay11(context.Background(), monkeys, 20, 3)
		if err != nil {
			t.Fatalf("simulate error: %v", err)
		}
		if mb != 10605 {
			t.Fatalf("monkey business = %d, want 10605", mb)
		}

		wantItems := [][]int64{
			{10, 12, 14, 26, 34},
			{245, 93, 53, 199, 115},
			{},
			{},
		}
		wantInspections := []int64{101, 95, 7, 105}
		for i := range monkeys {
			if !slices.Equal(monkeys[i].items, wantItems[i]) {
				t.Fatalf("monkey %d items = %v, want %v", i, monkeys[i].items, wantItems[i])
			}
			if monkeys[i].inspections != wantInspections[i] {
				t.Fatalf("monkey %d inspections = %d, want %d", i, monkeys[i].inspections, wantInspections[i])
			}
		}
	})
}

func TestDay11Part1EdgeCases(t *testing.T) {
	t.Run("CRLF and extra blank lines", func(t *testing.T) {
		crlf := "\r\n" + strings.ReplaceAll(day11SampleInput, "\n", "\r\n") + "\r\n\r\n"
		crlf = strings.Replace(crlf, "\r\n\r\nMonkey 1:", "\r\n\r\n\r\nMonkey 1:", 1)
		got, err := solveDay11Part1(context.Background(), crlf)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10605" {
			t.Fatalf("got %q, want %q", got, "10605")
		}
	})

	t.Run("empty starting items and reversed/doubled operations", func(t *testing.T) {
		input := `Monkey 0:
  Starting items:
  Operation: new = 5 + old
  Test: divisible by 2
    If true: throw to monkey 1
    If false: throw to monkey 1

Monkey 1:
  Starting items: 10
  Operation: new = old + old
  Test: divisible by 3
    If true: throw to monkey 0
    If false: throw to monkey 0

Monkey 2:
  Starting items: 3
  Operation: new = 4 * old
  Test: divisible by 5
    If true: throw to monkey 0
    If false: throw to monkey 1`

		got, err := solveDay11Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == "" {
			t.Fatalf("expected non-empty result")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay11Part1(ctx, day11SampleInput)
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
			name: "fewer than 2 monkeys",
			input: `Monkey 0:
  Starting items: 10
  Operation: new = old + 1
  Test: divisible by 2
    If true: throw to monkey 0
    If false: throw to monkey 0`,
		},
		{
			name: "non-sequential monkey ID",
			input: `Monkey 0:
  Starting items: 10
  Operation: new = old + 1
  Test: divisible by 2
    If true: throw to monkey 1
    If false: throw to monkey 1

Monkey 2:
  Starting items: 20
  Operation: new = old + 2
  Test: divisible by 3
    If true: throw to monkey 0
    If false: throw to monkey 0`,
		},
		{
			name: "invalid operator",
			input: `Monkey 0:
  Starting items: 10
  Operation: new = old - 1
  Test: divisible by 2
    If true: throw to monkey 1
    If false: throw to monkey 1

Monkey 1:
  Starting items: 20
  Operation: new = old + 2
  Test: divisible by 3
    If true: throw to monkey 0
    If false: throw to monkey 0`,
		},
		{
			name: "zero divisor",
			input: `Monkey 0:
  Starting items: 10
  Operation: new = old + 1
  Test: divisible by 0
    If true: throw to monkey 1
    If false: throw to monkey 1

Monkey 1:
  Starting items: 20
  Operation: new = old + 2
  Test: divisible by 3
    If true: throw to monkey 0
    If false: throw to monkey 0`,
		},
		{
			name: "negative divisor",
			input: `Monkey 0:
  Starting items: 10
  Operation: new = old + 1
  Test: divisible by -5
    If true: throw to monkey 1
    If false: throw to monkey 1

Monkey 1:
  Starting items: 20
  Operation: new = old + 2
  Test: divisible by 3
    If true: throw to monkey 0
    If false: throw to monkey 0`,
		},
		{
			name: "out-of-range throw target",
			input: `Monkey 0:
  Starting items: 10
  Operation: new = old + 1
  Test: divisible by 2
    If true: throw to monkey 5
    If false: throw to monkey 1

Monkey 1:
  Starting items: 20
  Operation: new = old + 2
  Test: divisible by 3
    If true: throw to monkey 0
    If false: throw to monkey 0`,
		},
		{
			name: "malformed block missing lines",
			input: `Monkey 0:
  Starting items: 10
  Operation: new = old + 1

Monkey 1:
  Starting items: 20
  Operation: new = old + 2
  Test: divisible by 3
    If true: throw to monkey 0
    If false: throw to monkey 0`,
		},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay11Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay11Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 11, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 11, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part2Sample(t *testing.T) {
	got, err := solveDay11Part2(context.Background(), day11SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2713310158" {
		t.Fatalf("got %q, want %q", got, "2713310158")
	}
}

func TestDay11Part2RoundSnapshots(t *testing.T) {
	cases := []struct {
		rounds          int
		wantInspections []int64
		wantMB          int64
	}{
		{rounds: 1, wantInspections: []int64{2, 4, 3, 6}, wantMB: 24},
		{rounds: 20, wantInspections: []int64{99, 97, 8, 103}, wantMB: 10197},
		{rounds: 1000, wantInspections: []int64{5204, 4792, 199, 5192}, wantMB: 27019168},
		{rounds: 10000, wantInspections: []int64{52166, 47830, 1938, 52013}, wantMB: 2713310158},
	}

	for _, tc := range cases {
		monkeys, err := parseDay11Monkeys(context.Background(), day11SampleInput)
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		mod, err := day11CommonModulus(monkeys)
		if err != nil {
			t.Fatalf("common modulus error: %v", err)
		}
		mb, err := simulateDay11WithMod(context.Background(), monkeys, tc.rounds, 1, mod)
		if err != nil {
			t.Fatalf("simulate(%d) error: %v", tc.rounds, err)
		}
		if mb != tc.wantMB {
			t.Fatalf("after %d rounds: monkey business = %d, want %d", tc.rounds, mb, tc.wantMB)
		}
		for i, want := range tc.wantInspections {
			if monkeys[i].inspections != want {
				t.Fatalf("after %d rounds: monkey %d inspections = %d, want %d", tc.rounds, i, monkeys[i].inspections, want)
			}
		}
	}
}

func TestDay11Part2EdgeCases(t *testing.T) {
	t.Run("CRLF and extra blank lines", func(t *testing.T) {
		crlf := "\r\n" + strings.ReplaceAll(day11SampleInput, "\n", "\r\n") + "\r\n\r\n"
		crlf = strings.Replace(crlf, "\r\n\r\nMonkey 1:", "\r\n\r\n\r\nMonkey 1:", 1)
		got, err := solveDay11Part2(context.Background(), crlf)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2713310158" {
			t.Fatalf("got %q, want %q", got, "2713310158")
		}
	})

	t.Run("non-coprime divisors use LCM", func(t *testing.T) {
		input := `Monkey 0:
  Starting items: 12
  Operation: new = old + 18
  Test: divisible by 6
    If true: throw to monkey 1
    If false: throw to monkey 2

Monkey 1:
  Starting items: 10
  Operation: new = old * 2
  Test: divisible by 10
    If true: throw to monkey 2
    If false: throw to monkey 0

Monkey 2:
  Starting items: 15
  Operation: new = old * old
  Test: divisible by 15
    If true: throw to monkey 0
    If false: throw to monkey 1`

		monkeys, err := parseDay11Monkeys(context.Background(), input)
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		mod, err := day11CommonModulus(monkeys)
		if err != nil {
			t.Fatalf("common modulus error: %v", err)
		}
		if mod != 30 {
			t.Fatalf("common modulus = %d, want 30", mod)
		}
		got, err := solveDay11Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == "" {
			t.Fatalf("expected non-empty result")
		}
	})

	t.Run("large divisors exceeding MaxInt32 avoid squaring overflow", func(t *testing.T) {
		input := `Monkey 0:
  Starting items: 500001500000
  Operation: new = old * old
  Test: divisible by 1000003
    If true: throw to monkey 1
    If false: throw to monkey 2

Monkey 1:
  Starting items:
  Operation: new = old + 1000003
  Test: divisible by 1000033
    If true: throw to monkey 0
    If false: throw to monkey 0

Monkey 2:
  Starting items: 7
  Operation: new = old + 1
  Test: divisible by 2
    If true: throw to monkey 2
    If false: throw to monkey 2`

		monkeys, err := parseDay11Monkeys(context.Background(), input)
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		mod, err := day11CommonModulus(monkeys)
		if err != nil {
			t.Fatalf("common modulus error: %v", err)
		}
		if mod <= math.MaxInt32 {
			t.Fatalf("expected modulus > MaxInt32, got %d", mod)
		}
		got, err := solveDay11Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "100000000" {
			t.Fatalf("got %q, want %q", got, "100000000")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay11Part2(ctx, day11SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})

	t.Run("malformed input", func(t *testing.T) {
		if _, err := solveDay11Part2(context.Background(), "not a monkey spec"); err == nil {
			t.Fatalf("expected error for malformed input, got nil")
		}
	})
}
