package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day11ExampleProgram = "3,100,1005,100,63,104,1,104,0,3,100,1005,100,63,104,0,104,0,3,100,1005,100,63,104,1,104,0,3,100,1005,100,63,104,1,104,0,3,100,1006,100,63,104,0,104,1,3,100,1005,100,63,104,1,104,0,3,100,1005,100,63,104,1,104,0,99"

func TestDay11Example(t *testing.T) {
	t.Run("solveDay11Part1 returns 6 for spec example", func(t *testing.T) {
		got, err := solveDay11Part1(context.Background(), day11ExampleProgram+"\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "6" {
			t.Fatalf("got %q, want %q", got, "6")
		}
	})

	t.Run("runDay11Robot tracks final panel colors and count", func(t *testing.T) {
		program, err := parseDay05Program(context.Background(), day11ExampleProgram)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		panels, paintedCount, err := runDay11Robot(context.Background(), program, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if paintedCount != 6 {
			t.Fatalf("got paintedCount=%d, want 6", paintedCount)
		}

		wantPanels := map[day11Point]int64{
			{x: 0, y: 0}:  0,
			{x: -1, y: 0}: 0,
			{x: -1, y: 1}: 1,
			{x: 0, y: 1}:  1,
			{x: 1, y: 0}:  1,
			{x: 1, y: -1}: 1,
		}
		if len(panels) != len(wantPanels) {
			t.Fatalf("got %d panels (%v), want %d (%v)", len(panels), panels, len(wantPanels), wantPanels)
		}
		for pt, wantColor := range wantPanels {
			gotColor, ok := panels[pt]
			if !ok {
				t.Fatalf("missing panel %+v", pt)
			}
			if gotColor != wantColor {
				t.Fatalf("panel %+v color = %d, want %d", pt, gotColor, wantColor)
			}
		}
	})
}

func TestDay11RelativeBaseAnd64Bit(t *testing.T) {
	// Uses relative base (opcode 9), relative input (203), relative output (204),
	// and 64-bit multiplication to derive color 1 and turn 0/1 across two panels.
	// 1102, 1000000000, 1000000000, 100 -> mem[100] = 1000000000000000000
	// 109, 100 -> relBase = 100
	// 203, 1 -> mem[101] = camera(0)
	// 22108, 0, 1, 2 -> mem[102] = (mem[100] == mem[101]) ? 1 : 0 (0)
	// 22107, 1, 0, 3 -> mem[103] = (mem[101] < mem[100]) ? 1 : 0 (1)
	// 204, 3 -> paint 1
	// 204, 2 -> turn 0 (left) -> moves to (-1,0)
	// 203, 1 -> mem[101] = camera(0)
	// 204, 2 -> paint 0
	// 204, 3 -> turn 1 (right) -> moves to (-1,-1)
	// 99
	program := "1102,1000000000,1000000000,100,109,100,203,1,22108,0,1,2,22107,1,0,3,204,3,204,2,203,1,204,2,204,3,99"
	got, err := solveDay11Part1(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestDay11EdgeCases(t *testing.T) {
	t.Run("immediate halt paints zero panels", func(t *testing.T) {
		got, err := solveDay11Part1(context.Background(), "99")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("repainting same panel counts unique panels", func(t *testing.T) {
		// Step 1: (0,0) paint 1, turn right -> (1,0) facing Right
		// Step 2: (1,0) paint 1, turn right -> (1,1) facing Down
		// Step 3: (1,1) paint 0, turn right -> (0,1) facing Left
		// Step 4: (0,1) paint 1, turn right -> (0,0) facing Up
		// Step 5: (0,0) paint 0 (repaint!), turn left -> (-1,0) facing Left
		program := "104,1,104,1,104,1,104,1,104,0,104,1,104,1,104,1,3,50,104,0,104,0,99"
		got, err := solveDay11Part1(context.Background(), program)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "4" {
			t.Fatalf("got %q, want %q", got, "4")
		}
	})
}

func TestDay11ErrorsAndRegistry(t *testing.T) {
	errCases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "invalid paint color 2",
			input:   "104,2,104,0,99",
			wantErr: "invalid paint color",
		},
		{
			name:    "invalid paint color -1",
			input:   "104,-1,104,0,99",
			wantErr: "invalid paint color",
		},
		{
			name:    "invalid turn direction 2",
			input:   "104,1,104,2,99",
			wantErr: "invalid turn direction",
		},
		{
			name:    "invalid turn direction -1",
			input:   "104,1,104,-1,99",
			wantErr: "invalid turn direction",
		},
		{
			name:    "incomplete output pair",
			input:   "104,1,99",
			wantErr: "incomplete output pair",
		},
		{
			name:    "empty input",
			input:   "   \n",
			wantErr: "empty input",
		},
		{
			name:    "malformed integer",
			input:   "1,abc,99",
			wantErr: "invalid integer",
		},
	}

	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := solveDay11Part1(context.Background(), tc.input)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay11Part1(ctx, day11ExampleProgram)
		if err == nil {
			t.Fatalf("expected error on cancelled context, got nil")
		}
	})

	t.Run("registry registration", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 11, Part: 1})
		if !ok || fn == nil {
			t.Fatalf("expected (2019, 11, 1) to be registered")
		}
	})
}

