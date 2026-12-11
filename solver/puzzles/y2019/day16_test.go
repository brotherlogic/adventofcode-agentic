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

func TestRunDay16RepeatedMatchesFullFFT(t *testing.T) {
	tests := []struct {
		name   string
		raw    string
		repeat int
		offset int
		outLen int
	}{
		{name: "even_below_half", raw: "12345", repeat: 4, offset: 4, outLen: 6},
		{name: "even_at_half", raw: "12345", repeat: 4, offset: 10, outLen: 8},
		{name: "even_above_half", raw: "12345", repeat: 4, offset: 12, outLen: 8},
		{name: "odd_below_half", raw: "9876543", repeat: 3, offset: 5, outLen: 8},
		{name: "odd_at_half", raw: "9876543", repeat: 3, offset: 10, outLen: 8},
		{name: "odd_above_half", raw: "9876543", repeat: 3, offset: 13, outLen: 8},
	}

	for _, tc := range tests {
		digits, err := parseDay16Digits(tc.raw)
		if err != nil {
			t.Fatalf("%s: parse failed: %v", tc.name, err)
		}

		expanded := make([]int, len(digits)*tc.repeat)
		for r := 0; r < tc.repeat; r++ {
			copy(expanded[r*len(digits):], digits)
		}

		for _, phases := range []int{0, 1, 4, 10} {
			fullOut, err := runDay16FFT(context.Background(), expanded, phases)
			if err != nil {
				t.Fatalf("%s phases=%d: full FFT error: %v", tc.name, phases, err)
			}
			want := formatDay16Digits(fullOut[tc.offset : tc.offset+tc.outLen])

			gotDigits, err := runDay16RepeatedFFT(context.Background(), digits, tc.repeat, phases, tc.offset, tc.outLen)
			if err != nil {
				t.Fatalf("%s phases=%d: repeated FFT error: %v", tc.name, phases, err)
			}
			got := formatDay16Digits(gotDigits)
			if got != want {
				t.Fatalf("%s phases=%d: got %q, want %q", tc.name, phases, got, want)
			}
		}
	}
}

func TestSolveDay16Part2Examples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "example1",
			input: "03036732577212944063491565474664",
			want:  "84462026",
		},
		{
			name:  "example2",
			input: "02935109699940807407585447034323",
			want:  "78725270",
		},
		{
			name:  "example3",
			input: "03081770884921959731165446850517",
			want:  "53553731",
		},
		{
			name:  "whitespace_and_crlf",
			input: "\r\n  03036732577212944063491565474664 \t\r\n",
			want:  "84462026",
		},
	}

	for _, tc := range tests {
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

func TestSolveDay16Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "non_digit", input: "0303673a577212944063491565474664"},
		{name: "too_short_for_offset", input: "123456"},
		{name: "internal_newline", input: strings.Join([]string{"0303673", "2577212"}, "\n")},
		{name: "offset_beyond_total", input: "9999999"},
		{name: "offset_equal_total", input: "0070000"},
		{name: "offset_too_close_to_end", input: "0069993"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay16Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := solveDay16Part2(ctx, "03036732577212944063491565474664"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
