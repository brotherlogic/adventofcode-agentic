package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day18SampleHomework = `[[[0,[5,8]],[[1,7],[9,6]]],[[4,[1,2]],[[1,4],2]]]
[[[5,[2,8]],4],[5,[[9,9],0]]]
[6,[[[6,2],[5,6]],[[7,6],[4,7]]]]
[[[6,[0,7]],[0,9]],[4,[9,[9,0]]]]
[[[7,[6,4]],[3,[1,3]]],[[[5,5],1],9]]
[[6,[[7,3],[3,2]]],[[[3,8],[5,7]],4]]
[[[[5,4],[7,7]],8],[[8,3],8]]
[[9,3],[[9,9],[6,[4,9]]]]
[[2,[[7,7],7]],[[5,8],[[9,3],[0,2]]]]
[[[[5,2],5],[8,[3,7]]],[[5,[7,5]],[4,4]]]
`

func TestDay18Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 18, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 18, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestParseDay18Number(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		validCases := []string{
			"[1,2]",
			"[[1,2],3]",
			"[9,[8,7]]",
			"[[1,9],[8,5]]",
			"[[[[1,2],[3,4]],[[5,6],[7,8]]],9]",
			"[[[9,[3,8]],[[0,9],6]],[[[3,7],[4,9]],3]]",
			"[[[[1,3],[5,3]],[[1,3],[8,7]]],[[[4,9],[6,9]],[[8,2],[7,3]]]]",
			"[[[[0,7],4],[15,[0,13]]],[1,1]]",
		}

		for _, tc := range validCases {
			t.Run(tc, func(t *testing.T) {
				atoms, err := parseDay18Number(tc)
				if err != nil {
					t.Fatalf("unexpected error parsing %q: %v", tc, err)
				}
				formatted, err := day18Format(atoms)
				if err != nil {
					t.Fatalf("unexpected error formatting %q: %v", tc, err)
				}
				if formatted != tc {
					t.Fatalf("round-trip got %q, want %q", formatted, tc)
				}
			})
		}
	})

	t.Run("invalid", func(t *testing.T) {
		invalidCases := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace", input: "   \t  "},
			{name: "bare_integer", input: "5"},
			{name: "empty_pair", input: "[]"},
			{name: "space_separator", input: "[1 2]"},
			{name: "three_elements", input: "[1,2,3]"},
			{name: "missing_closing_bracket", input: "[1,2"},
			{name: "missing_opening_bracket", input: "1,2]"},
			{name: "negative_number", input: "[-1,2]"},
			{name: "trailing_char", input: "[1,2]x"},
			{name: "non_digit", input: "[a,2]"},
		}

		for _, tc := range invalidCases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := parseDay18Number(tc.input); err == nil {
					t.Fatalf("expected error for %q, got nil", tc.input)
				}
			})
		}
	})
}

func TestDay18ExplodeOnce(t *testing.T) {
	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{input: "[[[[[9,8],1],2],3],4]", want: "[[[[0,9],2],3],4]", ok: true},
		{input: "[7,[6,[5,[4,[3,2]]]]]", want: "[7,[6,[5,[7,0]]]]", ok: true},
		{input: "[[6,[5,[4,[3,2]]]],1]", want: "[[6,[5,[7,0]]],3]", ok: true},
		{input: "[[3,[2,[1,[7,3]]]],[6,[5,[4,[3,2]]]]]", want: "[[3,[2,[8,0]]],[9,[5,[4,[3,2]]]]]", ok: true},
		{input: "[[3,[2,[8,0]]],[9,[5,[4,[3,2]]]]]", want: "[[3,[2,[8,0]]],[9,[5,[7,0]]]]", ok: true},
		{input: "[[[[1,2],[3,4]],[[5,6],[7,8]]],9]", want: "[[[[1,2],[3,4]],[[5,6],[7,8]]],9]", ok: false},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			atoms, err := parseDay18Number(tc.input)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			got, ok := day18ExplodeOnce(atoms)
			if ok != tc.ok {
				t.Fatalf("exploded=%v, want %v", ok, tc.ok)
			}
			formatted, err := day18Format(got)
			if err != nil {
				t.Fatalf("format error: %v", err)
			}
			if formatted != tc.want {
				t.Fatalf("got %q, want %q", formatted, tc.want)
			}
		})
	}
}

