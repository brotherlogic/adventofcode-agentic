package y2026

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day08SampleInput = `Seed: abcde
Password start: 60
Password length: 8
`

func bruteForceExtendDay08(seed string, targetLen int) string {
	buf := []rune(seed)
	for step := 1; len(buf) < targetLen; step++ {
		startIdx := step - 1
		endIdx := startIdx + step
		if endIdx > len(buf) {
			panic(fmt.Sprintf("seed %q too short at step %d: len=%d need=%d", seed, step, len(buf), endIdx))
		}
		for i := endIdx - 1; i >= startIdx; i-- {
			buf = append(buf, buf[i])
		}
	}
	return string(buf)
}

func stepBackOnceRef(pos *big.Int, seedLen int64) (*big.Int, error) {
	seedLenBig := big.NewInt(seedLen)
	if pos.Cmp(seedLenBig) <= 0 {
		return new(big.Int).Set(pos), nil
	}
	d := new(big.Int).Sub(pos, seedLenBig)
	disc := new(big.Int).Mul(big.NewInt(8), d)
	disc.Sub(disc, big.NewInt(7))
	s := new(big.Int).Sqrt(disc)
	n := new(big.Int).Add(s, big.NewInt(1))
	n.Rsh(n, 1)

	nMinus1 := new(big.Int).Sub(n, big.NewInt(1))
	prevTri := new(big.Int).Mul(nMinus1, n)
	prevTri.Rsh(prevTri, 1)

	offset := new(big.Int).Sub(d, prevTri)
	prevLen := new(big.Int).Add(seedLenBig, prevTri)
	twoN := new(big.Int).Lsh(n, 1)
	maxSource := new(big.Int).Sub(twoN, big.NewInt(1))
	if maxSource.Cmp(prevLen) > 0 {
		return nil, fmt.Errorf("seed too short for step %s", n.String())
	}
	return new(big.Int).Sub(twoN, offset), nil
}

