package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 24, 1, solveDay24Part1)
	registry.Register(2022, 24, 2, solveDay24Part2)
}

type day24Pos struct {
	r, c int
}

const (
	day24Up uint8 = 1 << iota
	day24Down
	day24Left
	day24Right
)

type day24Valley struct {
	rows, cols     int
	innerH, innerW int
	start, goal    day24Pos
	blizzards      []uint8
}

func parseDay24BoundaryRow(line string, rowIdx int, label string) (int, error) {
	openCol := -1
	for c := 0; c < len(line); c++ {
		switch line[c] {
		case '#':
		case '.':
			if openCol != -1 {
				return 0, fmt.Errorf("y2022 day24: multiple openings in %s row %d", label, rowIdx+1)
			}
			openCol = c
		default:
			return 0, fmt.Errorf("y2022 day24: invalid character %q in %s row %d col %d", line[c], label, rowIdx+1, c+1)
		}
	}
	if openCol == -1 {
		return 0, fmt.Errorf("y2022 day24: missing opening in %s row %d", label, rowIdx+1)
	}
	return openCol, nil
}

func parseDay24Valley(ctx context.Context, input string) (*day24Valley, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	start := 0
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	end := len(lines)
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	lines = lines[start:end]

	rows := len(lines)
	if rows < 3 {
		return nil, fmt.Errorf("y2022 day24: valley must have at least 3 rows, got %d", rows)
	}

	cols := 0
	for r := 0; r < rows; r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		line := strings.TrimSpace(lines[r])
		if line == "" {
			return nil, fmt.Errorf("y2022 day24: empty row at line %d", r+1)
		}
		lines[r] = line
		if r == 0 {
			cols = len(line)
			if cols < 3 {
				return nil, fmt.Errorf("y2022 day24: valley must have at least 3 columns, got %d", cols)
			}
		} else if len(line) != cols {
			return nil, fmt.Errorf("y2022 day24: ragged row at line %d: got %d cols, want %d", r+1, len(line), cols)
		}
	}

	startCol, err := parseDay24BoundaryRow(lines[0], 0, "top")
	if err != nil {
		return nil, err
	}
	goalCol, err := parseDay24BoundaryRow(lines[rows-1], rows-1, "bottom")
	if err != nil {
		return nil, err
	}

	innerH := rows - 2
	innerW := cols - 2
	blizzards := make([]uint8, innerH*innerW)

	for r := 1; r <= rows-2; r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		line := lines[r]
		if line[0] != '#' || line[cols-1] != '#' {
			return nil, fmt.Errorf("y2022 day24: broken side wall at row %d", r+1)
		}
		rowOff := (r - 1) * innerW
		for c := 1; c <= cols-2; c++ {
			var flag uint8
			switch line[c] {
			case '.':
			case '^':
				flag = day24Up
			case 'v':
				flag = day24Down
			case '<':
				flag = day24Left
			case '>':
				flag = day24Right
			default:
				return nil, fmt.Errorf("y2022 day24: invalid character %q at row %d col %d", line[c], r+1, c+1)
			}
			blizzards[rowOff+(c-1)] = flag
		}
	}

	return &day24Valley{
		rows:      rows,
		cols:      cols,
		innerH:    innerH,
		innerW:    innerW,
		start:     day24Pos{r: 0, c: startCol},
		goal:      day24Pos{r: rows - 1, c: goalCol},
		blizzards: blizzards,
	}, nil
}

func (v *day24Valley) hasBlizzard(ir, ic, tModH, tModW int) bool {
	rightCol := ic - tModW
	if rightCol < 0 {
		rightCol += v.innerW
	}
	if v.blizzards[ir*v.innerW+rightCol]&day24Right != 0 {
		return true
	}

	leftCol := ic + tModW
	if leftCol >= v.innerW {
		leftCol -= v.innerW
	}
	if v.blizzards[ir*v.innerW+leftCol]&day24Left != 0 {
		return true
	}

	downRow := ir - tModH
	if downRow < 0 {
		downRow += v.innerH
	}
	if v.blizzards[downRow*v.innerW+ic]&day24Down != 0 {
		return true
	}

	upRow := ir + tModH
	if upRow >= v.innerH {
		upRow -= v.innerH
	}
	return v.blizzards[upRow*v.innerW+ic]&day24Up != 0
}

