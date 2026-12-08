package y2016

import (
	"context"
	"errors"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 18, 1, solveDay18Part1)
	registry.Register(2016, 18, 2, solveDay18Part2)
}

const (
	day18Part1Rows = 40
	day18Part2Rows = 400000
)

// parseDay18FirstRow parses the initial row of safe ('.') and trap ('^') tiles.
func parseDay18FirstRow(input string) ([]bool, error) {
	row := strings.TrimSpace(input)
	if row == "" {
		return nil, errors.New("y2016 day18: empty input")
	}

	traps := make([]bool, len(row))
	for i := 0; i < len(row); i++ {
		switch row[i] {
		case '.':
			traps[i] = false
		case '^':
			traps[i] = true
		default:
			return nil, fmt.Errorf("y2016 day18: invalid tile %q at index %d", row[i], i)
		}
	}

	return traps, nil
}

// day18FormatRow formats a boolean trap slice as '.' (safe) and '^' (trap).
func day18FormatRow(row []bool) string {
	buf := make([]byte, len(row))
	for i, trap := range row {
		if trap {
			buf[i] = '^'
		} else {
			buf[i] = '.'
		}
	}
	return string(buf)
}

// day18NextRow computes the next row of traps into dst from cur.
// A tile is a trap iff its left and right neighbors in cur differ (edges are safe).
func day18NextRow(cur, dst []bool) {
	n := len(cur)
	if n == 0 {
		return
	}
	if n == 1 {
		dst[0] = false
		return
	}

	dst[0] = cur[1]
	for i := 1; i < n-1; i++ {
		dst[i] = cur[i-1] != cur[i+1]
	}
	dst[n-1] = cur[n-2]
}

// countDay18SafeTiles counts safe tiles across totalRows starting from input.
func countDay18SafeTiles(ctx context.Context, input string, totalRows int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if totalRows <= 0 {
		return 0, fmt.Errorf("y2016 day18: invalid total rows %d", totalRows)
	}

	firstRow, err := parseDay18FirstRow(input)
	if err != nil {
		return 0, err
	}

	n := len(firstRow)
	words := (n + 63) / 64
	lastMask := ^uint64(0)
	if rem := n % 64; rem != 0 {
		lastMask = (uint64(1) << rem) - 1
	}

	cur := make([]uint64, words)
	for i, trap := range firstRow {
		if trap {
			cur[i/64] |= uint64(1) << (i % 64)
		}
	}
	next := make([]uint64, words)
	safeCount := 0

	for r := 0; r < totalRows; r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		traps := 0
		for _, w := range cur {
			traps += bits.OnesCount64(w)
		}
		safeCount += n - traps

		if r+1 < totalRows {
			for w := 0; w < words; w++ {
				left := cur[w] << 1
				if w > 0 {
					left |= cur[w-1] >> 63
				}
				right := cur[w] >> 1
				if w+1 < words {
					right |= cur[w+1] << 63
				}
				next[w] = left ^ right
			}
			// Clear padding bits in the final word so the next right-shift sees safe (0) beyond tile n-1.
			next[words-1] &= lastMask
			cur, next = next, cur
		}
	}

	return safeCount, nil
}

func solveDay18Part1(ctx context.Context, input string) (string, error) {
	count, err := countDay18SafeTiles(ctx, input, day18Part1Rows)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(count), nil
}

func solveDay18Part2(ctx context.Context, input string) (string, error) {
	count, err := countDay18SafeTiles(ctx, input, day18Part2Rows)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(count), nil
}
