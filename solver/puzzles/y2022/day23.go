package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 23, 1, solveDay23Part1)
	registry.Register(2022, 23, 2, solveDay23Part2)
}

type day23Pos struct {
	r, c int
}

const (
	day23BitNW uint8 = 1 << iota
	day23BitN
	day23BitNE
	day23BitW
	day23BitE
	day23BitSW
	day23BitS
	day23BitSE
)

var day23Neighbors = [8]day23Pos{
	{-1, -1}, // NW
	{-1, 0},  // N
	{-1, 1},  // NE
	{0, -1},  // W
	{0, 1},   // E
	{1, -1},  // SW
	{1, 0},   // S
	{1, 1},   // SE
}

type day23DirRule struct {
	checkMask uint8
	dr, dc    int
}

var day23DirRules = [4]day23DirRule{
	{checkMask: day23BitNW | day23BitN | day23BitNE, dr: -1, dc: 0}, // North
	{checkMask: day23BitSW | day23BitS | day23BitSE, dr: 1, dc: 0},  // South
	{checkMask: day23BitNW | day23BitW | day23BitSW, dr: 0, dc: -1}, // West
	{checkMask: day23BitNE | day23BitE | day23BitSE, dr: 0, dc: 1},  // East
}

func parseDay23Elves(ctx context.Context, input string) ([]day23Pos, error) {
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

	if len(lines) == 0 {
		return nil, fmt.Errorf("y2022 day23: empty input")
	}

	var elves []day23Pos
	for r := 0; r < len(lines); r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(lines[r])
		if line == "" {
			return nil, fmt.Errorf("y2022 day23: empty row at line %d", r+1)
		}

		for c := 0; c < len(line); c++ {
			switch line[c] {
			case '#':
				elves = append(elves, day23Pos{r: r, c: c})
			case '.':
			default:
				return nil, fmt.Errorf("y2022 day23: invalid character %q at row %d col %d", line[c], r+1, c+1)
			}
		}
	}

	if len(elves) == 0 {
		return nil, fmt.Errorf("y2022 day23: no elves found in input")
	}

	return elves, nil
}

func buildDay23Grid(elves []day23Pos, pad int) (grid []uint8, propOwner []int, elfGridIdx []int, offR, offC, rows, cols int) {
	minR, maxR := elves[0].r, elves[0].r
	minC, maxC := elves[0].c, elves[0].c
	for _, p := range elves[1:] {
		if p.r < minR {
			minR = p.r
		}
		if p.r > maxR {
			maxR = p.r
		}
		if p.c < minC {
			minC = p.c
		}
		if p.c > maxC {
			maxC = p.c
		}
	}

	offR = minR - pad
	offC = minC - pad
	rows = (maxR - minR + 1) + 2*pad
	cols = (maxC - minC + 1) + 2*pad
	size := rows * cols

	grid = make([]uint8, size)
	propOwner = make([]int, size)
	for i := range propOwner {
		propOwner[i] = -1
	}

	elfGridIdx = make([]int, len(elves))
	for i, p := range elves {
		gi := (p.r-offR)*cols + (p.c - offC)
		grid[gi] = 1
		elfGridIdx[i] = gi
	}
	return grid, propOwner, elfGridIdx, offR, offC, rows, cols
}

func simulateDay23(ctx context.Context, initial []day23Pos, maxRounds int) ([]day23Pos, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}

	elves := make([]day23Pos, len(initial))
	copy(elves, initial)
	if len(elves) == 0 {
		return elves, 1, nil
	}

	const pad = 64
	grid, propOwner, elfGridIdx, offR, offC, rows, cols := buildDay23Grid(elves, pad)
	proposedDests := make([]int, 0, len(elves))

	for round := 0; maxRounds <= 0 || round < maxRounds; round++ {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}

		var dirOffsets [4]struct {
			checkMask uint8
			delta     int
		}
		for d := 0; d < 4; d++ {
			rule := day23DirRules[(round+d)&3]
			dirOffsets[d].checkMask = rule.checkMask
			dirOffsets[d].delta = rule.dr*cols + rule.dc
		}

		for idx, gi := range elfGridIdx {
			if idx&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, 0, err
				}
			}

			mask := grid[gi-cols-1]*day23BitNW |
				grid[gi-cols]*day23BitN |
				grid[gi-cols+1]*day23BitNE |
				grid[gi-1]*day23BitW |
				grid[gi+1]*day23BitE |
				grid[gi+cols-1]*day23BitSW |
				grid[gi+cols]*day23BitS |
				grid[gi+cols+1]*day23BitSE
			if mask == 0 {
				continue
			}

			for d := 0; d < 4; d++ {
				if mask&dirOffsets[d].checkMask == 0 {
					destIdx := gi + dirOffsets[d].delta
					if propOwner[destIdx] == -1 {
						propOwner[destIdx] = idx
						proposedDests = append(proposedDests, destIdx)
					} else {
						propOwner[destIdx] = -2
					}
					break
				}
			}
		}

		moved := false
		needGrow := false
		for _, destIdx := range proposedDests {
			elfIdx := propOwner[destIdx]
			propOwner[destIdx] = -1
			if elfIdx < 0 {
				continue
			}

			oldIdx := elfGridIdx[elfIdx]
			grid[oldIdx] = 0
			grid[destIdx] = 1
			elfGridIdx[elfIdx] = destIdx

			gr := destIdx / cols
			gc := destIdx % cols
			elves[elfIdx] = day23Pos{r: gr + offR, c: gc + offC}
			moved = true

			if gr < 2 || gr >= rows-2 || gc < 2 || gc >= cols-2 {
				needGrow = true
			}
		}
		proposedDests = proposedDests[:0]

		if !moved {
			return elves, round + 1, nil
		}

		if needGrow && (maxRounds <= 0 || round+1 < maxRounds) {
			grid, propOwner, elfGridIdx, offR, offC, rows, cols = buildDay23Grid(elves, pad)
		}
	}

	return elves, 0, nil
}

func simulateDay23Rounds(ctx context.Context, initial []day23Pos, rounds int) ([]day23Pos, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if rounds <= 0 {
		elves := make([]day23Pos, len(initial))
		copy(elves, initial)
		return elves, nil
	}

	elves, _, err := simulateDay23(ctx, initial, rounds)
	return elves, err
}

func day23EmptyGround(elves []day23Pos) int {
	if len(elves) == 0 {
		return 0
	}

	minR, maxR := elves[0].r, elves[0].r
	minC, maxC := elves[0].c, elves[0].c
	for _, p := range elves[1:] {
		if p.r < minR {
			minR = p.r
		}
		if p.r > maxR {
			maxR = p.r
		}
		if p.c < minC {
			minC = p.c
		}
		if p.c > maxC {
			maxC = p.c
		}
	}

	return (maxR-minR+1)*(maxC-minC+1) - len(elves)
}

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	elves, err := parseDay23Elves(ctx, input)
	if err != nil {
		return "", err
	}

	after, err := simulateDay23Rounds(ctx, elves, 10)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(day23EmptyGround(after)), nil
}

func solveDay23Part2(ctx context.Context, input string) (string, error) {
	elves, err := parseDay23Elves(ctx, input)
	if err != nil {
		return "", err
	}

	_, round, err := simulateDay23(ctx, elves, 0)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(round), nil
}
