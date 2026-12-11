package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day11GlyphHeight = 6
	day11CellWidth   = 5
	day11MaxWidth    = 512
)

func init() {
	registry.Register(2019, 11, 1, solveDay11Part1)
	registry.Register(2019, 11, 2, solveDay11Part2)
}

type day11Point struct {
	x int
	y int
}

// Clockwise directions starting Up, with y increasing downward.
var day11Dirs = [4]day11Point{
	{x: 0, y: -1}, // Up
	{x: 1, y: 0},  // Right
	{x: 0, y: 1},  // Down
	{x: -1, y: 0}, // Left
}

func runDay11Intcode(
	ctx context.Context,
	program []int64,
	readInput func() (int64, error),
	writeOutput func(int64) error,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	vm, err := newDay09IntcodeVM(program)
	if err != nil {
		return fmt.Errorf("y2019 day11: %w", err)
	}

	for steps := 0; ; steps++ {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		inst, err := vm.readMem(vm.ip)
		if err != nil {
			return fmt.Errorf("y2019 day11: %w", err)
		}
		if inst < 0 {
			return fmt.Errorf("y2019 day11: negative instruction %d at ip=%d", inst, vm.ip)
		}

		opcode := inst % 100
		modes := inst / 100

		switch opcode {
		case 99:
			if modes != 0 {
				return fmt.Errorf("y2019 day11: invalid halt instruction %d at ip=%d", inst, vm.ip)
			}
			return nil

		case 1, 2, 7, 8:
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			mode3 := (modes / 100) % 10
			if modes/1000 != 0 {
				return fmt.Errorf("y2019 day11: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			v2, err := vm.readParam(2, mode2)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			dst, err := vm.resolveWriteAddr(3, mode3)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}

			var res int64
			switch opcode {
			case 1:
				res = v1 + v2
			case 2:
				res = v1 * v2
			case 7:
				if v1 < v2 {
					res = 1
				}
			case 8:
				if v1 == v2 {
					res = 1
				}
			}
			if err := vm.writeMem(dst, res); err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			vm.ip += 4

		case 5, 6:
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			if modes/100 != 0 {
				return fmt.Errorf("y2019 day11: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			v2, err := vm.readParam(2, mode2)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}

			if (opcode == 5 && v1 != 0) || (opcode == 6 && v1 == 0) {
				if v2 < 0 {
					return fmt.Errorf("y2019 day11: negative jump target %d at ip=%d", v2, vm.ip)
				}
				vm.ip = v2
			} else {
				vm.ip += 3
			}

		case 3:
			mode1 := modes % 10
			if modes/10 != 0 {
				return fmt.Errorf("y2019 day11: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			dst, err := vm.resolveWriteAddr(1, mode1)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			val, err := readInput()
			if err != nil {
				return err
			}
			if err := vm.writeMem(dst, val); err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			vm.ip += 2

		case 4:
			mode1 := modes % 10
			if modes/10 != 0 {
				return fmt.Errorf("y2019 day11: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			if err := writeOutput(v1); err != nil {
				return err
			}
			vm.ip += 2

		case 9:
			mode1 := modes % 10
			if modes/10 != 0 {
				return fmt.Errorf("y2019 day11: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			vm.relBase += v1
			vm.ip += 2

		default:
			return fmt.Errorf("y2019 day11: unknown opcode %d at ip=%d", opcode, vm.ip)
		}
	}
}

func runDay11Robot(ctx context.Context, program []int64, startColor int64) (map[day11Point]int64, int, error) {
	panels := make(map[day11Point]int64)
	if startColor != 0 {
		panels[day11Point{}] = startColor
	}
	painted := make(map[day11Point]struct{})
	pos := day11Point{}
	dir := 0 // Start facing Up.

	expectTurn := false
	var pendingColor int64

	readInput := func() (int64, error) {
		return panels[pos], nil
	}

	writeOutput := func(val int64) error {
		if !expectTurn {
			if val != 0 && val != 1 {
				return fmt.Errorf("y2019 day11: invalid paint color %d", val)
			}
			pendingColor = val
			expectTurn = true
			return nil
		}

		switch val {
		case 0:
			dir = (dir + 3) % 4
		case 1:
			dir = (dir + 1) % 4
		default:
			return fmt.Errorf("y2019 day11: invalid turn direction %d", val)
		}

		panels[pos] = pendingColor
		painted[pos] = struct{}{}
		pos.x += day11Dirs[dir].x
		pos.y += day11Dirs[dir].y
		expectTurn = false
		return nil
	}

	if err := runDay11Intcode(ctx, program, readInput, writeOutput); err != nil {
		return nil, 0, err
	}
	if expectTurn {
		return nil, 0, fmt.Errorf("y2019 day11: program halted with incomplete output pair")
	}

	return panels, len(painted), nil
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day11: %w", err)
	}

	_, paintedCount, err := runDay11Robot(ctx, program, 0)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(paintedCount), nil
}

var day11TightFont6 = map[string]byte{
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

var day11Font5x6 = map[string]byte{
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

func decodeDay11Tight(grid []bool, colHasLit []bool, width, height int) (string, bool) {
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
		colEnd := x - 1
		glyphW := colEnd - colStart + 1

		glyphBuf.Reset()
		glyphBuf.Grow(height * (glyphW + 1))
		for y := 0; y < height; y++ {
			if y > 0 {
				glyphBuf.WriteByte('\n')
			}
			rowOffset := y * width
			for col := colStart; col <= colEnd; col++ {
				if grid[rowOffset+col] {
					glyphBuf.WriteByte('#')
				} else {
					glyphBuf.WriteByte('.')
				}
			}
		}

		ch, ok := day11TightFont6[glyphBuf.String()]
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

func decodeDay11FixedStride(grid []bool, width, height, leftPad int) (string, bool) {
	paddedW := ((leftPad + width + day11CellWidth - 1) / day11CellWidth) * day11CellWidth
	numCells := paddedW / day11CellWidth

	var msg strings.Builder
	var glyphBuf strings.Builder
	msg.Grow(numCells)

	for cell := 0; cell < numCells; cell++ {
		cellStart := cell * day11CellWidth
		hasLit := false
		glyphBuf.Reset()
		glyphBuf.Grow(height * (day11CellWidth + 1))

		for y := 0; y < height; y++ {
			if y > 0 {
				glyphBuf.WriteByte('\n')
			}
			rowOffset := y * width
			for dx := 0; dx < day11CellWidth; dx++ {
				gx := cellStart + dx - leftPad
				if gx >= 0 && gx < width && grid[rowOffset+gx] {
					glyphBuf.WriteByte('#')
					hasLit = true
				} else {
					glyphBuf.WriteByte('.')
				}
			}
		}

		if !hasLit {
			continue
		}
		ch, ok := day11Font5x6[glyphBuf.String()]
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

func decodeDay11Panels(panels map[day11Point]int64) (string, error) {
	hasWhite := false
	var minX, maxX, minY, maxY int
	for pt, color := range panels {
		if color != 1 {
			continue
		}
		if !hasWhite {
			minX, maxX = pt.x, pt.x
			minY, maxY = pt.y, pt.y
			hasWhite = true
			continue
		}
		if pt.x < minX {
			minX = pt.x
		}
		if pt.x > maxX {
			maxX = pt.x
		}
		if pt.y < minY {
			minY = pt.y
		}
		if pt.y > maxY {
			maxY = pt.y
		}
	}

	if !hasWhite {
		return "", fmt.Errorf("y2019 day11: no white panels painted")
	}

	width := maxX - minX + 1
	height := maxY - minY + 1
	if height != day11GlyphHeight {
		return "", fmt.Errorf("y2019 day11: unexpected painted height %d (want %d)", height, day11GlyphHeight)
	}
	if width <= 0 || width > day11MaxWidth {
		return "", fmt.Errorf("y2019 day11: painted width %d out of renderable bounds", width)
	}

	grid := make([]bool, width*height)
	colHasLit := make([]bool, width)
	for pt, color := range panels {
		if color != 1 {
			continue
		}
		gx := pt.x - minX
		gy := pt.y - minY
		grid[gy*width+gx] = true
		colHasLit[gx] = true
	}

	if decoded, ok := decodeDay11Tight(grid, colHasLit, width, height); ok {
		return decoded, nil
	}

	for _, leftPad := range []int{0, 1} {
		if decoded, ok := decodeDay11FixedStride(grid, width, height, leftPad); ok {
			return decoded, nil
		}
	}

	return "", fmt.Errorf("y2019 day11: unrecognized glyph in painted %dx%d grid", width, height)
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day11: %w", err)
	}

	panels, _, err := runDay11Robot(ctx, program, 1)
	if err != nil {
		return "", err
	}

	return decodeDay11Panels(panels)
}
