package y2021

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 18, 1, solveDay18Part1)
	registry.Register(2021, 18, 2, solveDay18Part2)
}

// day18Atom represents a regular number leaf in a snailfish number along with its pair nesting depth.
type day18Atom struct {
	val   int64
	depth int
}

type day18Parser struct {
	s     string
	pos   int
	atoms []day18Atom
}

func (p *day18Parser) parsePair(depth int) error {
	if p.pos >= len(p.s) || p.s[p.pos] != '[' {
		return fmt.Errorf("y2021 day18: expected '[' at index %d", p.pos)
	}
	p.pos++

	if err := p.parseElem(depth + 1); err != nil {
		return err
	}

	if p.pos >= len(p.s) || p.s[p.pos] != ',' {
		return fmt.Errorf("y2021 day18: expected ',' at index %d", p.pos)
	}
	p.pos++

	if err := p.parseElem(depth + 1); err != nil {
		return err
	}

	if p.pos >= len(p.s) || p.s[p.pos] != ']' {
		return fmt.Errorf("y2021 day18: expected ']' at index %d", p.pos)
	}
	p.pos++
	return nil
}

func (p *day18Parser) parseElem(depth int) error {
	if p.pos >= len(p.s) {
		return fmt.Errorf("y2021 day18: unexpected end of input at index %d", p.pos)
	}
	if p.s[p.pos] == '[' {
		return p.parsePair(depth)
	}

	start := p.pos
	for p.pos < len(p.s) && p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
		p.pos++
	}
	if p.pos == start {
		return fmt.Errorf("y2021 day18: expected integer or '[' at index %d", p.pos)
	}

	val, err := strconv.ParseInt(p.s[start:p.pos], 10, 64)
	if err != nil {
		return fmt.Errorf("y2021 day18: invalid integer %q: %w", p.s[start:p.pos], err)
	}
	p.atoms = append(p.atoms, day18Atom{val: val, depth: depth})
	return nil
}

func parseDay18Number(line string) ([]day18Atom, error) {
	if line == "" {
		return nil, fmt.Errorf("y2021 day18: empty snailfish number")
	}

	p := day18Parser{s: line}
	if err := p.parsePair(0); err != nil {
		return nil, err
	}
	if p.pos != len(p.s) {
		return nil, fmt.Errorf("y2021 day18: unexpected trailing character at index %d", p.pos)
	}
	return p.atoms, nil
}

func parseDay18Homework(ctx context.Context, input string) ([][]day18Atom, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	nums := make([][]day18Atom, 0, len(lines))
	for i, raw := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		atoms, err := parseDay18Number(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		nums = append(nums, atoms)
	}

	if len(nums) == 0 {
		return nil, fmt.Errorf("y2021 day18: empty input")
	}
	return nums, nil
}

func day18ExplodeOnce(atoms []day18Atom) ([]day18Atom, bool) {
	for i := 0; i < len(atoms)-1; i++ {
		if atoms[i].depth >= 5 && atoms[i+1].depth == atoms[i].depth {
			if i > 0 {
				atoms[i-1].val += atoms[i].val
			}
			if i+2 < len(atoms) {
				atoms[i+2].val += atoms[i+1].val
			}
			atoms[i] = day18Atom{val: 0, depth: atoms[i].depth - 1}
			atoms = slices.Delete(atoms, i+1, i+2)
			return atoms, true
		}
	}
	return atoms, false
}

func day18SplitOnce(atoms []day18Atom) ([]day18Atom, bool) {
	for i := 0; i < len(atoms); i++ {
		if atoms[i].val >= 10 {
			left := atoms[i].val / 2
			right := (atoms[i].val + 1) / 2
			d := atoms[i].depth + 1
			atoms[i] = day18Atom{val: left, depth: d}
			atoms = slices.Insert(atoms, i+1, day18Atom{val: right, depth: d})
			return atoms, true
		}
	}
	return atoms, false
}

