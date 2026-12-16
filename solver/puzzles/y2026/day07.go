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

	activeRows := len(rows)
	deactivateRow := func(rIdx int) {
		if !rows[rIdx].active {
			return
		}
		rows[rIdx].active = false
		activeRows--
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

	// Phase 1: unit propagation first; peel degree-1 variables only for large residual systems (> 300 active rows).
	const day07PeelThreshold = 300
	rowHead, degHead := 0, 0
	steps := 0
	for rowHead < len(rowQueue) || (activeRows > day07PeelThreshold && degHead < len(deg1Queue)) {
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

	type day07LinExpr struct {
		constX *big.Rat
		constY *big.Rat
		coeffs map[string]*big.Rat
	}
	exprOf := make(map[string]day07LinExpr)

	for i, rIdx := range pivotedOrder {
		v := pivotedVarOrder[i]
		r := &rows[rIdx]
		if len(r.coeffs) == 1 {
			if err := assignSolved(v, r.rhsX, r.rhsY); err != nil {
				return nil, err
			}
			continue
		}
		cMap := make(map[string]*big.Rat, len(r.coeffs)-1)
		for u, c := range r.coeffs {
			if u != v && c.Sign() != 0 {
				cMap[u] = new(big.Rat).Neg(c)
			}
		}
		if len(cMap) == 0 {
			if err := assignSolved(v, r.rhsX, r.rhsY); err != nil {
				return nil, err
			}
		} else {
			exprOf[v] = day07LinExpr{
				constX: cloneDay07Rat(r.rhsX),
				constY: cloneDay07Rat(r.rhsY),
				coeffs: cMap,
			}
		}
	}

	// Phase 3: lossless unwinding of peeled degree-1 variables in reverse order.
	for i := len(peelStack) - 1; i >= 0; i-- {
		entry := peelStack[i]
		r := &rows[entry.rowIdx]
		pivC := r.coeffs[entry.varName]
		if pivC == nil || pivC.Sign() == 0 {
			continue
		}
		inv := new(big.Rat).Inv(pivC)
		constX := new(big.Rat).Mul(r.rhsX, inv)
		constY := new(big.Rat).Mul(r.rhsY, inv)
		newCoeffs := make(map[string]*big.Rat)

		addFreeTerm := func(f string, w *big.Rat) {
			if w.Sign() == 0 {
				return
			}
			if cur, ok := newCoeffs[f]; ok {
				cur.Add(cur, w)
				if cur.Sign() == 0 {
					delete(newCoeffs, f)
				}
			} else {
				newCoeffs[f] = cloneDay07Rat(w)
			}
		}

		for u, c := range r.coeffs {
			if u == entry.varName || c.Sign() == 0 {
				continue
			}
			w := new(big.Rat).Neg(new(big.Rat).Mul(c, inv))
			if pt, ok := solved[u]; ok {
				constX.Add(constX, new(big.Rat).Mul(w, pt.x))
				constY.Add(constY, new(big.Rat).Mul(w, pt.y))
			} else if expr, ok := exprOf[u]; ok {
				constX.Add(constX, new(big.Rat).Mul(w, expr.constX))
				constY.Add(constY, new(big.Rat).Mul(w, expr.constY))
				for f, cf := range expr.coeffs {
					addFreeTerm(f, new(big.Rat).Mul(w, cf))
				}
			} else {
				addFreeTerm(u, w)
			}
		}

		if len(newCoeffs) == 0 {
			if err := assignSolved(entry.varName, constX, constY); err != nil {
				return nil, err
			}
		} else {
			exprOf[entry.varName] = day07LinExpr{
				constX: constX,
				constY: constY,
				coeffs: newCoeffs,
			}
		}
	}

	return solved, nil
}

func solveAllDay07Locations(ctx context.Context, rules []day07Rule) (map[string]day07Point, map[string]bool, map[string]int, error) {
	adj := make(map[string][]int)
	targets := make(map[string]bool)
	referenced := make(map[string]bool)

	for idx, r := range rules {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, nil, err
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
	compID := make(map[string]int)
	compIdx := 0

	for _, start := range varNames {
		if visitedVars[start] {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, nil, nil, err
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
				return nil, nil, nil, err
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
						return nil, nil, nil, err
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

		compIdx++
		for k, pt := range compKnown {
			allKnown[k] = pt
			compID[k] = compIdx
		}
		for k, pt := range compSolved {
			allKnown[k] = pt
			compID[k] = compIdx
		}
	}

	return allKnown, sinks, compID, nil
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
	effW     float64
	llr1D    float64
	isBand   bool
	isHollow bool
}

type day07ApproxLine struct {
	// Line equation: a*x + b*y = c (normalized a*a + b*b == 1, b < 0 for pos slope, b > 0 for neg slope)
	a      float64
	b      float64
	c      float64
	pos    bool
	tol    float64
	effW   float64
	llr1D  float64
	pts    []int
	inlier map[int]bool
}

type day07CandLine struct {
	isExact bool
	exact   day07ExactLine
	approx  day07ApproxLine
	ux      float64
	uy      float64
	effW    float64
	pts     []int
	inSet   map[int]bool
}

type day07XCandidate struct {
	score        float64
	minArmLLR    float64
	minArm       int
	symmRank     int
	totalPts     int
	bestR        float64
	cx           *big.Int
	cy           *big.Int
	cxS          float64
	cyS          float64
	k1L          int
	k1R          int
	k2L          int
	k2R          int
	w1Eff        float64
	w2Eff        float64
	u1x          float64
	u1y          float64
	u2x          float64
	u2y          float64
	isExact1     bool
	isExact2     bool
	ea1          int64
	eb1          int64
	ea2          int64
	eb2          int64
	isHollow1    bool
	isHollow2    bool
	isVoid       bool
	balFactor    float64
	symmFac      float64
	isExact      bool
	localPurity  float64
	subsetPurity float64
	l1Set        map[int]bool
	l2Set        map[int]bool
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

func day07RoundRatToBigInt(r *big.Rat) *big.Int {
	if r.IsInt() {
		return new(big.Int).Set(r.Num())
	}
	num := new(big.Int).Set(r.Num())
	den := r.Denom()
	q, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	absRem2 := new(big.Int).Mul(new(big.Int).Abs(rem), big.NewInt(2))
	if absRem2.Cmp(den) >= 0 {
		if num.Sign() >= 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	}
	return q
}

func day07BigIntFloat64(v *big.Int) float64 {
	f, _ := new(big.Float).SetInt(v).Float64()
	return f
}

func day07PtFloat(pt day07ShiftedPt, small bool) (float64, float64) {
	if small {
		return float64(pt.sx), float64(pt.sy)
	}
	return day07BigIntFloat64(pt.bx), day07BigIntFloat64(pt.by)
}

func day07PoissonLLR(k, lambda float64) float64 {
	if k <= 0 || k <= lambda {
		return 0
	}
	lam := math.Max(lambda, 1e-12)
	return k*math.Log(k/lam) - (k - lam)
}

func day07PoissonDepletionLLR(k, lambda float64) float64 {
	if lambda <= 0 || k >= lambda {
		return 0
	}
	if k <= 0 {
		return lambda
	}
	return lambda - k + k*math.Log(k/lambda)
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

func day07CandidateBetter(a, b day07XCandidate) bool {
	if math.Abs(a.score-b.score) > 1e-9 {
		return a.score > b.score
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
	if cmp := a.cx.Cmp(b.cx); cmp != 0 {
		return cmp < 0
	}
	return a.cy.Cmp(b.cy) < 0
}

func day07SubsetDensity(pts []day07ShiftedPt, subset []int, small bool) (rhoGlobal, rhoBase, robustSpan, globalArea float64, sortedX []int) {
	m := len(subset)
	if m == 0 {
		return 1e-12, 1e-12, 1.0, 1.0, nil
	}
	xs := make([]float64, m)
	ys := make([]float64, m)
	sortedX = make([]int, m)
	copy(sortedX, subset)
	sort.Slice(sortedX, func(i, j int) bool {
		pxi, pyi := day07PtFloat(pts[sortedX[i]], small)
		pxj, pyj := day07PtFloat(pts[sortedX[j]], small)
		if pxi != pxj {
			return pxi < pxj
		}
		return pyi < pyj
	})
	for i, id := range subset {
		xs[i], ys[i] = day07PtFloat(pts[id], small)
	}
	sort.Float64s(xs)
	sort.Float64s(ys)

	xSpan := xs[m-1] - xs[0]
	ySpan := ys[m-1] - ys[0]
	globalArea = math.Max((xSpan+1.0)*(ySpan+1.0), 1.0)
	rhoGlobal = float64(m) / globalArea
	rhoBase = rhoGlobal
	robustSpan = math.Max(xSpan, ySpan)

	if m >= 20 {
		i05 := int(math.Floor(0.05 * float64(m-1)))
		i95 := int(math.Ceil(0.95 * float64(m-1)))
		coreW := math.Max(xs[i95]-xs[i05]+1.0, 1.0)
		coreH := math.Max(ys[i95]-ys[i05]+1.0, 1.0)
		rhoCore := (0.9 * float64(m)) / (coreW * coreH)
		if rhoCore > rhoBase {
			rhoBase = rhoCore
		}
		robustSpan = math.Max(coreW-1.0, coreH-1.0)
	}
	if robustSpan < 1.0 {
		robustSpan = 1.0
	}
	return rhoGlobal, rhoBase, robustSpan, globalArea, sortedX
}

func day07BuildApproxLineFromPts(pos bool, a, b, c float64, pts []day07ShiftedPt, subset []int, tol, rhoBase float64) day07ApproxLine {
	var inliers []int
	inSet := make(map[int]bool)
	ux, uy := -b, a
	if ux < 0 {
		ux, uy = -ux, -uy
	}
	var tMin, tMax float64
	first := true
	for _, id := range subset {
		pt := pts[id]
		if math.Abs(a*float64(pt.sx)+b*float64(pt.sy)-c) <= tol {
			inliers = append(inliers, id)
			inSet[id] = true
			t := ux*float64(pt.sx) + uy*float64(pt.sy)
			if first || t < tMin {
				tMin = t
			}
			if first || t > tMax {
				tMax = t
			}
			first = false
		}
	}
	effW := 2.0 * tol
	if effW < 1.0 {
		effW = 1.0
	}
	span := math.Max(tMax-tMin, 1.0)
	llr1D := day07PoissonLLR(float64(len(inliers)), rhoBase*span*effW)
	return day07ApproxLine{
		a:      a,
		b:      b,
		c:      c,
		pos:    pos,
		tol:    tol,
		effW:   effW,
		llr1D:  llr1D,
		pts:    inliers,
		inlier: inSet,
	}
}

func day07FitOrthogonalWithRatio(pts []day07ShiftedPt, ids []int, minRatio float64) (float64, float64, float64, bool, bool) {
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
	if sxx+syy <= 0 {
		return 0, 0, 0, false, false
	}
	disc := math.Hypot(sxx-syy, 2*sxy)
	lambdaMax := 0.5 * (sxx + syy + disc)
	lambdaMin := 0.5 * (sxx + syy - disc)
	if lambdaMax < minRatio*math.Max(lambdaMin, 0.1) {
		return 0, 0, 0, false, false
	}

	theta := 0.5 * math.Atan2(2*sxy, sxx-syy)
	vx := math.Cos(theta)
	vy := math.Sin(theta)
	if math.Abs(vx) < 0.15 || math.Abs(vy) < 0.15 {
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

func day07FitOrthogonal(pts []day07ShiftedPt, ids []int) (float64, float64, float64, bool, bool) {
	return day07FitOrthogonalWithRatio(pts, ids, 6.0)
}

func day07FitOrthogonalTrimmed(pts []day07ShiftedPt, ids []int, minRatio float64) (float64, float64, float64, bool, bool) {
	a, b, c, pos, ok := day07FitOrthogonalWithRatio(pts, ids, minRatio)
	if !ok {
		return 0, 0, 0, false, false
	}
	curIDs := ids
	ds := make([]float64, len(ids))
	absDevs := make([]float64, len(ids))
	for iter := 0; iter < 3; iter++ {
		if len(curIDs) < 6 {
			break
		}
		ds = ds[:len(curIDs)]
		for i, id := range curIDs {
			ds[i] = a*float64(pts[id].sx) + b*float64(pts[id].sy) - c
		}
		sortedD := make([]float64, len(curIDs))
		copy(sortedD, ds)
		sort.Float64s(sortedD)
		medD := sortedD[len(sortedD)/2]

		absDevs = absDevs[:len(curIDs)]
		for i, d := range ds {
			absDevs[i] = math.Abs(d - medD)
		}
		sortedAbs := make([]float64, len(curIDs))
		copy(sortedAbs, absDevs)
		sort.Float64s(sortedAbs)
		mad := sortedAbs[len(sortedAbs)/2]
		thresh := math.Max(3.0, 2.0*mad)

		trimmed := make([]int, 0, len(curIDs))
		for i, id := range curIDs {
			if absDevs[i] <= thresh {
				trimmed = append(trimmed, id)
			}
		}
		if len(trimmed) < 4 || len(trimmed) == len(curIDs) {
			break
		}
		na, nb, nc, nPos, nOk := day07FitOrthogonalWithRatio(pts, trimmed, minRatio)
		if !nOk || nPos != pos {
			break
		}
		a, b, c = na, nb, nc
		curIDs = trimmed
	}
	return a, b, c, pos, true
}

func day07FindTier1Lines(ctx context.Context, pts []day07ShiftedPt, subset []int, sortedX []int, small bool, rhoBase float64) ([]day07ExactLine, []day07ExactLine, error) {
	m := len(subset)
	minLinePts := 3
	if m <= 10 {
		minLinePts = 2
	}

	var fixedBSize int64 = 20
	if small && m > 0 {
		minX, maxX := pts[subset[0]].sx, pts[subset[0]].sx
		minY, maxY := pts[subset[0]].sy, pts[subset[0]].sy
		for _, id := range subset[1:] {
			pt := pts[id]
			if pt.sx < minX {
				minX = pt.sx
			}
			if pt.sx > maxX {
				maxX = pt.sx
			}
			if pt.sy < minY {
				minY = pt.sy
			}
			if pt.sy > maxY {
				maxY = pt.sy
			}
		}
		span := float64(maxX - minX)
		if dy := float64(maxY - minY); dy > span {
			span = dy
		}
		if b := int64(span / 24.0); b > fixedBSize {
			fixedBSize = b
		}
	}
	lineMidBucket := func(l day07ExactLine) day07Int2 {
		if len(l.pts) == 0 {
			return day07Int2{}
		}
		var sumX, sumY int64
		for _, id := range l.pts {
			sumX += pts[id].sx
			sumY += pts[id].sy
		}
		n := int64(len(l.pts))
		return day07Int2{
			x: (sumX / n) / fixedBSize,
			y: (sumY / n) / fixedBSize,
		}
	}

	linesBySlope := make(map[day07Slope][]day07ExactLine)
	scannedSlopes := make(map[day07Slope]bool)

	groupSlope := func(sl day07Slope) {
		if scannedSlopes[sl] {
			return
		}
		scannedSlopes[sl] = true

		type cGroup struct {
			cVal *big.Int
			ids  []int
		}
		var candGroups []*cGroup
		if small {
			groups := make(map[int64]*cGroup)
			for _, id := range subset {
				c := sl.a*pts[id].sx + sl.b*pts[id].sy
				g, ok := groups[c]
				if !ok {
					g = &cGroup{cVal: big.NewInt(c)}
					groups[c] = g
				}
				g.ids = append(g.ids, id)
			}
			for _, g := range groups {
				if len(g.ids) >= minLinePts {
					candGroups = append(candGroups, g)
				}
			}
		} else {
			groups := make(map[string]*cGroup)
			for _, id := range subset {
				c := day07DotC(pts[id], sl.a, sl.b, false)
				key := c.String()
				g, ok := groups[key]
				if !ok {
					g = &cGroup{cVal: c}
					groups[key] = g
				}
				g.ids = append(g.ids, id)
			}
			for _, g := range groups {
				if len(g.ids) >= minLinePts {
					candGroups = append(candGroups, g)
				}
			}
		}

		norm := math.Hypot(float64(sl.a), float64(sl.b))
		effW := 1.0 / norm
		ux, uy := day07LineDir(sl.a, sl.b)
		var cands []day07ExactLine
		for _, g := range candGroups {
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
			spanF := math.Max(day07BigIntFloat64(span)/norm, 1.0)
			llrRaw := day07PoissonLLR(float64(len(g.ids)), rhoBase*spanF*effW)
			mdlPen := 2.0 * math.Log(math.Max(norm, 1.0))
			llr1D := math.Max(llrRaw-mdlPen, 0)
			cands = append(cands, day07ExactLine{
				a:     sl.a,
				b:     sl.b,
				cNum:  g.cVal,
				cDen:  1,
				pts:   g.ids,
				tMin:  tMin,
				tMax:  tMax,
				span:  span,
				effW:  effW,
				llr1D: llr1D,
			})
		}
		if len(cands) == 0 {
			return
		}
		sort.Slice(cands, func(i, j int) bool {
			if math.Abs(cands[i].llr1D-cands[j].llr1D) > 1e-9 {
				return cands[i].llr1D > cands[j].llr1D
			}
			if len(cands[i].pts) != len(cands[j].pts) {
				return len(cands[i].pts) > len(cands[j].pts)
			}
			if cmp := cands[i].span.Cmp(cands[j].span); cmp != 0 {
				return cmp > 0
			}
			return cands[i].cNum.Cmp(cands[j].cNum) < 0
		})
		if len(cands) > 60 {
			byCount := make([]day07ExactLine, len(cands))
			copy(byCount, cands)
			sort.Slice(byCount, func(i, j int) bool {
				if len(byCount[i].pts) != len(byCount[j].pts) {
					return len(byCount[i].pts) > len(byCount[j].pts)
				}
				if cmp := byCount[i].span.Cmp(byCount[j].span); cmp != 0 {
					return cmp > 0
				}
				return byCount[i].llr1D > byCount[j].llr1D
			})
			kept := make([]day07ExactLine, 0, 70)
			seenC := make(map[string]bool, 70)
			addLine := func(l day07ExactLine) bool {
				k := l.cNum.String()
				if seenC[k] {
					return false
				}
				seenC[k] = true
				kept = append(kept, l)
				return true
			}
			for i := 0; i < 30 && i < len(cands); i++ {
				addLine(cands[i])
			}
			for i := 0; i < 15 && i < len(byCount); i++ {
				addLine(byCount[i])
			}
			if small {
				bucketCounts := make(map[day07Int2]int, 32)
				addedDiv := 0
				for _, l := range cands {
					if seenC[l.cNum.String()] {
						continue
					}
					bk := lineMidBucket(l)
					if bucketCounts[bk] >= 2 {
						continue
					}
					if addLine(l) {
						bucketCounts[bk]++
						addedDiv++
						if addedDiv >= 25 {
							break
						}
					}
				}
			}
			cands = kept
		}
		linesBySlope[sl] = cands
	}

	// Step 1a: common diagonal slopes (1 <= a <= 8, -8 <= b <= 8, b != 0).
	for a := int64(1); a <= 8; a++ {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		for b := int64(-8); b <= 8; b++ {
			if b == 0 || gcd64(a, b) != 1 {
				continue
			}
			groupSlope(day07Slope{a: a, b: b})
		}
	}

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

	// Step 1b: general arbitrary diagonal slope discovery.
	slopeMaxHits := make(map[day07Slope]int)
	if m <= 1000 {
		minDiscover := 3
		if m > 800 {
			minDiscover = 4
		}
		counts := make(map[day07Slope]int, 256)
		for i := 0; i < m; i++ {
			if i&63 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, nil, err
				}
			}
			clear(counts)
			pi := pts[subset[i]]
			for j := i + 1; j < m; j++ {
				sl, ok := normalizeSlopePair(pi, pts[subset[j]])
				if !ok || scannedSlopes[sl] {
					continue
				}
				c := counts[sl] + 1
				counts[sl] = c
				if c+1 >= minDiscover && c+1 > slopeMaxHits[sl] {
					slopeMaxHits[sl] = c + 1
				}
			}
		}
	} else {
		type lineHits map[string]int
		hits := make(map[day07Slope]lineHits)
		recordPair := func(id1, id2 int) {
			sl, ok := normalizeSlopePair(pts[id1], pts[id2])
			if !ok || scannedSlopes[sl] {
				return
			}
			var cKey string
			if small {
				cKey = fmt.Sprintf("%d", sl.a*pts[id1].sx+sl.b*pts[id1].sy)
			} else {
				cKey = day07DotC(pts[id1], sl.a, sl.b, false).String()
			}
			lh := hits[sl]
			if lh == nil {
				lh = make(lineHits)
				hits[sl] = lh
			}
			lh[cKey]++
			if lh[cKey] >= 2 && lh[cKey] > slopeMaxHits[sl] {
				slopeMaxHits[sl] = lh[cKey]
			}
		}

		// Global seeded random pairs.
		rng := rand.New(rand.NewSource(20260702))
		for iter := 0; iter < 100000; iter++ {
			if iter&4095 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, nil, err
				}
			}
			i := rng.Intn(m)
			j := rng.Intn(m)
			if i != j {
				recordPair(subset[i], subset[j])
			}
		}

		// Local spatial pairs along x-sorted and y-sorted orders to catch compact X's in huge clouds.
		const localWindow = 16
		for i := 0; i < m; i++ {
			if i&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, nil, err
				}
			}
			limit := i + localWindow
			if limit > m {
				limit = m
			}
			for j := i + 1; j < limit; j++ {
				recordPair(sortedX[i], sortedX[j])
			}
		}

		sortedY := make([]int, m)
		copy(sortedY, subset)
		sort.Slice(sortedY, func(i, j int) bool {
			pxi, pyi := day07PtFloat(pts[sortedY[i]], small)
			pxj, pyj := day07PtFloat(pts[sortedY[j]], small)
			if pyi != pyj {
				return pyi < pyj
			}
			return pxi < pxj
		})
		for i := 0; i < m; i++ {
			if i&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, nil, err
				}
			}
			limit := i + localWindow
			if limit > m {
				limit = m
			}
			for j := i + 1; j < limit; j++ {
				recordPair(sortedY[i], sortedY[j])
			}
		}
	}

	type slopeRank struct {
		sl   day07Slope
		hits int
	}
	sortedDiscovered := make([]slopeRank, 0, len(slopeMaxHits))
	for sl, h := range slopeMaxHits {
		sortedDiscovered = append(sortedDiscovered, slopeRank{sl: sl, hits: h})
	}
	sort.Slice(sortedDiscovered, func(i, j int) bool {
		if sortedDiscovered[i].hits != sortedDiscovered[j].hits {
			return sortedDiscovered[i].hits > sortedDiscovered[j].hits
		}
		if sortedDiscovered[i].sl.a != sortedDiscovered[j].sl.a {
			return sortedDiscovered[i].sl.a < sortedDiscovered[j].sl.a
		}
		return sortedDiscovered[i].sl.b < sortedDiscovered[j].sl.b
	})
	if len(sortedDiscovered) > 60 {
		sortedDiscovered = sortedDiscovered[:60]
	}
	for _, sr := range sortedDiscovered {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		groupSlope(sr.sl)
	}

	// Step 1c: statistically-gated tight band merging.
	var posCands, negCands []day07ExactLine
	emitBand := func(sl day07Slope, band day07ExactLine) {
		if sl.b < 0 {
			posCands = append(posCands, band)
		} else {
			negCands = append(negCands, band)
		}
	}

	for sl, lines := range linesBySlope {
		if sl.b < 0 {
			posCands = append(posCands, lines...)
		} else {
			negCands = append(negCands, lines...)
		}
		if len(lines) < 2 {
			continue
		}

		norm := math.Hypot(float64(sl.a), float64(sl.b))
		seenBands := make(map[string]bool)
		anchorLimit := 25
		if len(lines) < anchorLimit {
			anchorLimit = len(lines)
		}

		for aRank := 0; aRank < anchorLimit; aRank++ {
			lMax := lines[aRank]
			if len(lMax.pts) < 4 || lMax.span.Sign() <= 0 {
				continue
			}

			spanF := day07BigIntFloat64(lMax.span) / norm
			maxPerpWSolid := math.Min(math.Max(12.0, spanF*0.25), spanF*0.30)
			maxCWidthSolidF := maxPerpWSolid * norm
			maxCGapF := math.Max(2.0*norm, maxCWidthSolidF*0.35)
			maxCWidthSolidBig := big.NewInt(int64(math.Ceil(maxCWidthSolidF)))
			maxCGapBig := big.NewInt(int64(math.Ceil(maxCGapF)))

			maxPerpWHollow := math.Min(math.Max(20.0, spanF*0.40), spanF*0.45)
			maxCWidthHollowBig := big.NewInt(int64(math.Ceil(maxPerpWHollow * norm)))

			// Solid band merging.
			minSibPts := len(lMax.pts) / 4
			if minSibPts < 3 {
				minSibPts = 3
			}
			var siblings []day07ExactLine
			for _, l := range lines {
				if len(l.pts) < minSibPts {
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
				okOverlap := new(big.Int).Mul(overlap, big.NewInt(2)).Cmp(unionSpan) >= 0
				if !okOverlap {
					minSpan := l.span
					if lMax.span.Cmp(minSpan) < 0 {
						minSpan = lMax.span
					}
					if new(big.Int).Mul(overlap, big.NewInt(2)).Cmp(minSpan) >= 0 &&
						new(big.Int).Mul(l.span, big.NewInt(5)).Cmp(new(big.Int).Mul(lMax.span, big.NewInt(2))) >= 0 {
						okOverlap = true
					}
				}
				if !okOverlap {
					continue
				}
				siblings = append(siblings, l)
			}

			if len(siblings) >= 2 {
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
				if anchorIdx >= 0 {
					lo, hi := anchorIdx, anchorIdx
					for {
						expanded := false
						if lo > 0 {
							gap := new(big.Int).Sub(siblings[lo].cNum, siblings[lo-1].cNum)
							w := new(big.Int).Sub(siblings[hi].cNum, siblings[lo-1].cNum)
							if gap.Cmp(maxCGapBig) <= 0 && w.Cmp(maxCWidthSolidBig) <= 0 {
								lo--
								expanded = true
							}
						}
						if hi+1 < len(siblings) {
							gap := new(big.Int).Sub(siblings[hi+1].cNum, siblings[hi].cNum)
							w := new(big.Int).Sub(siblings[hi+1].cNum, siblings[lo].cNum)
							if gap.Cmp(maxCGapBig) <= 0 && w.Cmp(maxCWidthSolidBig) <= 0 {
								hi++
								expanded = true
							}
						}
						if !expanded {
							break
						}
					}
					if hi-lo+1 >= 2 {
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
						wC := day07BigIntFloat64(new(big.Int).Sub(siblings[hi].cNum, siblings[lo].cNum))
						effW := (wC + 1.0) / norm
						bandSpan := new(big.Int).Sub(tMax, tMin)
						bandSpanF := math.Max(day07BigIntFloat64(bandSpan)/norm, 1.0)
						bandLLR := math.Max(day07PoissonLLR(float64(len(unionPts)), rhoBase*bandSpanF*effW)-2.0*math.Log(math.Max(norm, 1.0)), 0)
						if bandLLR > lMax.llr1D*1.05 {
							cSum := new(big.Int).Add(siblings[lo].cNum, siblings[hi].cNum)
							cDen := int64(2)
							if cSum.Bit(0) == 0 {
								cSum.Rsh(cSum, 1)
								cDen = 1
							}
							bKey := fmt.Sprintf("S:%s/%d:%d", cSum.String(), cDen, len(unionPts))
							if !seenBands[bKey] {
								seenBands[bKey] = true
								emitBand(sl, day07ExactLine{
									a:      sl.a,
									b:      sl.b,
									cNum:   cSum,
									cDen:   cDen,
									pts:    unionPts,
									tMin:   tMin,
									tMax:   tMax,
									span:   bandSpan,
									effW:   effW,
									llr1D:  bandLLR,
									isBand: true,
								})
							}
						}
					}
				}
			}

			// Hollow 2-border band merging.
			for j := aRank + 1; j < len(lines); j++ {
				sib := lines[j]
				cDiff := new(big.Int).Abs(new(big.Int).Sub(sib.cNum, lMax.cNum))
				if cDiff.Sign() == 0 || cDiff.Cmp(maxCWidthHollowBig) > 0 {
					continue
				}
				minCnt, maxCnt := len(lMax.pts), len(sib.pts)
				if maxCnt < minCnt {
					minCnt, maxCnt = maxCnt, minCnt
				}
				if minCnt*2 < maxCnt {
					continue
				}
				ovMin := sib.tMin
				if lMax.tMin.Cmp(ovMin) > 0 {
					ovMin = lMax.tMin
				}
				ovMax := sib.tMax
				if lMax.tMax.Cmp(ovMax) < 0 {
					ovMax = lMax.tMax
				}
				overlap := new(big.Int).Sub(ovMax, ovMin)
				if overlap.Sign() <= 0 {
					continue
				}
				unMin := sib.tMin
				if lMax.tMin.Cmp(unMin) < 0 {
					unMin = lMax.tMin
				}
				unMax := sib.tMax
				if lMax.tMax.Cmp(unMax) > 0 {
					unMax = lMax.tMax
				}
				unionSpan := new(big.Int).Sub(unMax, unMin)
				if new(big.Int).Mul(overlap, big.NewInt(2)).Cmp(unionSpan) < 0 {
					continue
				}

				cLo, cHi := lMax.cNum, sib.cNum
				if cHi.Cmp(cLo) < 0 {
					cLo, cHi = cHi, cLo
				}
				interiorPts := 0
				hasLeftFlank, hasRightFlank := false, false
				twoC := new(big.Int).Lsh(cDiff, 1)
				leftBound := new(big.Int).Sub(cLo, twoC)
				rightBound := new(big.Int).Add(cHi, twoC)
				for k, l := range lines {
					if k == aRank || k == j {
						continue
					}
					if l.tMax.Cmp(unMin) <= 0 || l.tMin.Cmp(unMax) >= 0 {
						continue
					}
					if l.cNum.Cmp(cLo) > 0 && l.cNum.Cmp(cHi) < 0 {
						interiorPts += len(l.pts)
					} else if len(l.pts)*2 >= minCnt {
						if l.cNum.Cmp(cLo) < 0 && l.cNum.Cmp(leftBound) >= 0 {
							hasLeftFlank = true
						} else if l.cNum.Cmp(cHi) > 0 && l.cNum.Cmp(rightBound) <= 0 {
							hasRightFlank = true
						}
					}
				}
				if interiorPts*2 >= minCnt || (hasLeftFlank && hasRightFlank) {
					continue
				}

				ptSet := make(map[int]bool, len(lMax.pts)+len(sib.pts))
				unionPts := make([]int, 0, len(lMax.pts)+len(sib.pts))
				for _, id := range lMax.pts {
					if !ptSet[id] {
						ptSet[id] = true
						unionPts = append(unionPts, id)
					}
				}
				for _, id := range sib.pts {
					if !ptSet[id] {
						ptSet[id] = true
						unionPts = append(unionPts, id)
					}
				}
				wPerp := day07BigIntFloat64(cDiff) / norm
				effW := 2.0 / norm
				bandSpanF := math.Max(day07BigIntFloat64(unionSpan)/norm, 1.0)
				bandLLR := math.Max(
					day07PoissonLLR(float64(len(unionPts)), rhoBase*bandSpanF*effW)-
						math.Log(math.Max(wPerp, 1.0))-2.0*math.Log(math.Max(norm, 1.0)),
					0,
				)
				maxSingleLLR := math.Max(lMax.llr1D, sib.llr1D)
				if bandLLR > maxSingleLLR*1.05 {
					cSum := new(big.Int).Add(lMax.cNum, sib.cNum)
					cDen := int64(2)
					if cSum.Bit(0) == 0 {
						cSum.Rsh(cSum, 1)
						cDen = 1
					}
					bKey := fmt.Sprintf("H:%s/%d:%d", cSum.String(), cDen, len(unionPts))
					if !seenBands[bKey] {
						seenBands[bKey] = true
						emitBand(sl, day07ExactLine{
							a:        sl.a,
							b:        sl.b,
							cNum:     cSum,
							cDen:     cDen,
							pts:      unionPts,
							tMin:     unMin,
							tMax:     unMax,
							span:     unionSpan,
							effW:     effW,
							llr1D:    bandLLR,
							isBand:   true,
							isHollow: true,
						})
					}
				}
			}
		}
	}

	sortCands := func(cands []day07ExactLine) []day07ExactLine {
		if len(cands) == 0 {
			return nil
		}
		sort.Slice(cands, func(i, j int) bool {
			if math.Abs(cands[i].llr1D-cands[j].llr1D) > 1e-9 {
				return cands[i].llr1D > cands[j].llr1D
			}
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
		if len(cands) <= 60 {
			return cands
		}
		byCount := make([]day07ExactLine, len(cands))
		copy(byCount, cands)
		sort.Slice(byCount, func(i, j int) bool {
			if len(byCount[i].pts) != len(byCount[j].pts) {
				return len(byCount[i].pts) > len(byCount[j].pts)
			}
			if cmp := byCount[i].span.Cmp(byCount[j].span); cmp != 0 {
				return cmp > 0
			}
			return byCount[i].llr1D > byCount[j].llr1D
		})
		seen := make(map[string]bool, 90)
		out := make([]day07ExactLine, 0, 90)
		addExact := func(l day07ExactLine) bool {
			k := fmt.Sprintf("%d,%d:%s/%d:%v:%v", l.a, l.b, l.cNum.String(), l.cDen, l.isBand, l.isHollow)
			if seen[k] {
				return false
			}
			seen[k] = true
			out = append(out, l)
			return true
		}
		for i := 0; i < 30 && i < len(cands); i++ {
			addExact(cands[i])
		}
		for i := 0; i < 20 && i < len(byCount); i++ {
			addExact(byCount[i])
		}
		diagCount := 0
		for _, l := range cands {
			if l.a == 1 && (l.b == 1 || l.b == -1) {
				addExact(l)
				diagCount++
				if diagCount >= 15 {
					break
				}
			}
		}
		if small {
			bucketCounts := make(map[day07Int2]int, 32)
			addedDiv := 0
			for _, l := range cands {
				k := fmt.Sprintf("%d,%d:%s/%d:%v:%v", l.a, l.b, l.cNum.String(), l.cDen, l.isBand, l.isHollow)
				if seen[k] {
					continue
				}
				bk := lineMidBucket(l)
				if bucketCounts[bk] >= 2 {
					continue
				}
				if addExact(l) {
					bucketCounts[bk]++
					addedDiv++
					if addedDiv >= 25 {
						break
					}
				}
			}
		}
		return out
	}
	return sortCands(posCands), sortCands(negCands), nil
}

func day07FindTier2Lines(ctx context.Context, pts []day07ShiftedPt, subset []int, sortedX []int, rhoBase, robustSpan float64) ([]day07ApproxLine, []day07ApproxLine, error) {
	if len(subset) < 8 {
		return nil, nil, nil
	}

	var allCands []day07ApproxLine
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
		allCands = append(allCands, cand)
	}

	// Scale-adaptive tolerances.
	tols := []float64{1.0}
	if robustSpan >= 16 {
		tols = append(tols, 2.0)
	}
	if robustSpan >= 32 {
		tols = append(tols, 4.0)
	}
	if robustSpan > 150 {
		capTol := math.Min(0.10*robustSpan, 250.0)
		for _, frac := range []float64{0.008, 0.02, 0.05} {
			t := math.Min(frac*robustSpan, capTol)
			if t > 5.0 {
				tols = append(tols, t)
			}
		}
	}

	// Build projection angles: coprime 1<=a,b<=4 plus uniform 12..78 deg step 3 deg.
	type projDir struct {
		an, bn float64
		pos    bool
	}
	var dirs []projDir
	seenDir := make(map[string]bool)
	addDir := func(an, bn float64, pos bool) {
		key := fmt.Sprintf("%v:%.4f:%.4f", pos, an, bn)
		if !seenDir[key] {
			seenDir[key] = true
			dirs = append(dirs, projDir{an: an, bn: bn, pos: pos})
		}
	}
	for aInt := int64(1); aInt <= 4; aInt++ {
		for bAbs := int64(1); bAbs <= 4; bAbs++ {
			if gcd64(aInt, bAbs) != 1 {
				continue
			}
			for _, pos := range []bool{true, false} {
				bInt := bAbs
				if pos {
					bInt = -bAbs
				}
				norm := math.Hypot(float64(aInt), float64(bInt))
				addDir(float64(aInt)/norm, float64(bInt)/norm, pos)
			}
		}
	}
	for deg := 12; deg <= 78; deg += 3 {
		rad := float64(deg) * math.Pi / 180.0
		// Line direction (cos, sin) or (cos, -sin). Normal with a > 0: (sin, -cos) for pos, (sin, cos) for neg.
		an := math.Sin(rad)
		bn := math.Cos(rad)
		addDir(an, -bn, true)
		addDir(an, bn, false)
	}

	type projPt struct {
		id int
		d  float64
	}
	projBuf := make([]projPt, len(subset))

	for _, dir := range dirs {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		for i, id := range subset {
			pt := pts[id]
			projBuf[i] = projPt{id: id, d: dir.an*float64(pt.sx) + dir.bn*float64(pt.sy)}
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
				if fa, fb, fc, fPos, ok := day07FitOrthogonal(pts, ids); ok && fPos == dir.pos {
					addCand(day07BuildApproxLineFromPts(dir.pos, fa, fb, fc, pts, subset, tol, rhoBase), tol)
				}
				kept++
				if kept >= 5 {
					break
				}
			}
		}
	}

	// Fast local + global RANSAC (4000 iterations).
	evalSubset := subset
	if len(evalSubset) > 1000 {
		step := len(subset) / 1000
		if step < 1 {
			step = 1
		}
		trimmed := make([]int, 0, 1000)
		for i := 0; i < len(subset) && len(trimmed) < 1000; i += step {
			trimmed = append(trimmed, subset[i])
		}
		evalSubset = trimmed
	}

	sortedY := make([]int, len(subset))
	copy(sortedY, subset)
	sort.Slice(sortedY, func(i, j int) bool {
		if pts[sortedY[i]].sy != pts[sortedY[j]].sy {
			return pts[sortedY[i]].sy < pts[sortedY[j]].sy
		}
		return pts[sortedY[i]].sx < pts[sortedY[j]].sx
	})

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
	const ransacIters = 4000
	m := len(subset)
	for iter := 0; iter < ransacIters; iter++ {
		if iter&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}
		var id1, id2 int
		if iter < ransacIters/2 {
			i := rng.Intn(m)
			j := rng.Intn(m)
			if i == j {
				continue
			}
			id1, id2 = subset[i], subset[j]
		} else {
			order := sortedX
			if iter&1 == 1 {
				order = sortedY
			}
			i := rng.Intn(m)
			delta := rng.Intn(61) - 30
			j := i + delta
			if j < 0 || j >= m || i == j {
				continue
			}
			id1, id2 = order[i], order[j]
		}
		p1 := pts[id1]
		p2 := pts[id2]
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
		if math.Abs(a) < 0.15 || math.Abs(b) < 0.15 {
			continue
		}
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
			initial := day07BuildApproxLineFromPts(rb.pos, rb.a, rb.b, rb.c, pts, subset, 1.0, rhoBase)
			if fa, fb, fc, fPos, ok := day07FitOrthogonal(pts, initial.pts); ok && fPos == rb.pos {
				addCand(day07BuildApproxLineFromPts(rb.pos, fa, fb, fc, pts, subset, 1.0, rhoBase), 1.0)
			}
		}
	}

	// Sort by 1D LLR descending, deduplicate overlapping lines, keep top 35 pos/neg.
	sort.Slice(allCands, func(i, j int) bool {
		if math.Abs(allCands[i].llr1D-allCands[j].llr1D) > 1e-9 {
			return allCands[i].llr1D > allCands[j].llr1D
		}
		return len(allCands[i].pts) > len(allCands[j].pts)
	})

	var posLines, negLines []day07ApproxLine
	isDup := func(list []day07ApproxLine, cand day07ApproxLine) bool {
		for _, prev := range list {
			if math.Abs(prev.a*cand.a+prev.b*cand.b) < 0.998 {
				continue
			}
			shorter, largerSet := cand.pts, prev.inlier
			if len(prev.pts) < len(cand.pts) {
				shorter, largerSet = prev.pts, cand.inlier
			}
			overlap := 0
			for _, id := range shorter {
				if largerSet[id] {
					overlap++
				}
			}
			if overlap*10 >= 7*len(shorter) {
				return true
			}
		}
		return false
	}

	for _, cand := range allCands {
		if cand.pos {
			if len(posLines) < 25 && !isDup(posLines, cand) {
				posLines = append(posLines, cand)
			}
		} else {
			if len(negLines) < 25 && !isDup(negLines, cand) {
				negLines = append(negLines, cand)
			}
		}
	}

	// Also retain top lines by raw point count so dense-cluster global rhoBase does not starve wide lines.
	byCount := make([]day07ApproxLine, len(allCands))
	copy(byCount, allCands)
	sort.Slice(byCount, func(i, j int) bool {
		if len(byCount[i].pts) != len(byCount[j].pts) {
			return len(byCount[i].pts) > len(byCount[j].pts)
		}
		return byCount[i].llr1D > byCount[j].llr1D
	})
	for _, cand := range byCount {
		if cand.pos {
			if len(posLines) < 40 && !isDup(posLines, cand) {
				posLines = append(posLines, cand)
			}
		} else {
			if len(negLines) < 40 && !isDup(negLines, cand) {
				negLines = append(negLines, cand)
			}
		}
	}
	return posLines, negLines, nil
}

