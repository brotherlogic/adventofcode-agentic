package y2025

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day05SampleInput = `3-5
10-14
16-20
12-18

1
5
8
11
17
32
`

func TestSolveDay05Part1Sample(t *testing.T) {
	got, err := solveDay05Part1(context.Background(), day05SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestSolveDay05Part1WhitespaceAndLineEndings(t *testing.T) {
	input := "\r\n\r\n" +
		"  3-5  \r\n" +
		"\t10 - 14\t\r" +
		"16-20\r\n" +
		"12-18\n\n\r\n" +
		"  1 \r\n" +
		"\t5\t\r" +
		"8\r\n\n" +
		"11\n" +
		"17\r\n" +
		" 32 \n\n"

	got, err := solveDay05Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestSolveDay05Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single element range",
			input: "5-5\n\n4\n5\n6\n",
			want:  "1",
		},
		{
			name:  "exact boundaries",
			input: "10-20\n\n9\n10\n15\n20\n21\n",
			want:  "3",
		},
		{
			name:  "overlapping nested identical and adjacent ranges",
			input: "1-3\n4-6\n10-20\n12-15\n10-20\n18-25\n\n0\n1\n3\n4\n6\n7\n9\n10\n13\n20\n25\n26\n",
			want:  "8",
		},
		{
			name:  "unsorted ranges and unsorted IDs",
			input: "30-40\n5-8\n12-15\n\n35\n4\n14\n6\n41\n",
			want:  "3",
		},
		{
			name:  "duplicate available IDs counted each time",
			input: "3-5\n\n5\n5\n2\n",
			want:  "2",
		},
		{
			name:  "all spoiled",
			input: "10-20\n30-40\n\n1\n9\n21\n29\n41\n",
			want:  "0",
		},
		{
			name:  "all fresh",
			input: "1-10\n\n1\n5\n10\n",
			want:  "3",
		},
		{
			name:  "zero ID",
			input: "0-0\n\n0\n1\n",
			want:  "1",
		},
		{
			name:  "large 64-bit unsigned IDs and MaxUint64 boundary",
			input: "100000000000000-100000000000010\n18446744073709551614-18446744073709551615\n\n99999999999999\n100000000000005\n18446744073709551613\n18446744073709551614\n18446744073709551615\n",
			want:  "3",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay05Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay05Part1InvalidInputs(t *testing.T) {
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
			input: "  \n\t\r\n ",
		},
		{
			name:  "missing blank line separator and IDs",
			input: "3-5\n10-14\n",
		},
		{
			name:  "blank line followed by no IDs",
			input: "3-5\n\n  \n",
		},
		{
			name:  "malformed range missing dash",
			input: "35\n\n5\n",
		},
		{
			name:  "malformed range extra dash",
			input: "3-5-7\n\n5\n",
		},
		{
			name:  "reversed range start greater than end",
			input: "10-5\n\n7\n",
		},
		{
			name:  "non-numeric range start",
			input: "a-5\n\n5\n",
		},
		{
			name:  "non-numeric range end",
			input: "3-b\n\n5\n",
		},
		{
			name:  "negative range endpoint",
			input: "-1-5\n\n3\n",
		},
		{
			name:  "negative available ID",
			input: "1-5\n\n-3\n",
		},
		{
			name:  "non-numeric available ID",
			input: "1-5\n\nabc\n",
		},
		{
			name:  "range line in available IDs section",
			input: "1-5\n\n2-4\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay05Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay05Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay05Part1(ctx, day05SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay05Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 5, 1) to be registered")
	}

	got, err := fn(context.Background(), day05SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestSolveDay05Part2Sample(t *testing.T) {
	got, err := solveDay05Part2(context.Background(), day05SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "14" {
		t.Fatalf("got %q, want %q", got, "14")
	}

	rangeOnlyInput := "3-5\n10-14\n16-20\n12-18\n"
	got, err = solveDay05Part2(context.Background(), rangeOnlyInput)
	if err != nil {
		t.Fatalf("unexpected error on range-only input: %v", err)
	}
	if got != "14" {
		t.Fatalf("got %q, want %q", got, "14")
	}
}

func TestSolveDay05Part2WhitespaceAndLineEndings(t *testing.T) {
	input := "\r\n\r\n" +
		"  3-5  \r\n" +
		"\t10 - 14\t\r" +
		"16-20\r\n" +
		"12-18\n\n\r\n" +
		"  1 \r\n" +
		"\t5\t\r" +
		"8\r\n\n" +
		"11\n" +
		"17\r\n" +
		" 32 \n\n"

	got, err := solveDay05Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "14" {
		t.Fatalf("got %q, want %q", got, "14")
	}
}

func TestSolveDay05Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single element range",
			input: "5-5\n",
			want:  "1",
		},
		{
			name:  "zero ID single range",
			input: "0-0\n",
			want:  "1",
		},
		{
			name:  "disjoint ranges",
			input: "1-3\n10-12\n20-20\n",
			want:  "7",
		},
		{
			name:  "overlapping nested identical and adjacent ranges",
			input: "1-3\n4-6\n10-20\n12-15\n10-20\n18-25\n",
			want:  "22",
		},
		{
			name:  "unsorted ranges",
			input: "30-40\n5-8\n12-15\n",
			want:  "19",
		},
		{
			name:  "second section ignored even if non-numeric",
			input: "3-5\n10-14\n\nnot-an-id\n-5\n",
			want:  "8",
		},
		{
			name:  "large 64-bit unsigned ranges and MaxUint64 boundary",
			input: "100000000000000-100000000000010\n18446744073709551614-18446744073709551615\n",
			want:  "13",
		},
		{
			name:  "full uint64 range without overflow",
			input: "0-18446744073709551615\n",
			want:  "18446744073709551616",
		},
		{
			name:  "adjacent ranges crossing MaxInt64",
			input: "0-9223372036854775807\n9223372036854775808-9223372036854775810\n",
			want:  "9223372036854775811",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay05Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay05Part2InvalidInputs(t *testing.T) {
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
			input: "  \n\t\r\n ",
		},
		{
			name:  "malformed range missing dash",
			input: "35\n",
		},
		{
			name:  "malformed range extra dash",
			input: "3-5-7\n",
		},
		{
			name:  "reversed range start greater than end",
			input: "10-5\n",
		},
		{
			name:  "non-numeric range start",
			input: "a-5\n",
		},
		{
			name:  "non-numeric range end",
			input: "3-b\n",
		},
		{
			name:  "negative range endpoint",
			input: "-1-5\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay05Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay05Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay05Part2(ctx, day05SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay05Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 5, 2) to be registered")
	}

	got, err := fn(context.Background(), day05SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "14" {
		t.Fatalf("got %q, want %q", got, "14")
	}
}
