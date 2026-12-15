package y2026

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"sort"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 7, 1, solveDay07Part1)
	registry.Register(2026, 7, 2, solveDay07Part2)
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

type day07RatRow struct {
	coeffs map[string]*big.Rat
	rhsX   *big.Rat
	rhsY   *big.Rat
	active bool
}

type day07PeeledEntry struct {
	rowIdx  int
	varName string
}

func cloneDay07Rat(r *big.Rat) *big.Rat {
	return new(big.Rat).Set(r)
}

func solveDay07ResidualComponent(ctx context.Context, resEqs []day07LinEq) (map[string]day07Point, error) {
	rows := make([]day07RatRow, len(resEqs))
	colRows := make(map[string]map[int]struct{})

	for idx, eq := range resEqs {
		cMap := make(map[string]*big.Rat, len(eq.coeffs))
		for name, c := range eq.coeffs {
			if c == 0 {
				continue
			}
			cMap[name] = big.NewRat(c, 1)
			if colRows[name] == nil {
				colRows[name] = make(map[int]struct{})
			}
			colRows[name][idx] = struct{}{}
		}
		rows[idx] = day07RatRow{
			coeffs: cMap,
			rhsX:   cloneDay07Rat(eq.rhsX),
			rhsY:   cloneDay07Rat(eq.rhsY),
			active: true,
		}
	}

	solved := make(map[string]day07Point)
	var peelStack []day07PeeledEntry

	rowQueue := make([]int, 0, len(rows))
	inRowQ := make([]bool, len(rows))
	pushRow := func(rIdx int) {
		if rows[rIdx].active && !inRowQ[rIdx] && len(rows[rIdx].coeffs) <= 1 {
			inRowQ[rIdx] = true
			rowQueue = append(rowQueue, rIdx)
		}
	}
	for i := range rows {
		pushRow(i)
	}

	deg1Queue := make([]string, 0)
	inDeg1Q := make(map[string]bool)
	pushDeg1 := func(name string) {
		if len(colRows[name]) == 1 && !inDeg1Q[name] {
			inDeg1Q[name] = true
			deg1Queue = append(deg1Queue, name)
		}
	}
	var allVarNames []string
	for name := range colRows {
		allVarNames = append(allVarNames, name)
	}
	sort.Strings(allVarNames)
	for _, name := range allVarNames {
		pushDeg1(name)
	}

	deactivateRow := func(rIdx int) {
		if !rows[rIdx].active {
			return
		}
		rows[rIdx].active = false
		for name := range rows[rIdx].coeffs {
			if cr := colRows[name]; cr != nil {
				delete(cr, rIdx)
				if len(cr) == 1 {
					pushDeg1(name)
				}
			}
		}
	}

	assignSolved := func(name string, px, py *big.Rat) error {
		if existing, ok := solved[name]; ok {
			if existing.x.Cmp(px) != 0 || existing.y.Cmp(py) != 0 {
				return fmt.Errorf("y2026 day07: inconsistent residual system for %s", name)
			}
			return nil
		}
		solved[name] = day07Point{x: cloneDay07Rat(px), y: cloneDay07Rat(py)}
		return nil
	}

	// Phase 1: unit propagation and degree-1 variable peeling.
	rowHead, degHead := 0, 0
	steps := 0
	for rowHead < len(rowQueue) || degHead < len(deg1Queue) {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		steps++

		if rowHead < len(rowQueue) {
			rIdx := rowQueue[rowHead]
			rowHead++
			inRowQ[rIdx] = false
			if !rows[rIdx].active {
				continue
			}
			r := &rows[rIdx]
			if len(r.coeffs) == 0 {
				if r.rhsX.Sign() != 0 || r.rhsY.Sign() != 0 {
					return nil, fmt.Errorf("y2026 day07: inconsistent residual linear system")
				}
				deactivateRow(rIdx)
				continue
			}
			if len(r.coeffs) > 1 {
				continue
			}

			var vName string
			var vCoeff *big.Rat
			for k, v := range r.coeffs {
				vName = k
				vCoeff = v
			}
			inv := new(big.Rat).Inv(vCoeff)
			px := new(big.Rat).Mul(r.rhsX, inv)
			py := new(big.Rat).Mul(r.rhsY, inv)
			if err := assignSolved(vName, px, py); err != nil {
				return nil, err
			}
			deactivateRow(rIdx)

			// Substitute vName out of all other active rows.
			cr := colRows[vName]
			if len(cr) > 0 {
				affected := make([]int, 0, len(cr))
				for otherIdx := range cr {
					affected = append(affected, otherIdx)
				}
				sort.Ints(affected)
				for _, otherIdx := range affected {
					if !rows[otherIdx].active {
						continue
					}
					c := rows[otherIdx].coeffs[vName]
					rows[otherIdx].rhsX.Sub(rows[otherIdx].rhsX, new(big.Rat).Mul(c, px))
					rows[otherIdx].rhsY.Sub(rows[otherIdx].rhsY, new(big.Rat).Mul(c, py))
					delete(rows[otherIdx].coeffs, vName)
					delete(colRows[vName], otherIdx)
					pushRow(otherIdx)
				}
			}
			continue
		}

		vName := deg1Queue[degHead]
		degHead++
		inDeg1Q[vName] = false
		cr := colRows[vName]
		if len(cr) != 1 {
			continue
		}
		var onlyRow int
		for rIdx := range cr {
			onlyRow = rIdx
		}
		if !rows[onlyRow].active {
			continue
		}
		if len(rows[onlyRow].coeffs) <= 1 {
			pushRow(onlyRow)
			continue
		}
		peelStack = append(peelStack, day07PeeledEntry{rowIdx: onlyRow, varName: vName})
		deactivateRow(onlyRow)
	}

	// Phase 2: sparse Gauss-Jordan elimination to full RREF on remaining core.
	var coreVars []string
	for _, name := range allVarNames {
		if len(colRows[name]) > 0 {
			coreVars = append(coreVars, name)
		}
	}

	pivotedRow := make([]bool, len(rows))
	var pivotedOrder []int
	var pivotedVarOrder []string

	for step := 0; ; step++ {
		if step&63 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		bestRow := -1
		bestVar := ""
		bestScore := int64(math.MaxInt64)

		for _, v := range coreVars {
			cr := colRows[v]
			cLen := int64(len(cr))
			if cLen == 0 {
				continue
			}
			for rIdx := range cr {
				if !rows[rIdx].active || pivotedRow[rIdx] {
					continue
				}
				rLen := int64(len(rows[rIdx].coeffs))
				score := (rLen - 1) * (cLen - 1)
				if bestRow < 0 || score < bestScore || (score == bestScore && (v < bestVar || (v == bestVar && rIdx < bestRow))) {
					bestScore = score
					bestRow = rIdx
					bestVar = v
				}
			}
			if bestScore == 0 {
				break
			}
		}

		if bestRow < 0 {
			break
		}

		pivotedRow[bestRow] = true
		pivotedOrder = append(pivotedOrder, bestRow)
		pivotedVarOrder = append(pivotedVarOrder, bestVar)

		pRow := &rows[bestRow]
		pivCoeff := pRow.coeffs[bestVar]
		if pivCoeff.Cmp(big.NewRat(1, 1)) != 0 {
			inv := new(big.Rat).Inv(pivCoeff)
			for _, c := range pRow.coeffs {
				c.Mul(c, inv)
			}
			pRow.rhsX.Mul(pRow.rhsX, inv)
			pRow.rhsY.Mul(pRow.rhsY, inv)
		}

		// Eliminate bestVar from every other active row (including previously pivoted rows).
		cr := colRows[bestVar]
		targets := make([]int, 0, len(cr))
		for rIdx := range cr {
			if rIdx != bestRow && rows[rIdx].active {
				targets = append(targets, rIdx)
			}
		}
		sort.Ints(targets)

		pKeys := make([]string, 0, len(pRow.coeffs))
		for u := range pRow.coeffs {
			if u != bestVar {
				pKeys = append(pKeys, u)
			}
		}

		for _, tIdx := range targets {
			tRow := &rows[tIdx]
			factor := cloneDay07Rat(tRow.coeffs[bestVar])
			delete(tRow.coeffs, bestVar)
			delete(colRows[bestVar], tIdx)

			tRow.rhsX.Sub(tRow.rhsX, new(big.Rat).Mul(factor, pRow.rhsX))
			tRow.rhsY.Sub(tRow.rhsY, new(big.Rat).Mul(factor, pRow.rhsY))

			for _, u := range pKeys {
				pCoeff := pRow.coeffs[u]
				delta := new(big.Rat).Mul(factor, pCoeff)
				cur, exists := tRow.coeffs[u]
				if !exists {
					neg := new(big.Rat).Neg(delta)
					tRow.coeffs[u] = neg
					if colRows[u] == nil {
						colRows[u] = make(map[int]struct{})
					}
					colRows[u][tIdx] = struct{}{}
				} else {
					cur.Sub(cur, delta)
					if cur.Sign() == 0 {
						delete(tRow.coeffs, u)
						delete(colRows[u], tIdx)
					}
				}
			}
		}
	}

	for rIdx := range rows {
		if rows[rIdx].active && !pivotedRow[rIdx] {
			if rows[rIdx].rhsX.Sign() != 0 || rows[rIdx].rhsY.Sign() != 0 {
				return nil, fmt.Errorf("y2026 day07: inconsistent residual linear system")
			}
		}
	}

	for i, rIdx := range pivotedOrder {
		if len(rows[rIdx].coeffs) == 1 {
			v := pivotedVarOrder[i]
			if err := assignSolved(v, rows[rIdx].rhsX, rows[rIdx].rhsY); err != nil {
				return nil, err
			}
		}
	}

	// Phase 3: unwind peeled degree-1 variables in reverse order.
	for i := len(peelStack) - 1; i >= 0; i-- {
		entry := peelStack[i]
		r := &rows[entry.rowIdx]
		rhsX := cloneDay07Rat(r.rhsX)
		rhsY := cloneDay07Rat(r.rhsY)
		canSolve := true
		for u, c := range r.coeffs {
			if u == entry.varName {
				continue
			}
			pt, ok := solved[u]
			if !ok {
				canSolve = false
				break
			}
			rhsX.Sub(rhsX, new(big.Rat).Mul(c, pt.x))
			rhsY.Sub(rhsY, new(big.Rat).Mul(c, pt.y))
		}
		if canSolve {
			inv := new(big.Rat).Inv(r.coeffs[entry.varName])
			px := new(big.Rat).Mul(rhsX, inv)
			py := new(big.Rat).Mul(rhsY, inv)
			if err := assignSolved(entry.varName, px, py); err != nil {
				return nil, err
			}
		}
	}

	return solved, nil
}