type day07Int2 struct {
	x int64
	y int64
}

func day07TrySymmetrySnap(pts []day07ShiftedPt, posArmIDs, negArmIDs []int, cx0, cy0 int64, maxOffset float64) (int64, int64, bool) {
	if len(posArmIDs) < 6 || len(negArmIDs) < 6 {
		return 0, 0, false
	}
	sample := func(ids []int, limit int) []int {
		if len(ids) <= limit {
			return ids
		}
		out := make([]int, 0, limit)
		step := float64(len(ids)) / float64(limit)
		for i := 0; i < limit; i++ {
			out = append(out, ids[int(float64(i)*step)])
		}
		return out
	}
	pIDs := sample(posArmIDs, 320)
	nIDs := sample(negArmIDs, 320)
	maxOff := int64(math.Ceil(maxOffset))
	if maxOff < 8 {
		maxOff = 8
	}

	voteMap := func(ids []int) map[day07Int2]int {
		votes := make(map[day07Int2]int, len(ids)*2)
		for i := 0; i < len(ids); i++ {
			pi := pts[ids[i]]
			for j := i + 1; j < len(ids); j++ {
				pj := pts[ids[j]]
				sx := pi.sx + pj.sx
				sy := pi.sy + pj.sy
				if (sx&1) != 0 || (sy&1) != 0 {
					continue
				}
				mx := sx >> 1
				my := sy >> 1
				dx := mx - cx0
				if dx < 0 {
					dx = -dx
				}
				dy := my - cy0
				if dy < 0 {
					dy = -dy
				}
				if dx <= maxOff && dy <= maxOff {
					votes[day07Int2{x: mx, y: my}]++
				}
			}
		}
		return votes
	}

	posVotes := voteMap(pIDs)
	if len(posVotes) == 0 {
		return 0, 0, false
	}
	negVotes := voteMap(nIDs)
	if len(negVotes) == 0 {
		return 0, 0, false
	}

	var bestKey day07Int2
	bestSum := 0
	bestMin := 0
	runnerUp := 0
	for k, pv := range posVotes {
		nv := negVotes[k]
		if pv == 0 || nv == 0 {
			continue
		}
		sum := pv + nv
		mn := pv
		if nv < mn {
			mn = nv
		}
		if pv >= 3 && nv >= 3 && (sum > bestSum || (sum == bestSum && mn > bestMin)) {
			if bestSum > runnerUp {
				runnerUp = bestSum
			}
			bestSum = sum
			bestMin = mn
			bestKey = k
		} else if sum > runnerUp {
			runnerUp = sum
		}
	}
	if bestSum < 6 {
		return 0, 0, false
	}
	totalArm := len(pIDs) + len(nIDs)
	if float64(bestSum)*2.0 < 0.25*float64(totalArm) && (runnerUp > 0 && float64(bestSum) < 2.5*float64(runnerUp)) {
		return 0, 0, false
	}
	return bestKey.x, bestKey.y, true
}

