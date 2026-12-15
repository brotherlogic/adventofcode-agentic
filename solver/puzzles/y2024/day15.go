package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 15, 1, solveDay15Part1)
	registry.Register(2024, 15, 2, solveDay15Part2)
}

type day15Pos struct {
	r int
	c int
}

type day15Warehouse struct {
	grid   [][]byte
	rows   int
	cols   int
	robotR int
	robotC int
	moves  []byte
}

func day15MoveDelta(move byte) (int, int, bool) {
	switch move {
	case '^':
		return -1, 0, true
	case 'v':
		return 1, 0, true
	case '<':
		return 0, -1, true
	case '>':
		return 0, 1, true
	default:
		return 0, 0, false
	}
}

// parseDay15Input parses the warehouse grid and subsequent move sequence.
func parseDay15Input(ctx context.Context, input string) (*day15Warehouse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}

	var grid [][]byte
	cols := -1
	robotCount := 0
	robotR, robotC := -1, -1

	for ; i < len(lines); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			i++
			break
		}

		if cols == -1 {
			cols = len(trimmed)
		} else if len(trimmed) != cols {
			return nil, fmt.Errorf("y2024 day15: grid row %d has width %d, expected %d", len(grid)+1, len(trimmed), cols)
		}

		row := []byte(trimmed)
		for c, ch := range row {
			switch ch {
			case '#', 'O', '.':
			case '@':
				robotCount++
				robotR = len(grid)
				robotC = c
			default:
				return nil, fmt.Errorf("y2024 day15: invalid grid character %q at (%d, %d)", ch, len(grid), c)
			}
		}
		grid = append(grid, row)
	}

	if len(grid) == 0 || cols <= 0 {
		return nil, fmt.Errorf("y2024 day15: empty warehouse grid")
	}
	if robotCount != 1 {
		return nil, fmt.Errorf("y2024 day15: expected exactly 1 robot '@', found %d", robotCount)
	}

	var moves []byte
	for ; i < len(lines); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := lines[i]
		for j := 0; j < len(line); j++ {
			ch := line[j]
			if ch == ' ' || ch == '\t' {
				continue
			}
			if _, _, ok := day15MoveDelta(ch); !ok {
				return nil, fmt.Errorf("y2024 day15: invalid move character %q on line %d", ch, i+1)
			}
			moves = append(moves, ch)
		}
	}

	return &day15Warehouse{
		grid:   grid,
		rows:   len(grid),
		cols:   cols,
		robotR: robotR,
		robotC: robotC,
		moves:  moves,
	}, nil
}

func (w *day15Warehouse) inBounds(r, c int) bool {
	return r >= 0 && r < w.rows && c >= 0 && c < w.cols
}

// simulatePart1 applies all recorded robot moves according to Part 1 box-pushing rules.
func (w *day15Warehouse) simulatePart1(ctx context.Context) error {
	for i, move := range w.moves {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		dr, dc, ok := day15MoveDelta(move)
		if !ok {
			return fmt.Errorf("y2024 day15: invalid move %q at step %d", move, i)
		}

		nr, nc := w.robotR+dr, w.robotC+dc
		if !w.inBounds(nr, nc) || w.grid[nr][nc] == '#' {
			continue
		}

		if w.grid[nr][nc] == '.' {
			w.grid[w.robotR][w.robotC] = '.'
			w.grid[nr][nc] = '@'
			w.robotR, w.robotC = nr, nc
			continue
		}

		if w.grid[nr][nc] == 'O' {
			er, ec := nr+dr, nc+dc
			for w.inBounds(er, ec) && w.grid[er][ec] == 'O' {
				er += dr
				ec += dc
			}
			if w.inBounds(er, ec) && w.grid[er][ec] == '.' {
				w.grid[er][ec] = 'O'
				w.grid[nr][nc] = '@'
				w.grid[w.robotR][w.robotC] = '.'
				w.robotR, w.robotC = nr, nc
			}
		}
	}
	return nil
}

// gpsSum computes the sum of 100*row + col for every box ('O') in the warehouse.
func (w *day15Warehouse) gpsSum() int64 {
	return w.gpsSumFor('O')
}

// gpsSumFor computes the sum of 100*row + col for every tile matching boxChar.
func (w *day15Warehouse) gpsSumFor(boxChar byte) int64 {
	var total int64
	for r := 0; r < w.rows; r++ {
		for c := 0; c < w.cols; c++ {
			if w.grid[r][c] == boxChar {
				total += int64(100*r + c)
			}
		}
	}
	return total
}

