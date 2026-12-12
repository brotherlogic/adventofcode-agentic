package y2021

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day13SampleInput = `6,10
0,14
9,10
0,3
10,4
4,11
6,0
6,12
4,1
0,13
10,12
3,4
3,0
8,4
1,10
2,14
8,10
9,0

fold along y=7
fold along x=5
`

func TestDay13Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 13, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 1) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day13SampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day13SampleInput,
			want:  "17",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "17",
		},
		{
			name:  "first_fold_vertical_x",
			input: "0,0\n10,0\n2,1\n8,1\n4,2\n7,2\n\nfold along x=5\n",
			want:  "4",
		},
		{
			name:  "ignores_subsequent_folds",
			input: "0,0\n10,0\n0,8\n\nfold along y=5\nfold along x=5\n",
			want:  "3",
		},
		{
			name:  "duplicate_input_dots",
			input: "1,1\n1,1\n0,5\n\nfold along y=3\n",
			want:  "2",
		},
		{
			name:  "dots_all_on_unchanged_side",
			input: "0,0\n1,2\n2,3\n\nfold along y=5\n",
			want:  "3",
		},
		{
			name:  "dots_all_folded_over",
			input: "0,8\n0,8\n2,7\n\nfold along y=5\n",
			want:  "2",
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

func TestDay13Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_folds", input: "0,0\n1,2\n"},
		{name: "missing_dots", input: "fold along y=5\n"},
		{name: "dot_after_fold", input: "0,0\nfold along y=5\n1,1\n"},
		{name: "missing_comma", input: "10\nfold along y=5\n"},
		{name: "extra_comma", input: "1,2,3\nfold along y=5\n"},
		{name: "non_integer_x", input: "a,2\nfold along y=5\n"},
		{name: "non_integer_y", input: "1,b\nfold along y=5\n"},
		{name: "negative_x", input: "-1,2\nfold along y=5\n"},
		{name: "negative_y", input: "1,-2\nfold along y=5\n"},
		{name: "wrong_fold_prefix", input: "0,0\nfold y=5\n"},
		{name: "invalid_fold_axis", input: "0,0\nfold along z=3\n"},
		{name: "missing_fold_equals", input: "0,0\nfold along y 5\n"},
		{name: "non_integer_fold_pos", input: "0,0\nfold along y=abc\n"},
		{name: "negative_fold_pos", input: "0,0\nfold along x=-1\n"},
		{name: "dot_on_y_fold_line", input: "0,5\nfold along y=5\n"},
		{name: "dot_on_x_fold_line", input: "5,0\nfold along x=5\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay13Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day13SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

var testDay13Glyphs5x6 = map[byte][]string{
	'A': {".##..", "#..#.", "#..#.", "####.", "#..#.", "#..#."},
	'B': {"###..", "#..#.", "###..", "#..#.", "#..#.", "###.."},
	'C': {".##..", "#..#.", "#....", "#....", "#..#.", ".##.."},
	'D': {"###..", "#..#.", "#..#.", "#..#.", "#..#.", "###.."},
	'E': {"####.", "#....", "###..", "#....", "#....", "####."},
	'F': {"####.", "#....", "###..", "#....", "#....", "#...."},
	'G': {".##..", "#..#.", "#....", "#.##.", "#..#.", ".###."},
	'H': {"#..#.", "#..#.", "####.", "#..#.", "#..#.", "#..#."},
	'I': {".###.", "..#..", "..#..", "..#..", "..#..", ".###."},
	'J': {"..##.", "...#.", "...#.", "...#.", "#..#.", ".##.."},
	'K': {"#..#.", "#.#..", "##...", "#.#..", "#.#..", "#..#."},
	'L': {"#....", "#....", "#....", "#....", "#....", "####."},
	'O': {".##..", "#..#.", "#..#.", "#..#.", "#..#.", ".##.."},
	'P': {"###..", "#..#.", "#..#.", "###..", "#....", "#...."},
	'R': {"###..", "#..#.", "#..#.", "###..", "#.#..", "#..#."},
	'S': {".###.", "#....", "#....", ".##..", "...#.", "###.."},
	'U': {"#..#.", "#..#.", "#..#.", "#..#.", "#..#.", ".##.."},
	'Y': {"#...#", "#...#", ".#.#.", "..#..", "..#..", "..#.."},
	'Z': {"####.", "...#.", "..#..", ".#...", "#....", "####."},
}

func renderTestDay13Rows(word string, glyphs map[byte][]string) []string {
	rows := make([]string, 6)
	for y := 0; y < 6; y++ {
		var line strings.Builder
		for i := 0; i < len(word); i++ {
			g, ok := glyphs[word[i]]
			if !ok {
				panic(fmt.Sprintf("missing test glyph for %c", word[i]))
			}
			line.WriteString(g[y])
		}
		rows[y] = line.String()
	}
	return rows
}

func buildTestDay13FoldedInput(rows []string, offsetX, offsetY int, folds []day13Fold, duplicateFirst bool) string {
	type pt struct{ x, y int }
	pts := make([]pt, 0)
	for y, row := range rows {
		for x := 0; x < len(row); x++ {
			if row[x] == '#' {
				pts = append(pts, pt{x: x + offsetX, y: y + offsetY})
			}
		}
	}

	// Unfold in reverse order so applying folds forward restores the rendered pattern.
	for i := len(folds) - 1; i >= 0; i-- {
		f := folds[i]
		var next []pt
		for j, p := range pts {
			if j%2 == 0 {
				next = append(next, p)
				if duplicateFirst && j == 0 {
					// Add mirrored duplicate that folds onto the same dot.
					switch f.axis {
					case 'x':
						next = append(next, pt{x: 2*f.pos - p.x, y: p.y})
					case 'y':
						next = append(next, pt{x: p.x, y: 2*f.pos - p.y})
					}
				}
				continue
			}
			switch f.axis {
			case 'x':
				next = append(next, pt{x: 2*f.pos - p.x, y: p.y})
			case 'y':
				next = append(next, pt{x: p.x, y: 2*f.pos - p.y})
			}
		}
		pts = next
	}

	var b strings.Builder
	for _, p := range pts {
		b.WriteString(strconv.Itoa(p.x))
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(p.y))
		b.WriteByte('\n')
	}
	b.WriteByte('\n')
	for _, f := range folds {
		b.WriteString("fold along ")
		b.WriteByte(f.axis)
		b.WriteByte('=')
		b.WriteString(strconv.Itoa(f.pos))
		b.WriteByte('\n')
	}
	return b.String()
}

func TestDay13Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 13, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 2) to be registered")
	}

	altGlyphs := make(map[byte][]string, len(testDay13Glyphs5x6))
	for k, v := range testDay13Glyphs5x6 {
		altGlyphs[k] = v
	}
	altGlyphs['I'] = []string{"###..", ".#...", ".#...", ".#...", ".#...", "###.."}
	altGlyphs['S'] = []string{".###.", "#....", ".##..", "...#.", "...#.", "###.."}
	altGlyphs['Y'] = []string{"#.#..", "#.#..", ".#...", ".#...", ".#...", ".#..."}

	standardFolds := []day13Fold{
		{axis: 'x', pos: 655},
		{axis: 'y', pos: 447},
		{axis: 'x', pos: 327},
		{axis: 'y', pos: 223},
		{axis: 'x', pos: 163},
		{axis: 'y', pos: 111},
		{axis: 'x', pos: 81},
		{axis: 'y', pos: 55},
		{axis: 'x', pos: 40},
		{axis: 'y', pos: 27},
		{axis: 'y', pos: 13},
		{axis: 'y', pos: 6},
	}

	word1Input := buildTestDay13FoldedInput(renderTestDay13Rows("ABCDEFGH", testDay13Glyphs5x6), 0, 0, standardFolds, true)
	word2Input := buildTestDay13FoldedInput(renderTestDay13Rows("IJKLOPRS", testDay13Glyphs5x6), 0, 0, standardFolds[:4], true)
	word3Input := buildTestDay13FoldedInput(renderTestDay13Rows("UZISYA", altGlyphs), 0, 0, []day13Fold{{axis: 'x', pos: 40}, {axis: 'y', pos: 10}}, false)
	// Fixed-stride fallback: 5-wide Y followed immediately by A (no blank column between Y and A).
	fixedStrideInput := buildTestDay13FoldedInput(renderTestDay13Rows("YA", testDay13Glyphs5x6), 0, 0, []day13Fold{{axis: 'x', pos: 15}, {axis: 'y', pos: 7}}, false)
	// Fixed-stride with leftPad = 1 (leading dot column trimmed during bounding-box normalization, e.g. '.##..' -> '##..').
	leftPadRows := make([]string, 6)
	cRows := renderTestDay13Rows("CA", testDay13Glyphs5x6)
	yRows := renderTestDay13Rows("Y", testDay13Glyphs5x6)
	for r := 0; r < 6; r++ {
		// Combine 'C' (starts with '.') + 'Y' (5-wide) + 'A' (starts with '.') so tight fails on 'YA' and fixed-stride needs leftPad=1.
		leftPadRows[r] = cRows[r][:5] + yRows[r] + cRows[r][5:]
	}
	leftPadInput := buildTestDay13FoldedInput(leftPadRows, 0, 0, []day13Fold{{axis: 'x', pos: 20}, {axis: 'y', pos: 8}}, false)
	shiftedInput := buildTestDay13FoldedInput(renderTestDay13Rows("ZPUH", testDay13Glyphs5x6), 2, 1, []day13Fold{{axis: 'x', pos: 25}, {axis: 'y', pos: 10}}, true)
	crlfInput := "\r\n" + strings.ReplaceAll(strings.TrimSpace(word1Input), "\n", "\r\n\r\n") + "\r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "eight_letters_ABCDEFGH", input: word1Input, want: "ABCDEFGH"},
		{name: "eight_letters_IJKLOPRS", input: word2Input, want: "IJKLOPRS"},
		{name: "alt_glyphs_UZISYA", input: word3Input, want: "UZISYA"},
		{name: "fixed_stride_adjacent_YA", input: fixedStrideInput, want: "YA"},
		{name: "fixed_stride_leftpad1_CYA", input: leftPadInput, want: "CYA"},
		{name: "shifted_origin_ZPUH", input: shiftedInput, want: "ZPUH"},
		{name: "crlf_and_blank_lines", input: crlfInput, want: "ABCDEFGH"},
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

func TestDay13Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 2) to be registered")
	}

	unrecognizedRows := []string{
		"#####",
		"#####",
		"#####",
		"#####",
		"#####",
		"#####",
	}
	unrecognizedInput := buildTestDay13FoldedInput(unrecognizedRows, 0, 0, []day13Fold{{axis: 'y', pos: 10}}, false)

	// Dots spanning width > 256 after folding.
	wideInput := "0,0\n300,5\n\nfold along y=10\n"

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_folds", input: "0,0\n1,2\n"},
		{name: "missing_dots", input: "fold along y=5\n"},
		{name: "dot_after_fold", input: "0,0\nfold along y=5\n1,1\n"},
		{name: "dot_on_second_fold_line", input: "0,0\n8,1\n0,5\n\nfold along y=7\nfold along x=5\n5,2\n"},
		{name: "dot_on_second_fold_line_after_first_fold", input: "0,0\n5,1\n\nfold along y=7\nfold along x=5\n"},
		{name: "sample_square_height_5", input: day13SampleInput},
		{name: "unrecognized_glyph", input: unrecognizedInput},
		{name: "excessive_width", input: wideInput},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.name, got)
			}
		})
	}
}

func TestDay13Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day13SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
