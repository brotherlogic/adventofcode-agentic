package y2022

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 22, 1, solveDay22Part1)
}

type day22Instruction struct {
	isTurn bool
	turn   byte
	steps  int
}

type day22Board struct {
	grid     [][]byte
	height   int
	width    int
	rowFirst []int
	rowLast  []int
	colFirst []int
	colLast  []int
	path     []day22Instruction
}

func parseDay22Input(ctx context.Context, input string) (*day22Board, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i == len(lines) {
		return nil, fmt.Errorf("y2022 day22: empty input")
	}

	var mapLines []string
	for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
		line := strings.TrimSuffix(lines[i], "\r")
		mapLines = append(mapLines, line)
		i++
	}

	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i == len(lines) {
		return nil, fmt.Errorf("y2022 day22: missing path instruction line")
	}

	pathLine := strings.TrimSpace(lines[i])
	i++
	for i < len(lines) {
		if strings.TrimSpace(lines[i]) != "" {
			return nil, fmt.Errorf("y2022 day22: unexpected trailing line %d after path", i+1)
		}
		i++
	}

	height := len(mapLines)
	width := 0
	for _, line := range mapLines {
		if len(line) > width {
			width = len(line)
		}
	}
	if width == 0 {
		return nil, fmt.Errorf("y2022 day22: empty board")
	}

	grid := make([][]byte, height)
	rowFirst := make([]int, height)
	rowLast := make([]int, height)
	colFirst := make([]int, width)
	colLast := make([]int, width)
	for c := 0; c < width; c++ {
		colFirst[c] = -1
		colLast[c] = -1
	}

	for r, line := range mapLines {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		row := make([]byte, width)
		first := -1
		last := -1
		for c := 0; c < width; c++ {
			ch := byte(' ')
			if c < len(line) {
				ch = line[c]
			}
			switch ch {
			case ' ', '.', '#':
			default:
				return nil, fmt.Errorf("y2022 day22: row %d col %d: invalid map character %q", r+1, c+1, ch)
			}
			row[c] = ch
			if ch != ' ' {
				if first == -1 {
					first = c
				}
				last = c
				if colFirst[c] == -1 {
					colFirst[c] = r
				}
				colLast[c] = r
			}
		}
		if first == -1 {
			return nil, fmt.Errorf("y2022 day22: row %d has no board tiles", r+1)
		}
		grid[r] = row
		rowFirst[r] = first
		rowLast[r] = last
	}

	path, err := parseDay22Path(ctx, pathLine)
	if err != nil {
		return nil, err
	}

	return &day22Board{
		grid:     grid,
		height:   height,
		width:    width,
		rowFirst: rowFirst,
		rowLast:  rowLast,
		colFirst: colFirst,
		colLast:  colLast,
		path:     path,
	}, nil
}

func parseDay22Path(ctx context.Context, pathLine string) ([]day22Instruction, error) {
	if pathLine == "" {
		return nil, fmt.Errorf("y2022 day22: empty path")
	}

	var instructions []day22Instruction
	for i := 0; i < len(pathLine); {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		ch := pathLine[i]
		if ch == 'L' || ch == 'R' {
			instructions = append(instructions, day22Instruction{
				isTurn: true,
				turn:   ch,
			})
			i++
			continue
		}

		if ch < '0' || ch > '9' {
			return nil, fmt.Errorf("y2022 day22: invalid path character %q at index %d", ch, i)
		}

		steps := 0
		for i < len(pathLine) && pathLine[i] >= '0' && pathLine[i] <= '9' {
			d := int(pathLine[i] - '0')
			if steps > (math.MaxInt-d)/10 {
				return nil, fmt.Errorf("y2022 day22: step count overflow at index %d", i)
			}
			steps = steps*10 + d
			i++
		}
		instructions = append(instructions, day22Instruction{
			steps: steps,
		})
	}

	return instructions, nil
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	board, err := parseDay22Input(ctx, input)
	if err != nil {
		return "", err
	}

	r := 0
	c := -1
	for col := 0; col < board.width; col++ {
		if board.grid[0][col] == '.' {
			c = col
			break
		}
	}
	if c == -1 {
		return "", fmt.Errorf("y2022 day22: no open tile on top row")
	}

	// Facing: 0=right, 1=down, 2=left, 3=up.
	dr := [4]int{0, 1, 0, -1}
	dc := [4]int{1, 0, -1, 0}
	facing := 0

	for idx, inst := range board.path {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		if inst.isTurn {
			if inst.turn == 'R' {
				facing = (facing + 1) % 4
			} else {
				facing = (facing + 3) % 4
			}
			continue
		}

		startR, startC := r, c
		for step := 0; step < inst.steps; step++ {
			if step&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}

			nr := r + dr[facing]
			nc := c + dc[facing]
			if nr < 0 || nr >= board.height || nc < 0 || nc >= board.width || board.grid[nr][nc] == ' ' {
				switch facing {
				case 0:
					nc = board.rowFirst[r]
					nr = r
				case 1:
					nr = board.colFirst[c]
					nc = c
				case 2:
					nc = board.rowLast[r]
					nr = r
				case 3:
					nr = board.colLast[c]
					nc = c
				}
			}

			if board.grid[nr][nc] == '#' {
				break
			}

			r = nr
			c = nc

			if r == startR && c == startC {
				cycleLen := step + 1
				remaining := inst.steps - 1 - step
				step += (remaining / cycleLen) * cycleLen
			}
		}
	}

	password := 1000*(r+1) + 4*(c+1) + facing
	return strconv.Itoa(password), nil
}
