package y2016

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 18, 1, solveDay18Part1)
}

const day18Part1Rows = 40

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

	cur, err := parseDay18FirstRow(input)
	if err != nil {
		return 0, err
	}

	next := make([]bool, len(cur))
	safeCount := 0

	for r := 0; r < totalRows; r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		for _, trap := range cur {
			if !trap {
				safeCount++
			}
		}

		if r+1 < totalRows {
			day18NextRow(cur, next)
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