func day07ScoreLinesAtCenter(l1, l2 day07CandLine, cxInt, cyInt *big.Int, u1x, u1y, u2x, u2y float64, pts []day07ShiftedPt, small bool, rhoBase float64) (day07XCandidate, bool) {
	cxF := day07BigIntFloat64(cxInt)
	cyF := day07BigIntFloat64(cyInt)

	extractArms := func(l day07CandLine, otherSet map[int]bool, ux, uy float64) ([]float64, []float64) {
		var leftDists, rightDists []float64
		if l.isExact {
			eux, euy := day07LineDir(l.exact.a, l.exact.b)
			norm := math.Hypot(float64(eux), float64(euy))
			tCenter := new(big.Int).Add(
				new(big.Int).Mul(big.NewInt(eux), cxInt),
				new(big.Int).Mul(big.NewInt(euy), cyInt),
			)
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
				t := day07DotT(pt, eux, euy, small)
				diff := new(big.Int).Sub(t, tCenter)
				sgn := diff.Sign()
				if sgn == 0 {
					continue
				}
				dist := day07BigIntFloat64(new(big.Int).Abs(diff)) / norm
				if sgn < 0 {
					leftDists = append(leftDists, dist)
				} else {
					rightDists = append(rightDists, dist)
				}
			}
		} else {
			cx64 := cxInt.Int64()
			cy64 := cyInt.Int64()
			for _, id := range l.pts {
				if otherSet[id] {
					continue
				}
				pt := pts[id]
				if pt.sx == cx64 && pt.sy == cy64 {
					continue
				}
				t := ux*float64(pt.sx-cx64) + uy*float64(pt.sy-cy64)
				if math.Abs(t) < 1e-6 {
					continue
				}
				if t < 0 {
					leftDists = append(leftDists, -t)
				} else {
					rightDists = append(rightDists, t)
				}
			}
		}
		sort.Float64s(leftDists)
		sort.Float64s(rightDists)
		return leftDists, rightDists
	}

	t1L, t1R := extractArms(l1, l2.inSet, u1x, u1y)
	if len(t1L) == 0 || len(t1R) == 0 {
		return day07XCandidate{}, false
	}
	t2L, t2R := extractArms(l2, l1.inSet, u2x, u2y)
	if len(t2L) == 0 || len(t2R) == 0 {
		return day07XCandidate{}, false
	}

	// Build candidate cutoff radii (arm endpoints, pre-gap cutoffs, and quantiles).
	var radii []float64
	addArmRadii := func(arm []float64) {
		radii = append(radii, arm[len(arm)-1])
		if len(arm) >= 4 {
			gaps := make([]float64, 0, len(arm)-1)
			for i := 1; i < len(arm); i++ {
				if d := arm[i] - arm[i-1]; d > 0 {
					gaps = append(gaps, d)
				}
			}
			if len(gaps) > 0 {
				sort.Float64s(gaps)
				medGap := gaps[len(gaps)/2]
				if medGap > 0 {
					for i := 1; i < len(arm); i++ {
						if arm[i]-arm[i-1] > 3.0*medGap {
							radii = append(radii, arm[i-1])
						}
					}
				}
			}
		}
	}
	addArmRadii(t1L)
	addArmRadii(t1R)
	addArmRadii(t2L)
	addArmRadii(t2R)

	allT := make([]float64, 0, len(t1L)+len(t1R)+len(t2L)+len(t2R))
	allT = append(allT, t1L...)
	allT = append(allT, t1R...)
	allT = append(allT, t2L...)
	allT = append(allT, t2R...)
	sort.Float64s(allT)
	if len(allT) <= 20 {
		radii = append(radii, allT...)
	} else {
		for q := 1; q <= 20; q++ {
			idx := (q * (len(allT) - 1)) / 20
			radii = append(radii, allT[idx])
		}
	}
	sort.Float64s(radii)

	minReqR := math.Max(math.Max(t1L[0], t1R[0]), math.Max(t2L[0], t2R[0]))

	symmRank := 0
	symmFac := 1.0
	m1 := u1y / u1x
	m2 := u2y / u2x
	if math.Abs(math.Abs(m1)-1.0) < 0.05 && math.Abs(math.Abs(m2)-1.0) < 0.05 {
		symmRank = 2
		symmFac = 1.15
	} else if math.Abs(m1+m2)/math.Max(math.Abs(m1), math.Abs(m2)) < 0.08 {
		symmRank = 1
		symmFac = 1.08
	}

	var bestCand day07XCandidate
	foundBest := false
	p1L, p1R, p2L, p2R := 0, 0, 0, 0
	prevR := -1.0

	for _, r := range radii {
		if r < minReqR-1e-9 || r-prevR <= 1e-9 {
			continue
		}
		prevR = r
		for p1L < len(t1L) && t1L[p1L] <= r+1e-9 {
			p1L++
		}
		for p1R < len(t1R) && t1R[p1R] <= r+1e-9 {
			p1R++
		}
		for p2L < len(t2L) && t2L[p2L] <= r+1e-9 {
			p2L++
		}
		for p2R < len(t2R) && t2R[p2R] <= r+1e-9 {
			p2R++
		}
		if p1L == 0 || p1R == 0 || p2L == 0 || p2R == 0 {
			continue
		}
		if l1.effW > 0.55*r || l2.effW > 0.55*r {
			continue
		}
		if r >= 8.0 && (l1.effW > 0.45*r || l2.effW > 0.45*r) {
			continue
		}

		r1L, r1R := t1L[p1L-1], t1R[p1R-1]
		r2L, r2R := t2L[p2L-1], t2R[p2R-1]
		lam1 := rhoBase * math.Max(r, 1.0) * l1.effW
		lam2 := rhoBase * math.Max(r, 1.0) * l2.effW

		llr1L := day07PoissonLLR(float64(p1L), lam1)
		llr1R := day07PoissonLLR(float64(p1R), lam1)
		llr2L := day07PoissonLLR(float64(p2L), lam2)
		llr2R := day07PoissonLLR(float64(p2R), lam2)
		minArmLLR := math.Min(math.Min(llr1L, llr1R), math.Min(llr2L, llr2R))
		if minArmLLR <= 0 {
			continue
		}
		sumLLR := llr1L + llr1R + llr2L + llr2R
		excessLLR := sumLLR - 4.0*minArmLLR
		if excessLLR > 4.0*minArmLLR {
			excessLLR = 4.0 * minArmLLR
		}
		minR := math.Min(math.Min(r1L, r1R), math.Min(r2L, r2R))
		maxR := math.Max(math.Max(r1L, r1R), math.Max(r2L, r2R))
		lenBal := minR / math.Max(maxR, 1e-9)
		balFac := 0.5 + 0.5*lenBal
		score := (minArmLLR + 0.15*excessLLR) * balFac * symmFac

		minArm := p1L
		if p1R < minArm {
			minArm = p1R
		}
		if p2L < minArm {
			minArm = p2L
		}
		if p2R < minArm {
			minArm = p2R
		}
		totalPts := p1L + p1R + p2L + p2R

		cand := day07XCandidate{
			score:     score,
			minArmLLR: minArmLLR,
			minArm:    minArm,
			symmRank:  symmRank,
			totalPts:  totalPts,
			bestR:     r,
			cx:        cxInt,
			cy:        cyInt,
			cxS:       cxF,
			cyS:       cyF,
			k1L:       p1L,
			k1R:       p1R,
			k2L:       p2L,
			k2R:       p2R,
			w1Eff:     l1.effW,
			w2Eff:     l2.effW,
			u1x:       u1x,
			u1y:       u1y,
			u2x:       u2x,
			u2y:       u2y,
			isExact1:  l1.isExact,
			isExact2:  l2.isExact,
			ea1:       l1.exact.a,
			eb1:       l1.exact.b,
			ea2:       l2.exact.a,
			eb2:       l2.exact.b,
			isHollow1: l1.exact.isHollow,
			isHollow2: l2.exact.isHollow,
			balFactor: balFac,
			symmFac:   symmFac,
			isExact:   l1.isExact && l2.isExact,
			l1Set:     l1.inSet,
			l2Set:     l2.inSet,
		}
		if !foundBest || day07CandidateBetter(cand, bestCand) {
			bestCand = cand
			foundBest = true
		}
	}

	return bestCand, foundBest
}

