package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day10CRTWidth  = 40
	day10CRTHeight = 6
	day10CRTPixels = day10CRTWidth * day10CRTHeight
	day10CellWidth = 5
)

func init() {
	registry.Register(2022, 10, 1, solveDay10Part1)
	registry.Register(2022, 10, 2, solveDay10Part2)
}

type day10Op uint8

const (
	day10OpNoop day10Op = iota
	day10OpAddx
)

type day10Instruction struct {
	op  day10Op
	val int
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	instrs, err := parseDay10Instructions(ctx, input)
	if err != nil {
		return "", err
	}

	xDuring, _, err := traceDay10RegisterX(ctx, instrs)
	if err != nil {
		return "", err
	}

	sum := 0
	for cycle := 20; cycle <= 220 && cycle <= len(xDuring); cycle += 40 {
		sum += cycle * xDuring[cycle-1]
	}

	return strconv.Itoa(sum), nil
}

// parseDay10Instructions parses CPU instructions ("noop" or "addx <V>") from the input.
func parseDay10Instructions(ctx context.Context, input string) ([]day10Instruction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	instrs := make([]day10Instruction, 0, len(lines))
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

		fields := strings.Fields(line)
		switch fields[0] {
		case "noop":
			if len(fields) != 1 {
				return nil, fmt.Errorf("y2022 day10: line %d: noop takes no arguments", i+1)
			}
			instrs = append(instrs, day10Instruction{op: day10OpNoop})
		case "addx":
			if len(fields) != 2 {
				return nil, fmt.Errorf("y2022 day10: line %d: addx requires 1 argument", i+1)
			}
			val, err := strconv.Atoi(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2022 day10: line %d: invalid addx value %q", i+1, fields[1])
			}
			instrs = append(instrs, day10Instruction{op: day10OpAddx, val: val})
		default:
			return nil, fmt.Errorf("y2022 day10: line %d: unknown instruction %q", i+1, fields[0])
		}
	}

	if len(instrs) == 0 {
		return nil, fmt.Errorf("y2022 day10: empty input")
	}

	return instrs, nil
}

// traceDay10RegisterX executes instructions and returns X during each 1-based cycle (at index c-1) and final X.
func traceDay10RegisterX(ctx context.Context, instrs []day10Instruction) ([]int, int, error) {
	x := 1
	xDuring := make([]int, 0, len(instrs)*2)

	for i, instr := range instrs {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
		}

		switch instr.op {
		case day10OpNoop:
			xDuring = append(xDuring, x)
		case day10OpAddx:
			xDuring = append(xDuring, x, x)
			x += instr.val
		default:
			return nil, 0, fmt.Errorf("y2022 day10: unsupported opcode %d", instr.op)
		}
	}

	return xDuring, x, nil
}

// renderDay10CRTGrid renders the 40x6 CRT pixel grid from X register values during each cycle.
func renderDay10CRTGrid(xDuring []int) ([]bool, error) {
	if len(xDuring) < day10CRTPixels {
		return nil, fmt.Errorf("y2022 day10: expected at least %d cycles for CRT, got %d", day10CRTPixels, len(xDuring))
	}

	grid := make([]bool, day10CRTPixels)
	for idx := 0; idx < day10CRTPixels; idx++ {
		col := idx % day10CRTWidth
		x := xDuring[idx]
		if col >= x-1 && col <= x+1 {
			grid[idx] = true
		}
	}

	return grid, nil
}

// formatDay10CRT formats a 40x6 pixel grid as 6 newline-separated rows of '#' and '.'.
func formatDay10CRT(grid []bool) string {
	var b strings.Builder
	b.Grow(day10CRTHeight * (day10CRTWidth + 1))
	for y := 0; y < day10CRTHeight; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		rowOffset := y * day10CRTWidth
		for x := 0; x < day10CRTWidth; x++ {
			if grid[rowOffset+x] {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
	}
	return b.String()
}

// renderDay10CRT executes input instructions and returns the rendered 40x6 CRT screen.
func renderDay10CRT(ctx context.Context, input string) (string, error) {
	instrs, err := parseDay10Instructions(ctx, input)
	if err != nil {
		return "", err
	}

	xDuring, _, err := traceDay10RegisterX(ctx, instrs)
	if err != nil {
		return "", err
	}

	grid, err := renderDay10CRTGrid(xDuring)
	if err != nil {
		return "", err
	}

	return formatDay10CRT(grid), nil
}

var day10TightFont6 = map[string]byte{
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

var day10Font5x6 = map[string]byte{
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

func renderDay10Slice(buf *strings.Builder, grid []bool, startX, spanW int) bool {
	buf.Reset()
	buf.Grow(day10CRTHeight * (spanW + 1))
	hasLit := false
	for y := 0; y < day10CRTHeight; y++ {
		if y > 0 {
			buf.WriteByte('\n')
		}
		rowOffset := y * day10CRTWidth
		for dx := 0; dx < spanW; dx++ {
			gx := startX + dx
			if gx >= 0 && gx < day10CRTWidth && grid[rowOffset+gx] {
				buf.WriteByte('#')
				hasLit = true
			} else {
				buf.WriteByte('.')
			}
		}
	}
	return hasLit
}

func decodeDay10FixedStride(grid []bool) (string, bool) {
	numCells := day10CRTWidth / day10CellWidth
	var msg strings.Builder
	var glyphBuf strings.Builder
	msg.Grow(numCells)

	for cell := 0; cell < numCells; cell++ {
		hasLit := renderDay10Slice(&glyphBuf, grid, cell*day10CellWidth, day10CellWidth)
		if !hasLit {
			continue
		}
		ch, ok := day10Font5x6[glyphBuf.String()]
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

func decodeDay10Tight(grid []bool) (string, bool) {
	colHasLit := make([]bool, day10CRTWidth)
	for y := 0; y < day10CRTHeight; y++ {
		rowOffset := y * day10CRTWidth
		for x := 0; x < day10CRTWidth; x++ {
			if grid[rowOffset+x] {
				colHasLit[x] = true
			}
		}
	}

	var msg strings.Builder
	var glyphBuf strings.Builder
	for x := 0; x < day10CRTWidth; {
		if !colHasLit[x] {
			x++
			continue
		}
		colStart := x
		for x < day10CRTWidth && colHasLit[x] {
			x++
		}
		renderDay10Slice(&glyphBuf, grid, colStart, x-colStart)
		ch, ok := day10TightFont6[glyphBuf.String()]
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

// decodeDay10CRT decodes capital letters from a 40x6 CRT pixel grid.
func decodeDay10CRT(grid []bool) (string, error) {
	if len(grid) != day10CRTPixels {
		return "", fmt.Errorf("y2022 day10: expected %d CRT pixels, got %d", day10CRTPixels, len(grid))
	}

	if decoded, ok := decodeDay10FixedStride(grid); ok {
		return decoded, nil
	}
	if decoded, ok := decodeDay10Tight(grid); ok {
		return decoded, nil
	}

	return "", fmt.Errorf("y2022 day10: unrecognized glyph in %dx%d CRT output", day10CRTWidth, day10CRTHeight)
}

func solveDay10Part2(ctx context.Context, input string) (string, error) {
	instrs, err := parseDay10Instructions(ctx, input)
	if err != nil {
		return "", err
	}

	xDuring, _, err := traceDay10RegisterX(ctx, instrs)
	if err != nil {
		return "", err
	}

	grid, err := renderDay10CRTGrid(xDuring)
	if err != nil {
		return "", err
	}

	return decodeDay10CRT(grid)
}
