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
	registry.Register(2026, 3, 2, solveDay03Part2)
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

func solveDay03Part2(ctx context.Context, input string) (string, error) {
	grid, numRows, numCols, err := parseDay03Grid(ctx, input)
	if err != nil {
		return "", err
	}

	if numRows < 2 || numCols < 2 {
		return "0", nil
	}

	var treeCount int
	for _, row := range grid {
		for _, w := range row {
			treeCount += bits.OnesCount64(w)
		}
	}
	if treeCount < 4 {
		return "0", nil
	}

	maxSide := numRows
	if numCols < maxSide {
		maxSide = numCols
	}

	var bitsetOps int64
	for l := 1; l < maxSide; l++ {
		limitW := (numCols - l + 63) / 64
		bitsetOps += int64(l) * int64(numRows-l) * int64(limitW)
	}
	pairOps := int64(treeCount) * int64(treeCount-1) / 2

	var total int64
	if pairOps < bitsetOps*2 {
		total, err = countRotatedSquaresPairs(ctx, grid, numRows, numCols, treeCount)
	} else {
		total, err = countRotatedSquaresBitset(ctx, grid, numRows, numCols)
	}
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(total, 10), nil
}

func countRotatedSquaresBitset(ctx context.Context, grid [][]uint64, numRows, numCols int) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	maxSide := numRows
	if numCols < maxSide {
		maxSide = numCols
	}

	words := len(grid[0])
	stride := words + 1
	padded := make([]uint64, numRows*stride)
	for r, row := range grid {
		copy(padded[r*stride:], row)
	}

	var total int64
	for l := 1; l < maxSide; l++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		lWord := l / 64
		lBit := uint(l % 64)
		lInv := 64 - lBit
		limitR := numRows - l
		limitW := (numCols - l + 63) / 64

		for a := 0; a < l; a++ {
			if a&63 == 0 {
				if err := ctx.Err(); err != nil {
					return 0, err
				}
			}

			b := l - a
			aWord := a / 64
			aBit := uint(a % 64)
			aInv := 64 - aBit
			bWord := b / 64
			bBit := uint(b % 64)
			bInv := 64 - bBit

			for r := 0; r < limitR; r++ {
				if r&1023 == 0 {
					if err := ctx.Err(); err != nil {
						return 0, err
					}
				}

				offA := r * stride
				offB := (r + a) * stride
				offC := (r + l) * stride
				offD := (r + b) * stride

				for w := 0; w < limitW; w++ {
					m := padded[offD+w]
					if m == 0 {
						continue
					}
					i1 := offB + w + lWord
					m &= (padded[i1] >> lBit) | (padded[i1+1] << lInv)
					if m == 0 {
						continue
					}
					i0 := offA + w + aWord
					m &= (padded[i0] >> aBit) | (padded[i0+1] << aInv)
					if m == 0 {
						continue
					}
					i2 := offC + w + bWord
					m &= (padded[i2] >> bBit) | (padded[i2+1] << bInv)
					if m != 0 {
						total += int64(bits.OnesCount64(m))
					}
				}
			}
		}
	}

	return total, nil
}

func countRotatedSquaresPairs(ctx context.Context, grid [][]uint64, numRows, numCols, treeCount int) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	type point struct {
		r, c int
	}

	pts := make([]point, 0, treeCount)
	for r, row := range grid {
		baseC := 0
		for _, w := range row {
			for x := w; x != 0; x &= x - 1 {
				pts = append(pts, point{r: r, c: baseC + bits.TrailingZeros64(x)})
			}
			baseC += 64
		}
	}

	var total int64
	for i := 0; i < len(pts); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		r1, c1 := pts[i].r, pts[i].c
		for j := i + 1; j < len(pts); j++ {
			r2, c2 := pts[j].r, pts[j].c
			b := c2 - c1
			if b <= 0 {
				continue
			}

			a := r2 - r1
			r3 := r2 + b
			if r3 >= numRows {
				continue
			}
			c4 := c1 - a
			if c4 < 0 {
				continue
			}

			r4 := r1 + b
			c3 := c2 - a
			if (grid[r4][c4/64]&(uint64(1)<<uint(c4&63))) != 0 &&
				(grid[r3][c3/64]&(uint64(1)<<uint(c3&63))) != 0 {
				total++
			}
		}
	}

	return total, nil
}
