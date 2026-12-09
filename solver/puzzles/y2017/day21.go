package y2017

import (
	"bytes"
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day21Part1Iterations = 5
	day21Part2Iterations = 18
	day21InitialPattern  = ".#./..#/###"
)

func init() {
	registry.Register(2017, 21, 1, solveDay21Part1)
	registry.Register(2017, 21, 2, solveDay21Part2)
}

type day21Grid struct {
	size  int
	cells []byte
}

func (g day21Grid) pattern() string {
	if g.size <= 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(g.size*g.size + g.size - 1)
	for r := 0; r < g.size; r++ {
		if r > 0 {
			b.WriteByte('/')
		}
		b.Write(g.cells[r*g.size : (r+1)*g.size])
	}
	return b.String()
}

func (g day21Grid) countOn() int {
	count := 0
	for _, c := range g.cells {
		if c == '#' {
			count++
		}
	}
	return count
}

type day21Rulebook struct {
	rules2 map[uint16][]byte
	rules3 map[uint16][]byte
}

func solveDay21Part1(ctx context.Context, input string) (string, error) {
	return solveDay21Iterations(ctx, input, day21Part1Iterations)
}

func solveDay21Part2(ctx context.Context, input string) (string, error) {
	return solveDay21Iterations(ctx, input, day21Part2Iterations)
}

func solveDay21Iterations(ctx context.Context, input string, iterations int) (string, error) {
	if iterations < 0 {
		return "", fmt.Errorf("y2017 day21: negative iterations %d", iterations)
	}
	rb, err := parseDay21Rulebook(ctx, input)
	if err != nil {
		return "", err
	}
	initGrid, err := parseDay21Pattern(day21InitialPattern)
	if err != nil {
		return "", err
	}

	// Starting from a 3x3 grid, every 3 steps maps each 3x3 block independently
	// through 3x3 -> 4x4 -> 6x6 -> 9x9 (nine 3x3 blocks) with no cross-block coupling.
	counts := map[uint16]int64{encodeDay21Mask(initGrid): 1}
	memo := make(map[uint16][9]uint16)

	cycles := iterations / 3
	for cycle := 0; cycle < cycles; cycle++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		next := make(map[uint16]int64, len(counts))
		for mask, cnt := range counts {
			children, ok := memo[mask]
			if !ok {
				children, err = expandDay21Block3Steps(ctx, mask, rb)
				if err != nil {
					return "", fmt.Errorf("y2017 day21: cycle %d: %w", cycle+1, err)
				}
				memo[mask] = children
			}
			for _, child := range children {
				next[child] += cnt
			}
		}
		counts = next
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	rem := iterations % 3
	var total int64
	for mask, cnt := range counts {
		if rem == 0 {
			total += cnt * int64(bits.OnesCount16(mask))
			continue
		}
		g := decodeDay21Mask3x3(mask)
		for step := 0; step < rem; step++ {
			g, err = enhanceDay21Grid(ctx, g, rb)
			if err != nil {
				return "", fmt.Errorf("y2017 day21: iteration %d: %w", cycles*3+step+1, err)
			}
		}
		total += cnt * int64(g.countOn())
	}

	return strconv.FormatInt(total, 10), nil
}

func decodeDay21Mask3x3(mask uint16) day21Grid {
	cells := make([]byte, 9)
	for i := 0; i < 9; i++ {
		if (mask>>uint(i))&1 != 0 {
			cells[i] = '#'
		} else {
			cells[i] = '.'
		}
	}
	return day21Grid{size: 3, cells: cells}
}

func expandDay21Block3Steps(ctx context.Context, mask uint16, rb day21Rulebook) ([9]uint16, error) {
	var out [9]uint16
	g := decodeDay21Mask3x3(mask)
	for step := 0; step < 3; step++ {
		var err error
		g, err = enhanceDay21Grid(ctx, g, rb)
		if err != nil {
			return out, fmt.Errorf("step %d: %w", step+1, err)
		}
	}

	idx := 0
	for br := 0; br < 3; br++ {
		for bc := 0; bc < 3; bc++ {
			var subMask uint16
			bit := uint(0)
			for r := 0; r < 3; r++ {
				rowOff := (br*3+r)*g.size + bc*3
				for c := 0; c < 3; c++ {
					if g.cells[rowOff+c] == '#' {
						subMask |= 1 << bit
					}
					bit++
				}
			}
			out[idx] = subMask
			idx++
		}
	}
	return out, nil
}

func solveDay21Grid(ctx context.Context, input string, iterations int) (day21Grid, error) {
	if iterations < 0 {
		return day21Grid{}, fmt.Errorf("y2017 day21: negative iterations %d", iterations)
	}
	rb, err := parseDay21Rulebook(ctx, input)
	if err != nil {
		return day21Grid{}, err
	}
	grid, err := parseDay21Pattern(day21InitialPattern)
	if err != nil {
		return day21Grid{}, err
	}
	for step := 0; step < iterations; step++ {
		grid, err = enhanceDay21Grid(ctx, grid, rb)
		if err != nil {
			return day21Grid{}, fmt.Errorf("y2017 day21: iteration %d: %w", step+1, err)
		}
	}
	return grid, nil
}