func solveAllDay07Locations(ctx context.Context, rules []day07Rule) (map[string]day07Point, map[string]bool, error) {
	adj := make(map[string][]int)
	targets := make(map[string]bool)
	referenced := make(map[string]bool)

	for idx, r := range rules {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}
		targets[r.target] = true
		if r.ref1 != "" && r.ref1 != r.target {
			referenced[r.ref1] = true
		}
		if r.ref2 != "" && r.ref2 != r.target {
			referenced[r.ref2] = true
		}
		for _, v := range day07RuleVars(r) {
			adj[v] = append(adj[v], idx)
		}
	}

	sinks := make(map[string]bool)
	for name := range targets {
		if !referenced[name] {
			sinks[name] = true
		}
	}

	var varNames []string
	for name := range adj {
		varNames = append(varNames, name)
	}
	sort.Strings(varNames)

	visitedVars := make(map[string]bool, len(varNames))
	visitedRules := make([]bool, len(rules))
	allKnown := make(map[string]day07Point)

	for _, start := range varNames {
		if visitedVars[start] {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}

		visitedVars[start] = true
		queue := []string{start}
		var compRules []day07Rule

		for head := 0; head < len(queue); head++ {
			name := queue[head]
			for _, rIdx := range adj[name] {
				if visitedRules[rIdx] {
					continue
				}
				visitedRules[rIdx] = true
				r := rules[rIdx]
				compRules = append(compRules, r)
				for _, v := range day07RuleVars(r) {
					if !visitedVars[v] {
						visitedVars[v] = true
						queue = append(queue, v)
					}
				}
			}
		}

		compKnown, err := propagateDay07(ctx, compRules)
		if err != nil {
			if ctx.Err() != nil {
				return nil, nil, err
			}
			// Discard unrelated inconsistent component.
			continue
		}

		eqs := make([]day07LinEq, 0, len(compRules))
		compInconsistent := false
		for _, r := range compRules {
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
				if pt, ok := compKnown[name]; ok {
					cRat := big.NewRat(c, 1)
					rhsX.Sub(rhsX, new(big.Rat).Mul(cRat, pt.x))
					rhsY.Sub(rhsY, new(big.Rat).Mul(cRat, pt.y))
					delete(coeffs, name)
				}
			}

			if len(coeffs) == 0 {
				if rhsX.Sign() != 0 || rhsY.Sign() != 0 {
					compInconsistent = true
					break
				}
				continue
			}
			eqs = append(eqs, day07LinEq{coeffs: coeffs, rhsX: rhsX, rhsY: rhsY})
		}
		if compInconsistent {
			continue
		}

		compSolved := make(map[string]day07Point)
		if len(eqs) > 0 {
			resAdj := make(map[string][]int)
			for idx, eq := range eqs {
				for name := range eq.coeffs {
					resAdj[name] = append(resAdj[name], idx)
				}
			}
			resVars := make([]string, 0, len(resAdj))
			for name := range resAdj {
				resVars = append(resVars, name)
			}
			sort.Strings(resVars)

			resVisitedVars := make(map[string]bool, len(resVars))
			resVisitedEqs := make([]bool, len(eqs))

			for _, rStart := range resVars {
				if resVisitedVars[rStart] {
					continue
				}
				resVisitedVars[rStart] = true
				rq := []string{rStart}
				var resCompEqs []day07LinEq
				hasAnchor := false

				for head := 0; head < len(rq); head++ {
					name := rq[head]
					for _, eqIdx := range resAdj[name] {
						if resVisitedEqs[eqIdx] {
							continue
						}
						resVisitedEqs[eqIdx] = true
						eq := eqs[eqIdx]
						resCompEqs = append(resCompEqs, eq)
						var coeffSum int64
						for v, c := range eq.coeffs {
							coeffSum += c
							if !resVisitedVars[v] {
								resVisitedVars[v] = true
								rq = append(rq, v)
							}
						}
						if coeffSum != 0 {
							hasAnchor = true
						}
					}
				}

				if !hasAnchor {
					// Translation-invariant residual component; no variable is uniquely anchored.
					continue
				}

				solved, err := solveDay07ResidualComponent(ctx, resCompEqs)
				if err != nil {
					if ctx.Err() != nil {
						return nil, nil, err
					}
					compInconsistent = true
					break
				}
				for k, pt := range solved {
					compSolved[k] = pt
				}
			}
		}

		if compInconsistent {
			continue
		}

		for k, pt := range compKnown {
			allKnown[k] = pt
		}
		for k, pt := range compSolved {
			allKnown[k] = pt
		}
	}

	return allKnown, sinks, nil
}