// widen scales the Part 1 warehouse grid horizontally by 2x according to Part 2 rules.
func (w *day15Warehouse) widen() *day15Warehouse {
	wideGrid := make([][]byte, w.rows)
	for r := 0; r < w.rows; r++ {
		row := make([]byte, w.cols*2)
		for c := 0; c < w.cols; c++ {
			switch w.grid[r][c] {
			case '#':
				row[2*c] = '#'
				row[2*c+1] = '#'
			case 'O':
				row[2*c] = '['
				row[2*c+1] = ']'
			case '.':
				row[2*c] = '.'
				row[2*c+1] = '.'
			case '@':
				row[2*c] = '@'
				row[2*c+1] = '.'
			}
		}
		wideGrid[r] = row
	}
	return &day15Warehouse{
		grid:   wideGrid,
		rows:   w.rows,
		cols:   w.cols * 2,
		robotR: w.robotR,
		robotC: w.robotC * 2,
		moves:  w.moves,
	}
}

// simulatePart2 applies all recorded robot moves on the widened grid with wide-box rules.
func (w *day15Warehouse) simulatePart2(ctx context.Context) error {
	for i, move := range w.moves {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		dr, dc, ok := day15MoveDelta(move)
		if !ok {
			return fmt.Errorf("y2024 day15: invalid move %q at step %d", move, i)
		}

		nr, nc := w.robotR+dr, w.robotC+dc
		if !w.inBounds(nr, nc) || w.grid[nr][nc] == '#' {
			continue
		}

		if w.grid[nr][nc] == '.' {
			w.grid[w.robotR][w.robotC] = '.'
			w.grid[nr][nc] = '@'
			w.robotR, w.robotC = nr, nc
			continue
		}

		if w.grid[nr][nc] != '[' && w.grid[nr][nc] != ']' {
			continue
		}

		if dr == 0 {
			ec := nc
			for w.inBounds(nr, ec) && (w.grid[nr][ec] == '[' || w.grid[nr][ec] == ']') {
				ec += dc
			}
			if w.inBounds(nr, ec) && w.grid[nr][ec] == '.' {
				for c := ec; c != nc; c -= dc {
					w.grid[nr][c] = w.grid[nr][c-dc]
				}
				w.grid[nr][nc] = '@'
				w.grid[w.robotR][w.robotC] = '.'
				w.robotC = nc
			}
			continue
		}

		startC := nc
		if w.grid[nr][nc] == ']' {
			startC = nc - 1
		}
		start := day15Pos{r: nr, c: startC}
		queue := []day15Pos{start}
		visited := map[day15Pos]struct{}{start: {}}
		boxes := []day15Pos{start}
		blocked := false

		for len(queue) > 0 {
			b := queue[0]
			queue = queue[1:]

			tr := b.r + dr
			for _, tc := range []int{b.c, b.c + 1} {
				if !w.inBounds(tr, tc) || w.grid[tr][tc] == '#' {
					blocked = true
					break
				}
				switch w.grid[tr][tc] {
				case '[':
					next := day15Pos{r: tr, c: tc}
					if _, seen := visited[next]; !seen {
						visited[next] = struct{}{}
						queue = append(queue, next)
						boxes = append(boxes, next)
					}
				case ']':
					next := day15Pos{r: tr, c: tc - 1}
					if _, seen := visited[next]; !seen {
						visited[next] = struct{}{}
						queue = append(queue, next)
						boxes = append(boxes, next)
					}
				}
			}
			if blocked {
				break
			}
		}

		if blocked {
			continue
		}

		// Two-pass update prevents diamond-shaped pushes from overwriting shifted box halves.
		for _, b := range boxes {
			w.grid[b.r][b.c] = '.'
			w.grid[b.r][b.c+1] = '.'
		}
		for _, b := range boxes {
			w.grid[b.r+dr][b.c] = '['
			w.grid[b.r+dr][b.c+1] = ']'
		}
		w.grid[w.robotR][w.robotC] = '.'
		w.grid[nr][nc] = '@'
		w.robotR, w.robotC = nr, nc
	}
	return nil
}

// solveDay15Part1 simulates the warehouse robot and returns the sum of final box GPS coordinates.
func solveDay15Part1(ctx context.Context, input string) (string, error) {
	w, err := parseDay15Input(ctx, input)
	if err != nil {
		return "", err
	}
	if err := w.simulatePart1(ctx); err != nil {
		return "", err
	}
	return strconv.FormatInt(w.gpsSum(), 10), nil
}

// solveDay15Part2 scales the warehouse grid 2x horizontally, simulates wide-box pushes,
// and returns the sum of final wide box GPS coordinates.
func solveDay15Part2(ctx context.Context, input string) (string, error) {
	w, err := parseDay15Input(ctx, input)
	if err != nil {
		return "", err
	}
	wide := w.widen()
	if err := wide.simulatePart2(ctx); err != nil {
		return "", err
	}
	return strconv.FormatInt(wide.gpsSumFor('['), 10), nil
}
