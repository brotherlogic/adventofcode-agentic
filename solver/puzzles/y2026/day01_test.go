package y2026

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day01SampleInput = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestSolveDay01Part1Sample(t *testing.T) {
	got, err := solveDay01Part1(context.Background(), day01SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "186276" {
		t.Fatalf("got %q, want %q", got, "186276")
	}
}

func TestSolveDay01Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "exactly three distinct IDs",
			input: "2\n3\n5\n",
			want:  "30",
		},
		{
			name:  "ties among top three IDs",
			input: "10\n20\n30\n10\n20\n30\n99\n",
			want:  "6000",
		},
		{
			name:  "large IDs overflowing int64 and uint64",
			input: "1000000000\n2000000000\n3000000000\n1000000000\n2000000000\n3000000000\n7\n",
			want:  "6000000000000000000000000000",
		},
		{
			name:  "IDs exceeding int64 range",
			input: "9223372036854775808\n9223372036854775809\n2\n",
			want:  "170141183460469231750134047789593657344",
		},
		{
			name:  "zero ID in top three",
			input: "0\n0\n5\n5\n7\n7\n9\n",
			want:  "0",
		},
		{
			name:  "negative IDs",
			input: "-2\n3\n5\n-2\n3\n5\n1\n",
			want:  "-30",
		},
		{
			name:  "crlf cr blank lines and whitespace",
			input: "\r\n  2 \r\n\r\n\t3\t\r5\r\n\n  2  \n",
			want:  "30",
		},
		{
			name:  "leading zeros normalized numerically",
			input: "05\n5\n2\n2\n3\n3\n",
			want:  "30",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay01Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay01Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: " \n\t\r\n "},
		{name: "one distinct ID", input: "5\n5\n5\n"},
		{name: "two distinct IDs", input: "5\n5\n7\n7\n"},
		{name: "non-numeric line", input: "57\nabc\n43\n76\n"},
		{name: "multiple numbers on one line", input: "57 43\n76\n"},
		{name: "underscore in number", input: "1_000\n2\n3\n"},
		{name: "plus sign", input: "+5\n2\n3\n"},
		{name: "lone minus", input: "-\n2\n3\n"},
		{name: "decimal number", input: "12.3\n2\n3\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay01Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay01Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay01Part1(ctx, day01SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay01Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 1, 1) to be registered")
	}
	got, err := fn(context.Background(), day01SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "186276" {
		t.Fatalf("got %q, want %q", got, "186276")
	}

	fn2, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 1, Part: 2})
	if !ok || fn2 == nil {
		t.Fatalf("expected (2026, 1, 2) to be registered")
	}
	got2, err := fn2(context.Background(), day01SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got2 != "193050" {
		t.Fatalf("got %q, want %q", got2, "193050")
	}
}

func TestSolveDay01Part2Sample(t *testing.T) {
	got, err := solveDay01Part2(context.Background(), day01SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "193050" {
		t.Fatalf("got %q, want %q", got, "193050")
	}
}

func TestSolveDay01Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "exactly three distinct IDs",
			input: "2\n3\n5\n",
			want:  "30",
		},
		{
			name:  "ties among bottom three IDs",
			input: "10\n20\n30\n99\n99\n99\n",
			want:  "6000",
		},
		{
			name:  "large IDs overflowing int64 and uint64",
			input: "1000000000\n2000000000\n3000000000\n7\n7\n7\n",
			want:  "6000000000000000000000000000",
		},
		{
			name:  "IDs exceeding int64 range",
			input: "9223372036854775808\n9223372036854775809\n2\n5\n5\n",
			want:  "170141183460469231750134047789593657344",
		},
		{
			name:  "zero ID in bottom three",
			input: "0\n5\n7\n9\n9\n9\n",
			want:  "0",
		},
		{
			name:  "negative IDs",
			input: "-2\n3\n5\n1\n1\n1\n",
			want:  "-30",
		},
		{
			name:  "crlf cr blank lines and whitespace",
			input: "\r\n  2 \r\n\r\n\t3\t\r5\r\n\n  9  \n  9  \n",
			want:  "30",
		},
		{
			name:  "leading zeros normalized numerically",
			input: "05\n5\n5\n2\n3\n4\n",
			want:  "24",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay01Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay01Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: " \n\t\r\n "},
		{name: "one distinct ID", input: "5\n5\n5\n"},
		{name: "two distinct IDs", input: "5\n5\n7\n7\n"},
		{name: "non-numeric line", input: "57\nabc\n43\n76\n"},
		{name: "multiple numbers on one line", input: "57 43\n76\n"},
		{name: "underscore in number", input: "1_000\n2\n3\n"},
		{name: "plus sign", input: "+5\n2\n3\n"},
		{name: "lone minus", input: "-\n2\n3\n"},
		{name: "decimal number", input: "12.3\n2\n3\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay01Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay01Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay01Part2(ctx, day01SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
