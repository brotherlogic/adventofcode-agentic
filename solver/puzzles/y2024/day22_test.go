package y2024

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day22SampleInput = "1\n10\n100\n2024\n"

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
}
