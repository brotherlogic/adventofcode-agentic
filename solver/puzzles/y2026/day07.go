package y2026

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 7, 1, solveDay07Part1)
}

type day07RuleKind uint8

const (
	day07At day07RuleKind = iota
	day07Offset
	day07Between
)

type day07Rule struct {
	kind   day07RuleKind
	line   int
	target string
	ref1   string
	ref2   string
	x      *big.Int
	y      *big.Int
}

type day07Point struct {
	x *big.Rat
	y *big.Rat
}

const day07MaxRREFVars = 500

func isDay07LocationName(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 'A' || s[i] > 'Z' {
			return false
		}
	}
	return true
}

func parseDay07SignedBigInt(s string) (*big.Int, bool) {
	if len(s) == 0 {
		return nil, false
	}
	digits := s
	if digits[0] == '+' || digits[0] == '-' {
		digits = digits[1:]
	}
	if len(digits) == 0 {
		return nil, false
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return nil, false
		}
	}
	val, ok := new(big.Int).SetString(s, 10)
	return val, ok
}

func parseDay07Coords(s string) (*big.Int, *big.Int, bool) {
	comma := strings.IndexByte(s, ',')
	if comma < 0 {
		return nil, nil, false
	}
	rest := s[comma+1:]
	if strings.IndexByte(rest, ',') >= 0 {
		return nil, nil, false
	}
	x, okX := parseDay07SignedBigInt(s[:comma])
	if !okX {
		return nil, nil, false
	}
	y, okY := parseDay07SignedBigInt(rest)
	if !okY {
		return nil, nil, false
	}
	return x, y, true
}

func parseDay07Rules(ctx context.Context, input string) ([]day07Rule, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	rules := make([]day07Rule, 0, len(lines))
	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		fields := strings.Fields(trimmed)
		if len(fields) < 4 || fields[1] != "is" || !isDay07LocationName(fields[0]) {
			return nil, fmt.Errorf("y2026 day07: line %d: invalid instruction %q", i+1, trimmed)
		}

		switch len(fields) {
		case 4:
			if fields[2] != "at" {
				return nil, fmt.Errorf("y2026 day07: line %d: invalid instruction %q", i+1, trimmed)
			}
			x, y, ok := parseDay07Coords(fields[3])
			if !ok {
				return nil, fmt.Errorf("y2026 day07: line %d: invalid coordinates %q", i+1, fields[3])
			}
			rules = append(rules, day07Rule{
				kind:   day07At,
				line:   i + 1,
				target: fields[0],
				x:      x,
				y:      y,
			})
		case 5:
			if fields[3] != "from" || !isDay07LocationName(fields[4]) {
				return nil, fmt.Errorf("y2026 day07: line %d: invalid instruction %q", i+1, trimmed)
			}
			dx, dy, ok := parseDay07Coords(fields[2])
			if !ok {
				return nil, fmt.Errorf("y2026 day07: line %d: invalid offset %q", i+1, fields[2])
			}
			rules = append(rules, day07Rule{
				kind:   day07Offset,
				line:   i + 1,
				target: fields[0],
				ref1:   fields[4],
				x:      dx,
				y:      dy,
			})
		case 6:
			if fields[2] != "between" || fields[4] != "and" ||
				!isDay07LocationName(fields[3]) || !isDay07LocationName(fields[5]) {
				return nil, fmt.Errorf("y2026 day07: line %d: invalid instruction %q", i+1, trimmed)
			}
			rules = append(rules, day07Rule{
				kind:   day07Between,
				line:   i + 1,
				target: fields[0],
				ref1:   fields[3],
				ref2:   fields[5],
			})
		default:
			return nil, fmt.Errorf("y2026 day07: line %d: invalid instruction %q", i+1, trimmed)
		}
	}

	if len(rules) == 0 {
		return nil, fmt.Errorf("y2026 day07: empty input")
	}

	return rules, nil
}