func TestDay18SplitOnce(t *testing.T) {
	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{input: "[10,0]", want: "[[5,5],0]", ok: true},
		{input: "[11,0]", want: "[[5,6],0]", ok: true},
		{input: "[12,0]", want: "[[6,6],0]", ok: true},
		{input: "[15,[0,13]]", want: "[[7,8],[0,13]]", ok: true},
		{input: "[9,9]", want: "[9,9]", ok: false},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			atoms, err := parseDay18Number(tc.input)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			got, ok := day18SplitOnce(atoms)
			if ok != tc.ok {
				t.Fatalf("split=%v, want %v", ok, tc.ok)
			}
			formatted, err := day18Format(got)
			if err != nil {
				t.Fatalf("format error: %v", err)
			}
			if formatted != tc.want {
				t.Fatalf("got %q, want %q", formatted, tc.want)
			}
		})
	}
}

func TestDay18Add(t *testing.T) {
	aStr := "[[[[4,3],4],4],[7,[[8,4],9]]]"
	bStr := "[1,1]"
	want := "[[[[0,7],4],[[7,8],[6,0]]],[8,1]]"

	a, err := parseDay18Number(aStr)
	if err != nil {
		t.Fatalf("parse a: %v", err)
	}
	b, err := parseDay18Number(bStr)
	if err != nil {
		t.Fatalf("parse b: %v", err)
	}
	aOrig := slices.Clone(a)
	bOrig := slices.Clone(b)

	got, err := day18Add(context.Background(), a, b)
	if err != nil {
		t.Fatalf("day18Add error: %v", err)
	}
	formatted, err := day18Format(got)
	if err != nil {
		t.Fatalf("format error: %v", err)
	}
	if formatted != want {
		t.Fatalf("got %q, want %q", formatted, want)
	}

	if !slices.Equal(a, aOrig) {
		t.Fatalf("input a was mutated: got %v, want %v", a, aOrig)
	}
	if !slices.Equal(b, bOrig) {
		t.Fatalf("input b was mutated: got %v, want %v", b, bOrig)
	}
}

func TestDay18Sum(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "four_lines",
			input: `[1,1]
[2,2]
[3,3]
[4,4]`,
			want: "[[[[1,1],[2,2]],[3,3]],[4,4]]",
		},
		{
			name: "five_lines",
			input: `[1,1]
[2,2]
[3,3]
[4,4]
[5,5]`,
			want: "[[[[3,0],[5,3]],[4,4]],[5,5]]",
		},
		{
			name: "six_lines",
			input: `[1,1]
[2,2]
[3,3]
[4,4]
[5,5]
[6,6]`,
			want: "[[[[5,0],[7,4]],[5,5]],[6,6]]",
		},
		{
			name: "larger_example",
			input: `[[[0,[4,5]],[0,0]],[[[4,5],[2,6]],[9,5]]]
[7,[[[3,7],[4,3]],[[6,3],[8,8]]]]
[[2,[[0,8],[3,4]]],[[[6,7],1],[7,[1,6]]]]
[[[[2,4],7],[6,[0,5]]],[[[6,8],[2,8]],[[2,1],[4,5]]]]
[7,[5,[[3,8],[1,4]]]]
[[2,[2,2]],[8,[8,1]]]
[2,9]
[1,[[[9,3],9],[[9,0],[0,7]]]]
[[[5,[7,4]],7],1]
[[[[4,2],2],6],[8,7]]`,
			want: "[[[[8,7],[7,7]],[[8,6],[7,7]]],[[[0,7],[6,6]],[8,7]]]",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			nums, err := parseDay18Homework(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("parse homework error: %v", err)
			}
			sum, err := day18Sum(context.Background(), nums)
			if err != nil {
				t.Fatalf("sum error: %v", err)
			}
			formatted, err := day18Format(sum)
			if err != nil {
				t.Fatalf("format error: %v", err)
			}
			if formatted != tc.want {
				t.Fatalf("got %q, want %q", formatted, tc.want)
			}
		})
	}
}

