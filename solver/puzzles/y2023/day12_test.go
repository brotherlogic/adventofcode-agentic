package y2023

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day12Sample = "" +
	"???.### 1,1,3\n" +
	".??..??...?##. 1,1,3\n" +
	"?#?#?#?#?#?#?#? 1,3,1,6\n" +
	"????.#...#... 4,1,1\n" +
	"????.######..#####. 1,6,5\n" +
	"?###???????? 3,2,1\n"

func TestDay12Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 12, 1) solver to be registered")
	}
}

func TestSolveDay12Part1Samples(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		want      string
		skipNaive bool
	}{
		{
			name:  "official sample",
			input: day12Sample,
			want:  "21",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n   \r\n" +
				strings.ReplaceAll(day12Sample, "\n", "\r\n") +
				"\r\n",
			want: "21",
		},
		{
			name:  "sample row 1",
			input: "???.### 1,1,3\n",
			want:  "1",
		},
		{
			name:  "sample row 2",
			input: ".??..??...?##. 1,1,3\n",
			want:  "4",
		},
		{
			name:  "sample row 3",
			input: "?#?#?#?#?#?#?#? 1,3,1,6\n",
			want:  "1",
		},
		{
			name:  "sample row 4",
			input: "????.#...#... 4,1,1\n",
			want:  "1",
		},
		{
			name:  "sample row 5",
			input: "????.######..#####. 1,6,5\n",
			want:  "4",
		},
		{
			name:  "sample row 6",
			input: "?###???????? 3,2,1\n",
			want:  "10",
		},
		{
			name: "known complete rows without unknowns",
			input: "#.#.### 1,1,3\n" +
				".#...#....###. 1,1,3\n" +
				".#.###.#.###### 1,3,1,6\n" +
				"####.#...#... 4,1,1\n" +
				"#....######..#####. 1,6,5\n" +
				".###.##....# 3,2,1\n",
			want: "6",
		},
		{
			name:  "all unknowns single group",
			input: "???? 2\n",
			want:  "3",
		},
		{
			name:  "impossible too many damaged",
			input: "### 1,1\n",
			want:  "0",
		},
		{
			name:  "impossible all operational",
			input: "... 1\n",
			want:  "0",
		},
		{
			name:  "impossible separated damaged",
			input: "#.# 3\n",
			want:  "0",
		},
		{
			name:  "single damaged boundary",
			input: "# 1\n",
			want:  "1",
		},
		{
			name:  "single unknown boundary",
			input: "? 1\n",
			want:  "1",
		},
		{
			name:  "leading operational boundary",
			input: ".# 1\n",
			want:  "1",
		},
		{
			name:  "trailing operational boundary",
			input: "#. 1\n",
			want:  "1",
		},
		{
			name:  "centered damaged with surrounding unknowns",
			input: "??#?? 2\n",
			want:  "2",
		},
		{
			name:      "larger unknown pattern dp performance",
			input:     "???????????????????? 1,1,1,1,1\n",
			want:      "4368", // C(20-5+1, 5) = C(16, 5) = 4368
			skipNaive: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay12Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			if !tc.skipNaive && maxUnknownsInInput(tc.input) <= 16 {
				refGot, err := sumDay12NaiveReference(tc.input)
				if err != nil {
					t.Fatalf("reference helper error: %v", err)
				}
				if got != refGot {
					t.Fatalf("solver %q disagreed with naive reference %q", got, refGot)
				}
			}
		})
	}
}

func maxUnknownsInInput(input string) int {
	maxQ := 0
	for _, rawLine := range strings.Split(input, "\n") {
		q := strings.Count(rawLine, "?")
		if q > maxQ {
			maxQ = q
		}
	}
	return maxQ
}

func sumDay12NaiveReference(input string) (string, error) {
	var total int64
	for _, rawLine := range strings.Split(input, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return "", errors.New("invalid line")
		}
		pattern := fields[0]
		groupStrs := strings.Split(fields[1], ",")
		groups := make([]int, len(groupStrs))
		for i, gs := range groupStrs {
			v, err := strconv.Atoi(gs)
			if err != nil {
				return "", err
			}
			groups[i] = v
		}
		total += countDay12NaiveRow([]byte(pattern), 0, groups)
	}
	return strconv.FormatInt(total, 10), nil
}

func countDay12NaiveRow(buf []byte, idx int, groups []int) int64 {
	for idx < len(buf) && buf[idx] != '?' {
		idx++
	}
	if idx == len(buf) {
		if matchesDay12Groups(buf, groups) {
			return 1
		}
		return 0
	}
	buf[idx] = '.'
	c := countDay12NaiveRow(buf, idx+1, groups)
	buf[idx] = '#'
	c += countDay12NaiveRow(buf, idx+1, groups)
	buf[idx] = '?'
	return c
}

