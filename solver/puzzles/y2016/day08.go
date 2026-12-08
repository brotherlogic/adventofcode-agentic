package y2016

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day08ScreenWidth  = 50
	day08ScreenHeight = 6
	day08GlyphWidth   = 5
	day08GlyphHeight  = 6
)

func init() {
	registry.Register(2016, 8, 1, solveDay08Part1)
	registry.Register(2016, 8, 2, solveDay08Part2)
}

type day08OpKind uint8

const (
	day08OpRect day08OpKind = iota
	day08OpRotateRow
	day08OpRotateCol
)

type day08Op struct {
	kind day08OpKind
	a    int
	b    int
}

func parseDay08NonNegativeInt(s string) (int, error) {
	v, err := strconv.Atoi(s)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("invalid non-negative integer %q", s)
	}
	return v, nil
}

func parseDay08Rotate(lineNum int, fields []string, kind day08OpKind, coordPrefix string) (day08Op, error) {
	coordStr, ok := strings.CutPrefix(fields[2], coordPrefix)
	if !ok {
		return day08Op{}, fmt.Errorf("y2016 day08: line %d expected %q prefix in %q", lineNum, coordPrefix, fields[2])
	}
	index, err := parseDay08NonNegativeInt(coordStr)
	if err != nil {
		return day08Op{}, fmt.Errorf("y2016 day08: line %d invalid coordinate: %w", lineNum, err)
	}
	shift, err := parseDay08NonNegativeInt(fields[4])
	if err != nil {
		return day08Op{}, fmt.Errorf("y2016 day08: line %d invalid shift: %w", lineNum, err)
	}
	return day08Op{kind: kind, a: index, b: shift}, nil
}

func parseDay08Line(lineNum int, line string) (day08Op, error) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return day08Op{}, fmt.Errorf("y2016 day08: line %d empty", lineNum)
	}

	switch fields[0] {
	case "rect":
		if len(fields) != 2 {
			return day08Op{}, fmt.Errorf("y2016 day08: line %d invalid rect syntax %q", lineNum, line)
		}
		wStr, hStr, ok := strings.Cut(fields[1], "x")
		if !ok {
			return day08Op{}, fmt.Errorf("y2016 day08: line %d invalid rect dimensions %q", lineNum, fields[1])
		}
		width, err := parseDay08NonNegativeInt(wStr)
		if err != nil {
			return day08Op{}, fmt.Errorf("y2016 day08: line %d invalid rect width: %w", lineNum, err)
		}
		height, err := parseDay08NonNegativeInt(hStr)
		if err != nil {
			return day08Op{}, fmt.Errorf("y2016 day08: line %d invalid rect height: %w", lineNum, err)
		}
		return day08Op{kind: day08OpRect, a: width, b: height}, nil

	case "rotate":
		if len(fields) != 5 || fields[3] != "by" {
			return day08Op{}, fmt.Errorf("y2016 day08: line %d invalid rotate syntax %q", lineNum, line)
		}
		switch fields[1] {
		case "row":
			return parseDay08Rotate(lineNum, fields, day08OpRotateRow, "y=")
		case "column":
			return parseDay08Rotate(lineNum, fields, day08OpRotateCol, "x=")
		default:
			return day08Op{}, fmt.Errorf("y2016 day08: line %d unknown rotate axis %q", lineNum, fields[1])
		}

	default:
		return day08Op{}, fmt.Errorf("y2016 day08: line %d unknown instruction %q", lineNum, fields[0])
	}
}

func parseDay08Input(input string) ([]day08Op, error) {
	rawLines := strings.Split(input, "\n")
	ops := make([]day08Op, 0, len(rawLines))

	for i, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		op, err := parseDay08Line(i+1, line)
		if err != nil {
			return nil, err
		}
		ops = append(ops, op)
	}

	if len(ops) == 0 {
		return nil, fmt.Errorf("y2016 day08: empty input")
	}

	return ops, nil
}

type day08Screen struct {
	width  int
	height int
	grid   []bool
}

func newDay08Screen(width, height int) (*day08Screen, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("y2016 day08: invalid screen dimensions %dx%d", width, height)
	}
	return &day08Screen{
		width:  width,
		height: height,
		grid:   make([]bool, width*height),
	}, nil
}

func (s *day08Screen) apply(op day08Op) error {
	switch op.kind {
	case day08OpRect:
		if op.a > s.width || op.b > s.height {
			return fmt.Errorf("y2016 day08: rect %dx%d exceeds %dx%d screen", op.a, op.b, s.width, s.height)
		}
		for y := 0; y < op.b; y++ {
			rowOffset := y * s.width
			for x := 0; x < op.a; x++ {
				s.grid[rowOffset+x] = true
			}
		}
		return nil

	case day08OpRotateRow:
		if op.a >= s.height {
			return fmt.Errorf("y2016 day08: row %d out of range for height %d", op.a, s.height)
		}
		shift := op.b % s.width
		if shift == 0 {
			return nil
		}
		rowOffset := op.a * s.width
		buf := make([]bool, s.width)
		copy(buf, s.grid[rowOffset:rowOffset+s.width])
		for x := 0; x < s.width; x++ {
			s.grid[rowOffset+(x+shift)%s.width] = buf[x]
		}
		return nil

	case day08OpRotateCol:
		if op.a >= s.width {
			return fmt.Errorf("y2016 day08: column %d out of range for width %d", op.a, s.width)
		}
		shift := op.b % s.height
		if shift == 0 {
			return nil
		}
		buf := make([]bool, s.height)
		for y := 0; y < s.height; y++ {
			buf[y] = s.grid[y*s.width+op.a]
		}
		for y := 0; y < s.height; y++ {
			s.grid[((y+shift)%s.height)*s.width+op.a] = buf[y]
		}
		return nil

	default:
		return fmt.Errorf("y2016 day08: unsupported operation kind %d", op.kind)
	}
}

