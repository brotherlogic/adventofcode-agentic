package y2017

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day21Part1Iterations = 5
	day21InitialPattern  = ".#./..#/###"
)

func init() {
	registry.Register(2017, 21, 1, solveDay21Part1)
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

func solveDay21Iterations(ctx context.Context, input string, iterations int) (string, error) {
	grid, err := solveDay21Grid(ctx, input, iterations)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(grid.countOn()), nil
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
