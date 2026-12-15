package y2026

import (
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 3, 1, solveDay03Part1)
}

func parseDay03Grid(ctx context.Context, input string) (rows [][]uint64, numRows, numCols int, err error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, 0, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	rows = make([][]uint64, 0, len(lines))
	numCols = -1
	words := 0

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, 0, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if numCols == -1 {
			numCols = len(trimmed)
			words = (numCols + 63) / 64
		} else if len(trimmed) != numCols {
			return nil, 0, 0, fmt.Errorf("y2026 day03: line %d: ragged row width %d (expected %d)", i+1, len(trimmed), numCols)
		}

		row := make([]uint64, words)
		for c := 0; c < numCols; c++ {
			switch trimmed[c] {
			case '#':
				row[c/64] |= uint64(1) << uint(c&63)
			case '.':
			default:
				return nil, 0, 0, fmt.Errorf("y2026 day03: line %d: invalid grid character %q", i+1, trimmed[c])
			}
		}
		rows = append(rows, row)
	}

	if len(rows) == 0 {
		return nil, 0, 0, fmt.Errorf("y2026 day03: empty input")
	}

	return rows, len(rows), numCols, nil
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	grid, numRows, numCols, err := parseDay03Grid(ctx, input)
	if err != nil {
		return "", err
	}

	if numRows < 2 || numCols < 2 {
		return "0", nil
	}

	maxSide := numRows
	if numCols < maxSide {
		maxSide = numCols
	}

	words := len(grid[0])
	both := make([]uint64, words)
	var total int64

	for s := 1; s < maxSide; s++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		wordShift := s / 64
		bitShift := uint(s % 64)
		limitR := numRows - s
		limitW := words - wordShift

		if bitShift == 0 {
			for r := 0; r < limitR; r++ {
				if r&1023 == 0 {
					if err := ctx.Err(); err != nil {
						return "", err
					}
				}

				rowA := grid[r]
				rowB := grid[r+s]
				for w := 0; w < words; w++ {
					both[w] = rowA[w] & rowB[w]
				}
				for w := 0; w < limitW; w++ {
					total += int64(bits.OnesCount64(both[w] & both[w+wordShift]))
				}
			}
			continue
		}

		invShift := 64 - bitShift
		for r := 0; r < limitR; r++ {
			if r&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}

			rowA := grid[r]
			rowB := grid[r+s]
			for w := 0; w < words; w++ {
				both[w] = rowA[w] & rowB[w]
			}
			for w := 0; w < limitW; w++ {
				w2 := w + wordShift
				shifted := both[w2] >> bitShift
				if w2+1 < words {
					shifted |= both[w2+1] << invShift
				}
				total += int64(bits.OnesCount64(both[w] & shifted))
			}
		}
	}

	return strconv.FormatInt(total, 10), nil
}
