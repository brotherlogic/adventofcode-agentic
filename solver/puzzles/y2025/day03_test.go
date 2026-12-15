package y2025

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day03SampleInput = `987654321111111
811111111111119
234234234234278
818181911112111
`

func bruteForceMaxDay03BankJoltage(bank string) int {
	best := -1
	for i := 0; i < len(bank); i++ {
		d1 := int(bank[i] - '0')
		for j := i + 1; j < len(bank); j++ {
			d2 := int(bank[j] - '0')
			if cand := d1*10 + d2; cand > best {
				best = cand
			}
		}
	}
	return best
}

func TestSolveDay03Part1Sample(t *testing.T) {
	got, err := solveDay03Part1(context.Background(), day03SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "357" {
		t.Fatalf("got %q, want %q", got, "357")
	}
}

func TestSolveDay03Part1IndividualSampleBanksAndWhitespace(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample bank 1",
			input: "987654321111111\n",
			want:  "98",
		},
		{
			name:  "sample bank 2",
			input: "811111111111119\n",
			want:  "89",
		},
		{
			name:  "sample bank 3",
			input: "234234234234278\n",
			want:  "78",
		},
		{
			name:  "sample bank 4",
			input: "818181911112111\n",
			want:  "92",
		},
		{
			name:  "crlf cr blank lines and spaces",
			input: "\r\n  987654321111111  \r\n\r\n\t811111111111119\t\r234234234234278\r\n  818181911112111  \n\n",
			want:  "357",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay03Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay03Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "two digits ascending",
			input: "12",
			want:  "12",
		},
		{
			name:  "two digits descending",
			input: "91",
			want:  "91",
		},
		{
			name:  "all identical digits",
			input: "5555",
			want:  "55",
		},
		{
			name:  "strictly increasing",
			input: "12345",
			want:  "45",
		},
		{
			name:  "strictly decreasing",
			input: "98765",
			want:  "98",
		},
		{
			name:  "largest digit only at very end",
			input: "12349",
			want:  "49",
		},
		{
			name:  "multiple occurrences of max digit",
			input: "919",
			want:  "99",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay03Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMaxDay03BankJoltageMatchesBruteForce(t *testing.T) {
	// Deterministic LCG generating banks of lengths 2..40 across digits 1..9 and 0..9.
	state := uint64(0x5eed20250301)
	nextByte := func(allowZero bool) byte {
		state = state*6364136223846793005 + 1442695040888963407
		if allowZero {
			return byte('0' + (state>>32)%10)
		}
		return byte('1' + (state>>32)%9)
	}

	var multiBankInput strings.Builder
	wantTotal := 0
	for i := 0; i < 200; i++ {
		length := 2 + (i % 39)
		buf := make([]byte, length)
		for j := 0; j < length; j++ {
			buf[j] = nextByte(i%5 == 0)
		}
		bank := string(buf)
		want := bruteForceMaxDay03BankJoltage(bank)
		got := maxDay03BankJoltage(bank)
		if got != want {
			t.Fatalf("bank %q: maxDay03BankJoltage=%d, bruteForce=%d", bank, got, want)
		}
		multiBankInput.WriteString(bank)
		multiBankInput.WriteByte('\n')
		wantTotal += want
	}

	gotStr, err := solveDay03Part1(context.Background(), multiBankInput.String())
	if err != nil {
		t.Fatalf("unexpected error on multi-bank input: %v", err)
	}
	if gotStr == "" {
		t.Fatalf("expected non-empty output")
	}
	gotTotal := 0
	for _, r := range gotStr {
		gotTotal = gotTotal*10 + int(r-'0')
	}
	if gotTotal != wantTotal {
		t.Fatalf("multi-bank total=%d (%q), want %d", gotTotal, gotStr, wantTotal)
	}
}

func TestSolveDay03Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "   \n\t\r\n  ",
		},
		{
			name:  "single digit bank",
			input: "9\n",
		},
		{
			name:  "single digit bank among valid banks",
			input: "123\n4\n567\n",
		},
		{
			name:  "non-digit character",
			input: "12a34\n",
		},
		{
			name:  "space inside bank",
			input: "12 34\n",
		},
		{
			name:  "punctuation inside bank",
			input: "12-34\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay03Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay03Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay03Part1(ctx, day03SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay03Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 3, 1) to be registered")
	}

	got, err := fn(context.Background(), day03SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "357" {
		t.Fatalf("got %q, want %q", got, "357")
	}
}