func day07EvalCandPair(l1, l2 day07CandLine, pts []day07ShiftedPt, small bool, rhoBase float64) (day07XCandidate, bool) {
	if math.Abs(l1.ux) < 0.15 || math.Abs(l1.uy) < 0.15 || math.Abs(l2.ux) < 0.15 || math.Abs(l2.uy) < 0.15 {
		return day07XCandidate{}, false
	}
	if math.Abs(l1.ux*l2.ux+l1.uy*l2.uy) > 0.906 {
		return day07XCandidate{}, false
	}

	if l1.isExact {
		a1 := big.NewRat(l1.exact.a, 1)
		b1 := big.NewRat(l1.exact.b, 1)
		c1 := new(big.Rat).SetFrac(l1.exact.cNum, big.NewInt(l1.exact.cDen))
		a2 := big.NewRat(l2.exact.a, 1)
		b2 := big.NewRat(l2.exact.b, 1)
		c2 := new(big.Rat).SetFrac(l2.exact.cNum, big.NewInt(l2.exact.cDen))

		det := new(big.Rat).Sub(new(big.Rat).Mul(a1, b2), new(big.Rat).Mul(a2, b1))
		if det.Sign() == 0 {
			return day07XCandidate{}, false
		}

		cx := new(big.Rat).Sub(new(big.Rat).Mul(c1, b2), new(big.Rat).Mul(c2, b1))
		cx.Quo(cx, det)
		cy := new(big.Rat).Sub(new(big.Rat).Mul(a1, c2), new(big.Rat).Mul(a2, c1))
		cy.Quo(cy, det)

		var cxInt, cyInt *big.Int
		if cx.IsInt() && cy.IsInt() {
			cxInt = new(big.Int).Set(cx.Num())
			cyInt = new(big.Int).Set(cy.Num())
		} else if l1.exact.isBand || l2.exact.isBand {
			cxInt = day07RoundRatToBigInt(cx)
			cyInt = day07RoundRatToBigInt(cy)
		} else {
			return day07XCandidate{}, false
		}
		return day07ScoreLinesAtCenter(l1, l2, cxInt, cyInt, l1.ux, l1.uy, l2.ux, l2.uy, pts, small, rhoBase)
	}

	// Approximate lines: initial intersection -> localized trimmed re-fit -> symmetry snap.
	a1, b1, c1 := l1.approx.a, l1.approx.b, l1.approx.c
	a2, b2, c2 := l2.approx.a, l2.approx.b, l2.approx.c
	u1x, u1y := l1.ux, l1.uy
	u2x, u2y := l2.ux, l2.uy

	det0 := a1*b2 - a2*b1
	if math.Abs(det0) < 1e-9 {
		return day07XCandidate{}, false
	}
	cx0 := int64(math.Round((c1*b2 - c2*b1) / det0))
	cy0 := int64(math.Round((a1*c2 - a2*c1) / det0))
	initCand, initOK := day07ScoreLinesAtCenter(l1, l2, big.NewInt(cx0), big.NewInt(cy0), u1x, u1y, u2x, u2y, pts, small, rhoBase)
	if !initOK {
		return day07XCandidate{}, false
	}

	boxR := math.Max(initCand.bestR*1.25, 25.0)
	local1 := make([]int, 0, len(l1.pts))
	for _, id := range l1.pts {
		if l2.inSet[id] {
			continue
		}
		pt := pts[id]
		if math.Abs(float64(pt.sx-cx0)) <= boxR && math.Abs(float64(pt.sy-cy0)) <= boxR {
			local1 = append(local1, id)
		}
	}
	local2 := make([]int, 0, len(l2.pts))
	for _, id := range l2.pts {
		if l1.inSet[id] {
			continue
		}
		pt := pts[id]
		if math.Abs(float64(pt.sx-cx0)) <= boxR && math.Abs(float64(pt.sy-cy0)) <= boxR {
			local2 = append(local2, id)
		}
	}

	bestCand := initCand
	cx1, cy1 := cx0, cy0

	if len(local1) >= 4 && len(local2) >= 4 {
		ra1, rb1, rc1, rPos1, ok1 := day07FitOrthogonalTrimmed(pts, local1, 4.5)
		ra2, rb2, rc2, rPos2, ok2 := day07FitOrthogonalTrimmed(pts, local2, 4.5)
		if ok1 && ok2 && rPos1 == l1.approx.pos && rPos2 == l2.approx.pos {
			ru1x, ru1y := -rb1, ra1
			if ru1x < 0 {
				ru1x, ru1y = -ru1x, -ru1y
			}
			ru2x, ru2y := -rb2, ra2
			if ru2x < 0 {
				ru2x, ru2y = -ru2x, -ru2y
			}
			if math.Abs(ru1x) >= 0.15 && math.Abs(ru1y) >= 0.15 && math.Abs(ru2x) >= 0.15 && math.Abs(ru2y) >= 0.15 &&
				math.Abs(ru1x*ru2x+ru1y*ru2y) <= 0.906 {
				det1 := ra1*rb2 - ra2*rb1
				if math.Abs(det1) >= 1e-9 {
					rx := int64(math.Round((rc1*rb2 - rc2*rb1) / det1))
					ry := int64(math.Round((ra1*rc2 - ra2*rc1) / det1))
					if cand1, okC1 := day07ScoreLinesAtCenter(l1, l2, big.NewInt(rx), big.NewInt(ry), ru1x, ru1y, ru2x, ru2y, pts, small, rhoBase); okC1 {
						bestCand = cand1
						cx1, cy1 = rx, ry
						u1x, u1y = ru1x, ru1y
						u2x, u2y = ru2x, ru2y
					}
				}
			}
		}
	}

	if mx, my, snapped := day07TrySymmetrySnap(pts, local1, local2, cx1, cy1, math.Max(12.0, 0.20*bestCand.bestR)); snapped {
		if snapCand, okSnap := day07ScoreLinesAtCenter(l1, l2, big.NewInt(mx), big.NewInt(my), u1x, u1y, u2x, u2y, pts, small, rhoBase); okSnap &&
			snapCand.minArm >= 3 && snapCand.score >= bestCand.score*0.92 {
			bestCand = snapCand
		}
	}

	return bestCand, true
}

type day07TemplatePeak struct {
	cx0     float64
	cy0     float64
	rx      float64
	ry      float64
	strokeW float64
	score   float64
}

type day07VoidPeak struct {
	cx0         float64
	cy0         float64
	rx          float64
	ry          float64
	ax          int
	ay          int
	strokeW     float64
	minExpected float64
	minArmDepl  float64
	maxArmPts   int
	score       float64
}

func day07ExtractBoxSortedX(pts []day07ShiftedPt, sortedX []int, xLo, xHi, yLo, yHi float64) []int {
	startIdx := sort.Search(len(sortedX), func(i int) bool {
		return float64(pts[sortedX[i]].sx) >= xLo
	})
	var out []int
	for i := startIdx; i < len(sortedX); i++ {
		id := sortedX[i]
		px := float64(pts[id].sx)
		if px > xHi {
			break
		}
		py := float64(pts[id].sy)
		if py >= yLo && py <= yHi {
			out = append(out, id)
		}
	}
	return out
}

func day07CountBoxSortedX(pts []day07ShiftedPt, sortedX []int, xLo, xHi, yLo, yHi float64) int {
	startIdx := sort.Search(len(sortedX), func(i int) bool {
		return float64(pts[sortedX[i]].sx) >= xLo
	})
	cnt := 0
	for i := startIdx; i < len(sortedX); i++ {
		id := sortedX[i]
		px := float64(pts[id].sx)
		if px > xHi {
			break
		}
		py := float64(pts[id].sy)
		if py >= yLo && py <= yHi {
			cnt++
		}
	}
	return cnt
}