func day24GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func day24LCM(a, b int) int {
	return (a / day24GCD(a, b)) * b
}

type day24State struct {
	cellIdx int
	modP    int
}

type day24Visited struct {
	period int
	bitset []uint64
	seen   map[day24State]struct{}
}

func newDay24Visited(numCells, period int) *day24Visited {
	const maxBitsetBits = int64(1) << 28
	if period > 0 && int64(numCells) <= maxBitsetBits/int64(period) {
		totalBits := numCells * period
		return &day24Visited{
			period: period,
			bitset: make([]uint64, (totalBits+63)/64),
		}
	}
	return &day24Visited{
		period: period,
		seen:   make(map[day24State]struct{}),
	}
}

func (vis *day24Visited) markIfUnvisited(cellIdx, modP int) bool {
	if vis.bitset != nil {
		bit := cellIdx*vis.period + modP
		word := bit >> 6
		mask := uint64(1) << (uint(bit) & 63)
		if vis.bitset[word]&mask != 0 {
			return false
		}
		vis.bitset[word] |= mask
		return true
	}
	st := day24State{cellIdx: cellIdx, modP: modP}
	if _, ok := vis.seen[st]; ok {
		return false
	}
	vis.seen[st] = struct{}{}
	return true
}

var day24Moves = [5]day24Pos{
	{0, 0},  // wait
	{1, 0},  // down
	{0, 1},  // right
	{-1, 0}, // up
	{0, -1}, // left
}

func shortestDay24Time(ctx context.Context, v *day24Valley, start, goal day24Pos, startTime int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if start == goal {
		return startTime, nil
	}

	period := day24LCM(v.innerH, v.innerW)
	numCells := v.rows * v.cols
	visited := newDay24Visited(numCells, period)

	startIdx := start.r*v.cols + start.c
	visited.markIfUnvisited(startIdx, startTime%period)

	curr := []day24Pos{start}
	var next []day24Pos
	t := startTime
	expansions := 0

	for len(curr) > 0 {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		nextT := t + 1
		nextModH := nextT % v.innerH
		nextModW := nextT % v.innerW
		nextModP := nextT % period

		for _, p := range curr {
			expansions++
			if expansions&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return 0, err
				}
			}

			for _, d := range day24Moves {
				nr := p.r + d.r
				nc := p.c + d.c

				if nr == goal.r && nc == goal.c {
					return nextT, nil
				}

				passable := (nr == v.start.r && nc == v.start.c) ||
					(nr == v.goal.r && nc == v.goal.c) ||
					(nr >= 1 && nr <= v.rows-2 && nc >= 1 && nc <= v.cols-2 &&
						!v.hasBlizzard(nr-1, nc-1, nextModH, nextModW))
				if !passable {
					continue
				}

				if visited.markIfUnvisited(nr*v.cols+nc, nextModP) {
					next = append(next, day24Pos{r: nr, c: nc})
				}
			}
		}

		curr, next = next, curr[:0]
		t = nextT
	}

	return 0, fmt.Errorf("y2022 day24: no path from %v to %v", start, goal)
}

func solveDay24Part1(ctx context.Context, input string) (string, error) {
	valley, err := parseDay24Valley(ctx, input)
	if err != nil {
		return "", err
	}

	minutes, err := shortestDay24Time(ctx, valley, valley.start, valley.goal, 0)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(minutes), nil
}

func solveDay24Part2(ctx context.Context, input string) (string, error) {
	valley, err := parseDay24Valley(ctx, input)
	if err != nil {
		return "", err
	}

	firstTrip, err := shortestDay24Time(ctx, valley, valley.start, valley.goal, 0)
	if err != nil {
		return "", err
	}
	backToStart, err := shortestDay24Time(ctx, valley, valley.goal, valley.start, firstTrip)
	if err != nil {
		return "", err
	}
	secondTrip, err := shortestDay24Time(ctx, valley, valley.start, valley.goal, backToStart)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(secondTrip), nil
}