func buildDay11PaintProgram(rows []string, offsetX, offsetY int) string {
	want := make(map[day11Point]int64)
	var targets []day11Point
	for y, row := range rows {
		for x := 0; x < len(row); x++ {
			pt := day11Point{x: offsetX + x, y: offsetY + y}
			if row[x] == '#' {
				want[pt] = 1
			} else {
				want[pt] = 0
			}
			targets = append(targets, pt)
		}
	}

	var ops []int64
	// Placeholder for initial camera read & conditional halt if start panel != 1:
	// 3, <scratch>, 1006, <scratch>, <haltAddr>
	ops = append(ops, 3, 0, 1006, 0, 0)

	pos := day11Point{x: 0, y: 0}
	dir := 0 // Up

	emitStep := func(turn int64) {
		ops = append(ops, 104, want[pos], 104, turn)
		if turn == 0 {
			dir = (dir + 3) % 4
		} else {
			dir = (dir + 1) % 4
		}
		pos.x += day11Dirs[dir].x
		pos.y += day11Dirs[dir].y
	}

	stepInDir := func(targetDir int) {
		switch {
		case (dir+1)%4 == targetDir:
			emitStep(1)
		case (dir+3)%4 == targetDir:
			emitStep(0)
		case dir == targetDir:
			emitStep(0)
			emitStep(1)
			emitStep(1)
		default:
			emitStep(1)
			emitStep(1)
			emitStep(1)
		}
	}

	moveTo := func(dst day11Point) {
		for pos.x < dst.x {
			stepInDir(1) // Right
		}
		for pos.x > dst.x {
			stepInDir(3) // Left
		}
		for pos.y < dst.y {
			stepInDir(2) // Down
		}
		for pos.y > dst.y {
			stepInDir(0) // Up
		}
	}

	for _, target := range targets {
		moveTo(target)
	}
	// Paint final target (and if pos == (0,0) with no targets, still harmless).
	if len(targets) > 0 {
		emitStep(0)
	}

	haltAddr := int64(len(ops))
	ops = append(ops, 99)
	scratchAddr := int64(len(ops) + 10)
	ops[1] = scratchAddr
	ops[3] = scratchAddr
	ops[4] = haltAddr

	var b strings.Builder
	for i, op := range ops {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatInt(op, 10))
	}
	return b.String()
}

var testDay11Glyphs5x6 = map[byte][]string{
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

func renderTestDay11Word(word string) []string {
	rows := make([]string, 6)
	for y := 0; y < 6; y++ {
		var line strings.Builder
		for i := 0; i < len(word); i++ {
			glyph, ok := testDay11Glyphs5x6[word[i]]
			if !ok {
				panic(fmt.Sprintf("missing test glyph for %c", word[i]))
			}
			line.WriteString(glyph[y])
		}
		rows[y] = line.String()
	}
	return rows
}

func TestDay11Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 11, 2) to be registered")
	}
}