func parseDay21Rulebook(ctx context.Context, input string) (day21Rulebook, error) {
	if err := ctx.Err(); err != nil {
		return day21Rulebook{}, err
	}

	rb := day21Rulebook{
		rules2: make(map[uint16][]byte),
		rules3: make(map[uint16][]byte),
	}

	lines := strings.Split(input, "\n")
	ruleCount := 0
	for idx, rawLine := range lines {
		if idx&255 == 0 {
			if err := ctx.Err(); err != nil {
				return day21Rulebook{}, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		lhsRaw, rhsRaw, ok := strings.Cut(line, "=>")
		if !ok || strings.Contains(rhsRaw, "=>") {
			return day21Rulebook{}, fmt.Errorf("y2017 day21: invalid rule on line %d: %q", idx+1, line)
		}

		lhs, err := parseDay21Pattern(strings.TrimSpace(lhsRaw))
		if err != nil {
			return day21Rulebook{}, fmt.Errorf("y2017 day21: invalid lhs on line %d: %w", idx+1, err)
		}
		rhs, err := parseDay21Pattern(strings.TrimSpace(rhsRaw))
		if err != nil {
			return day21Rulebook{}, fmt.Errorf("y2017 day21: invalid rhs on line %d: %w", idx+1, err)
		}

		var target map[uint16][]byte
		switch {
		case lhs.size == 2 && rhs.size == 3:
			target = rb.rules2
		case lhs.size == 3 && rhs.size == 4:
			target = rb.rules3
		default:
			return day21Rulebook{}, fmt.Errorf("y2017 day21: unsupported rule dimensions %dx%d => %dx%d on line %d", lhs.size, lhs.size, rhs.size, rhs.size, idx+1)
		}

		// Register all 8 dihedral symmetries of the input; the output is never transformed.
		cur := lhs
		for r := 0; r < 4; r++ {
			for _, variant := range [2]day21Grid{cur, flipDay21Horizontal(cur)} {
				mask := encodeDay21Mask(variant)
				if existing, exists := target[mask]; exists {
					if !bytes.Equal(existing, rhs.cells) {
						return day21Rulebook{}, fmt.Errorf("y2017 day21: conflicting rule for pattern on line %d", idx+1)
					}
					continue
				}
				target[mask] = rhs.cells
			}
			cur = rotateDay21CW(cur)
		}
		ruleCount++
	}

	if ruleCount == 0 {
		return day21Rulebook{}, fmt.Errorf("y2017 day21: empty input")
	}

	return rb, nil
}

func parseDay21Pattern(s string) (day21Grid, error) {
	if s == "" {
		return day21Grid{}, fmt.Errorf("empty pattern")
	}
	rows := strings.Split(s, "/")
	n := len(rows)
	cells := make([]byte, 0, n*n)
	for r, row := range rows {
		if len(row) != n {
			return day21Grid{}, fmt.Errorf("non-square pattern: row %d has length %d, expected %d", r, len(row), n)
		}
		for c := 0; c < n; c++ {
			ch := row[c]
			if ch != '.' && ch != '#' {
				return day21Grid{}, fmt.Errorf("invalid pixel %q in pattern", ch)
			}
			cells = append(cells, ch)
		}
	}
	return day21Grid{size: n, cells: cells}, nil
}

func rotateDay21CW(g day21Grid) day21Grid {
	n := g.size
	out := make([]byte, n*n)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			out[c*n+(n-1-r)] = g.cells[r*n+c]
		}
	}
	return day21Grid{size: n, cells: out}
}

func flipDay21Horizontal(g day21Grid) day21Grid {
	n := g.size
	out := make([]byte, n*n)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			out[r*n+(n-1-c)] = g.cells[r*n+c]
		}
	}
	return day21Grid{size: n, cells: out}
}

func encodeDay21Mask(g day21Grid) uint16 {
	var mask uint16
	for i, ch := range g.cells {
		if ch == '#' {
			mask |= 1 << uint(i)
		}
	}
	return mask
}

func enhanceDay21Grid(ctx context.Context, g day21Grid, rb day21Rulebook) (day21Grid, error) {
	if err := ctx.Err(); err != nil {
		return day21Grid{}, err
	}

	var inBlock, outBlock int
	var rules map[uint16][]byte
	switch {
	case g.size%2 == 0:
		inBlock, outBlock, rules = 2, 3, rb.rules2
	case g.size%3 == 0:
		inBlock, outBlock, rules = 3, 4, rb.rules3
	default:
		return day21Grid{}, fmt.Errorf("grid size %d is not divisible by 2 or 3", g.size)
	}

	blocks := g.size / inBlock
	nextSize := blocks * outBlock
	next := make([]byte, nextSize*nextSize)

	for br := 0; br < blocks; br++ {
		if br&31 == 0 {
			if err := ctx.Err(); err != nil {
				return day21Grid{}, err
			}
		}
		for bc := 0; bc < blocks; bc++ {
			var mask uint16
			bit := uint(0)
			baseR := br * inBlock
			baseC := bc * inBlock
			for r := 0; r < inBlock; r++ {
				rowOff := (baseR + r) * g.size
				for c := 0; c < inBlock; c++ {
					if g.cells[rowOff+baseC+c] == '#' {
						mask |= 1 << bit
					}
					bit++
				}
			}

			replacement, ok := rules[mask]
			if !ok {
				return day21Grid{}, fmt.Errorf("missing %dx%d rule for block (%d,%d)", inBlock, inBlock, br, bc)
			}

			dstBaseR := br * outBlock
			dstBaseC := bc * outBlock
			for r := 0; r < outBlock; r++ {
				copy(
					next[(dstBaseR+r)*nextSize+dstBaseC:(dstBaseR+r)*nextSize+dstBaseC+outBlock],
					replacement[r*outBlock:(r+1)*outBlock],
				)
			}
		}
	}

	return day21Grid{size: nextSize, cells: next}, nil
}
