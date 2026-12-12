package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day08SampleInput = `be cfbegad cbdgef fgaecd cgeb fdcge agebfd fecdb fabcd edb | fdgacbe cefdb cefbgd gcbe
edbfga begcd cbg gc gcadebf fbgde acbgfd abcde gfcbed gfec | fcgedb cgb dgebacf gc
fgaebd cg bdaec gdafb agbcfd gdcbef bgcad gfac gcb cdgabef | cg cg fdcagb cbg
fbegcd cbd adcefb dageb afcb bc aefdc ecdab fgdeca fcdbega | efabcd cedba gadfec cb
aecbfdg fbg gf bafeg dbefa fcge gcbea fcaegb dgceab fcbdga | gecf egdcabf bgf bfgea
fgeab ca afcebg bdacfeg cfaedg gcfdb baec bfadeg bafgc acf | gebdcfa ecba ca fadegcb
dbcfg fgd bdegcaf fgec aegbdf ecdfab fbedc dacgb gdcebf gf | cefg dcbef fcge gbcadfe
bdfegc cbegaf gecbf dfcage bdacg ed bedf ced adcbefg gebcd | ed bcgafe cdgba cbgef
egadfb cdbfeg cegd fecab cgb gbdefca cg fgcdab egfdb bfceg | gbdfcae bgc cg cgb
gcafb gcf dcaebfg ecagb gf abcdeg gaef cafbge fdbac fegbdc | fgae cfgab fg bagce
`

const day08SingleLineSample = "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cdfeb fcadb cdfeb cdbaf\n"

