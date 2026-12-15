package y2025

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day06SampleInput = "" +
	"123 328  51 64 \n" +
	" 45 64  387 23 \n" +
	"  6 98  215 314\n" +
	"*   +   *   +  \n"

func TestSolveDay06Part1Sample(t *testing.T) {
	got, err := solveDay06Part1(context.Background(), day06SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4277556" {
		t.Fatalf("got %q, want %q", got, "4277556")
	}
}

func TestSolveDay06Part1WhitespaceAndLineEndings(t *testing.T) {
	input := "\r\n\r\n" +
		"  123   328    51   64  \r\n" +
		"   45    64   387   23  \r" +
		"    6    98   215   314 \r\n" +
		"  *     +     *     +\r\n" +
		"   \n\r\n"

	got, err := solveDay06Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4277556" {
		t.Fatalf("got %q, want %q", got, "4277556")
	}
}

func TestSolveDay06Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single addition problem",
			input: "10\n20\n30\n+\n",
			want:  "60",
		},
		{
			name:  "single multiplication problem",
			input: "2\n3\n4\n*\n",
			want:  "24",
		},
		{
			name:  "single number addition",
			input: "42\n+\n",
			want:  "42",
		},
		{
			name:  "single number multiplication",
			input: "42\n*\n",
			want:  "42",
		},
		{
			name: "varied alignment within wide spans",
			input: "" +
				"10000  20000\n" +
				" 50      300\n" +
				"   7   40   \n" +
				"  +      *  \n",
			want: "240010057",
		},
		{
			name: "multiple consecutive space columns separating problems",
			input: "" +
				"12     34      56\n" +
				" 3      4       5\n" +
				"+      *       + \n",
			want: "212",
		},
		{
			name: "zero operands",
			input: "" +
				"0  0\n" +
				"99 0\n" +
				"*  +\n",
			want: "0",
		},
		{
			name: "ragged problem height with blank upper cell",
			input: "" +
				"10    \n" +
				"20 300\n" +
				"30 400\n" +
				"+  +  \n",
			want: "760",
		},
		{
			name: "big integer overflow beyond uint64",
			input: "" +
				"10000000000\n" +
				"10000000000\n" +
				"*\n",
			want: "100000000000000000000",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay06Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay06Part1InvalidInputs(t *testing.T) {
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
			name:  "single line numbers only",
			input: "12 34\n",
		},
		{
			name:  "single line operator only",
			input: "+ *\n",
		},
		{
			name:  "embedded blank line",
			input: "12 34\n\n56 78\n+  *\n",
		},
		{
			name:  "missing operator in problem span",
			input: "12 34\n56 78\n+    \n",
		},
		{
			name:  "unsupported minus operator",
			input: "12\n34\n-\n",
		},
		{
			name:  "unsupported slash operator",
			input: "12\n34\n/\n",
		},
		{
			name:  "multiple operators separated in one span",
			input: "12345\n67890\n+   *\n",
		},
		{
			name:  "repeated operator in one span",
			input: "12\n34\n++\n",
		},
		{
			name:  "alphabetic token in number cell",
			input: "abc\n123\n+\n",
		},
		{
			name:  "alphanumeric token in number cell",
			input: "12a\n34\n+\n",
		},
		{
			name:  "negative number in cell",
			input: "-5\n10\n+\n",
		},
		{
			name:  "plus sign prefix in number cell",
			input: "+5\n10\n+\n",
		},
		{
			name:  "two numbers in same row within one span",
			input: "12 34\n56789\n  +  \n",
		},
		{
			name:  "operator with no numbers in span",
			input: "12   \n34   \n+  * \n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay06Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay06Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay06Part1(ctx, day06SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay06Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 6, 1) to be registered")
	}

	got, err := fn(context.Background(), day06SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4277556" {
		t.Fatalf("got %q, want %q", got, "4277556")
	}
}

func TestSolveDay06Part2Sample(t *testing.T) {
	got, err := solveDay06Part2(context.Background(), day06SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3263827" {
		t.Fatalf("got %q, want %q", got, "3263827")
	}
}

func TestSolveDay06Part2WhitespaceAndLineEndings(t *testing.T) {
	input := "\r\n\r\n" +
		"  123   328    51   64   \r\n" +
		"   45   64    387   23   \r" +
		"    6   98    215   314  \r\n" +
		"  *     +     *     +    \r\n" +
		"   \n\r\n"

	got, err := solveDay06Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3263827" {
		t.Fatalf("got %q, want %q", got, "3263827")
	}
}

func TestSolveDay06Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single addition problem",
			input: "10\n20\n30\n+\n",
			want:  "123",
		},
		{
			name:  "single multiplication problem",
			input: "21\n34\n*\n",
			want:  "322",
		},
		{
			name:  "single column addition",
			input: "4\n+\n",
			want:  "4",
		},
		{
			name:  "single column multiplication",
			input: "4\n*\n",
			want:  "4",
		},
		{
			name:  "leading zeros in column",
			input: "05\n02\n+\n",
			want:  "52",
		},
		{
			name: "zero operands",
			input: "" +
				"0  0\n" +
				"90 0\n" +
				"*  +\n",
			want: "0",
		},
		{
			name: "column with vertical gap in ragged middle row",
			input: "" +
				"1234\n" +
				"  56\n" +
				" 789\n" +
				"1000\n" +
				"+   \n",
			want: "8551",
		},
		{
			name: "operator column extending beyond digit columns",
			input: "" +
				" 12\n" +
				" 34\n" +
				"+  \n",
			want: "37",
		},
		{
			name: "big integer overflow beyond uint64",
			input: "" +
				"11\n" +
				"00\n" +
				"00\n" +
				"00\n" +
				"00\n" +
				"00\n" +
				"00\n" +
				"00\n" +
				"00\n" +
				"00\n" +
				"00\n" +
				"* \n",
			want: "100000000000000000000",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay06Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay06Part2InvalidInputs(t *testing.T) {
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
			name:  "single line numbers only",
			input: "12 34\n",
		},
		{
			name:  "single line operator only",
			input: "+ *\n",
		},
		{
			name:  "embedded blank line",
			input: "12 34\n\n56 78\n+  *\n",
		},
		{
			name:  "missing operator in problem span",
			input: "12 34\n56 78\n+    \n",
		},
		{
			name:  "unsupported minus operator",
			input: "12\n34\n-\n",
		},
		{
			name:  "unsupported slash operator",
			input: "12\n34\n/\n",
		},
		{
			name:  "multiple operators separated in one span",
			input: "12345\n67890\n+   *\n",
		},
		{
			name:  "repeated operator in one span",
			input: "12\n34\n++\n",
		},
		{
			name:  "alphabetic token in number cell",
			input: "abc\n123\n+\n",
		},
		{
			name:  "alphanumeric token in number cell",
			input: "12a\n34\n+\n",
		},
		{
			name:  "negative number in cell",
			input: "-5\n10\n+\n",
		},
		{
			name:  "plus sign prefix in number cell",
			input: "+5\n10\n+\n",
		},
		{
			name:  "tab character in number row",
			input: "1\t2\n3 4\n+  \n",
		},
		{
			name:  "operator with no numbers in span",
			input: "12   \n34   \n+  * \n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay06Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay06Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay06Part2(ctx, day06SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay06Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 6, 2) to be registered")
	}

	got, err := fn(context.Background(), day06SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3263827" {
		t.Fatalf("got %q, want %q", got, "3263827")
	}
}