func day07RuleVars(r day07Rule) []string {
	switch r.kind {
	case day07At:
		return []string{r.target}
	case day07Offset:
		if r.ref1 == r.target {
			return []string{r.target}
		}
		return []string{r.target, r.ref1}
	case day07Between:
		vars := []string{r.target}
		if r.ref1 != r.target {
			vars = append(vars, r.ref1)
		}
		if r.ref2 != r.target && r.ref2 != r.ref1 {
			vars = append(vars, r.ref2)
		}
		return vars
	default:
		return nil
	}
}

func collectDay07ShovelComponent(ctx context.Context, rules []day07Rule) ([]day07Rule, error) {
	adj := make(map[string][]int)
	hasShovel := false
	for idx, r := range rules {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for _, v := range day07RuleVars(r) {
			adj[v] = append(adj[v], idx)
			if v == "SHOVEL" {
				hasShovel = true
			}
		}
	}
	if !hasShovel {
		return nil, fmt.Errorf("y2026 day07: SHOVEL not mentioned in input")
	}

	visitedVars := map[string]bool{"SHOVEL": true}
	visitedRules := make([]bool, len(rules))
	queue := []string{"SHOVEL"}
	var comp []day07Rule

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		name := queue[head]
		for _, rIdx := range adj[name] {
			if visitedRules[rIdx] {
				continue
			}
			visitedRules[rIdx] = true
			r := rules[rIdx]
			comp = append(comp, r)
			for _, v := range day07RuleVars(r) {
				if !visitedVars[v] {
					visitedVars[v] = true
					queue = append(queue, v)
				}
			}
		}
	}

	return comp, nil
}

func propagateDay07(ctx context.Context, comp []day07Rule) (map[string]day07Point, error) {
	adj := make(map[string][]int)
	for idx, r := range comp {
		for _, v := range day07RuleVars(r) {
			adj[v] = append(adj[v], idx)
		}
	}

	known := make(map[string]day07Point)
	queue := make([]string, 0)

	assign := func(name string, x, y *big.Rat, line int) error {
		if existing, ok := known[name]; ok {
			if existing.x.Cmp(x) != 0 || existing.y.Cmp(y) != 0 {
				return fmt.Errorf("y2026 day07: line %d: conflicting coordinates for %s", line, name)
			}
			return nil
		}
		known[name] = day07Point{
			x: new(big.Rat).Set(x),
			y: new(big.Rat).Set(y),
		}
		queue = append(queue, name)
		return nil
	}

	for _, r := range comp {
		switch r.kind {
		case day07At:
			x := new(big.Rat).SetInt(r.x)
			y := new(big.Rat).SetInt(r.y)
			if err := assign(r.target, x, y, r.line); err != nil {
				return nil, err
			}
		case day07Offset:
			if r.target == r.ref1 && (r.x.Sign() != 0 || r.y.Sign() != 0) {
				return nil, fmt.Errorf("y2026 day07: line %d: inconsistent self-offset for %s", r.line, r.target)
			}
		}
	}

	half := big.NewRat(1, 2)
	two := big.NewRat(2, 1)
	steps := 0

	for head := 0; head < len(queue); head++ {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		steps++

		name := queue[head]
		for _, rIdx := range adj[name] {
			r := comp[rIdx]
			switch r.kind {
			case day07At:
				// Already validated during seeding.
			case day07Offset:
				if r.target == r.ref1 {
					continue
				}
				dx := new(big.Rat).SetInt(r.x)
				dy := new(big.Rat).SetInt(r.y)
				if refPt, ok := known[r.ref1]; ok {
					nx := new(big.Rat).Add(refPt.x, dx)
					ny := new(big.Rat).Add(refPt.y, dy)
					if err := assign(r.target, nx, ny, r.line); err != nil {
						return nil, err
					}
				}
				if targetPt, ok := known[r.target]; ok {
					nx := new(big.Rat).Sub(targetPt.x, dx)
					ny := new(big.Rat).Sub(targetPt.y, dy)
					if err := assign(r.ref1, nx, ny, r.line); err != nil {
						return nil, err
					}
				}
			case day07Between:
				if r.target == r.ref1 && r.target == r.ref2 {
					continue
				}
				if r.target == r.ref1 || r.target == r.ref2 || r.ref1 == r.ref2 {
					a, b := r.target, r.ref1
					if a == b {
						b = r.ref2
					}
					if ptA, ok := known[a]; ok {
						if err := assign(b, ptA.x, ptA.y, r.line); err != nil {
							return nil, err
						}
					}
					if ptB, ok := known[b]; ok {
						if err := assign(a, ptB.x, ptB.y, r.line); err != nil {
							return nil, err
						}
					}
					continue
				}
				p1, ok1 := known[r.ref1]
				p2, ok2 := known[r.ref2]
				pt, okt := known[r.target]
				if ok1 && ok2 {
					mx := new(big.Rat).Add(p1.x, p2.x)
					mx.Mul(mx, half)
					my := new(big.Rat).Add(p1.y, p2.y)
					my.Mul(my, half)
					if err := assign(r.target, mx, my, r.line); err != nil {
						return nil, err
					}
				}
				if okt && ok1 {
					rx := new(big.Rat).Mul(two, pt.x)
					rx.Sub(rx, p1.x)
					ry := new(big.Rat).Mul(two, pt.y)
					ry.Sub(ry, p1.y)
					if err := assign(r.ref2, rx, ry, r.line); err != nil {
						return nil, err
					}
				}
				if okt && ok2 {
					rx := new(big.Rat).Mul(two, pt.x)
					rx.Sub(rx, p2.x)
					ry := new(big.Rat).Mul(two, pt.y)
					ry.Sub(ry, p2.y)
					if err := assign(r.ref1, rx, ry, r.line); err != nil {
						return nil, err
					}
				}
			}
		}
	}

	return known, nil
}

