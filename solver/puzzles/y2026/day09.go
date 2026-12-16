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
	registry.Register(2026, 9, 1, solveDay09Part1)
}

const (
	day09DirUp uint8 = 1 << iota
	day09DirDown
	day09DirLeft
	day09DirRight
	day09DirAll uint8 = day09DirUp | day09DirDown | day09DirLeft | day09DirRight
)

type day09DirSpec struct {
	dr  int
	dc  int
	bit uint8
	opp uint8
}

var day09Dirs = [4]day09DirSpec{
	{dr: -1, dc: 0, bit: day09DirUp, opp: day09DirDown},
	{dr: 1, dc: 0, bit: day09DirDown, opp: day09DirUp},
	{dr: 0, dc: -1, bit: day09DirLeft, opp: day09DirRight},
	{dr: 0, dc: 1, bit: day09DirRight, opp: day09DirLeft},
}

func day09TraceMask(ch byte) (uint8, bool) {
	switch ch {
	case '|':
		return day09DirUp | day09DirDown, true
	case '-':
		return day09DirLeft | day09DirRight, true
	case 'F':
		return day09DirDown | day09DirRight, true
	case '7':
		return day09DirDown | day09DirLeft, true
	case 'L':
		return day09DirUp | day09DirRight, true
	case 'J':
		return day09DirUp | day09DirLeft, true
	default:
		return 0, false
	}
}

func day09MaskToTrace(mask uint8) (byte, bool) {
	switch mask {
	case day09DirUp | day09DirDown:
		return '|', true
	case day09DirLeft | day09DirRight:
		return '-', true
	case day09DirDown | day09DirRight:
		return 'F', true
	case day09DirDown | day09DirLeft:
		return '7', true
	case day09DirUp | day09DirRight:
		return 'L', true
	case day09DirUp | day09DirLeft:
		return 'J', true
	default:
		return 0, false
	}
}

func day09BasePrintTime(ch byte) int64 {
	switch ch {
	case '|':
		return 2
	case '-':
		return 3
	case 'F':
		return 5
	case '7':
		return 7
	case 'L':
		return 11
	case 'J':
		return 13
	default:
		return 0
	}
}

func isValidDay09Tile(ch byte) bool {
	if ch == '#' || ch == '.' {
		return true
	}
	_, ok := day09TraceMask(ch)
	return ok
}

// parseDay09Grid parses the mainboard grid, trimming leading and trailing blank
// lines while rejecting empty grids, internal blank lines, ragged rows, and
// unknown tile characters.
func parseDay09Grid(ctx context.Context, input string) ([][]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	rawLines := strings.Split(normalized, "\n")

	start := 0
	for start < len(rawLines) && strings.TrimSpace(rawLines[start]) == "" {
		start++
	}
	end := len(rawLines)
	for end > start && strings.TrimSpace(rawLines[end-1]) == "" {
		end--
	}
	if start >= end {
		return nil, fmt.Errorf("y2026 day09: empty input grid")
	}

	lines := rawLines[start:end]
	cols := len(lines[0])
	if cols == 0 {
		return nil, fmt.Errorf("y2026 day09: empty first row")
	}

	grid := make([][]byte, len(lines))
	for r, line := range lines {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if strings.TrimSpace(line) == "" {
			return nil, fmt.Errorf("y2026 day09: internal blank line at row %d", r+1)
		}
		if len(line) != cols {
			return nil, fmt.Errorf("y2026 day09: ragged row %d width %d (expected %d)", r+1, len(line), cols)
		}
		row := []byte(line)
		for c, ch := range row {
			if !isValidDay09Tile(ch) {
				return nil, fmt.Errorf("y2026 day09: invalid tile %q at (%d,%d)", ch, r, c)
			}
		}
		grid[r] = row
	}

	return grid, nil
}

func checkDay09CellConstraints(r, c int, mc, mn uint8) error {
	if mc&mn != 0 {
		return fmt.Errorf("y2026 day09: contradictory constraints at (%d,%d)", r, c)
	}
	if bits.OnesCount8(mc) > 2 || bits.OnesCount8(mn) > 2 {
		return fmt.Errorf("y2026 day09: overconstrained degree at (%d,%d)", r, c)
	}
	return nil
}