func TestDay08Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 8, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 8, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 8, 1) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day08SampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day08SampleInput,
			want:  "26",
		},
		{
			name:  "single_line_none_unique",
			input: day08SingleLineSample,
			want:  "0",
		},
		{
			name:  "single_line_all_unique",
			input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | ab dab eafb acedgfb\n",
			want:  "4",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "26",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay08Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 8, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_pipe", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab cdfeb fcadb cdfeb cdbaf"},
		{name: "multiple_pipes", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cdfeb fcadb | cdfeb cdbaf"},
		{name: "too_few_patterns", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb | cdfeb fcadb cdfeb cdbaf"},
		{name: "too_many_patterns", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab abc | cdfeb fcadb cdfeb cdbaf"},
		{name: "too_few_outputs", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cdfeb fcadb cdfeb"},
		{name: "too_many_outputs", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cdfeb fcadb cdfeb cdbaf ab"},
		{name: "invalid_segment_h", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cdfeb fcadh cdfeb cdbaf"},
		{name: "invalid_segment_uppercase", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cdfeb fcadB cdfeb cdbaf"},
		{name: "duplicate_segment_in_pattern", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb aa | cdfeb fcadb cdfeb cdbaf"},
		{name: "pattern_too_short", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb a | cdfeb fcadb cdfeb cdbaf"},
		{name: "duplicate_left_pattern", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb ba ab | cdfeb fcadb cdfeb cdbaf"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay08Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 8, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day08SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay08Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 8, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 8, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part2SingleLineDecodes(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 8, 2) to be registered")
	}

	lines := strings.Split(strings.TrimSpace(day08SampleInput), "\n")
	wantLines := []string{
		"8394",
		"9781",
		"1197",
		"9361",
		"4873",
		"8418",
		"4548",
		"1625",
		"8717",
		"4315",
	}
	if len(lines) != len(wantLines) {
		t.Fatalf("expected %d sample lines, got %d", len(wantLines), len(lines))
	}

	for i, line := range lines {
		got, err := fn(context.Background(), line)
		if err != nil {
			t.Fatalf("line %d unexpected error: %v", i+1, err)
		}
		if got != wantLines[i] {
			t.Fatalf("line %d got %q, want %q", i+1, got, wantLines[i])
		}
	}

	got, err := fn(context.Background(), day08SingleLineSample)
	if err != nil {
		t.Fatalf("single line sample unexpected error: %v", err)
	}
	if got != "5353" {
		t.Fatalf("single line sample got %q, want %q", got, "5353")
	}
}

func TestDay08Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 8, 2) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day08SampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day08SampleInput,
			want:  "61229",
		},
		{
			name:  "single_line_sample",
			input: day08SingleLineSample,
			want:  "5353",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "61229",
		},
		{
			name:  "leading_zero_output",
			input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cagedb ab gcdfa fbcad\n",
			want:  "123",
		},
		{
			name:  "all_zero_output",
			input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cagedb cagedb cagedb cagedb\n",
			want:  "0",
		},
		{
			name:  "standard_unscrambled_wiring",
			input: "abcefg cf acdeg acdfg bcdf abdfg abdefg acf abcdefg abcdfg | cf acdeg acdfg bcdf\n",
			want:  "1234",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay08Part2AllWirePermutations(t *testing.T) {
	// Canonical segment masks for digits 0..9 in standard a..g layout:
	// a=bit0, b=bit1, c=bit2, d=bit3, e=bit4, f=bit5, g=bit6.
	canonical := [10]uint8{
		0b1110111, // 0: abcefg
		0b0100100, // 1: cf
		0b1011101, // 2: acdeg
		0b1101101, // 3: acdfg
		0b0101110, // 4: bcdf
		0b1101011, // 5: abdfg
		0b1111011, // 6: abdefg
		0b0100101, // 7: acf
		0b1111111, // 8: abcdefg
		0b1101111, // 9: abcdfg
	}

	permuteMask := func(m uint8, perm [7]uint8) uint8 {
		var out uint8
		for seg := range 7 {
			if m&(1<<seg) != 0 {
				out |= 1 << perm[seg]
			}
		}
		return out
	}

	var count int
	var perm [7]uint8
	var used [7]bool
	var dfs func(idx int)
	dfs = func(idx int) {
		if idx == 7 {
			count++
			var entry day08Entry
			for d := range 10 {
				// Shuffle pattern order slightly via (d*3)%10 so order is non-canonical.
				entry.patterns[(d*3)%10] = permuteMask(canonical[d], perm)
			}
			d0 := count % 10
			d1 := (count + 1) % 10
			d2 := (count + 4) % 10
			d3 := (count + 7) % 10
			entry.outputs = [4]uint8{
				permuteMask(canonical[d0], perm),
				permuteMask(canonical[d1], perm),
				permuteMask(canonical[d2], perm),
				permuteMask(canonical[d3], perm),
			}
			want := int64(d0*1000 + d1*100 + d2*10 + d3)
			got, err := decodeDay08Entry(entry)
			if err != nil {
				t.Fatalf("perm %v unexpected error: %v", perm, err)
			}
			if got != want {
				t.Fatalf("perm %v got %d, want %d", perm, got, want)
			}
			return
		}
		for s := range uint8(7) {
			if used[s] {
				continue
			}
			used[s] = true
			perm[idx] = s
			dfs(idx + 1)
			used[s] = false
		}
	}
	dfs(0)

	if count != 5040 {
		t.Fatalf("expected 5040 permutations, ran %d", count)
	}
}

func TestDay08Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 8, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_pipe", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab cdfeb fcadb cdfeb cdbaf"},
		{name: "multiple_pipes", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cdfeb fcadb | cdfeb cdbaf"},
		{name: "too_few_patterns", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb | cdfeb fcadb cdfeb cdbaf"},
		{name: "too_many_patterns", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab abc | cdfeb fcadb cdfeb cdbaf"},
		{name: "too_few_outputs", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cdfeb fcadb cdfeb"},
		{name: "too_many_outputs", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cdfeb fcadb cdfeb cdbaf ab"},
		{name: "invalid_segment_h", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cdfeb fcadh cdfeb cdbaf"},
		{name: "invalid_segment_uppercase", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | cdfeb fcadB cdfeb cdbaf"},
		{name: "duplicate_segment_in_pattern", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb aa | cdfeb fcadb cdfeb cdbaf"},
		{name: "pattern_too_short", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb a | cdfeb fcadb cdfeb cdbaf"},
		{name: "duplicate_left_pattern", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb ba ab | cdfeb fcadb cdfeb cdbaf"},
		{name: "wrong_length_distribution", input: "ab cd gcdfa fbcad cdfbe cefabd cdfgeb eafb cagedb acedgfb | cdfeb fcadb cdfeb cdbaf"},
		{name: "d1_not_subset_of_d7", input: "ab cde eafb acedgfb cdfbe gcdfa fbcad cefabd cdfgeb cagedb | cdfeb fcadb cdfeb cdbaf"},
		{name: "inconsistent_6seg_pattern", input: "ab dab eafb acedgfb cdfbe gcdfa fbcad cefabd cdfgeb cegfab | cdfeb fcadb cdfeb cdbaf"},
		{name: "inconsistent_5seg_pattern", input: "ab dab eafb acedgfb cdfbe gcdfa acdef cefabd cdfgeb cagedb | cdfeb fcadb cdfeb cdbaf"},
		{name: "output_not_in_patterns", input: "acedgfb cdfbe gcdfa fbcad dab cefabd cdfgeb eafb cagedb ab | abc cdfeb fcadb cdbaf"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay08Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 8, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day08SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
