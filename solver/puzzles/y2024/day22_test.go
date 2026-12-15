package y2024

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day22SampleInput      = "1\n10\n100\n2024\n"
	day22Part2SampleInput = "1\n2\n3\n2024\n"
)

func TestDay22MixAndPrune(t *testing.T) {
	if got := day22Mix(42, 15); got != 37 {
		t.Fatalf("day22Mix(42, 15) = %d, want 37", got)
	}
	if got := day22Prune(100000000); got != 16113920 {
		t.Fatalf("day22Prune(100000000) = %d, want 16113920", got)
	}
}

func TestDay22NextSecretSequenceFrom123(t *testing.T) {
	want := []uint64{
		15887950,
		16495136,
		527345,
		704524,
		1553684,
		12683156,
		11100544,
		12249484,
		7753432,
		5908254,
	}

	secret := uint64(123)
	for i, expected := range want {
		secret = day22NextSecret(secret)
		if secret != expected {
			t.Fatalf("step %d: got %d, want %d", i+1, secret, expected)
		}
	}
}

func TestDay22AdvanceSecret(t *testing.T) {
	cases := []struct {
		name   string
		secret uint64
		steps  int
		want   uint64
	}{
		{name: "zero steps", secret: 123, steps: 0, want: 123},
		{name: "zero fixed point", secret: 0, steps: 2000, want: 0},
		{name: "buyer 1", secret: 1, steps: 2000, want: 8685429},
		{name: "buyer 10", secret: 10, steps: 2000, want: 4700978},
		{name: "buyer 100", secret: 100, steps: 2000, want: 15273692},
		{name: "buyer 2024", secret: 2024, steps: 2000, want: 8667524},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := day22AdvanceSecret(tc.secret, tc.steps); got != tc.want {
				t.Fatalf("day22AdvanceSecret(%d, %d) = %d, want %d", tc.secret, tc.steps, got, tc.want)
			}
		})
	}
}

func TestDay22Part1Sample(t *testing.T) {
	got, err := solveDay22Part1(context.Background(), day22SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "37327623" {
		t.Fatalf("got %q, want %q", got, "37327623")
	}
}

func TestDay22Part1Normalization(t *testing.T) {
	input := "  1 \r\n\r\n 10\r\n\t100  \r 2024 \n\n"
	got, err := solveDay22Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "37327623" {
		t.Fatalf("got %q, want %q", got, "37327623")
	}
}

func TestDay22Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \r\n\t \n"},
		{name: "negative", input: "-5\n"},
		{name: "non-numeric", input: "abc\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input, got nil", tc.name)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := solveDay22Part1(ctx, day22SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay22Registry(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 22, 1) to be registered in default registry")
	}
	got, err := fn(context.Background(), day22SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "37327623" {
		t.Fatalf("got %q, want %q", got, "37327623")
	}

	fn2, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 22, Part: 2})
	if !ok || fn2 == nil {
		t.Fatalf("expected (2024, 22, 2) to be registered in default registry")
	}
	got2, err := fn2(context.Background(), day22Part2SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got2 != "23" {
		t.Fatalf("got %q, want %q", got2, "23")
	}
}

func referenceDay22BuyerFirstPrices(secret uint64, steps int) map[[4]int]uint64 {
	first := make(map[[4]int]uint64)
	if steps < 4 {
		return first
	}
	prevPrice := int(secret % 10)
	var window [4]int
	for step := 1; step <= steps; step++ {
		secret = day22NextSecret(secret)
		price := int(secret % 10)
		diff := price - prevPrice
		prevPrice = price
		window = [4]int{window[1], window[2], window[3], diff}
		if step >= 4 {
			if _, seen := first[window]; !seen {
				first[window] = uint64(price)
			}
		}
	}
	return first
}

func referenceDay22BestBananas(secrets []uint64, steps int) uint64 {
	totals := make(map[[4]int]uint64)
	var best uint64
	for _, s := range secrets {
		for seq, price := range referenceDay22BuyerFirstPrices(s, steps) {
			totals[seq] += price
			if totals[seq] > best {
				best = totals[seq]
			}
		}
	}
	return best
}

func TestDay22BestBananasShortSequenceFrom123(t *testing.T) {
	got, err := day22BestBananas(context.Background(), []uint64{123}, 9)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 6 {
		t.Fatalf("day22BestBananas([123], 9) = %d, want 6", got)
	}

	gotShort, err := day22BestBananas(context.Background(), []uint64{123}, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotShort != 0 {
		t.Fatalf("day22BestBananas([123], 3) = %d, want 0", gotShort)
	}
}

func TestDay22Part2Sample(t *testing.T) {
	got, err := solveDay22Part2(context.Background(), day22Part2SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "23" {
		t.Fatalf("got %q, want %q", got, "23")
	}
}

func TestDay22Part2SamplePerBuyerAndCrossCheck(t *testing.T) {
	targetSeq := [4]int{-2, 1, -1, 3}
	wantByBuyer := []struct {
		secret uint64
		seen   bool
		price  uint64
	}{
		{secret: 1, seen: true, price: 7},
		{secret: 2, seen: true, price: 7},
		{secret: 3, seen: false, price: 0},
		{secret: 2024, seen: true, price: 9},
	}

	for _, tc := range wantByBuyer {
		first := referenceDay22BuyerFirstPrices(tc.secret, day22Steps)
		price, ok := first[targetSeq]
		if ok != tc.seen || price != tc.price {
			t.Fatalf("buyer %d seq %v: got (price=%d, seen=%v), want (price=%d, seen=%v)",
				tc.secret, targetSeq, price, ok, tc.price, tc.seen)
		}
	}

	crossCases := []struct {
		name    string
		secrets []uint64
		steps   int
	}{
		{name: "single 123 short", secrets: []uint64{123}, steps: 9},
		{name: "part 2 sample", secrets: []uint64{1, 2, 3, 2024}, steps: day22Steps},
		{name: "part 1 sample", secrets: []uint64{1, 10, 100, 2024}, steps: day22Steps},
		{name: "with zero fixed point", secrets: []uint64{0, 17, 999, 123456}, steps: 50},
	}

	for _, tc := range crossCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := day22BestBananas(context.Background(), tc.secrets, tc.steps)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := referenceDay22BestBananas(tc.secrets, tc.steps)
			if got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		})
	}
}

func TestDay22Part2Normalization(t *testing.T) {
	input := "  1 \r\n\r\n 2\r\n\t3  \r 2024 \n\n"
	got, err := solveDay22Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "23" {
		t.Fatalf("got %q, want %q", got, "23")
	}
}

func TestDay22Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \r\n\t \n"},
		{name: "negative", input: "-5\n"},
		{name: "non-numeric", input: "abc\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input, got nil", tc.name)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := solveDay22Part2(ctx, day22Part2SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