// deduceDay09Grid performs iterative local constraint propagation (queue-based
// fixed-point over single-cell degree-2 constraints) without global search.
func deduceDay09Grid(ctx context.Context, grid [][]byte) ([][]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rows := len(grid)
	if rows == 0 {
		return nil, fmt.Errorf("y2026 day09: empty grid")
	}
	cols := len(grid[0])

	out := make([][]byte, rows)
	for r := 0; r < rows; r++ {
		out[r] = make([]byte, cols)
		copy(out[r], grid[r])
	}

	// Validate initially-known trace tiles against boundaries, obstructions,
	// and adjacent initially-known trace tiles.
	for r := 0; r < rows; r++ {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for c := 0; c < cols; c++ {
			mask, isTrace := day09TraceMask(out[r][c])
			if !isTrace {
				continue
			}
			for _, d := range day09Dirs {
				nr, nc := r+d.dr, c+d.dc
				wantsConn := (mask & d.bit) != 0
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols || out[nr][nc] == '#' {
					if wantsConn {
						return nil, fmt.Errorf("y2026 day09: trace at (%d,%d) connects into wall or boundary", r, c)
					}
					continue
				}
				if nMask, ok := day09TraceMask(out[nr][nc]); ok {
					neighborConn := (nMask & d.opp) != 0
					if wantsConn != neighborConn {
						return nil, fmt.Errorf("y2026 day09: inconsistent adjacent traces at (%d,%d) and (%d,%d)", r, c, nr, nc)
					}
				}
			}
		}
	}

	total := rows * cols
	mustConn := make([]uint8, total)
	mustNoConn := make([]uint8, total)
	inQueue := make([]bool, total)
	queue := make([]int, 0, total/4)

	// Seed constraints for every damaged tile '.' from its initial neighbors.
	for r := 0; r < rows; r++ {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for c := 0; c < cols; c++ {
			if out[r][c] != '.' {
				continue
			}
			var mc, mn uint8
			for _, d := range day09Dirs {
				nr, nc := r+d.dr, c+d.dc
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols || out[nr][nc] == '#' {
					mn |= d.bit
					continue
				}
				if nMask, ok := day09TraceMask(out[nr][nc]); ok {
					if (nMask & d.opp) != 0 {
						mc |= d.bit
					} else {
						mn |= d.bit
					}
				}
			}
			if err := checkDay09CellConstraints(r, c, mc, mn); err != nil {
				return nil, err
			}
			idx := r*cols + c
			mustConn[idx] = mc
			mustNoConn[idx] = mn
			if bits.OnesCount8(mc) == 2 || bits.OnesCount8(mn) == 2 {
				inQueue[idx] = true
				queue = append(queue, idx)
			}
		}
	}

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		idx := queue[head]
		inQueue[idx] = false
		r := idx / cols
		c := idx % cols
		if out[r][c] != '.' {
			continue
		}

		mc := mustConn[idx]
		mn := mustNoConn[idx]
		if err := checkDay09CellConstraints(r, c, mc, mn); err != nil {
			return nil, err
		}

		var connMask uint8
		if bits.OnesCount8(mc) == 2 {
			connMask = mc
		} else if bits.OnesCount8(mn) == 2 {
			connMask = day09DirAll ^ mn
		} else {
			continue
		}

		if (connMask&mc) != mc || (connMask&mn) != 0 || bits.OnesCount8(connMask) != 2 {
			return nil, fmt.Errorf("y2026 day09: failed to resolve tile at (%d,%d)", r, c)
		}
		ch, ok := day09MaskToTrace(connMask)
		if !ok {
			return nil, fmt.Errorf("y2026 day09: invalid resolved mask %04b at (%d,%d)", connMask, r, c)
		}
		out[r][c] = ch

		for _, d := range day09Dirs {
			nr, nc := r+d.dr, c+d.dc
			wantsConn := (connMask & d.bit) != 0
			if nr < 0 || nr >= rows || nc < 0 || nc >= cols || out[nr][nc] == '#' {
				if wantsConn {
					return nil, fmt.Errorf("y2026 day09: deduced trace at (%d,%d) connects into wall or boundary", r, c)
				}
				continue
			}

			if out[nr][nc] == '.' {
				nIdx := nr*cols + nc
				if wantsConn {
					mustConn[nIdx] |= d.opp
				} else {
					mustNoConn[nIdx] |= d.opp
				}
				nmc := mustConn[nIdx]
				nmn := mustNoConn[nIdx]
				if err := checkDay09CellConstraints(nr, nc, nmc, nmn); err != nil {
					return nil, err
				}
				if !inQueue[nIdx] && (bits.OnesCount8(nmc) == 2 || bits.OnesCount8(nmn) == 2) {
					inQueue[nIdx] = true
					queue = append(queue, nIdx)
				}
				continue
			}

			if nMask, ok := day09TraceMask(out[nr][nc]); ok {
				if wantsConn != ((nMask & d.opp) != 0) {
					return nil, fmt.Errorf("y2026 day09: deduced trace at (%d,%d) conflicts with (%d,%d)", r, c, nr, nc)
				}
			}
		}
	}

	return out, nil
}

// scoreDay09Grid computes the total print time in microseconds over all known
// trace tiles in the grid.
func scoreDay09Grid(grid [][]byte) int64 {
	var total int64
	for r, row := range grid {
		for c, ch := range row {
			base := day09BasePrintTime(ch)
			if base == 0 {
				continue
			}
			factor := 1 + int64(r) + 1000*int64(c)
			total += base * factor
		}
	}
	return total
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	grid, err := parseDay09Grid(ctx, input)
	if err != nil {
		return "", err
	}
	deduced, err := deduceDay09Grid(ctx, grid)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(scoreDay09Grid(deduced), 10), nil
}
