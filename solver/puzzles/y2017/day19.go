package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 19, 1, solveDay19Part1)
	registry.Register(2017, 19, 2, solveDay19Part2)
}

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	letters, _, err := traverseDay19(ctx, input)
	if err != nil {
		return "", err
	}
	return letters, nil
}

func solveDay19Part2(ctx context.Context, input string) (string, error) {
	_, steps, err := traverseDay19(ctx, input)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(steps), nil
}

type day19Dir struct {
	dr  int
	dc  int
	bit uint8
}

var (
	day19Down  = day19Dir{dr: 1, dc: 0, bit: 1 << 0}
	day19Up    = day19Dir{dr: -1, dc: 0, bit: 1 << 1}
	day19Right = day19Dir{dr: 0, dc: 1, bit: 1 << 2}
	day19Left  = day19Dir{dr: 0, dc: -1, bit: 1 << 3}
)

func traverseDay19(ctx context.Context, input string) (string, int, error) {
	if err := ctx.Err(); err != nil {
		return "", 0, err
	}

	rawLines := strings.Split(input, "\n")
	grid := make([]string, len(rawLines))
	startRow := -1
	for i, rawLine := range rawLines {
		line := strings.TrimSuffix(rawLine, "\r")
		grid[i] = line
		if startRow == -1 && strings.TrimSpace(line) != "" {
			startRow = i
		}
	}

	if startRow == -1 {
		return "", 0, fmt.Errorf("y2017 day19: empty input")
	}

	startCol := -1
	for c := 0; c < len(grid[startRow]); c++ {
		if grid[startRow][c] == '|' {
			if startCol != -1 {
				return "", 0, fmt.Errorf("y2017 day19: multiple starting '|' found on top row")
			}
			startCol = c
		}
	}
	if startCol == -1 {
		return "", 0, fmt.Errorf("y2017 day19: no starting '|' found on top row")
	}

	at := func(r, c int) byte {
		if r < 0 || r >= len(grid) || c < 0 || c >= len(grid[r]) {
			return ' '
		}
		return grid[r][c]
	}

	visited := make([][]uint8, len(grid))
	for r := range grid {
		visited[r] = make([]uint8, len(grid[r]))
	}

	r, c := startRow, startCol
	dir := day19Down
	steps := 0
	var letters strings.Builder

	for {
		ch := at(r, c)
		if ch == ' ' {
			break
		}

		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", 0, err
			}
		}

		if visited[r][c]&dir.bit != 0 {
			return "", 0, fmt.Errorf("y2017 day19: infinite loop detected at (%d, %d)", r, c)
		}
		visited[r][c] |= dir.bit
		steps++

		if 'A' <= ch && ch <= 'Z' {
			letters.WriteByte(ch)
		} else if ch == '|' || ch == '-' {
			// Continue straight across line segments and crossings.
		} else if ch == '+' {
			var cand1, cand2 day19Dir
			var wrongPipe byte
			if dir.dr != 0 {
				cand1, cand2 = day19Left, day19Right
				wrongPipe = '|'
			} else {
				cand1, cand2 = day19Up, day19Down
				wrongPipe = '-'
			}

			ch1 := at(r+cand1.dr, c+cand1.dc)
			ch2 := at(r+cand2.dr, c+cand2.dc)

			ok1 := ch1 != ' '
			ok2 := ch2 != ' '

			if !ok1 && !ok2 {
				break
			}
			if ok1 && !ok2 {
				dir = cand1
			} else if !ok1 && ok2 {
				dir = cand2
			} else {
				match1 := ch1 != wrongPipe
				match2 := ch2 != wrongPipe
				if match1 && !match2 {
					dir = cand1
				} else if !match1 && match2 {
					dir = cand2
				} else {
					return "", 0, fmt.Errorf("y2017 day19: ambiguous turn at (%d, %d)", r, c)
				}
			}
		} else {
			return "", 0, fmt.Errorf("y2017 day19: unexpected character %q at (%d, %d)", ch, r, c)
		}

		r += dir.dr
		c += dir.dc
	}

	return letters.String(), steps, nil
}
