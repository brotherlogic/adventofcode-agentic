package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day13GlyphHeight = 6
	day13CellWidth   = 5
	day13MaxWidth    = 256
)

func init() {
	registry.Register(2021, 13, 1, solveDay13Part1)
	registry.Register(2021, 13, 2, solveDay13Part2)
}

type day13Point struct {
	x int
	y int
}

type day13Fold struct {
	axis byte
	pos  int
}

type day13Input struct {
	dots  map[day13Point]struct{}
	folds []day13Fold
}

func parseDay13Input(ctx context.Context, input string) (*day13Input, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	dots := make(map[day13Point]struct{})
	var folds []day13Fold
	inFolds := false

	lines := strings.Split(input, "\n")
	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "fold along ") {
			inFolds = true
			spec := strings.TrimPrefix(line, "fold along ")
			axisStr, posStr, ok := strings.Cut(spec, "=")
			if !ok || len(axisStr) != 1 || (axisStr[0] != 'x' && axisStr[0] != 'y') {
				return nil, fmt.Errorf("y2021 day13: line %d invalid fold instruction %q", i+1, line)
			}
			pos, err := strconv.Atoi(posStr)
			if err != nil || pos < 0 {
				return nil, fmt.Errorf("y2021 day13: line %d invalid fold position %q", i+1, posStr)
			}
			folds = append(folds, day13Fold{axis: axisStr[0], pos: pos})
			continue
		}

		if inFolds {
			return nil, fmt.Errorf("y2021 day13: line %d dot coordinate after fold instruction %q", i+1, line)
		}

		xStr, yStr, ok := strings.Cut(line, ",")
		if !ok || strings.Contains(yStr, ",") {
			return nil, fmt.Errorf("y2021 day13: line %d invalid coordinate %q", i+1, line)
		}
		x, err := strconv.Atoi(xStr)
		if err != nil || x < 0 {
			return nil, fmt.Errorf("y2021 day13: line %d invalid x coordinate %q", i+1, xStr)
		}
		y, err := strconv.Atoi(yStr)
		if err != nil || y < 0 {
			return nil, fmt.Errorf("y2021 day13: line %d invalid y coordinate %q", i+1, yStr)
		}

		dots[day13Point{x: x, y: y}] = struct{}{}
	}

	if len(dots) == 0 {
		return nil, fmt.Errorf("y2021 day13: missing dots")
	}
	if len(folds) == 0 {
		return nil, fmt.Errorf("y2021 day13: missing fold instructions")
	}

	return &day13Input{
		dots:  dots,
		folds: folds,
	}, nil
}

func applyDay13Fold(ctx context.Context, dots map[day13Point]struct{}, fold day13Fold) (map[day13Point]struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	next := make(map[day13Point]struct{}, len(dots))
	count := 0
	for p := range dots {
		if count&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		count++

		switch fold.axis {
		case 'x':
			if p.x == fold.pos {
				return nil, fmt.Errorf("y2021 day13: dot %d,%d lies on fold line x=%d", p.x, p.y, fold.pos)
			}
			if p.x > fold.pos {
				p.x = 2*fold.pos - p.x
			}
		case 'y':
			if p.y == fold.pos {
				return nil, fmt.Errorf("y2021 day13: dot %d,%d lies on fold line y=%d", p.x, p.y, fold.pos)
			}
			if p.y > fold.pos {
				p.y = 2*fold.pos - p.y
			}
		default:
			return nil, fmt.Errorf("y2021 day13: invalid fold axis %q", fold.axis)
		}

		next[p] = struct{}{}
	}

	return next, nil
}

func solveDay13Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	parsed, err := parseDay13Input(ctx, input)
	if err != nil {
		return "", err
	}

	folded, err := applyDay13Fold(ctx, parsed.dots, parsed.folds[0])
	if err != nil {
		return "", err
	}

	return strconv.Itoa(len(folded)), nil
}

var day13TightFont6 = map[string]byte{
	".##.\n#..#\n#..#\n####\n#..#\n#..#":     'A',
	"###.\n#..#\n###.\n#..#\n#..#\n###.":     'B',
	".##.\n#..#\n#...\n#...\n#..#\n.##.":     'C',
	"###.\n#..#\n#..#\n#..#\n#..#\n###.":     'D',
	"####\n#...\n###.\n#...\n#...\n####":     'E',
	"####\n#...\n###.\n#...\n#...\n#...":     'F',
	".##.\n#..#\n#...\n#.##\n#..#\n.###":     'G',
	"#..#\n#..#\n####\n#..#\n#..#\n#..#":     'H',
	"###\n.#.\n.#.\n.#.\n.#.\n###":          'I',
	"..##\n...#\n...#\n...#\n#..#\n.##.":     'J',
	"#..#\n#.#.\n##..\n#.#.\n#.#.\n#..#":     'K',
	"#...\n#...\n#...\n#...\n#...\n####":     'L',
	".##.\n#..#\n#..#\n#..#\n#..#\n.##.":     'O',
	"###.\n#..#\n#..#\n###.\n#...\n#...":     'P',
	"###.\n#..#\n#..#\n###.\n#.#.\n#..#":     'R',
	".###\n#...\n#...\n.##.\n...#\n###.":     'S',
	".###\n#...\n.##.\n...#\n...#\n###.":     'S',
	"#..#\n#..#\n#..#\n#..#\n#..#\n.##.":     'U',
	"#...#\n#...#\n.#.#.\n..#..\n..#..\n..#..": 'Y',
	"#.#\n#.#\n.#.\n.#.\n.#.\n.#.":          'Y',
	"####\n...#\n..#.\n.#..\n#...\n####":     'Z',
}

