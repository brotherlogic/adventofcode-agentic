package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 10, 1, solveDay10Part1)
	registry.Register(2023, 10, 2, solveDay10Part2)
}

const (
	day10North uint8 = 1 << iota
	day10East
	day10South
	day10West
)

var day10Dirs = [4]uint8{day10North, day10East, day10South, day10West}

type day10Point struct {
	row int
	col int
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	grid, start, err := parseDay10Grid(ctx, input)
	if err != nil {
		return "", err
	}

	loop, _, err := findDay10Loop(ctx, grid, start)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(len(loop) / 2), nil
}

func solveDay10Part2(ctx context.Context, input string) (string, error) {
	grid, start, err := parseDay10Grid(ctx, input)
	if err != nil {
		return "", err
	}

	loop, _, err := findDay10Loop(ctx, grid, start)
	if err != nil {
		return "", err
	}

	enclosed, err := countDay10EnclosedTiles(ctx, loop)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(enclosed, 10), nil
}

func countDay10EnclosedTiles(ctx context.Context, loop []day10Point) (int64, error) {
	n := len(loop)
	var twiceArea int64
	for i := 0; i < n; i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		cur := loop[i]
		next := loop[(i+1)%n]
		twiceArea += int64(cur.col)*int64(next.row) - int64(next.col)*int64(cur.row)
	}
	if twiceArea < 0 {
		twiceArea = -twiceArea
	}
	return (twiceArea-int64(n))/2 + 1, nil
}

func parseDay10Grid(ctx context.Context, input string) ([]string, day10Point, error) {
	if err := ctx.Err(); err != nil {
		return nil, day10Point{}, err
	}

	rawLines := strings.Split(input, "\n")
	grid := make([]string, 0, len(rawLines))
	var start day10Point
	startCount := 0
	width := -1

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, day10Point{}, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if width == -1 {
			width = len(line)
		} else if len(line) != width {
			return nil, day10Point{}, fmt.Errorf("y2023 day10: ragged grid row %d (got %d, want %d)", len(grid)+1, len(line), width)
		}

		rowIdx := len(grid)
		for colIdx := 0; colIdx < len(line); colIdx++ {
			ch := line[colIdx]
			if ch == 'S' {
				startCount++
				if startCount > 1 {
					return nil, day10Point{}, fmt.Errorf("y2023 day10: multiple start positions")
				}
				start = day10Point{row: rowIdx, col: colIdx}
				continue
			}
			if _, ok := day10TileMask(ch); !ok {
				return nil, day10Point{}, fmt.Errorf("y2023 day10: invalid tile %q at (%d,%d)", ch, rowIdx, colIdx)
			}
		}

		grid = append(grid, line)
	}

	if len(grid) == 0 {
		return nil, day10Point{}, fmt.Errorf("y2023 day10: empty input")
	}
	if startCount == 0 {
		return nil, day10Point{}, fmt.Errorf("y2023 day10: missing start position")
	}

	return grid, start, nil
}

func findDay10Loop(ctx context.Context, grid []string, start day10Point) ([]day10Point, uint8, error) {
	rows := len(grid)
	cols := len(grid[0])

	connectDirs := make([]uint8, 0, 4)
	for _, dir := range day10Dirs {
		next := day10Step(start, dir)
		if next.row < 0 || next.row >= rows || next.col < 0 || next.col >= cols {
			continue
		}
		mask, ok := day10TileMask(grid[next.row][next.col])
		if ok && mask&day10Opposite(dir) != 0 {
			connectDirs = append(connectDirs, dir)
		}
	}

	if len(connectDirs) < 2 {
		return nil, 0, fmt.Errorf("y2023 day10: start has fewer than two connecting pipes")
	}

	visited := make([]bool, rows*cols)
	var bestLoop []day10Point
	var bestStartMask uint8
	var skipDir uint8
	found := false

	for _, dir := range connectDirs {
		if skipDir != 0 && dir == skipDir {
			continue
		}

		loop, startMask, err := traceDay10Loop(ctx, grid, start, dir, visited)
		if err != nil {
			return nil, 0, err
		}
		if loop == nil {
			continue
		}
		if found {
			return nil, 0, fmt.Errorf("y2023 day10: multiple loops connected to start")
		}

		bestLoop = loop
		bestStartMask = startMask
		skipDir = startMask ^ dir
		found = true
	}

	if !found {
		return nil, 0, fmt.Errorf("y2023 day10: no closed loop found")
	}

	return bestLoop, bestStartMask, nil
}

func traceDay10Loop(ctx context.Context, grid []string, start day10Point, firstDir uint8, visited []bool) ([]day10Point, uint8, error) {
	rows := len(grid)
	cols := len(grid[0])

	loop := []day10Point{start}
	defer func() {
		for _, pt := range loop[1:] {
			visited[pt.row*cols+pt.col] = false
		}
	}()

	cur := day10Step(start, firstDir)
	incoming := day10Opposite(firstDir)

	for {
		if len(loop)&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
		}

		if cur.row < 0 || cur.row >= rows || cur.col < 0 || cur.col >= cols {
			return nil, 0, nil
		}

		idx := cur.row*cols + cur.col
		if visited[idx] {
			return nil, 0, nil
		}

		mask, ok := day10TileMask(grid[cur.row][cur.col])
		if !ok || mask&incoming == 0 {
			return nil, 0, nil
		}

		visited[idx] = true
		loop = append(loop, cur)

		outDir := mask ^ incoming
		next := day10Step(cur, outDir)
		if next == start {
			return loop, firstDir | day10Opposite(outDir), nil
		}

		cur = next
		incoming = day10Opposite(outDir)
	}
}

func day10TileMask(ch byte) (uint8, bool) {
	switch ch {
	case '|':
		return day10North | day10South, true
	case '-':
		return day10East | day10West, true
	case 'L':
		return day10North | day10East, true
	case 'J':
		return day10North | day10West, true
	case '7':
		return day10South | day10West, true
	case 'F':
		return day10South | day10East, true
	case '.':
		return 0, true
	default:
		return 0, false
	}
}

func day10Opposite(dir uint8) uint8 {
	switch dir {
	case day10North:
		return day10South
	case day10East:
		return day10West
	case day10South:
		return day10North
	case day10West:
		return day10East
	default:
		return 0
	}
}

func day10Step(p day10Point, dir uint8) day10Point {
	switch dir {
	case day10North:
		return day10Point{row: p.row - 1, col: p.col}
	case day10East:
		return day10Point{row: p.row, col: p.col + 1}
	case day10South:
		return day10Point{row: p.row + 1, col: p.col}
	case day10West:
		return day10Point{row: p.row, col: p.col - 1}
	default:
		return p
	}
}