func TestDay11Part2DecodeAndRobot(t *testing.T) {
	t.Run("eight-letter registration identifiers", func(t *testing.T) {
		cases := []struct {
			name    string
			rows    []string
			offsetX int
			offsetY int
			want    string
		}{
			{
				name:    "ABCEFGHI",
				rows:    renderTestDay11Word("ABCEFGHI"),
				offsetX: 0,
				offsetY: 0,
				want:    "ABCEFGHI",
			},
			{
				name: "JKL with negative offset and black border",
				rows: func() []string {
					base := renderTestDay11Word("JKL")
					out := []string{strings.Repeat(".", len(base[0])+4)}
					for _, r := range base {
						out = append(out, ".."+r+"..")
					}
					out = append(out, strings.Repeat(".", len(base[0])+4))
					return out
				}(),
				offsetX: -10,
				offsetY: -3,
				want:    "JKL",
			},
			{
				name:    "JKLOPRSU full 8 chars with negative offset",
				rows:    renderTestDay11Word("JKLOPRSU"),
				offsetX: -12,
				offsetY: -4,
				want:    "JKLOPRSU",
			},
			{
				name:    "HEYUZABD covering Y and Z",
				rows:    renderTestDay11Word("HEYUZABD"),
				offsetX: 3,
				offsetY: 2,
				want:    "HEYUZABD",
			},
			{
				name:    "Y adjacent to next letter in 5-col stride",
				rows:    renderTestDay11Word("YABCEFGZ"),
				offsetX: 1,
				offsetY: -2,
				want:    "YABCEFGZ",
			},
			{
				name:    "centered I followed by adjacent Y and A",
				rows:    renderTestDay11Word("IYABCEFG"),
				offsetX: 0,
				offsetY: 0,
				want:    "IYABCEFG",
			},
			{
				name: "left-aligned I at start, middle, and end",
				rows: []string{
					"###..###..###.",
					".#....#....#..",
					".#....#....#..",
					".#....#....#..",
					".#....#....#..",
					"###..###..###.",
				},
				offsetX: 0,
				offsetY: 0,
				want:    "III",
			},
			{
				name: "alternate S variant",
				rows: []string{
					".###.",
					"#....",
					".##..",
					"...#.",
					"...#.",
					"###..",
				},
				offsetX: 0,
				offsetY: 0,
				want:    "S",
			},
			{
				name: "canonical S variant",
				rows: []string{
					".###.",
					"#....",
					"#....",
					".##..",
					"...#.",
					"###..",
				},
				offsetX: 0,
				offsetY: 0,
				want:    "S",
			},
			{
				name: "surrounding black panels outside white bounding box",
				rows: []string{
					".......",
					"..###..",
					"..#..#.",
					"..###..",
					"..#..#.",
					"..#..#.",
					"..###..",
					".......",
				},
				offsetX: -2,
				offsetY: -1,
				want:    "B",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				// Validate with trailing black column trimmed as well where applicable.
				prog := buildDay11PaintProgram(tc.rows, tc.offsetX, tc.offsetY)
				got, err := solveDay11Part2(context.Background(), prog)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != tc.want {
					t.Fatalf("got %q, want %q", got, tc.want)
				}
			})
		}
	})

	t.Run("starting on white panel vs black panel", func(t *testing.T) {
		// Reads initial panel at (0,0) into mem[50]; if it is 1, paints 2 white panels; if 0, paints 0 panels.
		// 3,50, 1006,50,15, 104,1,104,1, 104,1,104,1, 99 (idx 13 -> halt is at 13)
		// Wait: 3(0),50(1), 1006(2),50(3),13(4), 104(5),1(6),104(7),1(8), 104(9),1(10),104(11),1(12), 99(13)
		prog := "3,50,1006,50,13,104,1,104,1,104,1,104,1,99"
		p1, err := solveDay11Part1(context.Background(), prog)
		if err != nil {
			t.Fatalf("part 1 unexpected error: %v", err)
		}
		if p1 != "0" {
			t.Fatalf("part 1 got %q, want %q", p1, "0")
		}

		// For Part 2, verify runDay11Robot with startColor=1 executes the white-panel branch (2 painted panels).
		parsed, err := parseDay05Program(context.Background(), prog)
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		_, count, err := runDay11Robot(context.Background(), parsed, 1)
		if err != nil {
			t.Fatalf("runDay11Robot(startColor=1) error: %v", err)
		}
		if count != 2 {
			t.Fatalf("runDay11Robot(startColor=1) count = %d, want 2", count)
		}
	})

	t.Run("font integrity and round-trip", func(t *testing.T) {
		for glyph, ch := range day11TightFont6 {
			lines := strings.Split(glyph, "\n")
			if len(lines) != day11GlyphHeight {
				t.Fatalf("tight glyph for %c has %d lines, want %d", ch, len(lines), day11GlyphHeight)
			}
			w := len(lines[0])
			if w == 0 {
				t.Fatalf("tight glyph for %c has empty first line", ch)
			}
			panels := make(map[day11Point]int64)
			for y, line := range lines {
				if len(line) != w {
					t.Fatalf("tight glyph for %c has inconsistent row %d len %d != %d", ch, y, len(line), w)
				}
				for x := 0; x < len(line); x++ {
					if line[x] == '#' {
						panels[day11Point{x: x, y: y}] = 1
					}
				}
			}
			got, err := decodeDay11Panels(panels)
			if err != nil {
				t.Fatalf("decodeDay11Panels failed for tight glyph %c: %v", ch, err)
			}
			if got != string(ch) {
				t.Fatalf("tight glyph %c decoded as %q", ch, got)
			}
		}

		for glyph, ch := range day11Font5x6 {
			lines := strings.Split(glyph, "\n")
			if len(lines) != day11GlyphHeight {
				t.Fatalf("5x6 glyph for %c has %d lines, want %d", ch, len(lines), day11GlyphHeight)
			}
			panels := make(map[day11Point]int64)
			for y, line := range lines {
				if len(line) != day11CellWidth {
					t.Fatalf("5x6 glyph for %c has row %d len %d != %d", ch, y, len(line), day11CellWidth)
				}
				for x := 0; x < len(line); x++ {
					if line[x] == '#' {
						panels[day11Point{x: x, y: y}] = 1
					}
				}
			}
			got, err := decodeDay11Panels(panels)
			if err != nil {
				t.Fatalf("decodeDay11Panels failed for 5x6 glyph %c: %v", ch, err)
			}
			if got != string(ch) {
				t.Fatalf("5x6 glyph %c decoded as %q", ch, got)
			}
		}
	})
}