func TestSolveDay08Part1Sample(t *testing.T) {
	got, err := solveDay08Part1(context.Background(), day08SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "dceacbed" {
		t.Fatalf("got %q, want %q", got, "dceacbed")
	}
}

func TestSolveDay08Part1MatchesBruteForce(t *testing.T) {
	seeds := []string{
		"ab",
		"abc",
		"abcd",
		"abcde",
		"abcdefg",
		"abcdefghijklm",
	}
	const targetLen = 5000

	for _, seed := range seeds {
		t.Run("seed_len_"+fmt.Sprintf("%d", len(seed)), func(t *testing.T) {
			extended := []rune(bruteForceExtendDay08(seed, targetLen))

			// Check single-character lookups across all positions up to 5000,
			// plus multi-character substrings across seed and step boundaries.
			// Use a representative dense set of starts + step boundaries to keep
			// -race fast while still checking every position up to 5000.
			step := 1
			pos := len(seed) + 1
			boundaryPositions := make(map[int]bool)
			for i := 1; i <= len(seed)+20 && i <= targetLen; i++ {
				boundaryPositions[i] = true
			}
			for pos <= targetLen {
				for d := -2; d <= 2; d++ {
					p := pos + d
					if p >= 1 && p <= targetLen {
						boundaryPositions[p] = true
					}
				}
				pos += step
				step++
			}

			// Verify every single position 1..5000 via contiguous chunks and boundary checks.
			for start := 1; start <= targetLen; start += 25 {
				length := 25
				if start+length-1 > targetLen {
					length = targetLen - start + 1
				}
				input := fmt.Sprintf("Seed: %s\nPassword start: %d\nPassword length: %d\n", seed, start, length)
				got, err := solveDay08Part1(context.Background(), input)
				if err != nil {
					t.Fatalf("start=%d length=%d unexpected error: %v", start, length, err)
				}
				want := string(extended[start-1 : start-1+length])
				if got != want {
					t.Fatalf("start=%d length=%d got %q, want %q", start, length, got, want)
				}
			}

			for p := range boundaryPositions {
				length := 7
				if p+length-1 > targetLen {
					length = targetLen - p + 1
				}
				input := fmt.Sprintf("Seed: %s\nPassword start: %d\nPassword length: %d\n", seed, p, length)
				got, err := solveDay08Part1(context.Background(), input)
				if err != nil {
					t.Fatalf("boundary start=%d length=%d unexpected error: %v", p, length, err)
				}
				want := string(extended[p-1 : p-1+length])
				if got != want {
					t.Fatalf("boundary start=%d length=%d got %q, want %q", p, length, got, want)
				}
			}
		})
	}
}

func TestSolveDay08Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "entirely within seed",
			input: "Seed: abcde\nPassword start: 2\nPassword length: 3\n",
			want:  "bcd",
		},
		{
			name:  "spanning seed into step 1 and step 2",
			input: "Seed: abcde\nPassword start: 4\nPassword length: 5\n",
			want:  "deacb",
		},
		{
			name:  "single-char seed valid range start 1 len 2",
			input: "Seed: z\nPassword start: 1\nPassword length: 2\n",
			want:  "zz",
		},
		{
			name:  "single-char seed valid range start 2 len 1",
			input: "Seed: z\nPassword start: 2\nPassword length: 1\n",
			want:  "z",
		},
		{
			name:  "huge start beyond int64 uniform seed",
			input: "Seed: aa\nPassword start: 1000000000000000000000000000000\nPassword length: 8\n",
			want:  "aaaaaaaa",
		},
		{
			name:  "huge start 1e18 uniform seed",
			input: "Seed: bb\nPassword start: 1000000000000000000\nPassword length: 6\n",
			want:  "bbbbbb",
		},
		{
			name:  "case-insensitive reordered keys crlf and extra spaces",
			input: "\r\n  password   length :   8  \r\n\r\nseed:   abcde\rpassword START : 60\n\n",
			want:  "dceacbed",
		},
		{
			name:  "mixed case and unicode runes in seed",
			input: "Seed: ÄbÇdÉ\nPassword start: 60\nPassword length: 8\n",
			want:  "dÇÉÄÇbÉd",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay08Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay08Part1HugeStartMatchesRecurrence(t *testing.T) {
	starts := []string{
		"1000000000000000000",
		"1000000000000000000000000000000",
	}
	seed := "abcde"
	const length = 8

	for _, startStr := range starts {
		t.Run(startStr, func(t *testing.T) {
			input := fmt.Sprintf("Seed: %s\nPassword start: %s\nPassword length: %d\n", seed, startStr, length)
			got, err := solveDay08Part1(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len([]rune(got)) != length {
				t.Fatalf("got length %d, want %d", len([]rune(got)), length)
			}

			// Verify every character matches one backward recurrence step applied recursively.
			startBig, ok := new(big.Int).SetString(startStr, 10)
			if !ok {
				t.Fatalf("invalid test start %q", startStr)
			}
			var wantRunes []rune
			for i := 0; i < length; i++ {
				pos := new(big.Int).Add(startBig, big.NewInt(int64(i)))
				for pos.Cmp(big.NewInt(int64(len(seed)))) > 0 {
					prevPos, err := stepBackOnceRef(pos, int64(len(seed)))
					if err != nil {
						t.Fatalf("stepBackOnceRef(%s): %v", pos.String(), err)
					}
					pos = prevPos
				}
				wantRunes = append(wantRunes, []rune(seed)[pos.Int64()-1])
			}
			if got != string(wantRunes) {
				t.Fatalf("got %q, want %q", got, string(wantRunes))
			}

			// Also verify determinism and one-step recurrence consistency:
			// char at huge pos equals char at stepBackOnceRef(pos).
			pos0 := new(big.Int).Set(startBig)
			prev0, err := stepBackOnceRef(pos0, int64(len(seed)))
			if err != nil {
				t.Fatalf("stepBackOnceRef failed: %v", err)
			}
			prevChar, err := solveDay08Part1(context.Background(), fmt.Sprintf("Seed: %s\nPassword start: %s\nPassword length: 1\n", seed, prev0.String()))
			if err != nil {
				t.Fatalf("prevChar lookup failed: %v", err)
			}
			if string([]rune(got)[0]) != prevChar {
				t.Fatalf("first rune %q != predecessor rune %q", string([]rune(got)[0]), prevChar)
			}
		})
	}
}

func TestSolveDay08Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: " \n\t\r\n "},
		{name: "missing seed", input: "Password start: 1\nPassword length: 1\n"},
		{name: "missing start", input: "Seed: abcde\nPassword length: 1\n"},
		{name: "missing length", input: "Seed: abcde\nPassword start: 1\n"},
		{name: "duplicate seed", input: "Seed: abc\nSeed: def\nPassword start: 1\nPassword length: 1\n"},
		{name: "duplicate start", input: "Seed: abc\nPassword start: 1\nPassword start: 2\nPassword length: 1\n"},
		{name: "duplicate length", input: "Seed: abc\nPassword start: 1\nPassword length: 1\nPassword length: 2\n"},
		{name: "unknown key", input: "Seed: abc\nPassword start: 1\nPassword length: 1\nExtra: foo\n"},
		{name: "malformed line without colon", input: "Seed abc\nPassword start: 1\nPassword length: 1\n"},
		{name: "empty seed", input: "Seed:   \nPassword start: 1\nPassword length: 1\n"},
		{name: "seed with internal whitespace", input: "Seed: ab c\nPassword start: 1\nPassword length: 1\n"},
		{name: "start zero", input: "Seed: abcde\nPassword start: 0\nPassword length: 1\n"},
		{name: "start negative", input: "Seed: abcde\nPassword start: -1\nPassword length: 1\n"},
		{name: "start plus sign", input: "Seed: abcde\nPassword start: +5\nPassword length: 1\n"},
		{name: "start non-numeric", input: "Seed: abcde\nPassword start: abc\nPassword length: 1\n"},
		{name: "start underscore", input: "Seed: abcde\nPassword start: 1_000\nPassword length: 1\n"},
		{name: "start decimal", input: "Seed: abcde\nPassword start: 1.5\nPassword length: 1\n"},
		{name: "length zero", input: "Seed: abcde\nPassword start: 1\nPassword length: 0\n"},
		{name: "length negative", input: "Seed: abcde\nPassword start: 1\nPassword length: -2\n"},
		{name: "length plus sign", input: "Seed: abcde\nPassword start: 1\nPassword length: +8\n"},
		{name: "length non-numeric", input: "Seed: abcde\nPassword start: 1\nPassword length: abc\n"},
		{name: "length-1 seed requesting pos 3", input: "Seed: a\nPassword start: 2\nPassword length: 2\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay08Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay08Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay08Part1(ctx, day08SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay08Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 8, 1) to be registered")
	}
	got, err := fn(context.Background(), day08SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "dceacbed" {
		t.Fatalf("got %q, want %q", got, "dceacbed")
	}

	fn2, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 8, Part: 2})
	if !ok || fn2 == nil {
		t.Fatalf("expected (2026, 8, 2) to be registered")
	}
	got2, err := fn2(context.Background(), day08SampleInput)
	if err != nil {
		t.Fatalf("unexpected error for part 2: %v", err)
	}
	if got2 != "edebcaac" {
		t.Fatalf("part 2 got %q, want %q", got2, "edebcaac")
	}
}