func matchesDay12Groups(buf []byte, groups []int) bool {
	var runs []int
	cur := 0
	for _, b := range buf {
		if b == '#' {
			cur++
		} else if cur > 0 {
			runs = append(runs, cur)
			cur = 0
		}
	}
	if cur > 0 {
		runs = append(runs, cur)
	}
	if len(runs) != len(groups) {
		return false
	}
	for i := range runs {
		if runs[i] != groups[i] {
			return false
		}
	}
	return true
}

func TestSolveDay12Part1Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n"},
		{name: "missing groups field", input: "???.###\n"},
		{name: "extra fields", input: "???.### 1,1,3 extra\n"},
		{name: "invalid spring character", input: "??x.### 1,1,3\n"},
		{name: "invalid group alpha", input: "???.### 1,a,3\n"},
		{name: "invalid group empty token", input: "???.### 1,,3\n"},
		{name: "invalid group zero", input: "???.### 0,1\n"},
		{name: "invalid group negative", input: "???.### -1\n"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay12Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay12Part1(ctx, day12Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}

func TestDay12Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 12, 2) solver to be registered")
	}
}

func TestUnfoldDay12Row(t *testing.T) {
	cases := []struct {
		name        string
		row         day12Row
		copies      int
		wantPattern string
		wantGroups  []int
	}{
		{
			name:        "single copy preserves row",
			row:         day12Row{pattern: ".#", groups: []int{1}},
			copies:      1,
			wantPattern: ".#",
			wantGroups:  []int{1},
		},
		{
			name:        "example row five copies",
			row:         day12Row{pattern: ".#", groups: []int{1}},
			copies:      5,
			wantPattern: ".#?.#?.#?.#?.#",
			wantGroups:  []int{1, 1, 1, 1, 1},
		},
		{
			name:        "sample row 1 five copies",
			row:         day12Row{pattern: "???.###", groups: []int{1, 1, 3}},
			copies:      5,
			wantPattern: "???.###????.###????.###????.###????.###",
			wantGroups:  []int{1, 1, 3, 1, 1, 3, 1, 1, 3, 1, 1, 3, 1, 1, 3},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := unfoldDay12Row(tc.row, tc.copies)
			if got.pattern != tc.wantPattern {
				t.Fatalf("pattern = %q, want %q", got.pattern, tc.wantPattern)
			}
			if !reflect.DeepEqual(got.groups, tc.wantGroups) {
				t.Fatalf("groups = %v, want %v", got.groups, tc.wantGroups)
			}
		})
	}
}

func TestSolveDay12Part2Samples(t *testing.T) {
	cases := []struct {
		name          string
		input         string
		want          string
		naiveUnfolded string
	}{
		{
			name:  "official sample",
			input: day12Sample,
			want:  "525152",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n   \r\n" +
				strings.ReplaceAll(day12Sample, "\n", "\r\n") +
				"\r\n",
			want: "525152",
		},
		{
			name:  "sample row 1",
			input: "???.### 1,1,3\n",
			want:  "1",
		},
		{
			name:  "sample row 2",
			input: ".??..??...?##. 1,1,3\n",
			want:  "16384",
		},
		{
			name:  "sample row 3",
			input: "?#?#?#?#?#?#?#? 1,3,1,6\n",
			want:  "1",
		},
		{
			name:  "sample row 4",
			input: "????.#...#... 4,1,1\n",
			want:  "16",
		},
		{
			name:  "sample row 5",
			input: "????.######..#####. 1,6,5\n",
			want:  "2500",
		},
		{
			name:  "sample row 6",
			input: "?###???????? 3,2,1\n",
			want:  "506250",
		},
		{
			name:          "leading operational small unfolded cross-check",
			input:         ".# 1\n",
			want:          "1",
			naiveUnfolded: ".#?.#?.#?.#?.# 1,1,1,1,1\n",
		},
		{
			name:          "single damaged small unfolded cross-check",
			input:         "# 1\n",
			want:          "1",
			naiveUnfolded: "#?#?#?#?# 1,1,1,1,1\n",
		},
		{
			name:  "impossible too many damaged",
			input: "### 1,1\n",
			want:  "0",
		},
		{
			name:  "impossible all operational",
			input: "... 1\n",
			want:  "0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay12Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			if tc.naiveUnfolded != "" {
				refGot, err := sumDay12NaiveReference(tc.naiveUnfolded)
				if err != nil {
					t.Fatalf("reference helper error: %v", err)
				}
				if got != refGot {
					t.Fatalf("solver %q disagreed with naive reference %q", got, refGot)
				}
			}
		})
	}
}

func TestSolveDay12Part2Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n"},
		{name: "invalid spring character", input: "??x.### 1,1,3\n"},
		{name: "invalid group alpha", input: "???.### 1,a,3\n"},
		{name: "invalid group zero", input: "???.### 0,1\n"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay12Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay12Part2(ctx, day12Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}