var day13Font5x6 = map[string]byte{
	".##..\n#..#.\n#..#.\n####.\n#..#.\n#..#.": 'A',
	"###..\n#..#.\n###..\n#..#.\n#..#.\n###..": 'B',
	".##..\n#..#.\n#....\n#....\n#..#.\n.##..": 'C',
	"###..\n#..#.\n#..#.\n#..#.\n#..#.\n###..": 'D',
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
	".###.\n#....\n.##..\n...#.\n...#.\n###..": 'S',
	"#..#.\n#..#.\n#..#.\n#..#.\n#..#.\n.##..": 'U',
	"#...#\n#...#\n.#.#.\n..#..\n..#..\n..#..": 'Y',
	"#.#..\n#.#..\n.#...\n.#...\n.#...\n.#...": 'Y',
	"####.\n...#.\n..#..\n.#...\n#....\n####.": 'Z',
}

func renderDay13Slice(buf *strings.Builder, grid []bool, width, height, startX, spanW, offset int) bool {
	buf.Reset()
	buf.Grow(height * (spanW + 1))
	hasLit := false
	for y := 0; y < height; y++ {
		if y > 0 {
			buf.WriteByte('\n')
		}
		rowOffset := y * width
		for dx := 0; dx < spanW; dx++ {
			gx := startX + dx - offset
			if gx >= 0 && gx < width && grid[rowOffset+gx] {
				buf.WriteByte('#')
				hasLit = true
			} else {
				buf.WriteByte('.')
			}
		}
	}
	return hasLit
}

func decodeDay13Tight(grid []bool, colHasLit []bool, width, height int) (string, bool) {
	var msg strings.Builder
	var glyphBuf strings.Builder

	for x := 0; x < width; {
		if !colHasLit[x] {
			x++
			continue
		}
		colStart := x
		for x < width && colHasLit[x] {
			x++
		}
		glyphW := x - colStart
		renderDay13Slice(&glyphBuf, grid, width, height, colStart, glyphW, 0)

		ch, ok := day13TightFont6[glyphBuf.String()]
		if !ok {
			return "", false
		}
		msg.WriteByte(ch)
	}

	if msg.Len() == 0 {
		return "", false
	}
	return msg.String(), true
}

func decodeDay13FixedStride(grid []bool, width, height, leftPad int) (string, bool) {
	paddedW := ((leftPad + width + day13CellWidth - 1) / day13CellWidth) * day13CellWidth
	numCells := paddedW / day13CellWidth

	var msg strings.Builder
	var glyphBuf strings.Builder
	msg.Grow(numCells)

	for cell := 0; cell < numCells; cell++ {
		hasLit := renderDay13Slice(&glyphBuf, grid, width, height, cell*day13CellWidth, day13CellWidth, leftPad)
		if !hasLit {
			continue
		}
		ch, ok := day13Font5x6[glyphBuf.String()]
		if !ok {
			return "", false
		}
		msg.WriteByte(ch)
	}

	if msg.Len() == 0 {
		return "", false
	}
	return msg.String(), true
}

func decodeDay13Dots(dots map[day13Point]struct{}) (string, error) {
	if len(dots) == 0 {
		return "", fmt.Errorf("y2021 day13: no dots remain after folding")
	}

	first := true
	var minX, maxX, minY, maxY int
	for p := range dots {
		if first {
			minX, maxX = p.x, p.x
			minY, maxY = p.y, p.y
			first = false
			continue
		}
		if p.x < minX {
			minX = p.x
		}
		if p.x > maxX {
			maxX = p.x
		}
		if p.y < minY {
			minY = p.y
		}
		if p.y > maxY {
			maxY = p.y
		}
	}

	width := maxX - minX + 1
	height := maxY - minY + 1
	if height != day13GlyphHeight {
		return "", fmt.Errorf("y2021 day13: unexpected folded height %d (want %d)", height, day13GlyphHeight)
	}
	if width <= 0 || width > day13MaxWidth {
		return "", fmt.Errorf("y2021 day13: folded width %d out of renderable bounds", width)
	}

	grid := make([]bool, width*height)
	colHasLit := make([]bool, width)
	for p := range dots {
		gx := p.x - minX
		gy := p.y - minY
		grid[gy*width+gx] = true
		colHasLit[gx] = true
	}

	if decoded, ok := decodeDay13Tight(grid, colHasLit, width, height); ok {
		return decoded, nil
	}

	for _, leftPad := range []int{0, 1} {
		if decoded, ok := decodeDay13FixedStride(grid, width, height, leftPad); ok {
			return decoded, nil
		}
	}

	return "", fmt.Errorf("y2021 day13: unrecognized glyph in folded %dx%d grid", width, height)
}

func solveDay13Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	parsed, err := parseDay13Input(ctx, input)
	if err != nil {
		return "", err
	}

	dots := parsed.dots
	for _, fold := range parsed.folds {
		dots, err = applyDay13Fold(ctx, dots, fold)
		if err != nil {
			return "", err
		}
	}

	return decodeDay13Dots(dots)
}
