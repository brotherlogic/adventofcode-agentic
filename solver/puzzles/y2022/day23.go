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

func simulateDay23Rounds(ctx context.Context, initial []day23Pos, rounds int) ([]day23Pos, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	elves := make([]day23Pos, len(initial))
	copy(elves, initial)

	occupied := make(map[day23Pos]struct{}, len(elves))
	for _, p := range elves {
		occupied[p] = struct{}{}
	}

	for round := 0; round < rounds; round++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		proposals := make(map[day23Pos]int, len(elves))
		for idx, pos := range elves {
			if idx&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}

			var mask uint8
			for k, d := range day23Neighbors {
				if _, ok := occupied[day23Pos{r: pos.r + d.r, c: pos.c + d.c}]; ok {
					mask |= 1 << uint(k)
				}
			}
			if mask == 0 {
				continue
			}

			for d := 0; d < 4; d++ {
				rule := day23DirRules[(round+d)&3]
				if mask&rule.checkMask == 0 {
					dest := day23Pos{r: pos.r + rule.dr, c: pos.c + rule.dc}
					if _, exists := proposals[dest]; exists {
						proposals[dest] = -1
					} else {
						proposals[dest] = idx
					}
					break
				}
			}
		}

		for dest, elfIdx := range proposals {
			if elfIdx < 0 {
				continue
			}
			delete(occupied, elves[elfIdx])
			occupied[dest] = struct{}{}
			elves[elfIdx] = dest
		}
	}

	return elves, nil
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
