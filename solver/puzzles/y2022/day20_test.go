package y2022

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day20SampleInput = `1
2
-3
3
-2
0
4`

func TestDay20Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 20, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 20, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay20Part1Sample(t *testing.T) {
	got, err := solveDay20Part1(context.Background(), day20SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}

	vals, zeroIdx, err := parseDay20Input(context.Background(), day20SampleInput)
	if err != nil {
		t.Fatalf("parseDay20Input error: %v", err)
	}
	mixed, err := day20Mix(context.Background(), vals, zeroIdx, 1)
	if err != nil {
		t.Fatalf("day20Mix error: %v", err)
	}
	wantMixed := []int64{0, 3, -2, 1, 2, -3, 4}
	if !slices.Equal(mixed, wantMixed) {
		t.Fatalf("mixed cyclic order = %v, want %v", mixed, wantMixed)
	}
}

// day20NaiveMix performs literal single-step adjacent swaps on a circular slice
// for small values, returning the resulting cyclic order starting at zeroIdx.
func day20NaiveMix(vals []int64, zeroIdx int) []int64 {
	n := len(vals)
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	if n <= 1 {
		return slices.Clone(vals)
	}

	for id, v := range vals {
		pos := slices.Index(order, id)
		if v > 0 {
			for step := int64(0); step < v; step++ {
				next := (pos + 1) % n
				order[pos], order[next] = order[next], order[pos]
				pos = next
			}
		} else if v < 0 {
			for step := int64(0); step < -v; step++ {
				prev := (pos - 1 + n) % n
				order[pos], order[prev] = order[prev], order[pos]
				pos = prev
			}
		}
	}

	zPos := slices.Index(order, zeroIdx)
	res := make([]int64, n)
	for i := 0; i < n; i++ {
		res[i] = vals[order[(zPos+i)%n]]
	}
	return res
}

func day20FormatLines(vals []int64) string {
	var b strings.Builder
	for i, v := range vals {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(strconv.FormatInt(v, 10))
	}
	return b.String()
}

func TestDay20Part1EdgeCases(t *testing.T) {
	t.Run("table cases", func(t *testing.T) {
		reducedLarge := day20NaiveMix([]int64{0, 1, -1, 7, -7, 3}, 0)
		largeWant := strconv.FormatInt(reducedLarge[1000%6]+reducedLarge[2000%6]+reducedLarge[3000%6], 10)

		cases := []struct {
			name  string
			input string
			want  string
		}{
			{
				name:  "single zero",
				input: "0",
				want:  "0",
			},
			{
				name:  "two elements zero first",
				input: "0\n5",
				want:  "0",
			},
			{
				name:  "two elements zero second",
				input: "5\n0",
				want:  "0",
			},
			{
				name:  "duplicate non-zero values",
				input: "0\n2\n2\n-1\n1",
				want:  "0",
			},
			{
				name:  "duplicate non-zero values non-multiple length",
				input: "0\n2\n2\n-1\n1\n3\n-2",
				want:  strconv.FormatInt(func() int64 { m := day20NaiveMix([]int64{0, 2, 2, -1, 1, 3, -2}, 0); return m[1000%7] + m[2000%7] + m[3000%7] }(), 10),
			},
			{
				name:  "multiples of n-1 leave cyclic order unchanged",
				input: "0\n4\n-4\n8\n-8",
				want:  "0",
			},
			{
				name:  "large positive and negative moves",
				input: "0\n1000000001\n-1000000001\n7\n-7\n3",
				want:  largeWant,
			},
			{
				name:  "surrounding whitespace blank lines and CRLF",
				input: "  \r\n" + strings.ReplaceAll(day20SampleInput, "\n", "\r\n\r\n") + "\r\n  ",
				want:  "3",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := solveDay20Part1(context.Background(), tc.input)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != tc.want {
					t.Fatalf("got %q, want %q", got, tc.want)
				}
			})
		}
	})

	t.Run("cross check against naive mixer", func(t *testing.T) {
		inputs := [][]int64{
			{1, 2, -3, 3, -2, 0, 4},
			{0, 2, 2, -1, 1},
			{4, -2, 5, 6, 7, 8, 9, 0},
			{3, 3, 0, -3, -3, 6, -6},
			{-5, 4, 0, 2, -1, 8, -7, 3, 9, -4},
			{1, 0, -1},
			{0, 10, -10, 5, -5, 1},
		}

		for idx, vals := range inputs {
			zeroIdx := slices.Index(vals, 0)
			wantMixed := day20NaiveMix(vals, zeroIdx)
			gotMixed, err := day20Mix(context.Background(), vals, zeroIdx, 1)
			if err != nil {
				t.Fatalf("case %d: day20Mix error: %v", idx, err)
			}
			if !slices.Equal(gotMixed, wantMixed) {
				t.Fatalf("case %d: gotMixed=%v, wantMixed=%v", idx, gotMixed, wantMixed)
			}

			n := len(vals)
			wantSum := strconv.FormatInt(wantMixed[1000%n]+wantMixed[2000%n]+wantMixed[3000%n], 10)
			gotSum, err := solveDay20Part1(context.Background(), day20FormatLines(vals))
			if err != nil {
				t.Fatalf("case %d: solveDay20Part1 error: %v", idx, err)
			}
			if gotSum != wantSum {
				t.Fatalf("case %d: gotSum=%q, wantSum=%q", idx, gotSum, wantSum)
			}
		}
	})

	t.Run("large input 5000 elements", func(t *testing.T) {
		const n = 5000
		vals := make([]int64, n)
		var state uint64 = 0x9e3779b97f4a7c15
		for i := 0; i < n; i++ {
			state ^= state << 13
			state ^= state >> 7
			state ^= state << 17
			vals[i] = int64(int32(state)%20001) - 10000
		}
		vals[n/2] = 0

		got, err := solveDay20Part1(context.Background(), day20FormatLines(vals))
		if err != nil {
			t.Fatalf("unexpected error on 5000-element input: %v", err)
		}
		if _, err := strconv.ParseInt(got, 10, 64); err != nil {
			t.Fatalf("expected valid integer answer, got %q: %v", got, err)
		}
	})
}