func day07Find2DTemplateCands(ctx context.Context, pts []day07ShiftedPt, subset []int, sortedX []int, rhoGlobal float64, insertTop func(day07XCandidate)) ([]day07VoidPeak, error) {
	if len(subset) < 8 {
		return nil, nil
	}

	m := len(subset)
	ys := make([]float64, m)
	for i, id := range subset {
		ys[i] = float64(pts[id].sy)
	}
	sort.Float64s(ys)
	xMin := float64(pts[sortedX[0]].sx)
	xMax := float64(pts[sortedX[m-1]].sx)
	yMin := ys[0]
	yMax := ys[m-1]

	var peaks []day07TemplatePeak
	var voidPeaks []day07VoidPeak

	const gridSize = 64
	const gridPad = 6
	radii := []int{4, 7, 11, 16, 22, 26}
	halfWidths := []int{0, 1, 2, 3}
	type aspectSpec struct {
		ax int
		ay int
	}
	aspects := []aspectSpec{{1, 1}, {2, 3}, {1, 2}, {3, 2}, {2, 1}}

	scanBox := func(bx0, bx1, by0, by1 float64) error {
		dx := math.Max(bx1-bx0, 1.0)
		dy := math.Max(by1-by0, 1.0)
		S := math.Max(dx, dy) * 1.04
		midX := 0.5 * (bx0 + bx1)
		midY := 0.5 * (by0 + by1)
		cellW := S / float64(gridSize-1-2*gridPad)
		originX := midX - 0.5*float64(gridSize-1)*cellW
		originY := midY - 0.5*float64(gridSize-1)*cellW
		totalSpan := float64(gridSize-1) * cellW
		rhoFloorCell := rhoGlobal * cellW * cellW

		var grid [gridSize][gridSize]int
		maxCell := 0
		startIdx := sort.Search(len(sortedX), func(i int) bool {
			return float64(pts[sortedX[i]].sx) >= originX
		})
		for i := startIdx; i < len(sortedX); i++ {
			pt := pts[sortedX[i]]
			px := float64(pt.sx)
			if px > originX+totalSpan {
				break
			}
			py := float64(pt.sy)
			if py < originY || py > originY+totalSpan {
				continue
			}
			gx := int((px-originX)/cellW + 0.5)
			gy := int((py-originY)/cellW + 0.5)
			if gx < 0 {
				gx = 0
			} else if gx >= gridSize {
				gx = gridSize - 1
			}
			if gy < 0 {
				gy = 0
			} else if gy >= gridSize {
				gy = gridSize - 1
			}
			grid[gy][gx]++
			if grid[gy][gx] > maxCell {
				maxCell = grid[gy][gx]
			}
		}

		buildPrefs := func(g *[gridSize][gridSize]int, rP *[gridSize][gridSize + 1]int, cP *[gridSize][gridSize + 1]int, p2D *[gridSize + 1][gridSize + 1]int) int {
			total := 0
			for y := 0; y < gridSize; y++ {
				rSum := 0
				for x := 0; x < gridSize; x++ {
					rSum += g[y][x]
					rP[y][x+1] = rSum
					p2D[y+1][x+1] = p2D[y][x+1] + rSum
				}
				total += rSum
			}
			for x := 0; x < gridSize; x++ {
				cSum := 0
				for y := 0; y < gridSize; y++ {
					cSum += g[y][x]
					cP[x][y+1] = cSum
				}
			}
			return total
		}

		var rowPref [gridSize][gridSize + 1]int
		var colPref [gridSize][gridSize + 1]int
		var pref2D [gridSize + 1][gridSize + 1]int
		buildPrefs(&grid, &rowPref, &colPref, &pref2D)

		scanGrid := func(rP *[gridSize][gridSize + 1]int, cP *[gridSize][gridSize + 1]int, p2D *[gridSize + 1][gridSize + 1]int, floorCell float64, checkVoid bool) error {
			boxSum := func(x0, y0, x1, y1 int) int {
				return p2D[y1+1][x1+1] - p2D[y0][x1+1] - p2D[y1+1][x0] + p2D[y0][x0]
			}
			rowSum := func(y, x0, x1 int) int {
				return rP[y][x1+1] - rP[y][x0]
			}
			colSum := func(x, y0, y1 int) int {
				return cP[x][y1+1] - cP[x][y0]
			}

			recordPosPeak := func(cx, cy, center, aNE, aSW, aNW, aSE, bgPts, bgCells, armCells int, rxCells, ryCells, t int) {
				if aNE <= 0 || aSW <= 0 || aNW <= 0 || aSE <= 0 {
					return
				}
				if bgPts < 0 {
					bgPts = 0
				}
				rhoWedge := float64(bgPts) / float64(bgCells)
				lamArm := math.Max(rhoWedge, floorCell) * float64(armCells)
				llrNE := day07PoissonLLR(float64(aNE), lamArm)
				llrSW := day07PoissonLLR(float64(aSW), lamArm)
				llrNW := day07PoissonLLR(float64(aNW), lamArm)
				llrSE := day07PoissonLLR(float64(aSE), lamArm)
				minArmLLR := math.Min(math.Min(llrNE, llrSW), math.Min(llrNW, llrSE))
				if minArmLLR > 1.5 {
					sumLLR := llrNE + llrSW + llrNW + llrSE
					sc := minArmLLR + 0.1*(sumLLR-4.0*minArmLLR)
					peaks = append(peaks, day07TemplatePeak{
						cx0:     originX + float64(cx)*cellW,
						cy0:     originY + float64(cy)*cellW,
						rx:      float64(rxCells) * cellW,
						ry:      float64(ryCells) * cellW,
						strokeW: float64(2*t+1) * cellW,
						score:   sc,
					})
				}
			}

			recordVoidCandidate := func(cx, cy, center, aNE, aSW, aNW, aSE, wN, wS, wE, wW, wedgeNS, wedgeEW, armCells, rxCells, ryCells, t int, asp aspectSpec) {
				if wedgeNS <= 0 || wedgeEW <= 0 {
					return
				}
				minWedge := wN
				if wS < minWedge {
					minWedge = wS
				}
				if wE < minWedge {
					minWedge = wE
				}
				if wW < minWedge {
					minWedge = wW
				}
				if minWedge < 4 {
					return
				}
				rhoN := float64(wN) / float64(wedgeNS)
				rhoS := float64(wS) / float64(wedgeNS)
				rhoE := float64(wE) / float64(wedgeEW)
				rhoW := float64(wW) / float64(wedgeEW)
				minRho := math.Min(math.Min(rhoN, rhoS), math.Min(rhoE, rhoW))
				maxRho := math.Max(math.Max(rhoN, rhoS), math.Max(rhoE, rhoW))
				if minRho <= 0 || minRho*5.0 < maxRho {
					return
				}
				lamArm := minRho * float64(armCells)
				lamCenter := minRho * float64((2*t+1)*(2*t+1))
				if float64(center) > math.Max(2.0, 0.45*lamCenter) {
					return
				}
				if float64(aNE) > 0.45*lamArm || float64(aSW) > 0.45*lamArm ||
					float64(aNW) > 0.45*lamArm || float64(aSE) > 0.45*lamArm {
					return
				}
				dNE := day07PoissonDepletionLLR(float64(aNE), lamArm)
				dSW := day07PoissonDepletionLLR(float64(aSW), lamArm)
				dNW := day07PoissonDepletionLLR(float64(aNW), lamArm)
				dSE := day07PoissonDepletionLLR(float64(aSE), lamArm)
				minArmDepl := math.Min(math.Min(dNE, dSW), math.Min(dNW, dSE))
				if minArmDepl >= 5.0 {
					maxArm := aNE
					if aSW > maxArm {
						maxArm = aSW
					}
					if aNW > maxArm {
						maxArm = aNW
					}
					if aSE > maxArm {
						maxArm = aSE
					}
					sumDepl := dNE + dSW + dNW + dSE
					sc := minArmDepl + 0.1*(sumDepl-4.0*minArmDepl)
					voidPeaks = append(voidPeaks, day07VoidPeak{
						cx0:         originX + float64(cx)*cellW,
						cy0:         originY + float64(cy)*cellW,
						rx:          float64(rxCells) * cellW,
						ry:          float64(ryCells) * cellW,
						ax:          asp.ax,
						ay:          asp.ay,
						strokeW:     float64(2*t+1) * cellW,
						minExpected: lamArm,
						minArmDepl:  minArmDepl,
						maxArmPts:   maxArm,
						score:       sc,
					})
				}
			}

			for _, r := range radii {
				if err := ctx.Err(); err != nil {
					return err
				}
				for _, t := range halfWidths {
					if t == 0 && (!checkVoid || r < 7) {
						continue
					}
					if r == 4 && t > 1 {
						continue
					}
					if t > r/3 {
						continue
					}
					step := 1
					if r >= 16 && t >= 1 {
						step = 2
					}
					for _, asp := range aspects {
						if asp.ax == 1 && asp.ay == 1 {
							armCells := (r - t) * (2*t + 1)
							bgCells := (2*r+1)*(2*r+1) - (2*t+1)*(2*t+1) - 4*armCells
							if bgCells <= 0 {
								continue
							}
							wedgeCells := (r - t) * (r - t)
							for cy := r + t; cy < gridSize-r-t; cy += step {
								for cx := r + t; cx < gridSize-r-t; cx += step {
									tot := boxSum(cx-r, cy-r, cx+r, cy+r)
									if tot < 4 {
										continue
									}
									center := boxSum(cx-t, cy-t, cx+t, cy+t)
									aNE, aSW, aNW, aSE := 0, 0, 0, 0
									for k := t + 1; k <= r; k++ {
										aNE += rowSum(cy+k, cx+k-t, cx+k+t)
										aSW += rowSum(cy-k, cx-k-t, cx-k+t)
										aNW += rowSum(cy+k, cx-k-t, cx-k+t)
										aSE += rowSum(cy-k, cx+k-t, cx+k+t)
									}
									if t >= 1 {
										bgPts := tot - center - (aNE + aSW + aNW + aSE)
										recordPosPeak(cx, cy, center, aNE, aSW, aNW, aSE, bgPts, bgCells, armCells, r, r, t)
									}

									if checkVoid && wedgeCells > 0 && float64(center) <= 2.0+0.15*float64(tot) {
										wN, wS, wE, wW := 0, 0, 0, 0
										for k := t + 1; k <= r; k++ {
											lo := cx - k + t + 1
											hi := cx + k - t - 1
											if lo <= hi {
												wN += rowSum(cy+k, lo, hi)
												wS += rowSum(cy-k, lo, hi)
											}
											ylo := cy - k + t + 1
											yhi := cy + k - t - 1
											if ylo <= yhi {
												wE += colSum(cx+k, ylo, yhi)
												wW += colSum(cx-k, ylo, yhi)
											}
										}
										recordVoidCandidate(cx, cy, center, aNE, aSW, aNW, aSE, wN, wS, wE, wW, wedgeCells, wedgeCells, armCells, r, r, t, asp)
									}
								}
							}
						} else if asp.ay > asp.ax {
							rX := (r*asp.ax + asp.ay/2) / asp.ay
							if rX < t+2 {
								continue
							}
							armCells := (r - t) * (2*t + 1)
							bgCells := (2*rX+1)*(2*r+1) - (2*t+1)*(2*t+1) - 4*armCells
							if bgCells <= 0 {
								continue
							}
							wedgeNS, wedgeEW := 0, 0
							if checkVoid {
								for ky := t + 1; ky <= r; ky++ {
									kx := (ky*asp.ax + asp.ay/2) / asp.ay
									if w := 2*(kx-t-1) + 1; w > 0 {
										wedgeNS += w
									}
									if w := rX - (kx + t); w > 0 {
										wedgeEW += 2 * w
									}
								}
								if rX > t {
									wedgeEW += (2*t + 1) * (rX - t)
								}
							}
							for cy := r; cy < gridSize-r; cy += step {
								for cx := rX + t; cx < gridSize-rX-t; cx += step {
									tot := boxSum(cx-rX, cy-r, cx+rX, cy+r)
									if tot < 4 {
										continue
									}
									center := boxSum(cx-t, cy-t, cx+t, cy+t)
									aNE, aSW, aNW, aSE := 0, 0, 0, 0
									for ky := t + 1; ky <= r; ky++ {
										kx := (ky*asp.ax + asp.ay/2) / asp.ay
										aNE += rowSum(cy+ky, cx+kx-t, cx+kx+t)
										aSW += rowSum(cy-ky, cx-kx-t, cx-kx+t)
										aNW += rowSum(cy+ky, cx-kx-t, cx-kx+t)
										aSE += rowSum(cy-ky, cx+kx-t, cx+kx+t)
									}
									if t >= 1 {
										bgPts := tot - center - (aNE + aSW + aNW + aSE)
										recordPosPeak(cx, cy, center, aNE, aSW, aNW, aSE, bgPts, bgCells, armCells, rX, r, t)
									}

									if checkVoid && wedgeNS > 0 && wedgeEW > 0 && float64(center) <= 2.0+0.15*float64(tot) {
										wN, wS, wE, wW := 0, 0, 0, 0
										if rX > t {
											for ky := -t; ky <= t; ky++ {
												wE += rowSum(cy+ky, cx+t+1, cx+rX)
												wW += rowSum(cy+ky, cx-rX, cx-t-1)
											}
										}
										for ky := t + 1; ky <= r; ky++ {
											kx := (ky*asp.ax + asp.ay/2) / asp.ay
											lo := cx - kx + t + 1
											hi := cx + kx - t - 1
											if lo <= hi {
												wN += rowSum(cy+ky, lo, hi)
												wS += rowSum(cy-ky, lo, hi)
											}
											if kx+t+1 <= rX {
												wE += rowSum(cy+ky, cx+kx+t+1, cx+rX)
												wE += rowSum(cy-ky, cx+kx+t+1, cx+rX)
												wW += rowSum(cy+ky, cx-rX, cx-kx-t-1)
												wW += rowSum(cy-ky, cx-rX, cx-kx-t-1)
											}
										}
										recordVoidCandidate(cx, cy, center, aNE, aSW, aNW, aSE, wN, wS, wE, wW, wedgeNS, wedgeEW, armCells, rX, r, t, asp)
									}
								}
							}
						} else {
							rY := (r*asp.ay + asp.ax/2) / asp.ax
							if rY < t+2 {
								continue
							}
							armCells := (r - t) * (2*t + 1)
							bgCells := (2*r+1)*(2*rY+1) - (2*t+1)*(2*t+1) - 4*armCells
							if bgCells <= 0 {
								continue
							}
							wedgeNS, wedgeEW := 0, 0
							if checkVoid {
								for kx := t + 1; kx <= r; kx++ {
									ky := (kx*asp.ay + asp.ax/2) / asp.ax
									if h := 2*(ky-t-1) + 1; h > 0 {
										wedgeEW += h
									}
									if h := rY - (ky + t); h > 0 {
										wedgeNS += 2 * h
									}
								}
								if rY > t {
									wedgeNS += (2*t + 1) * (rY - t)
								}
							}
							for cy := rY + t; cy < gridSize-rY-t; cy += step {
								for cx := r; cx < gridSize-r; cx += step {
									tot := boxSum(cx-r, cy-rY, cx+r, cy+rY)
									if tot < 4 {
										continue
									}
									center := boxSum(cx-t, cy-t, cx+t, cy+t)
									aNE, aSW, aNW, aSE := 0, 0, 0, 0
									for kx := t + 1; kx <= r; kx++ {
										ky := (kx*asp.ay + asp.ax/2) / asp.ax
										aNE += colSum(cx+kx, cy+ky-t, cy+ky+t)
										aSE += colSum(cx+kx, cy-ky-t, cy-ky+t)
										aNW += colSum(cx-kx, cy+ky-t, cy+ky+t)
										aSW += colSum(cx-kx, cy-ky-t, cy-ky+t)
									}
									if t >= 1 {
										bgPts := tot - center - (aNE + aSW + aNW + aSE)
										recordPosPeak(cx, cy, center, aNE, aSW, aNW, aSE, bgPts, bgCells, armCells, r, rY, t)
									}

									if checkVoid && wedgeNS > 0 && wedgeEW > 0 && float64(center) <= 2.0+0.15*float64(tot) {
										wN, wS, wE, wW := 0, 0, 0, 0
										if rY > t {
											for kx := -t; kx <= t; kx++ {
												wN += colSum(cx+kx, cy+t+1, cy+rY)
												wS += colSum(cx+kx, cy-rY, cy-t-1)
											}
										}
										for kx := t + 1; kx <= r; kx++ {
											ky := (kx*asp.ay + asp.ax/2) / asp.ax
											ylo := cy - ky + t + 1
											yhi := cy + ky - t - 1
											if ylo <= yhi {
												wE += colSum(cx+kx, ylo, yhi)
												wW += colSum(cx-kx, ylo, yhi)
											}
											if ky+t+1 <= rY {
												wN += colSum(cx+kx, cy+ky+t+1, cy+rY)
												wN += colSum(cx-kx, cy+ky+t+1, cy+rY)
												wS += colSum(cx+kx, cy-rY, cy-ky-t-1)
												wS += colSum(cx-kx, cy-rY, cy-ky-t-1)
											}
										}
										recordVoidCandidate(cx, cy, center, aNE, aSW, aNW, aSE, wN, wS, wE, wW, wedgeNS, wedgeEW, armCells, r, rY, t, asp)
									}
								}
							}
						}
					}
				}
			}
			return nil
		}

		if err := scanGrid(&rowPref, &colPref, &pref2D, rhoFloorCell, true); err != nil {
			return err
		}

		if maxCell >= 4 {
			var binGrid [gridSize][gridSize]int
			for y := 0; y < gridSize; y++ {
				for x := 0; x < gridSize; x++ {
					if grid[y][x] > 0 {
						binGrid[y][x] = 1
					}
				}
			}
			var binRowPref [gridSize][gridSize + 1]int
			var binColPref [gridSize][gridSize + 1]int
			var binPref2D [gridSize + 1][gridSize + 1]int
			binTotal := buildPrefs(&binGrid, &binRowPref, &binColPref, &binPref2D)
			binFloor := math.Min(rhoFloorCell, float64(binTotal)/float64(gridSize*gridSize))
			if err := scanGrid(&binRowPref, &binColPref, &binPref2D, binFloor, false); err != nil {
				return err
			}
		}

		return nil
	}

	if m >= 20 {
		i05 := int(math.Floor(0.05 * float64(m-1)))
		i95 := int(math.Ceil(0.95 * float64(m-1)))
		cx05 := float64(pts[sortedX[i05]].sx)
		cx95 := float64(pts[sortedX[i95]].sx)
		cy05 := ys[i05]
		cy95 := ys[i95]
		if err := scanBox(cx05, cx95, cy05, cy95); err != nil {
			return nil, err
		}
		coreSpan := math.Max(cx95-cx05, cy95-cy05)
		fullSpan := math.Max(xMax-xMin, yMax-yMin)
		if fullSpan > 1.2*math.Max(coreSpan, 1.0) {
			if err := scanBox(xMin, xMax, yMin, yMax); err != nil {
				return nil, err
			}
		}
		if m >= 40 {
			coreDX := cx95 - cx05
			coreDY := cy95 - cy05
			subBoxes := [4][4]float64{
				{cx05, cx05 + 0.6*coreDX, cy05, cy05 + 0.6*coreDY},
				{cx05 + 0.4*coreDX, cx95, cy05, cy05 + 0.6*coreDY},
				{cx05, cx05 + 0.6*coreDX, cy05 + 0.4*coreDY, cy95},
				{cx05 + 0.4*coreDX, cx95, cy05 + 0.4*coreDY, cy95},
			}
			for _, sb := range subBoxes {
				if day07CountBoxSortedX(pts, sortedX, sb[0], sb[1], sb[2], sb[3]) < 16 {
					continue
				}
				if err := scanBox(sb[0], sb[1], sb[2], sb[3]); err != nil {
					return nil, err
				}
			}

			// Dense-cluster zoom over full map to catch compact X's outside the 5%-95% core.
			if fullSpan > 0 && xMax > xMin && yMax > yMin {
				const coarseN = 12
				var coarseCounts [coarseN][coarseN]int
				dxFull := xMax - xMin + 1e-9
				dyFull := yMax - yMin + 1e-9
				for _, id := range subset {
					px := float64(pts[id].sx)
					py := float64(pts[id].sy)
					cx := int((px - xMin) / dxFull * float64(coarseN))
					cy := int((py - yMin) / dyFull * float64(coarseN))
					if cx < 0 {
						cx = 0
					} else if cx >= coarseN {
						cx = coarseN - 1
					}
					if cy < 0 {
						cy = 0
					} else if cy >= coarseN {
						cy = coarseN - 1
					}
					coarseCounts[cy][cx]++
				}
				type coarseWin struct {
					wx, wy, cnt int
				}
				var wins []coarseWin
				for wy := 0; wy <= coarseN-3; wy++ {
					for wx := 0; wx <= coarseN-3; wx++ {
						cnt := 0
						for dy := 0; dy < 3; dy++ {
							for dx := 0; dx < 3; dx++ {
								cnt += coarseCounts[wy+dy][wx+dx]
							}
						}
						if cnt >= 16 {
							wins = append(wins, coarseWin{wx: wx, wy: wy, cnt: cnt})
						}
					}
				}
				sort.Slice(wins, func(i, j int) bool {
					if wins[i].cnt != wins[j].cnt {
						return wins[i].cnt > wins[j].cnt
					}
					if wins[i].wx != wins[j].wx {
						return wins[i].wx < wins[j].wx
					}
					return wins[i].wy < wins[j].wy
				})
				var keptWins []coarseWin
				for _, w := range wins {
					tooClose := false
					for _, kw := range keptWins {
						if w.wx-kw.wx >= -2 && w.wx-kw.wx <= 2 && w.wy-kw.wy >= -2 && w.wy-kw.wy <= 2 {
							tooClose = true
							break
						}
					}
					if tooClose {
						continue
					}
					keptWins = append(keptWins, w)
					bx0 := xMin + float64(w.wx)*dxFull/float64(coarseN)
					bx1 := xMin + float64(w.wx+3)*dxFull/float64(coarseN)
					by0 := yMin + float64(w.wy)*dyFull/float64(coarseN)
					by1 := yMin + float64(w.wy+3)*dyFull/float64(coarseN)
					wIDs := day07ExtractBoxSortedX(pts, sortedX, bx0, bx1, by0, by1)
					if len(wIDs) >= 16 {
						tx0, tx1 := float64(pts[wIDs[0]].sx), float64(pts[wIDs[0]].sx)
						ty0, ty1 := float64(pts[wIDs[0]].sy), float64(pts[wIDs[0]].sy)
						for _, id := range wIDs[1:] {
							px, py := float64(pts[id].sx), float64(pts[id].sy)
							if px < tx0 {
								tx0 = px
							}
							if px > tx1 {
								tx1 = px
							}
							if py < ty0 {
								ty0 = py
							}
							if py > ty1 {
								ty1 = py
							}
						}
						tSpan := math.Max(tx1-tx0, ty1-ty0)
						if tSpan > 0 && tSpan < 0.55*fullSpan {
							if err := scanBox(tx0, tx1, ty0, ty1); err != nil {
								return nil, err
							}
						}
					}
					if len(keptWins) >= 4 {
						break
					}
				}
			}
		}
	} else {
		if err := scanBox(xMin, xMax, yMin, yMax); err != nil {
			return nil, err
		}
	}

	var distinctVoids []day07VoidPeak
	if len(voidPeaks) > 0 {
		sort.Slice(voidPeaks, func(i, j int) bool {
			return voidPeaks[i].score > voidPeaks[j].score
		})
		for _, vp := range voidPeaks {
			tooClose := false
			for _, kept := range distinctVoids {
				sep := 0.5 * math.Max(math.Max(vp.rx, vp.ry), math.Max(kept.rx, kept.ry))
				if sep < 10.0 {
					sep = 10.0
				}
				if math.Abs(vp.cx0-kept.cx0) <= sep && math.Abs(vp.cy0-kept.cy0) <= sep {
					tooClose = true
					break
				}
			}
			if !tooClose {
				distinctVoids = append(distinctVoids, vp)
				if len(distinctVoids) >= 6 {
					break
				}
			}
		}
	}

	if len(peaks) == 0 {
		return distinctVoids, nil
	}

	sort.Slice(peaks, func(i, j int) bool {
		return peaks[i].score > peaks[j].score
	})

	var distinct []day07TemplatePeak
	for _, pk := range peaks {
		tooClose := false
		for _, kept := range distinct {
			sep := 0.5 * math.Max(math.Max(pk.rx, pk.ry), math.Max(kept.rx, kept.ry))
			if sep < 10.0 {
				sep = 10.0
			}
			if math.Abs(pk.cx0-kept.cx0) <= sep && math.Abs(pk.cy0-kept.cy0) <= sep {
				tooClose = true
				break
			}
		}
		if !tooClose {
			distinct = append(distinct, pk)
			if len(distinct) >= 12 {
				break
			}
		}
	}

	for peakIdx, pk := range distinct {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		scale := 1.35
		localIDs := day07ExtractBoxSortedX(pts, sortedX, pk.cx0-scale*pk.rx, pk.cx0+scale*pk.rx, pk.cy0-scale*pk.ry, pk.cy0+scale*pk.ry)
		if len(localIDs) < 12 {
			scale = 2.0
			localIDs = day07ExtractBoxSortedX(pts, sortedX, pk.cx0-scale*pk.rx, pk.cx0+scale*pk.rx, pk.cy0-scale*pk.ry, pk.cy0+scale*pk.ry)
		}
		if len(localIDs) < 8 {
			continue
		}

		// 1. Localized Tier 1 exact & hollow/solid lines on local subset.
		if peakIdx < 4 && len(localIDs) < len(subset) && len(localIDs) <= 800 {
			posL, negL, err := day07FindTier1Lines(ctx, pts, localIDs, localIDs, true, rhoGlobal)
			if err != nil {
				return nil, err
			}
			toExact := func(l day07ExactLine) day07CandLine {
				eux, euy := day07LineDir(l.a, l.b)
				norm := math.Hypot(float64(eux), float64(euy))
				set := make(map[int]bool, len(l.pts))
				for _, id := range l.pts {
					set[id] = true
				}
				return day07CandLine{
					isExact: true,
					exact:   l,
					ux:      float64(eux) / norm,
					uy:      float64(euy) / norm,
					effW:    l.effW,
					pts:     l.pts,
					inSet:   set,
				}
			}
			posW := make([]day07CandLine, len(posL))
			for i, l := range posL {
				posW[i] = toExact(l)
			}
			negW := make([]day07CandLine, len(negL))
			for i, l := range negL {
				negW[i] = toExact(l)
			}
			for _, l1 := range posW {
				for _, l2 := range negW {
					if cand, ok := day07EvalCandPair(l1, l2, pts, true, rhoGlobal); ok {
						insertTop(cand)
					}
				}
			}
		}

		// 2. Localized clipped IRLS arm fitting + symmetry snap.
		crossHalfX := math.Min(math.Max(2.0, pk.strokeW*0.7), 0.25*pk.rx)
		crossHalfY := math.Min(math.Max(2.0, pk.strokeW*0.7), 0.25*pk.ry)
		slope := pk.ry / math.Max(pk.rx, 1.0)
		if slope < 0.35 {
			slope = 0.35
		} else if slope > 3.0 {
			slope = 3.0
		}
		diagBand := math.Max(12.0, 0.45*math.Hypot(pk.rx, pk.ry))
		var posArmIDs, negArmIDs []int
		for _, id := range localIDs {
			dx := float64(pts[id].sx) - pk.cx0
			dy := float64(pts[id].sy) - pk.cy0
			if math.Abs(dx) <= crossHalfX && math.Abs(dy) <= crossHalfY {
				continue
			}
			if dx*dy > 0 && math.Abs(dy-slope*dx) <= diagBand {
				posArmIDs = append(posArmIDs, id)
			} else if dx*dy < 0 && math.Abs(dy+slope*dx) <= diagBand {
				negArmIDs = append(negArmIDs, id)
			}
		}

		maxR := math.Max(pk.rx, pk.ry)
		tol := math.Max(2.0, math.Min(pk.strokeW*1.1, 0.20*maxR))
		var posLine, negLine day07CandLine
		hasPosLine, hasNegLine := false, false
		if len(posArmIDs) >= 4 {
			if fa, fb, fc, fPos, ok := day07FitOrthogonalTrimmed(pts, posArmIDs, 4.5); ok && fPos {
				ap := day07BuildApproxLineFromPts(true, fa, fb, fc, pts, localIDs, tol, rhoGlobal)
				if len(ap.pts) >= 4 {
					ux, uy := -ap.b, ap.a
					if ux < 0 {
						ux, uy = -ux, -uy
					}
					posLine = day07CandLine{isExact: false, approx: ap, ux: ux, uy: uy, effW: ap.effW, pts: ap.pts, inSet: ap.inlier}
					hasPosLine = true
				}
			}
		}
		if len(negArmIDs) >= 4 {
			if fa, fb, fc, fPos, ok := day07FitOrthogonalTrimmed(pts, negArmIDs, 4.5); ok && !fPos {
				ap := day07BuildApproxLineFromPts(false, fa, fb, fc, pts, localIDs, tol, rhoGlobal)
				if len(ap.pts) >= 4 {
					ux, uy := -ap.b, ap.a
					if ux < 0 {
						ux, uy = -ux, -uy
					}
					negLine = day07CandLine{isExact: false, approx: ap, ux: ux, uy: uy, effW: ap.effW, pts: ap.pts, inSet: ap.inlier}
					hasNegLine = true
				}
			}
		}
		if hasPosLine && hasNegLine {
			if cand, ok := day07EvalCandPair(posLine, negLine, pts, true, rhoGlobal); ok && cand.minArm >= 3 {
				insertTop(cand)
			}
			// Also test exact symmetry center directly on raw diagonal arm sets.
			if mx, my, snapped := day07TrySymmetrySnap(pts, posArmIDs, negArmIDs, int64(math.Round(pk.cx0)), int64(math.Round(pk.cy0)), math.Max(15.0, 0.25*maxR)); snapped {
				if snapCand, okSnap := day07ScoreLinesAtCenter(posLine, negLine, big.NewInt(mx), big.NewInt(my), posLine.ux, posLine.uy, negLine.ux, negLine.uy, pts, true, rhoGlobal); okSnap && snapCand.minArm >= 3 {
					insertTop(snapCand)
				}
			}
		}
	}

	return distinctVoids, nil
}