type day07IntPoint struct {
	x *big.Int
	y *big.Int
}

type day07ShiftedPt struct {
	id int
	sx int64
	sy int64
	bx *big.Int
	by *big.Int
}

type day07Slope struct {
	a int64
	b int64
}

type day07ExactLine struct {
	a        int64
	b        int64
	cNum     *big.Int // c = cNum / cDen (cDen is 1 or 2)
	cDen     int64
	pts      []int
	tMin     *big.Int
	tMax     *big.Int
	span     *big.Int
	isBand   bool
	bandHalf *big.Int // non-nil only if needed; cNum/cDen is exact center
}

type day07ApproxLine struct {
	// Line equation: a*x + b*y = c (normalized a*a + b*b == 1, b < 0 for pos slope, b > 0 for neg slope)
	a      float64
	b      float64
	c      float64
	pos    bool
	pts    []int
	inlier map[int]bool
}

type day07XScore struct {
	balancedProd int
	minArm       int
	symmRank     int
	totalPts     int
	minArmSpan   float64
	cx           *big.Int
	cy           *big.Int
}

func gcd64(a, b int64) int64 {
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

func gcdBig(a, b *big.Int) *big.Int {
	x := new(big.Int).Abs(a)
	y := new(big.Int).Abs(b)
	return new(big.Int).GCD(nil, nil, x, y)
}

func day07LineDir(a, b int64) (int64, int64) {
	if b < 0 {
		return -b, a // positive slope: ux > 0, uy > 0
	}
	return b, -a // negative slope: ux > 0, uy < 0
}

func day07DotT(pt day07ShiftedPt, ux, uy int64, small bool) *big.Int {
	if small {
		return big.NewInt(ux*pt.sx + uy*pt.sy)
	}
	tx := new(big.Int).Mul(big.NewInt(ux), pt.bx)
	ty := new(big.Int).Mul(big.NewInt(uy), pt.by)
	return tx.Add(tx, ty)
}

func day07DotC(pt day07ShiftedPt, a, b int64, small bool) *big.Int {
	if small {
		return big.NewInt(a*pt.sx + b*pt.sy)
	}
	cx := new(big.Int).Mul(big.NewInt(a), pt.bx)
	cy := new(big.Int).Mul(big.NewInt(b), pt.by)
	return cx.Add(cx, cy)
}

func day07ScoreBetter(a, b day07XScore) bool {
	if a.balancedProd != b.balancedProd {
		return a.balancedProd > b.balancedProd
	}
	if a.minArm != b.minArm {
		return a.minArm > b.minArm
	}
	if a.symmRank != b.symmRank {
		return a.symmRank > b.symmRank
	}
	if a.totalPts != b.totalPts {
		return a.totalPts > b.totalPts
	}
	if math.Abs(a.minArmSpan-b.minArmSpan) > 1e-6 {
		return a.minArmSpan > b.minArmSpan
	}
	if cmp := a.cx.Cmp(b.cx); cmp != 0 {
		return cmp < 0
	}
	return a.cy.Cmp(b.cy) < 0
}

func day07EvalExactPair(l1, l2 day07ExactLine, pts []day07ShiftedPt, small bool) (day07XScore, bool) {
	// Solve l1: a1*x + b1*y = c1Num/c1Den and l2: a2*x + b2*y = c2Num/c2Den.
	a1 := big.NewRat(l1.a, 1)
	b1 := big.NewRat(l1.b, 1)
	c1 := new(big.Rat).SetFrac(l1.cNum, big.NewInt(l1.cDen))
	a2 := big.NewRat(l2.a, 1)
	b2 := big.NewRat(l2.b, 1)
	c2 := new(big.Rat).SetFrac(l2.cNum, big.NewInt(l2.cDen))

	det := new(big.Rat).Sub(new(big.Rat).Mul(a1, b2), new(big.Rat).Mul(a2, b1))
	if det.Sign() == 0 {
		return day07XScore{}, false
	}

	cx := new(big.Rat).Sub(new(big.Rat).Mul(c1, b2), new(big.Rat).Mul(c2, b1))
	cx.Quo(cx, det)
	cy := new(big.Rat).Sub(new(big.Rat).Mul(a1, c2), new(big.Rat).Mul(a2, c1))
	cy.Quo(cy, det)

	if !cx.IsInt() || !cy.IsInt() {
		return day07XScore{}, false
	}
	cxInt := new(big.Int).Set(cx.Num())
	cyInt := new(big.Int).Set(cy.Num())

	set1 := make(map[int]bool, len(l1.pts))
	for _, id := range l1.pts {
		set1[id] = true
	}
	set2 := make(map[int]bool, len(l2.pts))
	for _, id := range l2.pts {
		set2[id] = true
	}

	countArms := func(l day07ExactLine, otherSet map[int]bool) (int, int, float64, float64) {
		ux, uy := day07LineDir(l.a, l.b)
		tCenter := new(big.Int).Add(
			new(big.Int).Mul(big.NewInt(ux), cxInt),
			new(big.Int).Mul(big.NewInt(uy), cyInt),
		)
		leftCnt, rightCnt := 0, 0
		var maxLeftDist, maxRightDist float64
		norm := math.Hypot(float64(ux), float64(uy))
		for _, id := range l.pts {
			if otherSet[id] {
				continue
			}
			pt := pts[id]
			if small {
				if pt.sx == cxInt.Int64() && pt.sy == cyInt.Int64() {
					continue
				}
			} else if pt.bx.Cmp(cxInt) == 0 && pt.by.Cmp(cyInt) == 0 {
				continue
			}
			t := day07DotT(pt, ux, uy, small)
			diff := new(big.Int).Sub(t, tCenter)
			sgn := diff.Sign()
			if sgn == 0 {
				continue
			}
			df, _ := new(big.Float).SetInt(new(big.Int).Abs(diff)).Float64()
			dist := df / norm
			if sgn < 0 {
				leftCnt++
				if dist > maxLeftDist {
					maxLeftDist = dist
				}
			} else {
				rightCnt++
				if dist > maxRightDist {
					maxRightDist = dist
				}
			}
		}
		return leftCnt, rightCnt, maxLeftDist, maxRightDist
	}

	c1L, c1R, s1L, s1R := countArms(l1, set2)
	if c1L == 0 || c1R == 0 {
		return day07XScore{}, false
	}
	c2L, c2R, s2L, s2R := countArms(l2, set1)
	if c2L == 0 || c2R == 0 {
		return day07XScore{}, false
	}

	m1 := c1L
	if c1R < m1 {
		m1 = c1R
	}
	m2 := c2L
	if c2R < m2 {
		m2 = c2R
	}
	minArm := m1
	if m2 < minArm {
		minArm = m2
	}

	symmRank := 0
	if l1.a == 1 && l1.b == -1 && l2.a == 1 && l2.b == 1 {
		symmRank = 2
	} else if l1.a == l2.a && l1.b == -l2.b {
		symmRank = 1
	}

	totalPts := len(set1)
	for id := range set2 {
		if !set1[id] {
			totalPts++
		}
	}

	minSpan := math.Min(math.Min(s1L, s1R), math.Min(s2L, s2R))

	return day07XScore{
		balancedProd: m1 * m2,
		minArm:       minArm,
		symmRank:     symmRank,
		totalPts:     totalPts,
		minArmSpan:   minSpan,
		cx:           cxInt,
		cy:           cyInt,
	}, true
}

func day07BuildApproxLineFromPts(pos bool, a, b, c float64, pts []day07ShiftedPt, subset []int, tol float64) day07ApproxLine {
	var inliers []int
	inSet := make(map[int]bool)
	for _, id := range subset {
		pt := pts[id]
		if math.Abs(a*float64(pt.sx)+b*float64(pt.sy)-c) <= tol {
			inliers = append(inliers, id)
			inSet[id] = true
		}
	}
	return day07ApproxLine{a: a, b: b, c: c, pos: pos, pts: inliers, inlier: inSet}
}

func day07FitOrthogonal(pts []day07ShiftedPt, ids []int) (float64, float64, float64, bool, bool) {
	if len(ids) < 2 {
		return 0, 0, 0, false, false
	}
	var mx, my float64
	for _, id := range ids {
		mx += float64(pts[id].sx)
		my += float64(pts[id].sy)
	}
	n := float64(len(ids))
	mx /= n
	my /= n

	var sxx, syy, sxy float64
	for _, id := range ids {
		dx := float64(pts[id].sx) - mx
		dy := float64(pts[id].sy) - my
		sxx += dx * dx
		syy += dy * dy
		sxy += dx * dy
	}
	// Principal eigenvector of covariance matrix for direction (vx, vy).
	if sxx+syy <= 0 {
		return 0, 0, 0, false, false
	}
	disc := math.Hypot(sxx-syy, 2*sxy)
	lambdaMax := 0.5 * (sxx + syy + disc)
	lambdaMin := 0.5 * (sxx + syy - disc)
	if lambdaMax < 6.0*math.Max(lambdaMin, 0.1) {
		return 0, 0, 0, false, false
	}

	theta := 0.5 * math.Atan2(2*sxy, sxx-syy)
	vx := math.Cos(theta)
	vy := math.Sin(theta)
	if math.Abs(vx) < 0.05 || math.Abs(vy) < 0.05 {
		return 0, 0, 0, false, false
	}
	// Normal (-vy, vx) with a > 0.
	a := -vy
	b := vx
	if a < 0 {
		a = -a
		b = -b
	}
	c := a*mx + b*my
	pos := b < 0
	return a, b, c, pos, true
}

func day07FindTier2X(ctx context.Context, pts []day07ShiftedPt, subset []int) (day07XScore, bool, error) {
	if len(subset) < 8 {
		return day07XScore{}, false, nil
	}

	var posLines, negLines []day07ApproxLine
	seenKey := make(map[string]bool)
	addCand := func(cand day07ApproxLine, tol float64) {
		if len(cand.pts) < 4 {
			return
		}
		ux, uy := -cand.b, cand.a
		if ux < 0 {
			ux, uy = -ux, -uy
		}
		var tMin, tMax float64
		for idx, id := range cand.pts {
			pt := pts[id]
			t := ux*float64(pt.sx) + uy*float64(pt.sy)
			if idx == 0 || t < tMin {
				tMin = t
			}
			if idx == 0 || t > tMax {
				tMax = t
			}
		}
		if tMax-tMin < math.Max(4.0, 5.0*tol) {
			return
		}
		key := fmt.Sprintf("%v:%.3f:%.3f:%.1f:%d", cand.pos, cand.a, cand.b, cand.c, len(cand.pts))
		if seenKey[key] {
			return
		}
		seenKey[key] = true
		if cand.pos {
			posLines = append(posLines, cand)
		} else {
			negLines = append(negLines, cand)
		}
	}

	// Step 2a: symmetric slope sliding-window band scan.
	type projPt struct {
		id int
		d  float64
	}
	projBuf := make([]projPt, len(subset))
	tols := []float64{1.0, 2.0, 5.0}

	for aInt := int64(1); aInt <= 4; aInt++ {
		for bAbs := int64(1); bAbs <= 4; bAbs++ {
			if gcd64(aInt, bAbs) != 1 {
				continue
			}
			for _, pos := range []bool{true, false} {
				if err := ctx.Err(); err != nil {
					return day07XScore{}, false, err
				}
				bInt := bAbs
				if pos {
					bInt = -bAbs
				}
				norm := math.Hypot(float64(aInt), float64(bInt))
				an := float64(aInt) / norm
				bn := float64(bInt) / norm

				for i, id := range subset {
					pt := pts[id]
					projBuf[i] = projPt{id: id, d: an*float64(pt.sx) + bn*float64(pt.sy)}
				}
				sort.Slice(projBuf, func(i, j int) bool {
					return projBuf[i].d < projBuf[j].d
				})

				for _, tol := range tols {
					width := 2.0 * tol
					type peak struct {
						l, r int
						cnt  int
					}
					var peaks []peak
					r := 0
					for l := 0; l < len(projBuf); l++ {
						for r < len(projBuf) && projBuf[r].d-projBuf[l].d <= width {
							r++
						}
						if r-l >= 4 {
							peaks = append(peaks, peak{l: l, r: r, cnt: r - l})
						}
					}
					sort.Slice(peaks, func(i, j int) bool {
						if peaks[i].cnt != peaks[j].cnt {
							return peaks[i].cnt > peaks[j].cnt
						}
						return peaks[i].l < peaks[j].l
					})
					used := make([]bool, len(projBuf))
					kept := 0
					for _, pk := range peaks {
						overlap := false
						for k := pk.l; k < pk.r; k++ {
							if used[k] {
								overlap = true
								break
							}
						}
						if overlap {
							continue
						}
						ids := make([]int, 0, pk.cnt)
						for k := pk.l; k < pk.r; k++ {
							used[k] = true
							ids = append(ids, projBuf[k].id)
						}
						// Refine using orthogonal fit on band points.
						fa, fb, fc, fPos, ok := day07FitOrthogonal(pts, ids)
						if ok && fPos == pos {
							addCand(day07BuildApproxLineFromPts(pos, fa, fb, fc, pts, subset, tol), tol)
						}
						kept++
						if kept >= 10 {
							break
						}
					}
				}
			}
		}
	}

	// Step 2b: deterministic seeded RANSAC for arbitrary-slope Bresenham lines.
	evalSubset := subset
	if len(evalSubset) > 2000 {
		step := len(subset) / 2000
		if step < 1 {
			step = 1
		}
		trimmed := make([]int, 0, 2000)
		for i := 0; i < len(subset) && len(trimmed) < 2000; i += step {
			trimmed = append(trimmed, subset[i])
		}
		evalSubset = trimmed
	}

	rng := rand.New(rand.NewSource(20260702))
	type ransacBest struct {
		cnt int
		a   float64
		b   float64
		c   float64
		pos bool
	}
	var topPos, topNeg []ransacBest
	insertTop := func(list *[]ransacBest, cand ransacBest) {
		*list = append(*list, cand)
		sort.Slice(*list, func(i, j int) bool {
			return (*list)[i].cnt > (*list)[j].cnt
		})
		if len(*list) > 12 {
			*list = (*list)[:12]
		}
	}

	seenSlope := make(map[day07Slope]int)
	const ransacIters = 20000
	m := len(subset)
	for iter := 0; iter < ransacIters; iter++ {
		if iter&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day07XScore{}, false, err
			}
		}
		i := rng.Intn(m)
		j := rng.Intn(m)
		if i == j {
			continue
		}
		p1 := pts[subset[i]]
		p2 := pts[subset[j]]
		dx := p2.sx - p1.sx
		dy := p2.sy - p1.sy
		if dx == 0 || dy == 0 {
			continue
		}
		g := gcd64(dx, dy)
		aInt := -dy / g
		bInt := dx / g
		if aInt < 0 {
			aInt = -aInt
			bInt = -bInt
		}
		norm := math.Hypot(float64(aInt), float64(bInt))
		a := float64(aInt) / norm
		b := float64(bInt) / norm
		c := a*float64(p1.sx) + b*float64(p1.sy)

		cnt := 0
		for _, id := range evalSubset {
			pt := pts[id]
			if math.Abs(a*float64(pt.sx)+b*float64(pt.sy)-c) <= 1.0 {
				cnt++
			}
		}
		if cnt < 4 {
			continue
		}
		sl := day07Slope{a: aInt, b: bInt}
		if seenSlope[sl] >= cnt {
			continue
		}
		seenSlope[sl] = cnt
		cand := ransacBest{cnt: cnt, a: a, b: b, c: c, pos: bInt < 0}
		if cand.pos {
			insertTop(&topPos, cand)
		} else {
			insertTop(&topNeg, cand)
		}
	}

	for _, group := range [][]ransacBest{topPos, topNeg} {
		for _, rb := range group {
			initial := day07BuildApproxLineFromPts(rb.pos, rb.a, rb.b, rb.c, pts, subset, 1.0)
			if fa, fb, fc, fPos, ok := day07FitOrthogonal(pts, initial.pts); ok && fPos == rb.pos {
				addCand(day07BuildApproxLineFromPts(rb.pos, fa, fb, fc, pts, subset, 1.0), 1.0)
			}
		}
	}

	sort.Slice(posLines, func(i, j int) bool { return len(posLines[i].pts) > len(posLines[j].pts) })
	sort.Slice(negLines, func(i, j int) bool { return len(negLines[i].pts) > len(negLines[j].pts) })
	if len(posLines) > 30 {
		posLines = posLines[:30]
	}
	if len(negLines) > 30 {
		negLines = negLines[:30]
	}

	var best day07XScore
	found := false

	for _, l1 := range posLines {
		for _, l2 := range negLines {
			det := l1.a*l2.b - l2.a*l1.b
			if math.Abs(det) < 1e-9 {
				continue
			}
			cxf := (l1.c*l2.b - l2.c*l1.b) / det
			cyf := (l1.a*l2.c - l2.a*l1.c) / det
			cx := int64(math.Round(cxf))
			cy := int64(math.Round(cyf))

			// Direction vectors (ux > 0).
			u1x, u1y := -l1.b, l1.a
			if u1x < 0 {
				u1x, u1y = -u1x, -u1y
			}
			u2x, u2y := -l2.b, l2.a
			if u2x < 0 {
				u2x, u2y = -u2x, -u2y
			}

			countApproxArms := func(l day07ApproxLine, other day07ApproxLine, ux, uy float64) (int, int, float64, float64) {
				left, right := 0, 0
				var maxL, maxR float64
				for _, id := range l.pts {
					if other.inlier[id] {
						continue
					}
					pt := pts[id]
					if pt.sx == cx && pt.sy == cy {
						continue
					}
					t := ux*float64(pt.sx-cx) + uy*float64(pt.sy-cy)
					if math.Abs(t) < 1e-6 {
						continue
					}
					if t < 0 {
						left++
						if -t > maxL {
							maxL = -t
						}
					} else {
						right++
						if t > maxR {
							maxR = t
						}
					}
				}
				return left, right, maxL, maxR
			}

			c1L, c1R, s1L, s1R := countApproxArms(l1, l2, u1x, u1y)
			if c1L == 0 || c1R == 0 {
				continue
			}
			c2L, c2R, s2L, s2R := countApproxArms(l2, l1, u2x, u2y)
			if c2L == 0 || c2R == 0 {
				continue
			}
			m1 := c1L
			if c1R < m1 {
				m1 = c1R
			}
			m2 := c2L
			if c2R < m2 {
				m2 = c2R
			}
			minArm := m1
			if m2 < minArm {
				minArm = m2
			}
			totalPts := len(l1.inlier)
			for id := range l2.inlier {
				if !l1.inlier[id] {
					totalPts++
				}
			}
			symmRank := 0
			if math.Abs(math.Abs(l1.a)-math.Abs(l2.a)) < 0.05 && math.Abs(math.Abs(l1.b)-math.Abs(l2.b)) < 0.05 {
				if math.Abs(math.Abs(l1.a)-math.Abs(l1.b)) < 0.05 {
					symmRank = 2
				} else {
					symmRank = 1
				}
			}
			cand := day07XScore{
				balancedProd: m1 * m2,
				minArm:       minArm,
				symmRank:     symmRank,
				totalPts:     totalPts,
				minArmSpan:   math.Min(math.Min(s1L, s1R), math.Min(s2L, s2R)),
				cx:           big.NewInt(cx),
				cy:           big.NewInt(cy),
			}
			if !found || day07ScoreBetter(cand, best) {
				best = cand
				found = true
			}
		}
	}

	return best, found, nil
}

