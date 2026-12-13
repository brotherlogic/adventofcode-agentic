package y2023

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day13SamplePattern1 = "" +
		"#.##..##.\n" +
		"..#.##.#.\n" +
		"##......#\n" +
		"##......#\n" +
		"..#.##.#.\n" +
		"..##..##.\n" +
		"#.#.##.#.\n"

	day13SamplePattern2 = "" +
		"#...##..#\n" +
		"#....#..#\n" +
		"..##..###\n" +
		"#####.##.\n" +
		"#####.##.\n" +
		"..##..###\n" +
		"#....#..#\n"

	day13Sample = day13SamplePattern1 + "\n" + day13SamplePattern2
)

func buildWideDay13Pattern(halfCols int) string {
	rows := make([][]byte, 7)
	totalCols := halfCols * 2
	for r := range rows {
		rows[r] = make([]byte, totalCols)
		for c := 0; c < halfCols; c++ {
			ch := byte('.')
			if ((c + 1) & (1 << r)) != 0 {
				ch = '#'
			}
			rows[r][c] = ch
			rows[r][totalCols-1-c] = ch
		}
	}
	var sb strings.Builder
	for _, row := range rows {
		sb.Write(row)
		sb.WriteByte('\n')
	}
	return sb.String()
}

func buildTallDay13Pattern(halfRows int) string {
	totalRows := halfRows * 2
	lines := make([]string, totalRows)
	for r := 0; r < halfRows; r++ {
		var row [7]byte
		for c := range row {
			if ((r + 1) & (1 << c)) != 0 {
				row[c] = '#'
			} else {
				row[c] = '.'
			}
		}
		s := string(row[:])
		lines[r] = s
		lines[totalRows-1-r] = s
	}
	return strings.Join(lines, "\n") + "\n"
}

func TestDay13Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 13, 1) solver to be registered")
	}
}

func TestSolveDay13Part1SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official two-pattern sample",
			input: day13Sample,
			want:  "405",
		},
		{
			name:  "sample pattern 1 vertical",
			input: day13SamplePattern1,
			want:  "5",
		},
		{
			name:  "sample pattern 2 horizontal",
			input: day13SamplePattern2,
			want:  "400",
		},
		{
			name: "vertical leftmost boundary c=1",
			input: "" +
				"..#\n" +
				"##.\n",
			want: "1",
		},
		{
			name: "vertical rightmost boundary c=cols-1",
			input: "" +
				"#..\n" +
				".##\n",
			want: "2",
		},
		{
			name: "horizontal topmost boundary r=1",
			input: "" +
				"#..\n" +
				"#..\n" +
				".#.\n",
			want: "100",
		},
		{
			name: "horizontal bottommost boundary r=rows-1",
			input: "" +
				".#.\n" +
				"#..\n" +
				"#..\n",
			want: "200",
		},
		{
			name:  "wide grid exceeding 64 columns",
			input: buildWideDay13Pattern(35),
			want:  "35",
		},
		{
			name:  "tall grid exceeding 64 rows",
			input: buildTallDay13Pattern(35),
			want:  "3500",
		},
		{
			name: "crlf and extra blank lines",
			input: "\r\n  \r\n" +
				strings.ReplaceAll(day13SamplePattern1, "\n", "\r\n") +
				"\r\n\r\n   \r\n" +
				strings.ReplaceAll(day13SamplePattern2, "\n", "\r\n") +
				"\r\n\r\n",
			want: "405",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay13Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay13Part1 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay13Part1Errors(t *testing.T) {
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
			input: "   \n\t\r\n  ",
		},
		{
			name: "ragged grid",
			input: "" +
				"#.#.\n" +
				"#.#\n",
		},
		{
			name: "invalid character",
			input: "" +
				"#.#\n" +
				"#.?\n",
		},
		{
			name: "no reflection line",
			input: "" +
				"#..\n" +
				".#.\n" +
				"..#\n",
		},
		{
			name: "multiple reflection lines",
			input: "" +
				"..\n" +
				"..\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay13Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay13Part1(ctx, day13Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

func transposeDay13Pattern(pattern string) string {
	lines := strings.Split(strings.TrimSuffix(pattern, "\n"), "\n")
	if len(lines) == 0 || len(lines[0]) == 0 {
		return ""
	}
	rows := len(lines)
	cols := len(lines[0])
	var sb strings.Builder
	for c := 0; c < cols; c++ {
		for r := 0; r < rows; r++ {
			sb.WriteByte(lines[r][c])
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func flipDay13Cell(pattern string, row, col int) string {
	lines := strings.Split(strings.TrimSuffix(pattern, "\n"), "\n")
	b := []byte(lines[row])
	if b[col] == '.' {
		b[col] = '#'
	} else {
		b[col] = '.'
	}
	lines[row] = string(b)
	return strings.Join(lines, "\n") + "\n"
}

func TestDay13Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 13, 2) solver to be registered")
	}
}

func TestSolveDay13Part2SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official two-pattern sample",
			input: day13Sample,
			want:  "400",
		},
		{
			name:  "sample pattern 1 horizontal smudge",
			input: day13SamplePattern1,
			want:  "300",
		},
		{
			name:  "sample pattern 2 horizontal smudge",
			input: day13SamplePattern2,
			want:  "100",
		},
		{
			name:  "transposed sample pattern 1 vertical smudge ignoring old horizontal reflection",
			input: transposeDay13Pattern(day13SamplePattern1),
			want:  "3",
		},
		{
			name: "vertical leftmost boundary c=1",
			input: "" +
				"#...\n" +
				"###.\n" +
				"...#\n",
			want: "1",
		},
		{
			name: "vertical rightmost boundary c=cols-1",
			input: "" +
				"...#\n" +
				".###\n" +
				"#...\n",
			want: "3",
		},
		{
			name: "horizontal topmost boundary r=1",
			input: "" +
				"##.\n" +
				".#.\n" +
				".#.\n" +
				"..#\n",
			want: "100",
		},
		{
			name: "horizontal bottommost boundary r=rows-1",
			input: "" +
				"..#\n" +
				".#.\n" +
				".#.\n" +
				"##.\n",
			want: "300",
		},
		{
			name:  "wide grid exceeding 64 columns with smudge",
			input: flipDay13Cell(buildWideDay13Pattern(35), 3, 10),
			want:  "35",
		},
		{
			name:  "tall grid exceeding 64 rows with smudge",
			input: flipDay13Cell(buildTallDay13Pattern(35), 10, 3),
			want:  "3500",
		},
		{
			name: "crlf and extra blank lines",
			input: "\r\n  \r\n" +
				strings.ReplaceAll(day13SamplePattern1, "\n", "\r\n") +
				"\r\n\r\n   \r\n" +
				strings.ReplaceAll(day13SamplePattern2, "\n", "\r\n") +
				"\r\n\r\n",
			want: "400",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay13Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay13Part2 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay13Part2Errors(t *testing.T) {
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
			input: "   \n\t\r\n  ",
		},
		{
			name: "ragged grid",
			input: "" +
				"#.#.\n" +
				"#.#\n",
		},
		{
			name: "invalid character",
			input: "" +
				"#.#\n" +
				"#.?\n",
		},
		{
			name: "no smudge reflection line (only exact reflections)",
			input: "" +
				"...\n" +
				"...\n",
		},
		{
			name: "no smudge reflection line (all splits have >=2 diffs)",
			input: "" +
				"#..\n" +
				".#.\n" +
				"..#\n",
		},
		{
			name: "multiple smudge reflection lines",
			input: "" +
				"#.\n" +
				"..\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay13Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay13Part2(ctx, day13Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}