func day07RefineVoidX(pts []day07ShiftedPt, sortedX []int, vp day07VoidPeak) (int64, int64, float64, bool) {
	slope := 1.0
	if vp.ax > 0 && vp.ay > 0 {
		slope = float64(vp.ay) / float64(vp.ax)
	}
	localIDs := day07ExtractBoxSortedX(pts, sortedX, vp.cx0-1.35*vp.rx, vp.cx0+1.35*vp.rx, vp.cy0-1.35*vp.ry, vp.cy0+1.35*vp.ry)
	if len(localIDs) < 20 {
		return 0, 0, 0, false
	}

	var uTopLeft, uBotRight []float64
	var vTopRight, vBotLeft []float64
	maxX := 1.15 * vp.rx
	maxY := 1.15 * vp.ry
	for _, id := range localIDs {
		dx := float64(pts[id].sx) - vp.cx0
		dy := float64(pts[id].sy) - vp.cy0
		if math.Abs(dx) <= 2.0 && math.Abs(dy) <= 2.0 {
			continue
		}
		if math.Abs(dx) > maxX || math.Abs(dy) > maxY {
			continue
		}
		u := float64(pts[id].sy) - slope*float64(pts[id].sx)
		v := float64(pts[id].sy) + slope*float64(pts[id].sx)
		if dy > slope*math.Abs(dx) {
			uTopLeft = append(uTopLeft, u)
			vTopRight = append(vTopRight, v)
		} else if dy < -slope*math.Abs(dx) {
			uBotRight = append(uBotRight, u)
			vBotLeft = append(vBotLeft, v)
		} else if dx > math.Abs(dy)/slope {
			uBotRight = append(uBotRight, u)
			vTopRight = append(vTopRight, v)
		} else if dx < -math.Abs(dy)/slope {
			uTopLeft = append(uTopLeft, u)
			vBotLeft = append(vBotLeft, v)
		}
	}

	if len(uTopLeft) < 4 || len(uBotRight) < 4 || len(vTopRight) < 4 || len(vBotLeft) < 4 {
		return 0, 0, 0, false
	}
	sort.Float64s(uTopLeft)
	sort.Float64s(uBotRight)
	sort.Float64s(vTopRight)
	sort.Float64s(vBotLeft)

	trimIdx := func(n int) int {
		if n < 30 {
			return 0
		}
		t := n / 40
		if t > 4 {
			t = 4
		}
		return t
	}
	cUpper := uTopLeft[trimIdx(len(uTopLeft))]
	cLower := uBotRight[len(uBotRight)-1-trimIdx(len(uBotRight))]
	dUpper := vTopRight[trimIdx(len(vTopRight))]
	dLower := vBotLeft[len(vBotLeft)-1-trimIdx(len(vBotLeft))]
	if cUpper <= cLower || dUpper <= dLower {
		return 0, 0, 0, false
	}

	cMid := 0.5 * (cUpper + cLower)
	dMid := 0.5 * (dUpper + dLower)
	cxEst := int64(math.Round((dMid - cMid) / (2.0 * slope)))
	cyEst := int64(math.Round(0.5 * (dMid + cMid)))

	// Continuous-space void verification using the interior channel (excluding boundary rows at du == hwU).
	hwU := math.Max(0.5*(cUpper-cLower)-0.5, 0.5)
	hwV := math.Max(0.5*(dUpper-dLower)-0.5, 0.5)
	rx := math.Min(vp.rx, vp.ry/slope)
	ry := slope * rx
	if rx < 4.0 || hwU > 0.40*ry || hwV > 0.40*ry || 2.0*ry <= hwU+hwV {
		return 0, 0, 0, false
	}

	areaArmPos := 2.0*rx*hwU - 0.5*hwU*hwU/slope - hwU*hwV/slope
	areaArmNeg := 2.0*rx*hwV - 0.5*hwV*hwV/slope - hwU*hwV/slope
	rem := 2.0*ry - hwU - hwV
	areaWedge := (rem * rem) / (4.0 * slope)
	if areaArmPos <= 0 || areaArmNeg <= 0 || areaWedge <= 0 {
		return 0, 0, 0, false
	}

	evalVoidAt := func(cx0, cy0 int64) (float64, int, bool) {
		verifyIDs := day07ExtractBoxSortedX(pts, sortedX, float64(cx0)-rx, float64(cx0)+rx, float64(cy0)-ry, float64(cy0)+ry)
		aNE, aSW, aNW, aSE := 0, 0, 0, 0
		wN, wS, wE, wW := 0, 0, 0, 0
		nMinX, nMaxX := math.Inf(1), math.Inf(-1)
		sMinX, sMaxX := math.Inf(1), math.Inf(-1)
		eMinY, eMaxY := math.Inf(1), math.Inf(-1)
		wMinY, wMaxY := math.Inf(1), math.Inf(-1)
		for _, id := range verifyIDs {
			dx := float64(pts[id].sx - cx0)
			dy := float64(pts[id].sy - cy0)
			if math.Abs(dx) > rx || math.Abs(dy) > ry {
				continue
			}
			du := math.Abs(dy - slope*dx)
			dv := math.Abs(dy + slope*dx)
			if du < hwU && dv < hwV {
				continue
			}
			if du < hwU {
				if dx > 0 && dy > 0 {
					aNE++
				} else if dx < 0 && dy < 0 {
					aSW++
				}
			} else if dv < hwV {
				if dx < 0 && dy > 0 {
					aNW++
				} else if dx > 0 && dy < 0 {
					aSE++
				}
			} else {
				if dy > slope*math.Abs(dx) {
					wN++
					if dx < nMinX {
						nMinX = dx
					}
					if dx > nMaxX {
						nMaxX = dx
					}
				} else if dy < -slope*math.Abs(dx) {
					wS++
					if dx < sMinX {
						sMinX = dx
					}
					if dx > sMaxX {
						sMaxX = dx
					}
				} else if dx > math.Abs(dy)/slope {
					wE++
					if dy < eMinY {
						eMinY = dy
					}
					if dy > eMaxY {
						eMaxY = dy
					}
				} else {
					wW++
					if dy < wMinY {
						wMinY = dy
					}
					if dy > wMaxY {
						wMaxY = dy
					}
				}
			}
		}

		minWedge := wN
		if wS < minWedge {
			minWedge = wS
		}
		if wE < minWedge {
			minWedge = wE
		}
		if wW < minWedge {
			minWedge = wW
		}
		maxWedge := wN
		if wS > maxWedge {
			maxWedge = wS
		}
		if wE > maxWedge {
			maxWedge = wE
		}
		if wW > maxWedge {
			maxWedge = wW
		}
		if minWedge < 4 || minWedge*5 < maxWedge {
			return 0, 0, false
		}
		// Each wedge must span across its triangle rather than being a tight isolated blob.
		if nMaxX-nMinX < 0.35*rx || sMaxX-sMinX < 0.35*rx ||
			eMaxY-eMinY < 0.35*ry || wMaxY-wMinY < 0.35*ry {
			return 0, 0, false
		}
		rhoWedge := float64(minWedge) / areaWedge
		lamPos := rhoWedge * areaArmPos
		lamNeg := rhoWedge * areaArmNeg
		dNE := day07PoissonDepletionLLR(float64(aNE), lamPos)
		dSW := day07PoissonDepletionLLR(float64(aSW), lamPos)
		dNW := day07PoissonDepletionLLR(float64(aNW), lamNeg)
		dSE := day07PoissonDepletionLLR(float64(aSE), lamNeg)
		minDepl := math.Min(math.Min(dNE, dSW), math.Min(dNW, dSE))
		if minDepl < 6.0 {
			return 0, 0, false
		}
		return minDepl, aNE + aSW + aNW + aSE, true
	}

	vx, vy := cxEst, cyEst
	bestDepl, bestArms, bestOK := evalVoidAt(cxEst, cyEst)
	if len(localIDs) <= 1200 {
		maxOff := math.Max(8.0, 0.12*math.Max(vp.rx, vp.ry))
		if mx, my, snapped := day07TrySymmetrySnap(pts, localIDs, localIDs, cxEst, cyEst, maxOff); snapped {
			mu := float64(my) - slope*float64(mx)
			mv := float64(my) + slope*float64(mx)
			if mu > cLower && mu < cUpper && mv > dLower && mv < dUpper {
				if snapDepl, snapArms, snapOK := evalVoidAt(mx, my); snapOK &&
					(!bestOK || snapArms < bestArms || (snapArms == bestArms && snapDepl > bestDepl)) {
					vx, vy = mx, my
					bestDepl, bestOK = snapDepl, true
				}
			}
		}
	}
	if !bestOK {
		return 0, 0, 0, false
	}
	return vx, vy, bestDepl, true
}