type day07LinEq struct {
	coeffs map[string]int64
	rhsX   *big.Rat
	rhsY   *big.Rat
}

func solveDay07WithRREF(ctx context.Context, comp []day07Rule, known map[string]day07Point) (day07Point, error) {
	eqs := make([]day07LinEq, 0, len(comp))
	for _, r := range comp {
		coeffs := make(map[string]int64, 3)
		rhsX := new(big.Rat)
		rhsY := new(big.Rat)

		switch r.kind {
		case day07At:
			coeffs[r.target] += 1
			rhsX.SetInt(r.x)
			rhsY.SetInt(r.y)
		case day07Offset:
			coeffs[r.target] += 1
			coeffs[r.ref1] -= 1
			rhsX.SetInt(r.x)
			rhsY.SetInt(r.y)
		case day07Between:
			coeffs[r.target] += 2
			coeffs[r.ref1] -= 1
			coeffs[r.ref2] -= 1
		}

		for name, c := range coeffs {
			if c == 0 {
				delete(coeffs, name)
				continue
			}
			if pt, ok := known[name]; ok {
				cRat := big.NewRat(c, 1)
				rhsX.Sub(rhsX, new(big.Rat).Mul(cRat, pt.x))
				rhsY.Sub(rhsY, new(big.Rat).Mul(cRat, pt.y))
				delete(coeffs, name)
			}
		}

		if len(coeffs) == 0 {
			if rhsX.Sign() != 0 || rhsY.Sign() != 0 {
				return day07Point{}, fmt.Errorf("y2026 day07: line %d: inconsistent constraint", r.line)
			}
			continue
		}
		eqs = append(eqs, day07LinEq{coeffs: coeffs, rhsX: rhsX, rhsY: rhsY})
	}

	// Find the residual connected component containing SHOVEL.
	adj := make(map[string][]int)
	for idx, eq := range eqs {
		for name := range eq.coeffs {
			adj[name] = append(adj[name], idx)
		}
	}
	if len(adj["SHOVEL"]) == 0 {
		return day07Point{}, fmt.Errorf("y2026 day07: SHOVEL coordinates are underdetermined")
	}

	varIdx := map[string]int{"SHOVEL": 0}
	varQueue := []string{"SHOVEL"}
	visitedEqs := make([]bool, len(eqs))
	var activeEqs []day07LinEq

	for head := 0; head < len(varQueue); head++ {
		if err := ctx.Err(); err != nil {
			return day07Point{}, err
		}
		name := varQueue[head]
		for _, eqIdx := range adj[name] {
			if visitedEqs[eqIdx] {
				continue
			}
			visitedEqs[eqIdx] = true
			eq := eqs[eqIdx]
			activeEqs = append(activeEqs, eq)
			for v := range eq.coeffs {
				if _, ok := varIdx[v]; !ok {
					if len(varIdx) >= day07MaxRREFVars {
						return day07Point{}, fmt.Errorf("y2026 day07: residual linear system exceeds %d variables", day07MaxRREFVars)
					}
					varIdx[v] = len(varIdx)
					varQueue = append(varQueue, v)
				}
			}
		}
	}

	m := len(varIdx)
	cols := m + 2
	mat := make([][]*big.Rat, len(activeEqs))
	for i, eq := range activeEqs {
		row := make([]*big.Rat, cols)
		for c := 0; c < cols; c++ {
			row[c] = new(big.Rat)
		}
		for name, coeff := range eq.coeffs {
			row[varIdx[name]].SetInt64(coeff)
		}
		row[m].Set(eq.rhsX)
		row[m+1].Set(eq.rhsY)
		mat[i] = row
	}

	// Gauss-Jordan elimination to RREF.
	pivotRow := 0
	for col := 0; col < m && pivotRow < len(mat); col++ {
		if err := ctx.Err(); err != nil {
			return day07Point{}, err
		}
		sel := -1
		for r := pivotRow; r < len(mat); r++ {
			if mat[r][col].Sign() != 0 {
				sel = r
				break
			}
		}
		if sel < 0 {
			continue
		}
		mat[pivotRow], mat[sel] = mat[sel], mat[pivotRow]

		inv := new(big.Rat).Inv(mat[pivotRow][col])
		for c := col; c < cols; c++ {
			mat[pivotRow][c].Mul(mat[pivotRow][c], inv)
		}

		for r := 0; r < len(mat); r++ {
			if r == pivotRow || mat[r][col].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Set(mat[r][col])
			for c := col; c < cols; c++ {
				if mat[pivotRow][c].Sign() == 0 {
					continue
				}
				prod := new(big.Rat).Mul(factor, mat[pivotRow][c])
				mat[r][c].Sub(mat[r][c], prod)
			}
		}
		pivotRow++
	}

	for r := pivotRow; r < len(mat); r++ {
		if mat[r][m].Sign() != 0 || mat[r][m+1].Sign() != 0 {
			return day07Point{}, fmt.Errorf("y2026 day07: inconsistent linear system")
		}
	}

	one := big.NewRat(1, 1)
	if len(mat) == 0 || mat[0][0].Cmp(one) != 0 {
		return day07Point{}, fmt.Errorf("y2026 day07: SHOVEL coordinates are underdetermined")
	}
	for c := 1; c < m; c++ {
		if mat[0][c].Sign() != 0 {
			return day07Point{}, fmt.Errorf("y2026 day07: SHOVEL coordinates are underdetermined")
		}
	}

	return day07Point{
		x: new(big.Rat).Set(mat[0][m]),
		y: new(big.Rat).Set(mat[0][m+1]),
	}, nil
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	rules, err := parseDay07Rules(ctx, input)
	if err != nil {
		return "", err
	}

	comp, err := collectDay07ShovelComponent(ctx, rules)
	if err != nil {
		return "", err
	}

	known, err := propagateDay07(ctx, comp)
	if err != nil {
		return "", err
	}

	pt, ok := known["SHOVEL"]
	if !ok {
		pt, err = solveDay07WithRREF(ctx, comp, known)
		if err != nil {
			return "", err
		}
	}

	if !pt.x.IsInt() || !pt.y.IsInt() {
		return "", fmt.Errorf("y2026 day07: SHOVEL has non-integer coordinates (%s, %s)", pt.x.RatString(), pt.y.RatString())
	}

	return fmt.Sprintf("%s,%s", pt.x.Num().String(), pt.y.Num().String()), nil
}