func TestSolveDay08Part2Sample(t *testing.T) {
	got, err := solveDay08Part2(context.Background(), day08SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "edebcaac" {
		t.Fatalf("got %q, want %q", got, "edebcaac")
	}
}

func TestSolveDay08Part2EquivalenceWithPart1Offset(t *testing.T) {
	offset := big.NewInt(100_000_000_000_000)
	seeds := []string{"ab", "abcde", "abcdefghijklm", "ÄbÇdÉ"}
	starts := []string{"1", "60", "1000000000000000000000000000000"}

	for _, seed := range seeds {
		for _, startStr := range starts {
			t.Run(fmt.Sprintf("seed_%d_start_%s", len([]rune(seed)), startStr), func(t *testing.T) {
				startBig, ok := new(big.Int).SetString(startStr, 10)
				if !ok {
					t.Fatalf("invalid test start %q", startStr)
				}
				shifted := new(big.Int).Add(startBig, offset)

				inPart2 := fmt.Sprintf("Seed: %s\nPassword start: %s\nPassword length: 8\n", seed, startStr)
				inPart1 := fmt.Sprintf("Seed: %s\nPassword start: %s\nPassword length: 8\n", seed, shifted.String())

				got, err := solveDay08Part2(context.Background(), inPart2)
				if err != nil {
					t.Fatalf("part 2 unexpected error: %v", err)
				}
				want, err := solveDay08Part1(context.Background(), inPart1)
				if err != nil {
					t.Fatalf("part 1 unexpected error: %v", err)
				}
				if got != want {
					t.Fatalf("got %q, want %q", got, want)
				}
			})
		}
	}
}

func TestSolveDay08Part2MatchesRecurrence(t *testing.T) {
	offset := big.NewInt(100_000_000_000_000)
	tests := []struct {
		name  string
		seed  string
		start string
		len   int
	}{
		{name: "sample", seed: "abcde", start: "60", len: 8},
		{name: "huge_start", seed: "abcde", start: "1000000000000000000000000000000", len: 8},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := fmt.Sprintf("Seed: %s\nPassword start: %s\nPassword length: %d\n", tc.seed, tc.start, tc.len)
			got, err := solveDay08Part2(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			startBig, ok := new(big.Int).SetString(tc.start, 10)
			if !ok {
				t.Fatalf("invalid test start %q", tc.start)
			}
			effectiveStart := new(big.Int).Add(startBig, offset)
			seedRunes := []rune(tc.seed)
			seedLen := int64(len(seedRunes))

			var wantRunes []rune
			for i := 0; i < tc.len; i++ {
				pos := new(big.Int).Add(effectiveStart, big.NewInt(int64(i)))
				for pos.Cmp(big.NewInt(seedLen)) > 0 {
					prevPos, err := stepBackOnceRef(pos, seedLen)
					if err != nil {
						t.Fatalf("stepBackOnceRef(%s): %v", pos.String(), err)
					}
					pos = prevPos
				}
				wantRunes = append(wantRunes, seedRunes[pos.Int64()-1])
			}
			if got != string(wantRunes) {
				t.Fatalf("got %q, want %q", got, string(wantRunes))
			}
		})
	}
}

func TestSolveDay08Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "missing seed", input: "Password start: 1\nPassword length: 1\n"},
		{name: "missing start", input: "Seed: abcde\nPassword length: 1\n"},
		{name: "missing length", input: "Seed: abcde\nPassword start: 1\n"},
		{name: "start zero", input: "Seed: abcde\nPassword start: 0\nPassword length: 1\n"},
		{name: "start negative", input: "Seed: abcde\nPassword start: -1\nPassword length: 1\n"},
		{name: "length zero", input: "Seed: abcde\nPassword start: 1\nPassword length: 0\n"},
		{name: "length negative", input: "Seed: abcde\nPassword start: 1\nPassword length: -2\n"},
		{name: "length-1 seed exceeded after offset", input: "Seed: a\nPassword start: 1\nPassword length: 1\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay08Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay08Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay08Part2(ctx, day08SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