func (s *day08Screen) litCount() int {
	count := 0
	for _, on := range s.grid {
		if on {
			count++
		}
	}
	return count
}

func (s *day08Screen) render() string {
	var b strings.Builder
	b.Grow(s.height * (s.width + 1))
	for y := 0; y < s.height; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		rowOffset := y * s.width
		for x := 0; x < s.width; x++ {
			if s.grid[rowOffset+x] {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
	}
	return b.String()
}

func simulateDay08Screen(ctx context.Context, input string, width, height int) (*day08Screen, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	ops, err := parseDay08Input(input)
	if err != nil {
		return nil, err
	}

	screen, err := newDay08Screen(width, height)
	if err != nil {
		return nil, err
	}

	for i, op := range ops {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if err := screen.apply(op); err != nil {
			return nil, err
		}
	}

	return screen, nil
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	screen, err := simulateDay08Screen(ctx, input, day08ScreenWidth, day08ScreenHeight)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(screen.litCount()), nil
}

var day08Font5x6 = map[string]byte{
	".##..\n#..#.\n#..#.\n####.\n#..#.\n#..#.": 'A',
	"###..\n#..#.\n###..\n#..#.\n#..#.\n###..": 'B',
	".##..\n#..#.\n#....\n#....\n#..#.\n.##..": 'C',
	"####.\n#....\n###..\n#....\n#....\n####.": 'E',
	"####.\n#....\n###..\n#....\n#....\n#....": 'F',
	".##..\n#..#.\n#....\n#.##.\n#..#.\n.###.": 'G',
	"#..#.\n#..#.\n####.\n#..#.\n#..#.\n#..#.": 'H',
	".###.\n..#..\n..#..\n..#..\n..#..\n.###.": 'I',
	"###..\n.#...\n.#...\n.#...\n.#...\n###..": 'I',
	"..##.\n...#.\n...#.\n...#.\n#..#.\n.##..": 'J',
	"#..#.\n#.#..\n##...\n#.#..\n#.#..\n#..#.": 'K',
	"#....\n#....\n#....\n#....\n#....\n####.": 'L',
	".##..\n#..#.\n#..#.\n#..#.\n#..#.\n.##..": 'O',
	"###..\n#..#.\n#..#.\n###..\n#....\n#....": 'P',
	"###..\n#..#.\n#..#.\n###..\n#.#..\n#..#.": 'R',
	".###.\n#....\n#....\n.##..\n...#.\n###..": 'S',
	"#..#.\n#..#.\n#..#.\n#..#.\n#..#.\n.##..": 'U',
	"#...#\n#...#\n.#.#.\n..#..\n..#..\n..#..": 'Y',
	"####.\n...#.\n..#..\n.#...\n#....\n####.": 'Z',
}

func (s *day08Screen) cellGlyph(cell int) (string, bool) {
	var b strings.Builder
	b.Grow(day08GlyphHeight * (day08GlyphWidth + 1))
	startX := cell * day08GlyphWidth
	hasLit := false
	for y := 0; y < day08GlyphHeight; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		rowOffset := y * s.width
		for x := startX; x < startX+day08GlyphWidth; x++ {
			if s.grid[rowOffset+x] {
				b.WriteByte('#')
				hasLit = true
			} else {
				b.WriteByte('.')
			}
		}
	}
	return b.String(), hasLit
}

func (s *day08Screen) decode() (string, error) {
	if s.height != day08GlyphHeight || s.width <= 0 || s.width%day08GlyphWidth != 0 {
		return "", fmt.Errorf("y2016 day08: screen dimensions %dx%d not divisible into %dx%d glyphs", s.width, s.height, day08GlyphWidth, day08GlyphHeight)
	}

	var b strings.Builder
	numCells := s.width / day08GlyphWidth
	b.Grow(numCells)
	for cell := 0; cell < numCells; cell++ {
		glyph, hasLit := s.cellGlyph(cell)
		if !hasLit {
			continue
		}
		ch, ok := day08Font5x6[glyph]
		if !ok {
			return "", fmt.Errorf("y2016 day08: unrecognized glyph at cell %d", cell)
		}
		b.WriteByte(ch)
	}

	if b.Len() == 0 {
		return "", fmt.Errorf("y2016 day08: no glyphs rendered on screen")
	}
	return b.String(), nil
}

func solveDay08Part2(ctx context.Context, input string) (string, error) {
	screen, err := simulateDay08Screen(ctx, input, day08ScreenWidth, day08ScreenHeight)
	if err != nil {
		return "", err
	}
	return screen.decode()
}