func TestDay18Magnitude(t *testing.T) {
	cases := []struct {
		input string
		want  int64
	}{
		{input: "[9,1]", want: 29},
		{input: "[1,9]", want: 21},
		{input: "[[9,1],[1,9]]", want: 129},
		{input: "[[1,2],[[3,4],5]]", want: 143},
		{input: "[[[[0,7],4],[[7,8],[6,0]]],[8,1]]", want: 1384},
		{input: "[[[[1,1],[2,2]],[3,3]],[4,4]]", want: 445},
		{input: "[[[[3,0],[5,3]],[4,4]],[5,5]]", want: 791},
		{input: "[[[[5,0],[7,4]],[5,5]],[6,6]]", want: 1137},
		{input: "[[[[8,7],[7,7]],[[8,6],[7,7]]],[[[0,7],[6,6]],[8,7]]]", want: 3488},
		{input: "[[[[6,6],[7,6]],[[7,7],[7,0]]],[[[7,7],[7,7]],[[7,8],[9,9]]]]", want: 4140},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			atoms, err := parseDay18Number(tc.input)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			got, err := day18Magnitude(atoms)
			if err != nil {
				t.Fatalf("magnitude error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestSolveDay18Part1(t *testing.T) {
	t.Run("sample_homework", func(t *testing.T) {
		got, err := solveDay18Part1(context.Background(), day18SampleHomework)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "4140" {
			t.Fatalf("got %q, want %q", got, "4140")
		}
	})

	t.Run("crlf_and_blank_lines", func(t *testing.T) {
		crlfInput := "\r\n\r\n" + strings.ReplaceAll(strings.TrimSpace(day18SampleHomework), "\n", "\r\n\r\n") + "\r\n\r\n"
		got, err := solveDay18Part1(context.Background(), crlfInput)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "4140" {
			t.Fatalf("got %q, want %q", got, "4140")
		}
	})

	t.Run("single_line", func(t *testing.T) {
		got, err := solveDay18Part1(context.Background(), "[[1,2],[[3,4],5]]\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "143" {
			t.Fatalf("got %q, want %q", got, "143")
		}
	})

	t.Run("invalid_inputs", func(t *testing.T) {
		for _, bad := range []string{"", "   \n\t\n", "[1,2]\n[bad]\n"} {
			if _, err := solveDay18Part1(context.Background(), bad); err == nil {
				t.Fatalf("expected error for %q, got nil", bad)
			}
		}
	})

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay18Part1(ctx, day18SampleHomework)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}

func TestDay18Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 18, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 18, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestSolveDay18Part2(t *testing.T) {
	t.Run("sample_homework", func(t *testing.T) {
		got, err := solveDay18Part2(context.Background(), day18SampleHomework)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3993" {
			t.Fatalf("got %q, want %q", got, "3993")
		}
	})

	t.Run("winning_pair_reduction", func(t *testing.T) {
		a, err := parseDay18Number("[[2,[[7,7],7]],[[5,8],[[9,3],[0,2]]]]")
		if err != nil {
			t.Fatalf("parse a: %v", err)
		}
		b, err := parseDay18Number("[[[0,[5,8]],[[1,7],[9,6]]],[[4,[1,2]],[[1,4],2]]]")
		if err != nil {
			t.Fatalf("parse b: %v", err)
		}
		sum, err := day18Add(context.Background(), a, b)
		if err != nil {
			t.Fatalf("day18Add error: %v", err)
		}
		formatted, err := day18Format(sum)
		if err != nil {
			t.Fatalf("day18Format error: %v", err)
		}
		wantSum := "[[[[7,8],[6,6]],[[6,0],[7,7]]],[[[7,8],[8,8]],[[7,9],[0,6]]]]"
		if formatted != wantSum {
			t.Fatalf("got %q, want %q", formatted, wantSum)
		}
		mag, err := day18Magnitude(sum)
		if err != nil {
			t.Fatalf("day18Magnitude error: %v", err)
		}
		if mag != 3993 {
			t.Fatalf("got %d, want %d", mag, 3993)
		}
	})

	t.Run("non_commutative_pair", func(t *testing.T) {
		input := "[[[0,[5,8]],[[1,7],[9,6]]],[[4,[1,2]],[[1,4],2]]]\n[[2,[[7,7],7]],[[5,8],[[9,3],[0,2]]]]\n"
		got, err := solveDay18Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3993" {
			t.Fatalf("got %q, want %q", got, "3993")
		}
	})

	t.Run("two_simple_numbers", func(t *testing.T) {
		got, err := solveDay18Part2(context.Background(), "[9,1]\n[1,9]\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "129" {
			t.Fatalf("got %q, want %q", got, "129")
		}
	})

	t.Run("crlf_and_blank_lines", func(t *testing.T) {
		crlfInput := "\r\n\r\n" + strings.ReplaceAll(strings.TrimSpace(day18SampleHomework), "\n", "\r\n\r\n") + "\r\n\r\n"
		got, err := solveDay18Part2(context.Background(), crlfInput)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3993" {
			t.Fatalf("got %q, want %q", got, "3993")
		}
	})

	t.Run("invalid_inputs", func(t *testing.T) {
		for _, bad := range []string{"", "   \n\t\n", "[[1,2],[[3,4],5]]\n", "[1,2]\n[bad]\n"} {
			if _, err := solveDay18Part2(context.Background(), bad); err == nil {
				t.Fatalf("expected error for %q, got nil", bad)
			}
		}
	})

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay18Part2(ctx, day18SampleHomework)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}
