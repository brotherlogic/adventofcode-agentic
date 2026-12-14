package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 8, 1, solveDay08Part1)
	registry.Register(2024, 8, 2, solveDay08Part2)
}

type day08Pos struct {
	row int
	col int
}

type day08Map struct {
	rows     int
	cols     int
	antennas map[byte][]day08Pos
}

func isDay08Frequency(ch byte) bool {
	return (ch >= '0' && ch <= '9') ||
		(ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z')
}

func parseDay08Input(ctx context.Context, input string) (*day08Map, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	antennas := make(map[byte][]day08Pos)
	rows := 0
	cols := 0

	for i, raw := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		if rows == 0 {
			cols = len(line)
		} else if len(line) != cols {
			return nil, fmt.Errorf("y2024 day08: line %d: ragged row length %d, expected %d", i+1, len(line), cols)
		}

		for colIdx := 0; colIdx < len(line); colIdx++ {
			ch := line[colIdx]
			if ch == '.' {
				continue
			}
			if !isDay08Frequency(ch) {
				return nil, fmt.Errorf("y2024 day08: line %d col %d: invalid map character %q", i+1, colIdx+1, ch)
			}
			antennas[ch] = append(antennas[ch], day08Pos{row: rows, col: colIdx})
		}

		rows++
	}

	return &day08Map{
		rows:     rows,
		cols:     cols,
		antennas: antennas,
	}, nil
}

func day08GCD(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func countDay08Antinodes(ctx context.Context, input string, markPair func(a, b day08Pos, mark func(r, c int) bool)) (string, error) {
	m, err := parseDay08Input(ctx, input)
	if err != nil {
		return "", err
	}

	if m.rows == 0 || m.cols == 0 {
		return "0", nil
	}

	seen := make([]bool, m.rows*m.cols)
	count := 0
	mark := func(r, c int) bool {
		if r < 0 || r >= m.rows || c < 0 || c >= m.cols {
			return false
		}
		idx := r*m.cols + c
		if !seen[idx] {
			seen[idx] = true
			count++
		}
		return true
	}

	pairs := 0
	for _, positions := range m.antennas {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		for i := 0; i < len(positions); i++ {
			for j := i + 1; j < len(positions); j++ {
				if pairs&1023 == 0 {
					if err := ctx.Err(); err != nil {
						return "", err
					}
				}
				pairs++

				markPair(positions[i], positions[j], mark)
			}
		}
	}

	return strconv.Itoa(count), nil
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	return countDay08Antinodes(ctx, input, func(a, b day08Pos, mark func(r, c int) bool) {
		mark(2*a.row-b.row, 2*a.col-b.col)
		mark(2*b.row-a.row, 2*b.col-a.col)
	})
}

func solveDay08Part2(ctx context.Context, input string) (string, error) {
	return countDay08Antinodes(ctx, input, func(a, b day08Pos, mark func(r, c int) bool) {
		dr := b.row - a.row
		dc := b.col - a.col
		g := day08GCD(dr, dc)
		sr := dr / g
		sc := dc / g

		for r, c := a.row, a.col; mark(r, c); r, c = r+sr, c+sc {
		}
		for r, c := a.row-sr, a.col-sc; mark(r, c); r, c = r-sr, c-sc {
		}
	})
}