func TestDay11Part2Errors(t *testing.T) {
	t.Run("no white panels", func(t *testing.T) {
		_, err := solveDay11Part2(context.Background(), "104,0,104,0,99")
		if err == nil || !strings.Contains(err.Error(), "no white panels") {
			t.Fatalf("expected 'no white panels' error, got %v", err)
		}
	})

	t.Run("immediate halt leaves height 1", func(t *testing.T) {
		_, err := solveDay11Part2(context.Background(), "99")
		if err == nil || !strings.Contains(err.Error(), "height") {
			t.Fatalf("expected 'height' error, got %v", err)
		}
	})

	t.Run("unrecognized 6-tall glyph", func(t *testing.T) {
		prog := buildDay11PaintProgram([]string{
			"####",
			"####",
			"####",
			"####",
			"####",
			"####",
		}, 0, 0)
		_, err := solveDay11Part2(context.Background(), prog)
		if err == nil || !strings.Contains(err.Error(), "unrecognized") {
			t.Fatalf("expected 'unrecognized' error, got %v", err)
		}
	})

	errCases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{name: "empty input", input: "  \n", wantErr: "empty input"},
		{name: "malformed integer", input: "1,xyz,99", wantErr: "invalid integer"},
		{name: "invalid paint color", input: "104,2,104,0,99", wantErr: "invalid paint color"},
		{name: "invalid turn direction", input: "104,1,104,2,99", wantErr: "invalid turn direction"},
		{name: "incomplete output pair", input: "104,1,99", wantErr: "incomplete output pair"},
	}
	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := solveDay11Part2(context.Background(), tc.input)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay11Part2(ctx, day11ExampleProgram)
		if err == nil {
			t.Fatalf("expected error on cancelled context, got nil")
		}
	})
}
