package y2019

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func naiveDay16FFTPhase(digits []int) []int {
	basePattern := []int{0, 1, 0, -1}
	n := len(digits)
	out := make([]int, n)
	for i := 0; i < n; i++ {
		repeat := i + 1
		sum := 0
		for j, d := range digits {
			patternIdx := ((j + 1) / repeat) % len(basePattern)
			sum += d * basePattern[patternIdx]
		}
		if sum < 0 {
			sum = -sum
		}
		out[i] = sum % 10
	}
	return out
}

func TestRunDay16FFTPhases(t *testing.T) {
	digits, err := parseDay16Digits("12345678")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	tests := []struct {
		phases int
		want   string
	}{
		{phases: 1, want: "48226158"},
		{phases: 2, want: "34040438"},
		{phases: 3, want: "03415518"},
		{phases: 4, want: "01029498"},
	}

	for _, tc := range tests {
		out, err := runDay16FFT(context.Background(), digits, tc.phases)
		if err != nil {
			t.Fatalf("phases=%d unexpected error: %v", tc.phases, err)
		}
		got := formatDay16Digits(out)
		if got != tc.want {
			t.Fatalf("phases=%d got %q, want %q", tc.phases, got, tc.want)
		}
	}
}

func TestRunDay16FFTMatchesNaive(t *testing.T) {
	inputs := []string{
		"9",
		"98765",
		"12345678",
		"9182736450192",
		"80871224585914546619083218645595",
		"9090909090909090",
	}

	for _, raw := range inputs {
		digits, err := parseDay16Digits(raw)
		if err != nil {
			t.Fatalf("parse %q failed: %v", raw, err)
		}
		for _, phases := range []int{0, 1, 4, 10} {
			wantDigits := append([]int(nil), digits...)
			for p := 0; p < phases; p++ {
				wantDigits = naiveDay16FFTPhase(wantDigits)
			}
			gotDigits, err := runDay16FFT(context.Background(), digits, phases)
			if err != nil {
				t.Fatalf("input=%q phases=%d unexpected error: %v", raw, phases, err)
			}
			got := formatDay16Digits(gotDigits)
			want := formatDay16Digits(wantDigits)
			if got != want {
				t.Fatalf("input=%q phases=%d got %q, want %q", raw, phases, got, want)
			}
		}
	}
}

func TestSolveDay16Part1Examples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "example1",
			input: "80871224585914546619083218645595",
			want:  "24176176",
		},
		{
			name:  "example2",
			input: "19617804207202209144916044189917",
			want:  "73745418",
		},
		{
			name:  "example3",
			input: "69317163492948606335995924319873",
			want:  "52432133",
		},
		{
			name:  "whitespace_and_crlf",
			input: "\r\n  80871224585914546619083218645595 \t\r\n",
			want:  "24176176",
		},
	}

	for _, tc := range tests {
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

func TestSolveDay16Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "non_digit", input: "1234a678"},
		{name: "too_short", input: "1234567"},
		{name: "internal_newline", input: strings.Join([]string{"1234", "5678"}, "\n")},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay16Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := solveDay16Part1(ctx, "80871224585914546619083218645595"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