func findDay07GiantX(ctx context.Context, allPoints []day07IntPoint, sinkPoints []day07IntPoint) (day07IntPoint, error) {
	if len(allPoints) < 4 {
		return day07IntPoint{}, fmt.Errorf("y2026 day07: insufficient integer points (%d) to form an X", len(allPoints))
	}

	origin := allPoints[0]
	small := true
	const maxSmallCoord = 100_000_000 // 1e8 guarantees zero int64 overflow in arbitrary cross products
	limit := big.NewInt(maxSmallCoord)

	pts := make([]day07ShiftedPt, len(allPoints))
	ptIndex := make(map[string]int, len(allPoints))
	for i, p := range allPoints {
		bx := new(big.Int).Sub(p.x, origin.x)
		by := new(big.Int).Sub(p.y, origin.y)
		if small {
			if new(big.Int).Abs(bx).Cmp(limit) > 0 || new(big.Int).Abs(by).Cmp(limit) > 0 {
				small = false
			}
		}
		var sx, sy int64
		if small {
			sx = bx.Int64()
			sy = by.Int64()
		}
		pts[i] = day07ShiftedPt{id: i, sx: sx, sy: sy, bx: bx, by: by}
		ptIndex[p.x.String()+","+p.y.String()] = i
	}

	sinkIDs := make([]int, 0, len(sinkPoints))
	for _, p := range sinkPoints {
		if id, ok := ptIndex[p.x.String()+","+p.y.String()]; ok {
			sinkIDs = append(sinkIDs, id)
		}
	}

	n := len(pts)
	minLinePts := 3
	if n <= 10 {
		minLinePts = 2
	}

	linesBySlope := make(map[day07Slope][]day07ExactLine)
	scannedSlopes := make(map[day07Slope]bool)

	groupSlope := func(sl day07Slope) {
		if scannedSlopes[sl] {
			return
		}
		scannedSlopes[sl] = true

		type cGroup struct {
			cKey string
			cVal *big.Int
			ids  []int
		}
		groups := make(map[string]*cGroup)
		for _, pt := range pts {
			c := day07DotC(pt, sl.a, sl.b, small)
			key := c.String()
			g, ok := groups[key]
			if !ok {
				g = &cGroup{cKey: key, cVal: c}
				groups[key] = g
			}
			g.ids = append(g.ids, pt.id)
		}

		var cands []day07ExactLine
		ux, uy := day07LineDir(sl.a, sl.b)
		for _, g := range groups {
			if len(g.ids) < minLinePts {
				continue
			}
			var tMin, tMax *big.Int
			for _, id := range g.ids {
				t := day07DotT(pts[id], ux, uy, small)
				if tMin == nil || t.Cmp(tMin) < 0 {
					tMin = t
				}
				if tMax == nil || t.Cmp(tMax) > 0 {
					tMax = t
				}
			}
			span := new(big.Int).Sub(tMax, tMin)
			cands = append(cands, day07ExactLine{
				a:    sl.a,
				b:    sl.b,
				cNum: g.cVal,
				cDen: 1,
				pts:  g.ids,
				tMin: tMin,
				tMax: tMax,
				span: span,
			})
		}
		if len(cands) == 0 {
			return
		}
		sort.Slice(cands, func(i, j int) bool {
			if len(cands[i].pts) != len(cands[j].pts) {
				return len(cands[i].pts) > len(cands[j].pts)
			}
			if cmp := cands[i].span.Cmp(cands[j].span); cmp != 0 {
				return cmp > 0
			}
			return cands[i].cNum.Cmp(cands[j].cNum) < 0
		})
		if len(cands) > 25 {
			cands = cands[:25]
		}
		linesBySlope[sl] = cands
	}

	// Step 1a: O(N) common diagonal slopes (1 <= a <= 8, -8 <= b <= 8, b != 0).
	for a := int64(1); a <= 8; a++ {
		if err := ctx.Err(); err != nil {
			return day07IntPoint{}, err
		}
		for b := int64(-8); b <= 8; b++ {
			if b == 0 || gcd64(a, b) != 1 {
				continue
			}
			groupSlope(day07Slope{a: a, b: b})
		}
	}

	// Step 1b: general arbitrary diagonal slopes.
	normalizeSlopePair := func(p1, p2 day07ShiftedPt) (day07Slope, bool) {
		if small {
			dx := p2.sx - p1.sx
			dy := p2.sy - p1.sy
			if dx == 0 || dy == 0 {
				return day07Slope{}, false
			}
			g := gcd64(dx, dy)
			a := -dy / g
			b := dx / g
			if a < 0 {
				a = -a
				b = -b
			}
			return day07Slope{a: a, b: b}, true
		}
		dx := new(big.Int).Sub(p2.bx, p1.bx)
		dy := new(big.Int).Sub(p2.by, p1.by)
		if dx.Sign() == 0 || dy.Sign() == 0 {
			return day07Slope{}, false
		}
		g := gcdBig(dx, dy)
		aBig := new(big.Int).Neg(dy)
		aBig.Quo(aBig, g)
		bBig := new(big.Int).Quo(dx, g)
		if aBig.Sign() < 0 {
			aBig.Neg(aBig)
			bBig.Neg(bBig)
		}
		if !aBig.IsInt64() || !bBig.IsInt64() {
			return day07Slope{}, false
		}
		return day07Slope{a: aBig.Int64(), b: bBig.Int64()}, true
	}

	discoveredSlopes := make(map[day07Slope]bool)
	if n <= 2000 {
		for i := 0; i < n; i++ {
			if i&63 == 0 {
				if err := ctx.Err(); err != nil {
					return day07IntPoint{}, err
				}
			}
			counts := make(map[day07Slope]int)
			for j := i + 1; j < n; j++ {
				sl, ok := normalizeSlopePair(pts[i], pts[j])
				if !ok || scannedSlopes[sl] {
					continue
				}
				counts[sl]++
				if counts[sl]+1 >= 3 {
					discoveredSlopes[sl] = true
				}
			}
		}
	} else {
		rng := rand.New(rand.NewSource(20260702))
		type lineHits map[string]int
		hits := make(map[day07Slope]lineHits)
		for iter := 0; iter < 100000; iter++ {
			if iter&4095 == 0 {
				if err := ctx.Err(); err != nil {
					return day07IntPoint{}, err
				}
			}
			i := rng.Intn(n)
			j := rng.Intn(n)
			if i == j {
				continue
			}
			sl, ok := normalizeSlopePair(pts[i], pts[j])
			if !ok || scannedSlopes[sl] {
				continue
			}
			cKey := day07DotC(pts[i], sl.a, sl.b, small).String()
			lh := hits[sl]
			if lh == nil {
				lh = make(lineHits)
				hits[sl] = lh
			}
			lh[cKey]++
			if lh[cKey] >= 2 {
				discoveredSlopes[sl] = true
			}
		}
		if len(sinkIDs) >= 4 && len(sinkIDs) <= 2000 {
			for i := 0; i < len(sinkIDs); i++ {
				counts := make(map[day07Slope]int)
				for j := i + 1; j < len(sinkIDs); j++ {
					sl, ok := normalizeSlopePair(pts[sinkIDs[i]], pts[sinkIDs[j]])
					if !ok || scannedSlopes[sl] {
						continue
					}
					counts[sl]++
					if counts[sl]+1 >= 3 {
						discoveredSlopes[sl] = true
					}
				}
			}
		}
	}

	var sortedDiscovered []day07Slope
	for sl := range discoveredSlopes {
		sortedDiscovered = append(sortedDiscovered, sl)
	}
	sort.Slice(sortedDiscovered, func(i, j int) bool {
		if sortedDiscovered[i].a != sortedDiscovered[j].a {
			return sortedDiscovered[i].a < sortedDiscovered[j].a
		}
		return sortedDiscovered[i].b < sortedDiscovered[j].b
	})
	for _, sl := range sortedDiscovered {
		groupSlope(sl)
	}

	// Step 1c: parallel-band merging for thick/hollow exact X.
	var posCands, negCands []day07ExactLine
	five := big.NewInt(5)
	for sl, lines := range linesBySlope {
		// Copy original lines into pos/neg lists.
		if sl.b < 0 {
			posCands = append(posCands, lines...)
		} else {
			negCands = append(negCands, lines...)
		}

		// Try band merging anchored on the strongest line L_max (>= 4 pts).
		lMax := lines[0]
		if len(lMax.pts) < 4 || lMax.span.Sign() <= 0 {
			continue
		}
		var siblings []day07ExactLine
		for _, l := range lines {
			if len(l.pts)*2 < len(lMax.pts) {
				continue
			}
			ovMin := l.tMin
			if lMax.tMin.Cmp(ovMin) > 0 {
				ovMin = lMax.tMin
			}
			ovMax := l.tMax
			if lMax.tMax.Cmp(ovMax) < 0 {
				ovMax = lMax.tMax
			}
			overlap := new(big.Int).Sub(ovMax, ovMin)
			if overlap.Sign() <= 0 {
				continue
			}
			unMin := l.tMin
			if lMax.tMin.Cmp(unMin) < 0 {
				unMin = lMax.tMin
			}
			unMax := l.tMax
			if lMax.tMax.Cmp(unMax) > 0 {
				unMax = lMax.tMax
			}
			unionSpan := new(big.Int).Sub(unMax, unMin)
			// Require overlap / union >= 0.5 -> 2*overlap >= unionSpan.
			if new(big.Int).Mul(overlap, big.NewInt(2)).Cmp(unionSpan) < 0 {
				continue
			}
			siblings = append(siblings, l)
		}
		if len(siblings) < 2 {
			continue
		}
		sort.Slice(siblings, func(i, j int) bool {
			return siblings[i].cNum.Cmp(siblings[j].cNum) < 0
		})
		anchorIdx := -1
		for i, l := range siblings {
			if l.cNum.Cmp(lMax.cNum) == 0 {
				anchorIdx = i
				break
			}
		}
		if anchorIdx < 0 {
			continue
		}
		lo, hi := anchorIdx, anchorIdx
		for {
			expanded := false
			if lo > 0 {
				w := new(big.Int).Sub(siblings[hi].cNum, siblings[lo-1].cNum)
				if new(big.Int).Mul(five, w).Cmp(lMax.span) <= 0 {
					lo--
					expanded = true
				}
			}
			if hi+1 < len(siblings) {
				w := new(big.Int).Sub(siblings[hi+1].cNum, siblings[lo].cNum)
				if new(big.Int).Mul(five, w).Cmp(lMax.span) <= 0 {
					hi++
					expanded = true
				}
			}
			if !expanded {
				break
			}
		}
		if hi-lo+1 < 2 {
			continue
		}
		ptSet := make(map[int]bool)
		var unionPts []int
		var tMin, tMax *big.Int
		for i := lo; i <= hi; i++ {
			for _, id := range siblings[i].pts {
				if !ptSet[id] {
					ptSet[id] = true
					unionPts = append(unionPts, id)
				}
			}
			if tMin == nil || siblings[i].tMin.Cmp(tMin) < 0 {
				tMin = siblings[i].tMin
			}
			if tMax == nil || siblings[i].tMax.Cmp(tMax) > 0 {
				tMax = siblings[i].tMax
			}
		}
		cSum := new(big.Int).Add(siblings[lo].cNum, siblings[hi].cNum)
		cDen := int64(2)
		if cSum.Bit(0) == 0 {
			cSum.Rsh(cSum, 1)
			cDen = 1
		}
		bandLine := day07ExactLine{
			a:      sl.a,
			b:      sl.b,
			cNum:   cSum,
			cDen:   cDen,
			pts:    unionPts,
			tMin:   tMin,
			tMax:   tMax,
			span:   new(big.Int).Sub(tMax, tMin),
			isBand: true,
		}
		if sl.b < 0 {
			posCands = append(posCands, bandLine)
		} else {
			negCands = append(negCands, bandLine)
		}
	}

	sortCands := func(cands []day07ExactLine) []day07ExactLine {
		sort.Slice(cands, func(i, j int) bool {
			if len(cands[i].pts) != len(cands[j].pts) {
				return len(cands[i].pts) > len(cands[j].pts)
			}
			if cmp := cands[i].span.Cmp(cands[j].span); cmp != 0 {
				return cmp > 0
			}
			if cands[i].a != cands[j].a {
				return cands[i].a < cands[j].a
			}
			if cands[i].b != cands[j].b {
				return cands[i].b < cands[j].b
			}
			return cands[i].cNum.Cmp(cands[j].cNum) < 0
		})
		if len(cands) > 40 {
			return cands[:40]
		}
		return cands
	}
	posCands = sortCands(posCands)
	negCands = sortCands(negCands)

	// Step 1d: pairing & scoring.
	var bestTier1 day07XScore
	foundTier1 := false
	for _, l1 := range posCands {
		for _, l2 := range negCands {
			score, ok := day07EvalExactPair(l1, l2, pts, small)
			if !ok {
				continue
			}
			if !foundTier1 || day07ScoreBetter(score, bestTier1) {
				bestTier1 = score
				foundTier1 = true
			}
		}
	}

	decisiveTier1 := foundTier1 && ((n <= 20) || bestTier1.minArm >= 3)
	if !decisiveTier1 && small {
		allIDs := make([]int, n)
		for i := range allIDs {
			allIDs[i] = i
		}
		bestTier2, foundTier2, err := day07FindTier2X(ctx, pts, allIDs)
		if err != nil {
			return day07IntPoint{}, err
		}
		if len(sinkIDs) >= 8 && len(sinkIDs) < n {
			sinkTier2, foundSink, err := day07FindTier2X(ctx, pts, sinkIDs)
			if err != nil {
				return day07IntPoint{}, err
			}
			if foundSink && (!foundTier2 || day07ScoreBetter(sinkTier2, bestTier2)) {
				bestTier2 = sinkTier2
				foundTier2 = true
			}
		}
		if foundTier2 && bestTier2.minArm >= 4 && (!foundTier1 || day07ScoreBetter(bestTier2, bestTier1)) {
			return day07IntPoint{
				x: new(big.Int).Add(bestTier2.cx, origin.x),
				y: new(big.Int).Add(bestTier2.cy, origin.y),
			}, nil
		}
	}

	if !foundTier1 {
		return day07IntPoint{}, fmt.Errorf("y2026 day07: no giant X found among %d locations", n)
	}
	return day07IntPoint{
		x: new(big.Int).Add(bestTier1.cx, origin.x),
		y: new(big.Int).Add(bestTier1.cy, origin.y),
	}, nil
}

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	rules, err := parseDay07Rules(ctx, input)
	if err != nil {
		return "", err
	}

	known, sinks, err := solveAllDay07Locations(ctx, rules)
	if err != nil {
		return "", err
	}

	dedup := func(onlySinks bool) []day07IntPoint {
		seen := make(map[string]bool)
		var out []day07IntPoint
		for name, pt := range known {
			if onlySinks && !sinks[name] {
				continue
			}
			if !pt.x.IsInt() || !pt.y.IsInt() {
				continue
			}
			xi := pt.x.Num()
			yi := pt.y.Num()
			key := xi.String() + "," + yi.String()
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, day07IntPoint{x: new(big.Int).Set(xi), y: new(big.Int).Set(yi)})
		}
		sort.Slice(out, func(i, j int) bool {
			if cmp := out[i].x.Cmp(out[j].x); cmp != 0 {
				return cmp < 0
			}
			return out[i].y.Cmp(out[j].y) < 0
		})
		return out
	}

	allPoints := dedup(false)
	sinkPoints := dedup(true)

	center, err := findDay07GiantX(ctx, allPoints, sinkPoints)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s,%s", center.x.String(), center.y.String()), nil
}