func day18Reduce(ctx context.Context, atoms []day18Atom) ([]day18Atom, error) {
	cur := slices.Clone(atoms)
	for step := 0; ; step++ {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		if next, ok := day18ExplodeOnce(cur); ok {
			cur = next
			continue
		}
		if next, ok := day18SplitOnce(cur); ok {
			cur = next
			continue
		}
		return cur, nil
	}
}

func day18Add(ctx context.Context, a, b []day18Atom) ([]day18Atom, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	combined := make([]day18Atom, 0, len(a)+len(b))
	for _, atom := range a {
		combined = append(combined, day18Atom{val: atom.val, depth: atom.depth + 1})
	}
	for _, atom := range b {
		combined = append(combined, day18Atom{val: atom.val, depth: atom.depth + 1})
	}
	return day18Reduce(ctx, combined)
}

func day18Sum(ctx context.Context, nums [][]day18Atom) ([]day18Atom, error) {
	if len(nums) == 0 {
		return nil, fmt.Errorf("y2021 day18: empty snailfish list")
	}

	acc, err := day18Reduce(ctx, nums[0])
	if err != nil {
		return nil, err
	}
	for _, num := range nums[1:] {
		acc, err = day18Add(ctx, acc, num)
		if err != nil {
			return nil, err
		}
	}
	return acc, nil
}

func day18Fold[T any](atoms []day18Atom, leaf func(int64) T, combine func(left, right T) T) (T, error) {
	var zero T
	if len(atoms) == 0 {
		return zero, fmt.Errorf("y2021 day18: empty atom sequence")
	}

	type stackItem struct {
		depth int
		node  T
	}
	stack := make([]stackItem, 0, len(atoms))
	for _, a := range atoms {
		cur := stackItem{depth: a.depth, node: leaf(a.val)}
		for len(stack) > 0 && stack[len(stack)-1].depth == cur.depth {
			if cur.depth <= 0 {
				return zero, fmt.Errorf("y2021 day18: invalid atom depth %d", cur.depth)
			}
			left := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			cur = stackItem{depth: cur.depth - 1, node: combine(left.node, cur.node)}
		}
		stack = append(stack, cur)
	}

	if len(stack) != 1 || stack[0].depth != 0 {
		return zero, fmt.Errorf("y2021 day18: malformed snailfish atom sequence")
	}
	return stack[0].node, nil
}

func day18Magnitude(atoms []day18Atom) (int64, error) {
	return day18Fold(
		atoms,
		func(v int64) int64 { return v },
		func(left, right int64) int64 { return 3*left + 2*right },
	)
}

func day18Format(atoms []day18Atom) (string, error) {
	return day18Fold(
		atoms,
		func(v int64) string { return strconv.FormatInt(v, 10) },
		func(left, right string) string { return "[" + left + "," + right + "]" },
	)
}

func solveDay18Part1(ctx context.Context, input string) (string, error) {
	nums, err := parseDay18Homework(ctx, input)
	if err != nil {
		return "", err
	}
	sum, err := day18Sum(ctx, nums)
	if err != nil {
		return "", err
	}
	mag, err := day18Magnitude(sum)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(mag, 10), nil
}

func solveDay18Part2(ctx context.Context, input string) (string, error) {
	nums, err := parseDay18Homework(ctx, input)
	if err != nil {
		return "", err
	}
	if len(nums) < 2 {
		return "", fmt.Errorf("y2021 day18: part 2 requires at least 2 snailfish numbers, got %d", len(nums))
	}

	var maxMag int64
	haveMax := false
	for i := range nums {
		for j := range nums {
			if i == j {
				continue
			}
			sum, err := day18Add(ctx, nums[i], nums[j])
			if err != nil {
				return "", err
			}
			mag, err := day18Magnitude(sum)
			if err != nil {
				return "", err
			}
			if !haveMax || mag > maxMag {
				maxMag = mag
				haveMax = true
			}
		}
	}
	return strconv.FormatInt(maxMag, 10), nil
}
