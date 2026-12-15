package y2026

import (
	"context"
	"errors"
	"math/bits"
	"math/rand"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestSolveDay04Part1Samples(t *testing.T) {
	combined := strings.Join([]string{
		"rgbrgbrgbr",
		"?rv",
		"o??v???y",
		"??bg?v??",
		"??b?????",
		"???",
	}, "\n")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "rgbrgbrgbr", input: "rgbrgbrgbr\n", want: "3"},
		{name: "question_rv", input: "?rv\n", want: "2"},
		{name: "o_wildcards_v_wildcards_y", input: "o??v???y\n", want: "5"},
		{name: "wildcards_bg_v", input: "??bg?v??\n", want: "4"},
		{name: "single_known_b", input: "??b?????\n", want: "1"},
		{name: "all_wildcards", input: "???\n", want: "1"},
		{name: "combined", input: combined + "\n", want: "16"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay04Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay04Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single_color", input: "r", want: "1"},
		{name: "single_wildcard", input: "?", want: "1"},
		{name: "non_adjacent_conflict_dist2", input: "r?b", want: "3"},
		{name: "non_adjacent_conflict_dist3_allows_2", input: "r??b", want: "2"},
		{name: "distance_4_conflict_allows_3", input: "r???b", want: "3"},
		{name: "all_same_color_with_wildcards", input: "?g?g?g?", want: "1"},
		{name: "all_distinct_colors", input: "roygbv", want: "6"},
		{name: "whitespace_blank_lines_and_crlf", input: "  ?rv \r\n\r\n rgbrgbrgbr\r\n", want: "5"},
		{name: "long_ntt_conflict_at_end", input: strings.Repeat("r", 600) + "b", want: "601"},
		{name: "long_ntt_periodic_7", input: strings.Repeat("roygbv?", 150), want: "7"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay04Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func bruteForceMinPeriod(barcode string) int {
	n := len(barcode)
	for p := 1; p < n; p++ {
		valid := true
		for rem := 0; rem < p && valid; rem++ {
			var expected byte
			for idx := rem; idx < n; idx += p {
				ch := barcode[idx]
				if ch == '?' {
					continue
				}
				if expected == 0 {
					expected = ch
				} else if ch != expected {
					valid = false
					break
				}
			}
		}
		if valid {
			return p
		}
	}
	return n
}

func parseKnownForTest(t *testing.T, barcode string) (knownPos []int, knownColor []uint8, colorMask uint8) {
	t.Helper()
	for i := 0; i < len(barcode); i++ {
		idx, ok := day04ColorIndex(barcode[i])
		if !ok {
			t.Fatalf("unexpected invalid char %q in %q", barcode[i], barcode)
		}
		if idx >= 0 {
			knownPos = append(knownPos, i)
			knownColor = append(knownColor, uint8(idx))
			colorMask |= 1 << idx
		}
	}
	return knownPos, knownColor, colorMask
}

func TestMinPeriodNTTMatchesBruteForce(t *testing.T) {
	ctx := context.Background()
	colors := []byte{'r', 'o', 'y', 'g', 'b', 'v'}

	checkBarcode := func(t *testing.T, barcode string) {
		t.Helper()
		want := bruteForceMinPeriod(barcode)

		gotFull, err := minBarcodePeriod(ctx, barcode, 1)
		if err != nil {
			t.Fatalf("minBarcodePeriod(%q) error: %v", barcode, err)
		}
		if gotFull != want {
			t.Fatalf("minBarcodePeriod(%q) = %d, want %d", barcode, gotFull, want)
		}

		knownPos, knownColor, colorMask := parseKnownForTest(t, barcode)
		if bits.OnesCount8(colorMask) <= 1 {
			if want != 1 {
				t.Fatalf("expected period 1 for <=1 distinct color in %q, got %d", barcode, want)
			}
			return
		}

		gotDirect, err := minBarcodePeriodDirect(ctx, len(barcode), knownPos, knownColor)
		if err != nil {
			t.Fatalf("minBarcodePeriodDirect(%q) error: %v", barcode, err)
		}
		if gotDirect != want {
			t.Fatalf("minBarcodePeriodDirect(%q) = %d, want %d", barcode, gotDirect, want)
		}

		gotNTT, err := minBarcodePeriodNTT(ctx, len(barcode), knownPos, knownColor, colorMask)
		if err != nil {
			t.Fatalf("minBarcodePeriodNTT(%q) error: %v", barcode, err)
		}
		if gotNTT != want {
			t.Fatalf("minBarcodePeriodNTT(%q) = %d, want %d", barcode, gotNTT, want)
		}
	}

	// Exhaustive short binary/wildcard strings (n = 1..7 over {'r','b','?'})
	var genShort func(n int, buf []byte)
	genShort = func(n int, buf []byte) {
		if len(buf) == n {
			checkBarcode(t, string(buf))
			return
		}
		for _, ch := range []byte{'r', 'b', '?'} {
			genShort(n, append(buf, ch))
		}
	}
	for n := 1; n <= 7; n++ {
		genShort(n, make([]byte, 0, n))
	}

	// Diverse short strings up to n = 20 and random strings up to n = 64
	rng := rand.New(rand.NewSource(42))
	wildcardPcts := []int{0, 20, 50, 85}
	for n := 1; n <= 20; n++ {
		for _, wp := range wildcardPcts {
			for trial := 0; trial < 10; trial++ {
				b := make([]byte, n)
				for i := 0; i < n; i++ {
					if rng.Intn(100) < wp {
						b[i] = '?'
					} else {
						b[i] = colors[rng.Intn(len(colors))]
					}
				}
				checkBarcode(t, string(b))
			}
		}
	}

	for n := 21; n <= 64; n++ {
		for _, wp := range wildcardPcts {
			for trial := 0; trial < 5; trial++ {
				b := make([]byte, n)
				for i := 0; i < n; i++ {
					if rng.Intn(100) < wp {
						b[i] = '?'
					} else {
						b[i] = colors[rng.Intn(len(colors))]
					}
				}
				checkBarcode(t, string(b))
			}
		}
	}

	// Larger deterministic strings crossing the NTT threshold (n = 600, 1024)
	for _, n := range []int{600, 1024} {
		for _, wp := range []int{0, 40, 80} {
			b := make([]byte, n)
			for i := 0; i < n; i++ {
				if rng.Intn(100) < wp {
					b[i] = '?'
				} else {
					b[i] = colors[rng.Intn(len(colors))]
				}
			}
			checkBarcode(t, string(b))
		}

		// Periodic with random wildcard masking
		period := 17
		base := make([]byte, period)
		for i := 0; i < period; i++ {
			base[i] = colors[rng.Intn(len(colors))]
		}
		b := make([]byte, n)
		for i := 0; i < n; i++ {
			if rng.Intn(100) < 35 {
				b[i] = '?'
			} else {
				b[i] = base[i%period]
			}
		}
		checkBarcode(t, string(b))
	}
}

func TestSolveDay04Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n\n "},
		{name: "unknown_letter", input: "rgbx"},
		{name: "uppercase", input: "RGB"},
		{name: "digit", input: "r1b"},
		{name: "punctuation", input: "r,g"},
		{name: "embedded_space", input: "r g b"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay04Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay04Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay04Part1(ctx, "rgbrgbrgbr\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay04Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 4, 1) to be registered")
	}

	combined := "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???\n"
	got, err := fn(context.Background(), combined)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}

func TestSolveDay04Part2Samples(t *testing.T) {
	part2Sample := strings.Join([]string{
		"rro??",
		"?g",
		"?g???",
		"??r?????",
		"??g?",
		"??",
		"yy?v?o",
		"???v",
		"b?g??",
		"?y??v?or",
		"????r?o",
		"??",
		"?????",
		"?r??v?r",
	}, "\n") + "\n"

	concatSample := "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r\n"

	for _, tc := range []struct {
		name  string
		input string
		want  string
	}{
		{name: "multiline_spec_sample", input: part2Sample, want: "16"},
		{name: "concatenated_spec_sample", input: concatSample, want: "16"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay04Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	part1Combined := strings.Join([]string{
		"rgbrgbrgbr",
		"?rv",
		"o??v???y",
		"??bg?v??",
		"??b?????",
		"???",
	}, "\n")
	concatPart1 := strings.ReplaceAll(part1Combined, "\n", "")
	wantPeriod := strconv.Itoa(bruteForceMinPeriod(concatPart1))
	got, err := solveDay04Part2(context.Background(), part1Combined+"\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != wantPeriod {
		t.Fatalf("got %q, want %q", got, wantPeriod)
	}
}

func TestSolveDay04Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single_color", input: "r", want: "1"},
		{name: "single_wildcard", input: "?", want: "1"},
		{name: "multiline_all_wildcards", input: "??\n???\n?\n", want: "1"},
		{name: "multiline_single_color", input: "r?\n?r\n??r\n", want: "1"},
		{name: "cross_newline_allows_period_2", input: "r?\n?b", want: "2"},
		{name: "cross_newline_forces_period_3", input: "r\n?\nb", want: "3"},
		{name: "crlf_blank_lines_and_whitespace", input: "  r?\r\n\r\n ?b  \r\n", want: "2"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay04Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("large_multiline_ntt_period_37", func(t *testing.T) {
		rng := rand.New(rand.NewSource(20260402))
		colors := []byte{'r', 'o', 'y', 'g', 'b', 'v'}
		const period = 37
		const totalLen = 50000
		base := make([]byte, period)
		for i := 0; i < period; i++ {
			base[i] = colors[rng.Intn(len(colors))]
		}

		concatBytes := make([]byte, totalLen)
		for i := 0; i < totalLen; i++ {
			if rng.Intn(100) < 50 {
				concatBytes[i] = '?'
			} else {
				concatBytes[i] = base[i%period]
			}
		}
		concat := string(concatBytes)
		if gotBrute := bruteForceMinPeriod(concat); gotBrute != period {
			t.Fatalf("test fixture bruteForceMinPeriod = %d, want %d", gotBrute, period)
		}

		var sb strings.Builder
		sb.Grow(totalLen + totalLen/80 + 2)
		for i := 0; i < totalLen; i += 80 {
			end := i + 80
			if end > totalLen {
				end = totalLen
			}
			sb.Write(concatBytes[i:end])
			sb.WriteByte('\n')
		}

		got, err := solveDay04Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "37" {
			t.Fatalf("got %q, want %q", got, "37")
		}
	})
}

func TestSolveDay04Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n\n "},
		{name: "unknown_letter", input: "rgbx"},
		{name: "uppercase", input: "RGB"},
		{name: "digit", input: "r1b"},
		{name: "punctuation", input: "r,g"},
		{name: "embedded_space", input: "r g b"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay04Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay04Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay04Part2(ctx, "rro??\n?g\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay04Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 4, 2) to be registered")
	}

	part2Sample := "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r\n"
	got, err := fn(context.Background(), part2Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}