func day07FindSymmetryCands(ctx context.Context, pts []day07ShiftedPt, subset []int, sortedX []int, rhoGlobal float64, fixedBSize int64, insertTop func(day07XCandidate)) error {
	if len(subset) < 8 {
		return nil
	}
	if fixedBSize < 20 {
		fixedBSize = 20
	}

	ptSet := make(map[day07Int2]int, len(subset))
	for _, id := range subset {
		ptSet[day07Int2{x: pts[id].sx, y: pts[id].sy}] = id
	}

	const symBits = 18
	const symMask = (1 << symBits) - 1
	counts := make([]uint16, 1<<symBits)

	sampleIDs := subset
	if len(subset) > 1000 {
		const targetN = 800
		sampled := make([]int, 0, targetN)
		step := float64(len(subset)) / float64(targetN)
		for i := 0; i < targetN; i++ {
			sampled = append(sampled, subset[int(float64(i)*step)])
		}
		sampleIDs = sampled
	}

	hashCenter := func(mx, my int64) uint32 {
		h := (uint64(mx) * 0x9e3779b97f4a7c15) ^ (uint64(my) * 0xbf58476d1ce4e5b9)
		h ^= h >> 30
		return uint32(h) & symMask
	}

	forEachPair := func(visit func(p1, p2 day07ShiftedPt)) error {
		n := len(sampleIDs)
		for i := 0; i < n; i++ {
			if i&127 == 0 {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			p1 := pts[sampleIDs[i]]
			for j := i + 1; j < n; j++ {
				visit(p1, pts[sampleIDs[j]])
			}
		}
		if len(subset) > 1000 {
			const win = 32
			m := len(sortedX)
			for i := 0; i < m; i++ {
				if i&1023 == 0 {
					if err := ctx.Err(); err != nil {
						return err
					}
				}
				p1 := pts[sortedX[i]]
				lim := i + win
				if lim > m {
					lim = m
				}
				for j := i + 1; j < lim; j++ {
					visit(p1, pts[sortedX[j]])
				}
			}
		}
		return nil
	}

	if err := forEachPair(func(p1, p2 day07ShiftedPt) {
		sx := p1.sx + p2.sx
		sy := p1.sy + p2.sy
		if (sx&1) != 0 || (sy&1) != 0 {
			return
		}
		h := hashCenter(sx>>1, sy>>1)
		if counts[h] < 65535 {
			counts[h]++
		}
	}); err != nil {
		return err
	}

	minPairs := 6
	if len(subset) < 40 {
		minPairs = 4
	}
	minThreshold := uint16(minPairs)

	exactVotes := make(map[day07Int2]int)
	if err := forEachPair(func(p1, p2 day07ShiftedPt) {
		sx := p1.sx + p2.sx
		sy := p1.sy + p2.sy
		if (sx&1) != 0 || (sy&1) != 0 {
			return
		}
		mx := sx >> 1
		my := sy >> 1
		if counts[hashCenter(mx, my)] >= minThreshold {
			exactVotes[day07Int2{x: mx, y: my}]++
		}
	}); err != nil {
		return err
	}

	if len(exactVotes) == 0 {
		return nil
	}

	type symCenter struct {
		c     day07Int2
		votes int
	}
	centers := make([]symCenter, 0, len(exactVotes))
	for k, v := range exactVotes {
		if v >= minPairs {
			centers = append(centers, symCenter{c: k, votes: v})
		}
	}
	if len(centers) == 0 {
		return nil
	}
	sort.Slice(centers, func(i, j int) bool {
		if centers[i].votes != centers[j].votes {
			return centers[i].votes > centers[j].votes
		}
		if centers[i].c.x != centers[j].c.x {
			return centers[i].c.x < centers[j].c.x
		}
		return centers[i].c.y < centers[j].c.y
	})

	var distinct []day07Int2
	bucketCounts := make(map[day07Int2]int, 24)
	for _, sc := range centers {
		bk := day07Int2{x: sc.c.x / fixedBSize, y: sc.c.y / fixedBSize}
		if bucketCounts[bk] >= 2 {
			continue
		}
		tooClose := false
		for _, prev := range distinct {
			dx := sc.c.x - prev.x
			if dx < 0 {
				dx = -dx
			}
			dy := sc.c.y - prev.y
			if dy < 0 {
				dy = -dy
			}
			if dx < 8 && dy < 8 {
				tooClose = true
				break
			}
		}
		if !tooClose {
			bucketCounts[bk]++
			distinct = append(distinct, sc.c)
			if len(distinct) >= 24 {
				break
			}
		}
	}

	fitArmPinned := func(armIDs []int, wantPos bool, mx, my int64, maxR float64) (day07CandLine, bool) {
		var a, b float64
		var okFit bool
		if fa, fb, _, fPos, ok := day07FitOrthogonalTrimmed(pts, armIDs, 3.0); ok && fPos == wantPos {
			a, b, okFit = fa, fb, true
		} else if fa, fb, _, fPos, ok := day07FitOrthogonalWithRatio(pts, armIDs, 1.5); ok && fPos == wantPos {
			a, b, okFit = fa, fb, true
		}
		if !okFit {
			return day07CandLine{}, false
		}
		c := a*float64(mx) + b*float64(my)
		dists := make([]float64, len(armIDs))
		for i, id := range armIDs {
			pt := pts[id]
			dists[i] = math.Abs(a*float64(pt.sx) + b*float64(pt.sy) - c)
		}
		sort.Float64s(dists)
		p85 := dists[(85*(len(dists)-1))/100]
		tol := math.Max(1.0, p85*1.15)
		tolCap := math.Min(math.Max(12.0, 0.16*maxR), 0.28*maxR)
		if tol > tolCap {
			tol = tolCap
		}
		boxR := 1.3 * maxR
		if boxR < 20.0 {
			boxR = 20.0
		}
		localBox := day07ExtractBoxSortedX(pts, sortedX, float64(mx)-boxR, float64(mx)+boxR, float64(my)-boxR, float64(my)+boxR)
		ap := day07BuildApproxLineFromPts(wantPos, a, b, c, pts, localBox, tol, rhoGlobal)
		if len(ap.pts) < 4 {
			return day07CandLine{}, false
		}
		ux, uy := -ap.b, ap.a
		if ux < 0 {
			ux, uy = -ux, -uy
		}
		return day07CandLine{
			isExact: false,
			approx:  ap,
			ux:      ux,
			uy:      uy,
			effW:    ap.effW,
			pts:     ap.pts,
			inSet:   ap.inlier,
		}, true
	}

	for _, ctr := range distinct {
		if err := ctx.Err(); err != nil {
			return err
		}
		mx, my := ctr.x, ctr.y
		var symIDs []int
		qNE, qSW, qNW, qSE := 0, 0, 0, 0
		var posArmIDs, negArmIDs []int
		var symDists []float64

		for _, id := range subset {
			pt := pts[id]
			if pt.sx == mx && pt.sy == my {
				continue
			}
			rx := 2*mx - pt.sx
			ry := 2*my - pt.sy
			if _, ok := ptSet[day07Int2{x: rx, y: ry}]; !ok {
				continue
			}
			symIDs = append(symIDs, id)
			dx := pt.sx - mx
			dy := pt.sy - my
			dist := math.Hypot(float64(dx), float64(dy))
			symDists = append(symDists, dist)
			if dx > 0 && dy > 0 {
				qNE++
				posArmIDs = append(posArmIDs, id)
			} else if dx < 0 && dy < 0 {
				qSW++
				posArmIDs = append(posArmIDs, id)
			} else if dx < 0 && dy > 0 {
				qNW++
				negArmIDs = append(negArmIDs, id)
			} else if dx > 0 && dy < 0 {
				qSE++
				negArmIDs = append(negArmIDs, id)
			}
		}

		if len(symIDs) < 8 || qNE < 2 || qSW < 2 || qNW < 2 || qSE < 2 {
			continue
		}

		sort.Float64s(symDists)
		maxR := symDists[len(symDists)-1]
		if len(symDists) >= 8 {
			p85Dist := symDists[(85*(len(symDists)-1))/100]
			if maxR > 2.0*math.Max(p85Dist, 1.0) {
				maxR = 2.0 * p85Dist
			}
		}
		if maxR < 1.0 {
			maxR = 1.0
		}

		// Sub-check A: O(|symIDs|) exact rays passing through (mx, my).
		rayGroups := make(map[day07Slope][]int)
		for _, id := range symIDs {
			pt := pts[id]
			dx := pt.sx - mx
			dy := pt.sy - my
			if dx == 0 || dy == 0 {
				continue
			}
			g := gcd64(dx, dy)
			a := -dy / g
			b := dx / g
			if a < 0 {
				a = -a
				b = -b
			}
			sl := day07Slope{a: a, b: b}
			rayGroups[sl] = append(rayGroups[sl], id)
		}
		var posRays, negRays []day07CandLine
		for sl, ids := range rayGroups {
			if len(ids) < 4 {
				continue
			}
			norm := math.Hypot(float64(sl.a), float64(sl.b))
			effW := 1.0 / norm
			ux, uy := day07LineDir(sl.a, sl.b)
			var tMin, tMax *big.Int
			set := make(map[int]bool, len(ids))
			for _, id := range ids {
				set[id] = true
				t := day07DotT(pts[id], ux, uy, true)
				if tMin == nil || t.Cmp(tMin) < 0 {
					tMin = t
				}
				if tMax == nil || t.Cmp(tMax) > 0 {
					tMax = t
				}
			}
			span := new(big.Int).Sub(tMax, tMin)
			spanF := math.Max(day07BigIntFloat64(span)/norm, 1.0)
			llrRaw := day07PoissonLLR(float64(len(ids)), rhoGlobal*spanF*effW)
			mdlPen := 2.0 * math.Log(math.Max(norm, 1.0))
			cVal := big.NewInt(sl.a*mx + sl.b*my)
			candLine := day07CandLine{
				isExact: true,
				exact: day07ExactLine{
					a:     sl.a,
					b:     sl.b,
					cNum:  cVal,
					cDen:  1,
					pts:   ids,
					tMin:  tMin,
					tMax:  tMax,
					span:  span,
					effW:  effW,
					llr1D: math.Max(llrRaw-mdlPen, 0),
				},
				ux:    float64(ux) / norm,
				uy:    float64(uy) / norm,
				effW:  effW,
				pts:   ids,
				inSet: set,
			}
			if sl.b < 0 {
				posRays = append(posRays, candLine)
			} else {
				negRays = append(negRays, candLine)
			}
		}
		sortRays := func(rays []day07CandLine) []day07CandLine {
			sort.Slice(rays, func(i, j int) bool {
				if len(rays[i].pts) != len(rays[j].pts) {
					return len(rays[i].pts) > len(rays[j].pts)
				}
				return rays[i].exact.llr1D > rays[j].exact.llr1D
			})
			if len(rays) > 12 {
				return rays[:12]
			}
			return rays
		}
		posRays = sortRays(posRays)
		negRays = sortRays(negRays)
		for _, l1 := range posRays {
			for _, l2 := range negRays {
				if cand, ok := day07EvalCandPair(l1, l2, pts, true, rhoGlobal); ok {
					insertTop(cand)
				}
			}
		}

		// Sub-check B: trimmed arm fitting pinned to exact (mx, my).
		if len(posArmIDs) >= 4 && len(negArmIDs) >= 4 {
			posLine, okPos := fitArmPinned(posArmIDs, true, mx, my, maxR)
			negLine, okNeg := fitArmPinned(negArmIDs, false, mx, my, maxR)
			if okPos && okNeg {
				if cand, ok := day07ScoreLinesAtCenter(posLine, negLine, big.NewInt(mx), big.NewInt(my), posLine.ux, posLine.uy, negLine.ux, negLine.uy, pts, true, rhoGlobal); ok && cand.minArm >= 2 {
					cand.isExact = true
					insertTop(cand)
				}
			}
		}
	}

	return nil
}

func day07LocalLatticeStep(pts []day07ShiftedPt, bgIDs []int, a, b int64) float64 {
	if len(bgIDs) < 6 {
		return 1.0
	}
	ds := make([]int64, len(bgIDs))
	for i, id := range bgIDs {
		pt := pts[id]
		ds[i] = a*pt.sx + b*pt.sy
	}
	moduli := []int64{20, 16, 12, 10, 8, 6, 5, 4, 3, 2}
	for _, g := range moduli {
		var resCounts [20]int
		bestR, bestCnt := int64(0), 0
		for _, d := range ds {
			r := ((d % g) + g) % g
			resCounts[r]++
			if resCounts[r] > bestCnt {
				bestCnt = resCounts[r]
				bestR = r
			}
		}
		if bestCnt*5 >= len(ds)*4 {
			distinct := make(map[int64]bool, 8)
			for _, d := range ds {
				if ((d%g)+g)%g == bestR {
					distinct[d] = true
					if len(distinct) >= 6 {
						return float64(g)
					}
				}
			}
		}
	}

	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	var gaps []int64
	for i := 1; i < len(ds); i++ {
		if diff := ds[i] - ds[i-1]; diff > 0 {
			gaps = append(gaps, diff)
		}
	}
	if len(gaps) >= 8 {
		sortedGaps := make([]int64, len(gaps))
		copy(sortedGaps, gaps)
		sort.Slice(sortedGaps, func(i, j int) bool { return sortedGaps[i] < sortedGaps[j] })
		g0 := sortedGaps[len(sortedGaps)/4]
		if g0 >= 2 {
			divCnt := 0
			for _, gp := range gaps {
				if gp%g0 == 0 {
					divCnt++
				}
			}
			if divCnt*10 >= len(gaps)*7 {
				return float64(g0)
			}
		}
	}
	return 1.0
}

func day07ParallelLineBaseline(pts []day07ShiftedPt, bgIDs []int, a, b int64, cxS, cyS, ux, uy, r float64) (float64, float64) {
	norm := math.Hypot(float64(a), float64(b))
	if norm <= 0 {
		return 0, 0
	}
	dCenter := float64(a)*cxS + float64(b)*cyS
	maxPerp := math.Max(0.45*r, 20.0)
	leftCounts := make(map[int64]int)
	rightCounts := make(map[int64]int)
	for _, id := range bgIDs {
		pt := pts[id]
		t := ux*(float64(pt.sx)-cxS) + uy*(float64(pt.sy)-cyS)
		if math.Abs(t) > r || math.Abs(t) < 1e-6 {
			continue
		}
		d := a*pt.sx + b*pt.sy
		if math.Abs(float64(d)-dCenter)/norm > maxPerp {
			continue
		}
		if t < 0 {
			leftCounts[d]++
		} else {
			rightCounts[d]++
		}
	}
	thirdLargest := func(m map[int64]int) float64 {
		if len(m) < 4 {
			return 0
		}
		vals := make([]int, 0, len(m))
		for _, c := range m {
			vals = append(vals, c)
		}
		sort.Sort(sort.Reverse(sort.IntSlice(vals)))
		return float64(vals[2])
	}
	return thirdLargest(leftCounts), thirdLargest(rightCounts)
}

func day07RescoreLocalDensity(cand day07XCandidate, pts []day07ShiftedPt, sortedX []int, rhoGlobal, globalArea float64) (day07XCandidate, bool) {
	halfOuter := 1.5 * cand.bestR
	halfInner := 1.05 * cand.bestR
	halfCore := 0.70 * cand.bestR
	halfTight := 0.35 * cand.bestR
	xLo := cand.cxS - halfOuter
	xHi := cand.cxS + halfOuter
	yLo := cand.cyS - halfOuter
	yHi := cand.cyS + halfOuter
	xInLo := cand.cxS - halfInner
	xInHi := cand.cxS + halfInner
	yInLo := cand.cyS - halfInner
	yInHi := cand.cyS + halfInner
	xCoreLo := cand.cxS - halfCore
	xCoreHi := cand.cxS + halfCore
	yCoreLo := cand.cyS - halfCore
	yCoreHi := cand.cyS + halfCore
	xTightLo := cand.cxS - halfTight
	xTightHi := cand.cxS + halfTight
	yTightLo := cand.cyS - halfTight
	yTightHi := cand.cyS + halfTight

	startIdx := sort.Search(len(sortedX), func(i int) bool {
		return float64(pts[sortedX[i]].sx) >= xLo
	})
	nBgOuter := 0
	nBgInner := 0
	nBgCore := 0
	nBgTight := 0
	var bgInnerIDs []int
	for i := startIdx; i < len(sortedX); i++ {
		id := sortedX[i]
		px := float64(pts[id].sx)
		if px > xHi {
			break
		}
		py := float64(pts[id].sy)
		if py < yLo || py > yHi {
			continue
		}
		if cand.l1Set[id] || cand.l2Set[id] {
			continue
		}
		nBgOuter++
		if px >= xInLo && px <= xInHi && py >= yInLo && py <= yInHi {
			nBgInner++
			bgInnerIDs = append(bgInnerIDs, id)
			if px >= xCoreLo && px <= xCoreHi && py >= yCoreLo && py <= yCoreHi {
				nBgCore++
				if px >= xTightLo && px <= xTightHi && py >= yTightLo && py <= yTightHi {
					nBgTight++
				}
			}
		}
	}

	r := math.Max(cand.bestR, 1.0)
	w1Eff := cand.w1Eff
	w2Eff := cand.w2Eff
	if cand.isExact1 && len(bgInnerIDs) >= 6 {
		norm1 := math.Hypot(float64(cand.ea1), float64(cand.eb1))
		if norm1 > 0 {
			step1 := day07LocalLatticeStep(pts, bgInnerIDs, cand.ea1, cand.eb1)
			mult1 := 1.0
			if cand.isHollow1 {
				mult1 = 2.0
			}
			w1Eff = math.Max(w1Eff, mult1*step1/norm1)
		}
	}
	if cand.isExact2 && len(bgInnerIDs) >= 6 {
		norm2 := math.Hypot(float64(cand.ea2), float64(cand.eb2))
		if norm2 > 0 {
			step2 := day07LocalLatticeStep(pts, bgInnerIDs, cand.ea2, cand.eb2)
			mult2 := 1.0
			if cand.isHollow2 {
				mult2 = 2.0
			}
			w2Eff = math.Max(w2Eff, mult2*step2/norm2)
		}
	}

	areaOuter := math.Max(9.0*r*r-3.9*r*(w1Eff+w2Eff)+w1Eff*w2Eff, 0.15*9.0*r*r)
	areaInner := math.Max(4.41*r*r-2.73*r*(w1Eff+w2Eff)+w1Eff*w2Eff, 0.15*4.41*r*r)
	rhoLocal := math.Max(float64(nBgOuter)/areaOuter, float64(nBgInner)/areaInner)
	areaCore := math.Max(1.96*r*r-1.82*r*(w1Eff+w2Eff)+w1Eff*w2Eff, 0.10*1.96*r*r)
	if nBgCore >= 3 && areaCore >= 0.15*1.96*r*r {
		rhoCore := float64(nBgCore) / areaCore
		if rhoCore > rhoLocal {
			rhoLocal = rhoCore
		}
	}
	areaTight := 0.49*r*r - 0.91*r*(w1Eff+w2Eff) + w1Eff*w2Eff
	if nBgTight >= 6 && areaTight >= 0.25*0.49*r*r {
		rhoTight := float64(nBgTight) / areaTight
		if rhoTight > rhoLocal {
			rhoLocal = rhoTight
		}
	}
	rhoEff := math.Max(rhoGlobal, rhoLocal)
	rhoEff1 := rhoEff
	rhoEff2 := rhoEff

	if (cand.u1x != 0 || cand.u1y != 0) && (cand.u2x != 0 || cand.u2y != 0) && len(bgInnerIDs) >= 4 {
		n1x, n1y := -cand.u1y, cand.u1x
		n2x, n2y := -cand.u2y, cand.u2x
		halfW1 := 0.5 * w1Eff
		halfW2 := 0.5 * w2Eff
		exclW1 := math.Max(halfW1, 1.5)
		exclW2 := math.Max(halfW2, 1.5)
		flankMax1 := math.Min(0.45*r, math.Max(4.0*w1Eff, 12.0))
		flankMax2 := math.Min(0.45*r, math.Max(4.0*w2Eff, 12.0))
		nFlank1, nFlank2 := 0, 0
		for _, id := range bgInnerIDs {
			dx := float64(pts[id].sx) - cand.cxS
			dy := float64(pts[id].sy) - cand.cyS
			t1 := math.Abs(cand.u1x*dx + cand.u1y*dy)
			d1 := math.Abs(n1x*dx + n1y*dy)
			t2 := math.Abs(cand.u2x*dx + cand.u2y*dy)
			d2 := math.Abs(n2x*dx + n2y*dy)
			if flankMax1 > halfW1+0.5 && t1 >= 0.15*r && t1 <= r && d1 > halfW1 && d1 <= flankMax1 && d2 > exclW2 {
				nFlank1++
			}
			if flankMax2 > halfW2+0.5 && t2 >= 0.15*r && t2 <= r && d2 > halfW2 && d2 <= flankMax2 && d1 > exclW1 {
				nFlank2++
			}
		}
		if nFlank1 >= 4 && flankMax1 > halfW1+0.5 {
			flankArea1 := math.Max(3.4*r*(flankMax1-halfW1), 1.0)
			if rhoF1 := float64(nFlank1) / flankArea1; rhoF1 > rhoEff1 {
				rhoEff1 = rhoF1
			}
		}
		if nFlank2 >= 4 && flankMax2 > halfW2+0.5 {
			flankArea2 := math.Max(3.4*r*(flankMax2-halfW2), 1.0)
			if rhoF2 := float64(nFlank2) / flankArea2; rhoF2 > rhoEff2 {
				rhoEff2 = rhoF2
			}
		}
	}

	lam1L := rhoEff1 * r * w1Eff
	lam1R := lam1L
	lam2L := rhoEff2 * r * w2Eff
	lam2R := lam2L
	if cand.isExact1 && len(bgInnerIDs) >= 12 {
		p3L, p3R := day07ParallelLineBaseline(pts, bgInnerIDs, cand.ea1, cand.eb1, cand.cxS, cand.cyS, cand.u1x, cand.u1y, r)
		lam1L = math.Max(lam1L, p3L)
		lam1R = math.Max(lam1R, p3R)
	}
	if cand.isExact2 && len(bgInnerIDs) >= 12 {
		p3L, p3R := day07ParallelLineBaseline(pts, bgInnerIDs, cand.ea2, cand.eb2, cand.cxS, cand.cyS, cand.u2x, cand.u2y, r)
		lam2L = math.Max(lam2L, p3L)
		lam2R = math.Max(lam2R, p3R)
	}

	llr1L := day07PoissonLLR(float64(cand.k1L), lam1L)
	llr1R := day07PoissonLLR(float64(cand.k1R), lam1R)
	llr2L := day07PoissonLLR(float64(cand.k2L), lam2L)
	llr2R := day07PoissonLLR(float64(cand.k2R), lam2R)
	minArmLLR := math.Min(math.Min(llr1L, llr1R), math.Min(llr2L, llr2R))
	if minArmLLR <= 0 {
		return day07XCandidate{}, false
	}
	sumLLR := llr1L + llr1R + llr2L + llr2R
	excessLLR := sumLLR - 4.0*minArmLLR
	if excessLLR > 4.0*minArmLLR {
		excessLLR = 4.0 * minArmLLR
	}

	adjMin := minArmLLR
	if len(sortedX) >= 30 && globalArea > 0 {
		lePen := 0.25 * math.Log(math.Max(globalArea/math.Max(4.0*r*r, 1.0), 1.0))
		adjMin = math.Max(minArmLLR-lePen, 0.01*minArmLLR)
	}

	cand.w1Eff = w1Eff
	cand.w2Eff = w2Eff
	cand.minArmLLR = adjMin
	cand.score = (adjMin + 0.15*excessLLR) * cand.balFactor * cand.symmFac
	cand.localPurity = float64(cand.totalPts) / math.Max(float64(cand.totalPts+nBgInner), 1.0)
	return cand, true
}

func day07SpatialDedupCands(cands []day07XCandidate, small bool, fixedBSize int64, maxPerBucket, maxTotal int) []day07XCandidate {
	sort.Slice(cands, func(i, j int) bool {
		return day07CandidateBetter(cands[i], cands[j])
	})
	if !small {
		if len(cands) > maxTotal {
			return cands[:maxTotal]
		}
		return cands
	}
	if fixedBSize < 20 {
		fixedBSize = 20
	}
	bucketCounts := make(map[day07Int2]int, len(cands))
	kept := make([]day07XCandidate, 0, maxTotal)
	for _, cand := range cands {
		bk := day07Int2{
			x: cand.cx.Int64() / fixedBSize,
			y: cand.cy.Int64() / fixedBSize,
		}
		if bucketCounts[bk] >= maxPerBucket {
			continue
		}
		bucketCounts[bk]++
		kept = append(kept, cand)
		if len(kept) >= maxTotal {
			break
		}
	}
	return kept
}

func day07FindGiantXForSubset(ctx context.Context, pts []day07ShiftedPt, subset []int, small bool) (day07XCandidate, bool, error) {
	if len(subset) < 4 {
		return day07XCandidate{}, false, nil
	}

	rhoGlobal, rhoBase, robustSpan, globalArea, sortedX := day07SubsetDensity(pts, subset, small)
	fixedBSize := int64(robustSpan / 24.0)
	if fixedBSize < 20 {
		fixedBSize = 20
	}

	posExact, negExact, err := day07FindTier1Lines(ctx, pts, subset, sortedX, small, rhoBase)
	if err != nil {
		return day07XCandidate{}, false, err
	}

	toExactCand := func(l day07ExactLine) day07CandLine {
		eux, euy := day07LineDir(l.a, l.b)
		norm := math.Hypot(float64(eux), float64(euy))
		set := make(map[int]bool, len(l.pts))
		for _, id := range l.pts {
			set[id] = true
		}
		return day07CandLine{
			isExact: true,
			exact:   l,
			ux:      float64(eux) / norm,
			uy:      float64(euy) / norm,
			effW:    l.effW,
			pts:     l.pts,
			inSet:   set,
		}
	}

	posExactWrapped := make([]day07CandLine, len(posExact))
	for i, l := range posExact {
		posExactWrapped[i] = toExactCand(l)
	}
	negExactWrapped := make([]day07CandLine, len(negExact))
	for i, l := range negExact {
		negExactWrapped[i] = toExactCand(l)
	}

	var topCands []day07XCandidate
	insertTop := func(cand day07XCandidate) {
		topCands = append(topCands, cand)
		if len(topCands) > 400 {
			topCands = day07SpatialDedupCands(topCands, small, fixedBSize, 3, 240)
		}
	}

	for _, l1 := range posExactWrapped {
		if err := ctx.Err(); err != nil {
			return day07XCandidate{}, false, err
		}
		for _, l2 := range negExactWrapped {
			if cand, ok := day07EvalCandPair(l1, l2, pts, small, rhoBase); ok {
				insertTop(cand)
			}
		}
	}

	var voidPeaks []day07VoidPeak

	// Run Tier 2, multi-scale 2D template detector, and 180-degree symmetry voter when small && len(subset) >= 8.
	if small && len(subset) >= 8 {
		posApprox, negApprox, err := day07FindTier2Lines(ctx, pts, subset, sortedX, rhoBase, robustSpan)
		if err != nil {
			return day07XCandidate{}, false, err
		}
		toApproxCand := func(l day07ApproxLine) day07CandLine {
			ux, uy := -l.b, l.a
			if ux < 0 {
				ux, uy = -ux, -uy
			}
			return day07CandLine{
				isExact: false,
				approx:  l,
				ux:      ux,
				uy:      uy,
				effW:    l.effW,
				pts:     l.pts,
				inSet:   l.inlier,
			}
		}
		posApproxWrapped := make([]day07CandLine, len(posApprox))
		for i, l := range posApprox {
			posApproxWrapped[i] = toApproxCand(l)
		}
		negApproxWrapped := make([]day07CandLine, len(negApprox))
		for i, l := range negApprox {
			negApproxWrapped[i] = toApproxCand(l)
		}

		for _, l1 := range posApproxWrapped {
			if err := ctx.Err(); err != nil {
				return day07XCandidate{}, false, err
			}
			for _, l2 := range negApproxWrapped {
				if cand, ok := day07EvalCandPair(l1, l2, pts, small, rhoBase); ok && cand.minArm >= 3 {
					insertTop(cand)
				}
			}
		}

		voidPeaks, err = day07Find2DTemplateCands(ctx, pts, subset, sortedX, rhoGlobal, insertTop)
		if err != nil {
			return day07XCandidate{}, false, err
		}

		if err := day07FindSymmetryCands(ctx, pts, subset, sortedX, rhoGlobal, fixedBSize, insertTop); err != nil {
			return day07XCandidate{}, false, err
		}
	}

	var best day07XCandidate
	found := false

	if len(topCands) > 0 {
		// Spatially deduplicate before local-density rescoring so dense clusters cannot evict other regions.
		toRescore := day07SpatialDedupCands(topCands, small, fixedBSize, 3, 200)

		for _, cand := range toRescore {
			rescored := cand
			if small {
				var ok bool
				rescored, ok = day07RescoreLocalDensity(cand, pts, sortedX, rhoGlobal, globalArea)
				if !ok {
					continue
				}
			}
			if !found || day07CandidateBetter(rescored, best) {
				best = rescored
				found = true
			}
		}
	}

	// Unified Void-X comparison using continuous-space Poisson depletion LLR.
	for _, vp := range voidPeaks {
		if vx, vy, minArmDepl, ok := day07RefineVoidX(pts, sortedX, vp); ok && minArmDepl >= 8.0 {
			symmRank := 1
			symmFac := 1.08
			if vp.ax == vp.ay {
				symmRank = 2
				symmFac = 1.15
			}
			voidCand := day07XCandidate{
				score:       minArmDepl * symmFac,
				minArmLLR:   minArmDepl,
				minArm:      4,
				symmRank:    symmRank,
				totalPts:    16,
				bestR:       math.Max(vp.rx, vp.ry),
				cx:          big.NewInt(vx),
				cy:          big.NewInt(vy),
				cxS:         float64(vx),
				cyS:         float64(vy),
				isVoid:      true,
				localPurity: 0.90,
			}
			if !found || voidCand.score > best.score {
				best = voidCand
				found = true
			}
		}
	}

	if found {
		best.subsetPurity = float64(best.totalPts) / math.Max(float64(len(subset)), 1.0)
	}

	return best, found, nil
}

func findDay07GiantX(ctx context.Context, allPoints []day07IntPoint, subsets [][]day07IntPoint) (day07IntPoint, error) {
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

	allIDs := make([]int, len(pts))
	for i := range allIDs {
		allIDs[i] = i
	}
	mapSubsetIDs := func(subsetPts []day07IntPoint) []int {
		ids := make([]int, 0, len(subsetPts))
		for _, p := range subsetPts {
			if id, ok := ptIndex[p.x.String()+","+p.y.String()]; ok {
				ids = append(ids, id)
			}
		}
		sort.Ints(ids)
		return ids
	}

	allBest, allFound, err := day07FindGiantXForSubset(ctx, pts, allIDs, small)
	if err != nil {
		return day07IntPoint{}, err
	}

	chosen := allBest
	chosenFound := allFound

	seenSubsets := make(map[string]bool)
	subsetFingerprint := func(ids []int) string {
		var sb strings.Builder
		fmt.Fprintf(&sb, "%d:", len(ids))
		for _, id := range ids {
			fmt.Fprintf(&sb, "%d,", id)
		}
		return sb.String()
	}

	considerSubset := func(subIDs []int) error {
		if len(subIDs) < 4 || len(subIDs) >= len(allIDs) {
			return nil
		}
		fp := subsetFingerprint(subIDs)
		if seenSubsets[fp] {
			return nil
		}
		seenSubsets[fp] = true

		subBest, subFound, err := day07FindGiantXForSubset(ctx, pts, subIDs, small)
		if err != nil {
			return err
		}
		if !subFound || subBest.minArm < 2 {
			return nil
		}

		accept := false
		if !chosenFound {
			accept = true
		} else {
			threshold := chosen.score
			if chosen.minArmLLR >= 12.0 {
				threshold = chosen.score * 1.10
			}
			if subBest.score > threshold {
				accept = true
			} else if subBest.minArm >= 4 && subBest.minArmLLR >= 12.0 &&
				subBest.subsetPurity >= 0.55 && subBest.localPurity >= 0.75 &&
				!chosen.isVoid && chosen.localPurity < 0.45 && subBest.minArmLLR >= chosen.minArmLLR*0.30 {
				// Clean-subset purity override.
				accept = true
			} else if subBest.minArm >= 3 && subBest.minArmLLR >= 12.0 &&
				subBest.localPurity >= 0.75 && subBest.isExact &&
				(!chosen.isExact || chosen.localPurity < 0.55) &&
				math.Hypot(subBest.cxS-chosen.cxS, subBest.cyS-chosen.cyS) <= math.Max(chosen.bestR, subBest.bestR) {
				// Same-region exact-refinement override.
				accept = true
			}
		}

		if accept {
			chosen = subBest
			chosenFound = true
		}
		return nil
	}

	for _, sub := range subsets {
		if err := considerSubset(mapSubsetIDs(sub)); err != nil {
			return day07IntPoint{}, err
		}
	}

	if !chosenFound {
		return day07IntPoint{}, fmt.Errorf("y2026 day07: no giant X found among %d locations", len(allPoints))
	}

	return day07IntPoint{
		x: new(big.Int).Add(chosen.cx, origin.x),
		y: new(big.Int).Add(chosen.cy, origin.y),
	}, nil
}

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	rules, err := parseDay07Rules(ctx, input)
	if err != nil {
		return "", err
	}

	known, sinks, compID, err := solveAllDay07Locations(ctx, rules)
	if err != nil {
		return "", err
	}

	var shovelVars map[string]bool
	if comp, compErr := collectDay07ShovelComponent(ctx, rules); compErr == nil {
		shovelVars = make(map[string]bool)
		for _, r := range comp {
			for _, v := range day07RuleVars(r) {
				shovelVars[v] = true
			}
		}
	}

	dedup := func(filter func(name string) bool) []day07IntPoint {
		seen := make(map[string]bool)
		var out []day07IntPoint
		for name, pt := range known {
			if filter != nil && !filter(name) {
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

	allPoints := dedup(nil)
	var subsets [][]day07IntPoint
	addSubset := func(sub []day07IntPoint, maxFrac bool) {
		if len(sub) < 4 || len(sub) >= len(allPoints) {
			return
		}
		if maxFrac && len(allPoints) >= 20 && len(sub)*10 >= len(allPoints)*9 {
			return
		}
		subsets = append(subsets, sub)
	}
	addSubset(dedup(func(name string) bool { return sinks[name] }), false)
	if len(shovelVars) > 0 {
		addSubset(dedup(func(name string) bool { return !shovelVars[name] }), false)
		addSubset(dedup(func(name string) bool { return sinks[name] && !shovelVars[name] }), false)
		addSubset(dedup(func(name string) bool { return shovelVars[name] }), true)
	}

	atVars := make(map[string]bool)
	betweenVars := make(map[string]bool)
	for _, r := range rules {
		switch r.kind {
		case day07At:
			atVars[r.target] = true
		case day07Between:
			betweenVars[r.target] = true
		}
	}
	if len(atVars) > 0 {
		addSubset(dedup(func(name string) bool { return atVars[name] }), true)
	}
	if len(betweenVars) > 0 {
		addSubset(dedup(func(name string) bool { return betweenVars[name] }), true)
	}

	ptNameCounts := make(map[string]int)
	for _, pt := range known {
		if !pt.x.IsInt() || !pt.y.IsInt() {
			continue
		}
		key := pt.x.Num().String() + "," + pt.y.Num().String()
		ptNameCounts[key]++
	}
	var multiPts []day07IntPoint
	multiSeen := make(map[string]bool)
	for _, pt := range known {
		if !pt.x.IsInt() || !pt.y.IsInt() {
			continue
		}
		xi := pt.x.Num()
		yi := pt.y.Num()
		key := xi.String() + "," + yi.String()
		if ptNameCounts[key] >= 2 && !multiSeen[key] {
			multiSeen[key] = true
			multiPts = append(multiPts, day07IntPoint{x: new(big.Int).Set(xi), y: new(big.Int).Set(yi)})
		}
	}
	if len(multiPts) >= 4 {
		sort.Slice(multiPts, func(i, j int) bool {
			if cmp := multiPts[i].x.Cmp(multiPts[j].x); cmp != 0 {
				return cmp < 0
			}
			return multiPts[i].y.Cmp(multiPts[j].y) < 0
		})
		addSubset(multiPts, true)
	}

	// Up to top 8 largest non-SHOVEL connected components with >= 8 unique integer points.
	compPtCounts := make(map[int]map[string]bool)
	for name, pt := range known {
		if len(shovelVars) > 0 && shovelVars[name] {
			continue
		}
		if !pt.x.IsInt() || !pt.y.IsInt() {
			continue
		}
		cid := compID[name]
		if cid == 0 {
			continue
		}
		key := pt.x.Num().String() + "," + pt.y.Num().String()
		if compPtCounts[cid] == nil {
			compPtCounts[cid] = make(map[string]bool)
		}
		compPtCounts[cid][key] = true
	}
	type compRank struct {
		cid int
		cnt int
	}
	var rankedComps []compRank
	for cid, ptsMap := range compPtCounts {
		if len(ptsMap) >= 8 {
			rankedComps = append(rankedComps, compRank{cid: cid, cnt: len(ptsMap)})
		}
	}
	sort.Slice(rankedComps, func(i, j int) bool {
		if rankedComps[i].cnt != rankedComps[j].cnt {
			return rankedComps[i].cnt > rankedComps[j].cnt
		}
		return rankedComps[i].cid < rankedComps[j].cid
	})
	if len(rankedComps) > 8 {
		rankedComps = rankedComps[:8]
	}
	for _, rc := range rankedComps {
		cid := rc.cid
		subsets = append(subsets, dedup(func(name string) bool {
			return (len(shovelVars) == 0 || !shovelVars[name]) && compID[name] == cid
		}))
	}

	center, err := findDay07GiantX(ctx, allPoints, subsets)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s,%s", center.x.String(), center.y.String()), nil
}