func TestDay20Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: " \n\t\r\n ",
		},
		{
			name:  "non-integer line",
			input: "1\nabc\n0",
		},
		{
			name:  "missing zero",
			input: "1\n2\n3",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay20Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay20Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay20Part1(ctx, day20SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay20Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 20, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 20, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay20Part2Sample(t *testing.T) {
	got, err := solveDay20Part2(context.Background(), day20SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1623178306" {
		t.Fatalf("got %q, want %q", got, "1623178306")
	}

	vals, zeroIdx, err := parseDay20Input(context.Background(), day20SampleInput)
	if err != nil {
		t.Fatalf("parseDay20Input error: %v", err)
	}
	scaled := make([]int64, len(vals))
	for i, v := range vals {
		scaled[i] = v * day20DecryptionKey
	}

	roundExpectations := []struct {
		rounds int
		want   []int64
	}{
		{
			rounds: 1,
			want:   []int64{0, -2434767459, 3246356612, -1623178306, 2434767459, 1623178306, 811589153},
		},
		{
			rounds: 2,
			want:   []int64{0, 2434767459, 1623178306, 3246356612, -2434767459, -1623178306, 811589153},
		},
		{
			rounds: 10,
			want:   []int64{0, -2434767459, 1623178306, 3246356612, -1623178306, 2434767459, 811589153},
		},
	}

	for _, tc := range roundExpectations {
		mixed, err := day20Mix(context.Background(), scaled, zeroIdx, tc.rounds)
		if err != nil {
			t.Fatalf("day20Mix(rounds=%d) error: %v", tc.rounds, err)
		}
		if !slices.Equal(mixed, tc.want) {
			t.Fatalf("after %d rounds = %v, want %v", tc.rounds, mixed, tc.want)
		}
	}
}

// day20NaiveMixRounds performs literal single-step adjacent swaps over rounds
// using reduced step counts mod (n-1) to verify multi-round mixing on large values.
func day20NaiveMixRounds(vals []int64, zeroIdx int, rounds int) []int64 {
	n := len(vals)
	if n <= 1 {
		return slices.Clone(vals)
	}

	order := make([]int, n)
	for i := range order {
		order[i] = i
	}

	mod := int64(n - 1)
	for r := 0; r < rounds; r++ {
		for id, v := range vals {
			pos := slices.Index(order, id)
			steps := v % mod
			if steps > 0 {
				for step := int64(0); step < steps; step++ {
					next := (pos + 1) % n
					order[pos], order[next] = order[next], order[pos]
					pos = next
				}
			} else if steps < 0 {
				for step := int64(0); step < -steps; step++ {
					prev := (pos - 1 + n) % n
					order[pos], order[prev] = order[prev], order[pos]
					pos = prev
				}
			}
		}
	}

	zPos := slices.Index(order, zeroIdx)
	res := make([]int64, n)
	for i := 0; i < n; i++ {
		res[i] = vals[order[(zPos+i)%n]]
	}
	return res
}

func TestDay20Part2EdgeCases(t *testing.T) {
	t.Run("table cases", func(t *testing.T) {
		dup := []int64{0, 2 * day20DecryptionKey, 2 * day20DecryptionKey, -1 * day20DecryptionKey, 1 * day20DecryptionKey}
		dupMixed := day20NaiveMixRounds(dup, 0, 10)
		dupWant := strconv.FormatInt(dupMixed[1000%len(dupMixed)]+dupMixed[2000%len(dupMixed)]+dupMixed[3000%len(dupMixed)], 10)

		cases := []struct {
			name  string
			input string
			want  string
		}{
			{
				name:  "single zero",
				input: "0",
				want:  "0",
			},
			{
				name:  "two elements zero first",
				input: "0\n5",
				want:  "0",
			},
			{
				name:  "two elements zero second",
				input: "5\n0",
				want:  "0",
			},
			{
				name:  "duplicate non-zero values",
				input: "0\n2\n2\n-1\n1",
				want:  dupWant,
			},
			{
				name:  "surrounding whitespace blank lines and CRLF",
				input: "  \r\n" + strings.ReplaceAll(day20SampleInput, "\n", "\r\n\r\n") + "\r\n  ",
				want:  "1623178306",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := solveDay20Part2(context.Background(), tc.input)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != tc.want {
					t.Fatalf("got %q, want %q", got, tc.want)
				}
			})
		}
	})

	t.Run("cross check against naive mixer", func(t *testing.T) {
		inputs := [][]int64{
			{1, 2, -3, 3, -2, 0, 4},
			{0, 2, 2, -1, 1},
			{4, -2, 5, 6, 7, 8, 9, 0},
			{3, 3, 0, -3, -3, 6, -6},
			{-5, 4, 0, 2, -1, 8, -7, 3, 9, -4},
			{1, 0, -1},
			{0, 10, -10, 5, -5, 1},
		}

		for idx, vals := range inputs {
			zeroIdx := slices.Index(vals, 0)
			scaled := make([]int64, len(vals))
			for i, v := range vals {
				scaled[i] = v * day20DecryptionKey
			}
			wantMixed := day20NaiveMixRounds(scaled, zeroIdx, 10)
			gotMixed, err := day20Mix(context.Background(), scaled, zeroIdx, 10)
			if err != nil {
				t.Fatalf("case %d: day20Mix error: %v", idx, err)
			}
			if !slices.Equal(gotMixed, wantMixed) {
				t.Fatalf("case %d: gotMixed=%v, wantMixed=%v", idx, gotMixed, wantMixed)
			}

			n := len(vals)
			wantSum := strconv.FormatInt(wantMixed[1000%n]+wantMixed[2000%n]+wantMixed[3000%n], 10)
			gotSum, err := solveDay20Part2(context.Background(), day20FormatLines(vals))
			if err != nil {
				t.Fatalf("case %d: solveDay20Part2 error: %v", idx, err)
			}
			if gotSum != wantSum {
				t.Fatalf("case %d: gotSum=%q, wantSum=%q", idx, gotSum, wantSum)
			}
		}
	})

	t.Run("large input 5000 elements", func(t *testing.T) {
		const n = 5000
		vals := make([]int64, n)
		var state uint64 = 0x9e3779b97f4a7c15
		for i := 0; i < n; i++ {
			state ^= state << 13
			state ^= state >> 7
			state ^= state << 17
			vals[i] = int64(int32(state)%20001) - 10000
		}
		vals[n/2] = 0

		got, err := solveDay20Part2(context.Background(), day20FormatLines(vals))
		if err != nil {
			t.Fatalf("unexpected error on 5000-element input: %v", err)
		}
		if _, err := strconv.ParseInt(got, 10, 64); err != nil {
			t.Fatalf("expected valid integer answer, got %q: %v", got, err)
		}
	})
}

func TestDay20Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: " \n\t\r\n ",
		},
		{
			name:  "non-integer line",
			input: "1\nabc\n0",
		},
		{
			name:  "missing zero",
			input: "1\n2\n3",
		},
		{
			name:  "positive scaling overflow",
			input: "0\n9223372036854775807",
		},
		{
			name:  "negative scaling overflow",
			input: "0\n-9223372036854775808",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay20Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay20Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay20Part2(ctx, day20SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
