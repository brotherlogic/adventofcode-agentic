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

// --- Part 2 Clean-Slate Solver ---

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

// solveDay07ResidualComponent solves an anchored residual linear system using unit propagation,
// optional degree-1 peeling (for large systems), Markowitz Gauss-Jordan RREF, and lossless unwinding.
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
	allVarNames := make([]string, 0, len(colRows))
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
					tRow.coeffs[u] = new(big.Rat).Neg(delta)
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

type day07ResolvedData struct {
	known       map[string]day07Point
	rules       []day07Rule
	allVars     map[string]bool
	sinks       map[string]bool
	atVars      map[string]bool
	fromVars    map[string]bool
	betweenVars map[string]bool
	shovelVars  map[string]bool
	compID      map[string]int
}

func solveAllDay07LocationsV3(ctx context.Context, rules []day07Rule) (day07ResolvedData, error) {
	adj := make(map[string][]int)
	allVars := make(map[string]bool)
	targets := make(map[string]bool)
	referenced := make(map[string]bool)
	atVars := make(map[string]bool)
	fromVars := make(map[string]bool)
	betweenVars := make(map[string]bool)

	for idx, r := range rules {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day07ResolvedData{}, err
			}
		}
		targets[r.target] = true
		switch r.kind {
		case day07At:
			atVars[r.target] = true
		case day07Offset:
			fromVars[r.target] = true
		case day07Between:
			betweenVars[r.target] = true
		}
		if r.ref1 != "" && r.ref1 != r.target {
			referenced[r.ref1] = true
		}
		if r.ref2 != "" && r.ref2 != r.target {
			referenced[r.ref2] = true
		}
		for _, v := range day07RuleVars(r) {
			allVars[v] = true
			adj[v] = append(adj[v], idx)
		}
	}

	sinks := make(map[string]bool)
	for name := range targets {
		if !referenced[name] {
			sinks[name] = true
		}
	}

	var shovelVars map[string]bool
	if comp, compErr := collectDay07ShovelComponent(ctx, rules); compErr == nil {
		shovelVars = make(map[string]bool)
		for _, r := range comp {
			for _, v := range day07RuleVars(r) {
				shovelVars[v] = true
			}
		}
	} else if ctx.Err() != nil {
		return day07ResolvedData{}, ctx.Err()
	}

	varNames := make([]string, 0, len(adj))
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
			return day07ResolvedData{}, err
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
				return day07ResolvedData{}, err
			}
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
					continue
				}

				solved, err := solveDay07ResidualComponent(ctx, resCompEqs)
				if err != nil {
					if ctx.Err() != nil {
						return day07ResolvedData{}, err
					}
					continue
				}
				for k, pt := range solved {
					compSolved[k] = pt
				}
			}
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

	return day07ResolvedData{
		known:       allKnown,
		rules:       rules,
		allVars:     allVars,
		sinks:       sinks,
		atVars:      atVars,
		fromVars:    fromVars,
		betweenVars: betweenVars,
		shovelVars:  shovelVars,
		compID:      compID,
	}, nil
}

type day07IntPoint struct {
	x *big.Int
	y *big.Int
}

type day07Int2 struct {
	x int64
	y int64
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
	isBand   bool
	isHollow bool
}

type day07ApproxLine struct {
	a      float64
	b      float64
	c      float64
	pos    bool
	tol    float64
	effW   float64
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
	score          float64
	minArmLLR      float64
	minArm         int
	symmRank       int
	symmFac        float64
	symmPairedFrac float64
	totalPts       int
	bestR          float64
	cx             *big.Int
	cy             *big.Int
	cxS            float64
	cyS            float64
	k1L            int
	k1R            int
	k2L            int
	k2R            int
	w1Eff          float64
	w2Eff          float64
	u1x            float64
	u1y            float64
	u2x            float64
	u2y            float64
	isExact        bool
	isThinExact    bool
	isExact1       bool
	isExact2       bool
	ea1            int64
	eb1            int64
	ea2            int64
	eb2            int64
	isHollow1      bool
	isHollow2      bool
	isSymmShape    bool
	isVoid         bool
	balFactor      float64
	localPurity    float64
	l1Set          map[int]bool
	l2Set          map[int]bool
	tier           int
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
	return new(big.Int).GCD(nil, nil, new(big.Int).Abs(a), new(big.Int).Abs(b))
}

func day07RoundRatToBigInt(r *big.Rat) *big.Int {
	num := r.Num()
	den := r.Denom()
	q, rem := new(big.Int).QuoRem(new(big.Int).Set(num), den, new(big.Int))
	remAbs := new(big.Int).Abs(rem)
	twoRem := new(big.Int).Lsh(remAbs, 1)
	if twoRem.Cmp(den) >= 0 {
		if num.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return q
}

func day07BigIntFloat64(v *big.Int) float64 {
	f, _ := new(big.Float).SetInt(v).Float64()
	return f
}

func day07PoissonLLR(k, lam float64) float64 {
	if k <= lam || k <= 0 {
		return 0
	}
	if lam < 1e-12 {
		lam = 1e-12
	}
	return k*math.Log(k/lam) - (k - lam)
}

func day07PoissonDepletionLLR(k, lam float64) float64 {
	if k >= lam || lam <= 0 {
		return 0
	}
	if k <= 0 {
		return lam
	}
	return k*math.Log(k/lam) + (lam - k)
}

func day07LineDir(a, b int64) (int64, int64) {
	ux, uy := -b, a
	if ux < 0 || (ux == 0 && uy < 0) {
		ux, uy = -ux, -uy
	}
	return ux, uy
}

func day07DotT(pt day07ShiftedPt, ux, uy int64, small bool) *big.Int {
	if small {
		return big.NewInt(ux*pt.sx + uy*pt.sy)
	}
	t := new(big.Int).Mul(big.NewInt(ux), pt.bx)
	t.Add(t, new(big.Int).Mul(big.NewInt(uy), pt.by))
	return t
}

func day07DotC(pt day07ShiftedPt, a, b int64, small bool) *big.Int {
	if small {
		return big.NewInt(a*pt.sx + b*pt.sy)
	}
	c := new(big.Int).Mul(big.NewInt(a), pt.bx)
	c.Add(c, new(big.Int).Mul(big.NewInt(b), pt.by))
	return c
}

// --- Layer 0: Unambiguous Symbolic Name Check ---

func checkDay07SymbolicName(data day07ResolvedData) (day07IntPoint, bool) {
	check := func(name string) (day07IntPoint, bool) {
		pt, ok := data.known[name]
		if !ok || !pt.x.IsInt() || !pt.y.IsInt() {
			return day07IntPoint{}, false
		}
		return day07IntPoint{
			x: new(big.Int).Set(pt.x.Num()),
			y: new(big.Int).Set(pt.y.Num()),
		}, true
	}
	for _, name := range []string{"GIANTX", "BIGX", "LARGEX", "HUGEX", "THEX"} {
		if pt, ok := check(name); ok {
			return pt, true
		}
	}
	var allXNames []string
	for name := range data.known {
		if len(name) >= 3 && strings.Count(name, "X") == len(name) {
			allXNames = append(allXNames, name)
		}
	}
	sort.Strings(allXNames)
	for _, name := range allXNames {
		if pt, ok := check(name); ok {
			return pt, true
		}
	}
	// The puzzle asks for the coordinates of "the X" in the same style as "the SHOVEL",
	// so a resolved location literally named X is the answer regardless of other 1-letter names.
	if pt, ok := check("X"); ok {
		return pt, true
	}
	return day07IntPoint{}, false
}

// --- Layer 1: Graph & Segment X Detector ---

type day07ResolvedSeg struct {
	target  string
	x1, y1  *big.Int
	x2, y2  *big.Int
	ux, uy  float64
	length  float64
	nonShov bool
	kind    day07RuleKind
}

func day07SegmentUnitAndLen(x1, y1, x2, y2 *big.Int) (ux, uy, length float64, ok bool) {
	dx := day07BigIntFloat64(new(big.Int).Sub(x2, x1))
	dy := day07BigIntFloat64(new(big.Int).Sub(y2, y1))
	length = math.Hypot(dx, dy)
	if length <= 1e-9 {
		return 0, 0, 0, false
	}
	ux = dx / length
	uy = dy / length
	if ux < 0 || (ux == 0 && uy < 0) {
		ux, uy = -ux, -uy
	}
	return ux, uy, length, true
}

func day07SegEndpointsKey(x1, y1, x2, y2 *big.Int) string {
	c1 := x1.Cmp(x2)
	if c1 > 0 || (c1 == 0 && y1.Cmp(y2) > 0) {
		x1, x2 = x2, x1
		y1, y2 = y2, y1
	}
	return x1.String() + "," + y1.String() + "|" + x2.String() + "," + y2.String()
}

func day07ExactSegLine(x1, y1, x2, y2 *big.Int) (a, b, c *big.Int, ok bool) {
	dx := new(big.Int).Sub(x2, x1)
	dy := new(big.Int).Sub(y2, y1)
	if dx.Sign() == 0 && dy.Sign() == 0 {
		return nil, nil, nil, false
	}
	g := gcdBig(dx, dy)
	a = new(big.Int).Neg(dy)
	a.Quo(a, g)
	b = new(big.Int).Quo(dx, g)
	if a.Sign() < 0 || (a.Sign() == 0 && b.Sign() < 0) {
		a.Neg(a)
		b.Neg(b)
	}
	c = new(big.Int).Add(new(big.Int).Mul(a, x1), new(big.Int).Mul(b, y1))
	return a, b, c, true
}

func detectDay07GraphSegmentX(ctx context.Context, data day07ResolvedData) (day07IntPoint, bool, error) {
	getInt := func(name string) (*big.Int, *big.Int, bool) {
		pt, ok := data.known[name]
		if !ok || !pt.x.IsInt() || !pt.y.IsInt() {
			return nil, nil, false
		}
		return pt.x.Num(), pt.y.Num(), true
	}

	// 1a. Shared-midpoint between X: pairs of resolved non-cardinal between segments sharing (Mx, My).
	type betweenGroup struct {
		mx, my *big.Int
		segs   []day07ResolvedSeg
		seen   map[string]bool
	}
	midGroups := make(map[string]*betweenGroup)
	for _, r := range data.rules {
		if r.kind != day07Between || r.ref1 == r.ref2 {
			continue
		}
		mx, my, okM := getInt(r.target)
		x1, y1, ok1 := getInt(r.ref1)
		x2, y2, ok2 := getInt(r.ref2)
		if !okM || !ok1 || !ok2 {
			continue
		}
		ux, uy, segLen, okDir := day07SegmentUnitAndLen(x1, y1, x2, y2)
		if !okDir || math.Abs(ux) < 0.08 || math.Abs(uy) < 0.08 || segLen < 4.0 {
			continue
		}
		mKey := mx.String() + "," + my.String()
		g := midGroups[mKey]
		if g == nil {
			g = &betweenGroup{mx: mx, my: my, seen: make(map[string]bool)}
			midGroups[mKey] = g
		}
		eKey := day07SegEndpointsKey(x1, y1, x2, y2)
		if g.seen[eKey] {
			continue
		}
		g.seen[eKey] = true
		g.segs = append(g.segs, day07ResolvedSeg{
			target:  r.target,
			x1:      x1,
			y1:      y1,
			x2:      x2,
			y2:      y2,
			ux:      ux,
			uy:      uy,
			length:  segLen,
			nonShov: len(data.shovelVars) == 0 || (!data.shovelVars[r.target] && !data.shovelVars[r.ref1] && !data.shovelVars[r.ref2]),
			kind:    day07Between,
		})
	}

	type betweenCand struct {
		nonShov   bool
		sameVar   bool
		symmBonus float64
		minLen    float64
		mx, my    *big.Int
	}
	var bestBet betweenCand
	foundBet := false
	for _, g := range midGroups {
		if len(g.segs) < 2 {
			continue
		}
		for i := 0; i < len(g.segs); i++ {
			s1 := g.segs[i]
			for j := i + 1; j < len(g.segs); j++ {
				s2 := g.segs[j]
				if math.Abs(s1.ux*s2.ux+s1.uy*s2.uy) > 0.9397 {
					continue
				}
				minLen := math.Min(s1.length, s2.length)
				maxLen := math.Max(s1.length, s2.length)
				if minLen < 4.0 || minLen < 0.35*maxLen {
					continue
				}
				m1 := s1.uy / s1.ux
				m2 := s2.uy / s2.ux
				symmBonus := 0.0
				if math.Abs(m1+m2)/math.Max(math.Abs(m1), math.Abs(m2)) < 0.08 {
					symmBonus = 1.0
				}
				cand := betweenCand{
					nonShov:   s1.nonShov && s2.nonShov,
					sameVar:   s1.target == s2.target,
					symmBonus: symmBonus,
					minLen:    minLen,
					mx:        g.mx,
					my:        g.my,
				}
				better := !foundBet ||
					(cand.nonShov != bestBet.nonShov && cand.nonShov) ||
					(cand.nonShov == bestBet.nonShov && cand.sameVar != bestBet.sameVar && cand.sameVar) ||
					(cand.nonShov == bestBet.nonShov && cand.sameVar == bestBet.sameVar && cand.symmBonus != bestBet.symmBonus && cand.symmBonus > bestBet.symmBonus) ||
					(cand.nonShov == bestBet.nonShov && cand.sameVar == bestBet.sameVar && cand.symmBonus == bestBet.symmBonus && cand.minLen > bestBet.minLen)
				if better {
					bestBet = cand
					foundBet = true
				}
			}
		}
	}
	if foundBet {
		return day07IntPoint{x: new(big.Int).Set(bestBet.mx), y: new(big.Int).Set(bestBet.my)}, true, nil
	}

	// Collect all unique resolved geometric segments from from and between rules.
	var allSegs []day07ResolvedSeg
	seenSeg := make(map[string]bool)
	addRuleSeg := func(kind day07RuleKind, n1, n2 string) {
		if n1 == "" || n2 == "" || n1 == n2 {
			return
		}
		x1, y1, ok1 := getInt(n1)
		x2, y2, ok2 := getInt(n2)
		if !ok1 || !ok2 {
			return
		}
		ux, uy, segLen, okDir := day07SegmentUnitAndLen(x1, y1, x2, y2)
		if !okDir {
			return
		}
		eKey := day07SegEndpointsKey(x1, y1, x2, y2)
		if seenSeg[eKey] {
			return
		}
		seenSeg[eKey] = true
		allSegs = append(allSegs, day07ResolvedSeg{
			x1:      x1,
			y1:      y1,
			x2:      x2,
			y2:      y2,
			ux:      ux,
			uy:      uy,
			length:  segLen,
			nonShov: len(data.shovelVars) == 0 || (!data.shovelVars[n1] && !data.shovelVars[n2]),
			kind:    kind,
		})
	}
	for idx, r := range data.rules {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day07IntPoint{}, false, err
			}
		}
		switch r.kind {
		case day07Offset:
			addRuleSeg(day07Offset, r.ref1, r.target)
		case day07Between:
			addRuleSeg(day07Between, r.ref1, r.ref2)
		}
	}
	if len(allSegs) < 2 {
		return day07IntPoint{}, false, nil
	}

	// 1b-i. 4-way diagonal star center: vertex with >= 4 incident edges forming 2 crossing opposite-ray lines.
	type starRay struct {
		dx, dy float64
		ux, uy float64
		length float64
		nonShv bool
	}
	starAdj := make(map[string][]starRay)
	starCoords := make(map[string]day07IntPoint)
	for _, s := range allSegs {
		if math.Abs(s.ux) < 0.08 || math.Abs(s.uy) < 0.08 {
			continue
		}
		dx := day07BigIntFloat64(new(big.Int).Sub(s.x2, s.x1))
		dy := day07BigIntFloat64(new(big.Int).Sub(s.y2, s.y1))
		k1 := s.x1.String() + "," + s.y1.String()
		k2 := s.x2.String() + "," + s.y2.String()
		starCoords[k1] = day07IntPoint{x: s.x1, y: s.y1}
		starCoords[k2] = day07IntPoint{x: s.x2, y: s.y2}
		starAdj[k1] = append(starAdj[k1], starRay{dx: dx, dy: dy, ux: dx / s.length, uy: dy / s.length, length: s.length, nonShv: s.nonShov})
		starAdj[k2] = append(starAdj[k2], starRay{dx: -dx, dy: -dy, ux: -dx / s.length, uy: -dy / s.length, length: s.length, nonShv: s.nonShov})
	}
	bestStarNonShov := false
	bestStarMinLen := 0.0
	var bestStarPt day07IntPoint
	foundStar := false
	starKeys := make([]string, 0, len(starAdj))
	for k, rays := range starAdj {
		if len(rays) >= 4 {
			starKeys = append(starKeys, k)
		}
	}
	sort.Strings(starKeys)
	for _, k := range starKeys {
		rays := starAdj[k]
		// Group into opposite pairs (u_a + u_b ≈ 0).
		type rayPair struct {
			ux, uy float64
			minLen float64
			nonShv bool
		}
		var pairs []rayPair
		for i := 0; i < len(rays); i++ {
			for j := i + 1; j < len(rays); j++ {
				dot := rays[i].ux*rays[j].ux + rays[i].uy*rays[j].uy
				if dot > -0.996 {
					continue
				}
				ml := math.Min(rays[i].length, rays[j].length)
				mx := math.Max(rays[i].length, rays[j].length)
				if ml < 4.0 || ml < 0.30*mx {
					continue
				}
				pairs = append(pairs, rayPair{
					ux:     rays[i].ux,
					uy:     rays[i].uy,
					minLen: ml,
					nonShv: rays[i].nonShv && rays[j].nonShv,
				})
			}
		}
		for i := 0; i < len(pairs); i++ {
			for j := i + 1; j < len(pairs); j++ {
				if math.Abs(pairs[i].ux*pairs[j].ux+pairs[i].uy*pairs[j].uy) > 0.9397 {
					continue
				}
				ml := math.Min(pairs[i].minLen, pairs[j].minLen)
				mx := math.Max(pairs[i].minLen, pairs[j].minLen)
				if ml < 0.30*mx {
					continue
				}
				nonShv := pairs[i].nonShv && pairs[j].nonShv
				if !foundStar || (nonShv && !bestStarNonShov) || (nonShv == bestStarNonShov && ml > bestStarMinLen) {
					foundStar = true
					bestStarNonShov = nonShv
					bestStarMinLen = ml
					bestStarPt = starCoords[k]
				}
			}
		}
	}
	if foundStar {
		return day07IntPoint{x: new(big.Int).Set(bestStarPt.x), y: new(big.Int).Set(bestStarPt.y)}, true, nil
	}

	// 1b-ii. Build maximal collinear chains of non-cardinal segments and detect standout giant crossing segments.
	type colSegItem struct {
		a, b, c *big.Int
		ux, uy  float64
		t1, t2  float64
		x1, y1  *big.Int
		x2, y2  *big.Int
		nonShov bool
	}
	lineBuckets := make(map[string][]colSegItem)
	for _, s := range allSegs {
		if math.Abs(s.ux) < 0.08 || math.Abs(s.uy) < 0.08 {
			continue
		}
		a, b, c, ok := day07ExactSegLine(s.x1, s.y1, s.x2, s.y2)
		if !ok {
			continue
		}
		t1 := s.ux*day07BigIntFloat64(s.x1) + s.uy*day07BigIntFloat64(s.y1)
		t2 := s.ux*day07BigIntFloat64(s.x2) + s.uy*day07BigIntFloat64(s.y2)
		xLo, yLo, xHi, yHi := s.x1, s.y1, s.x2, s.y2
		if t2 < t1 {
			t1, t2 = t2, t1
			xLo, yLo, xHi, yHi = s.x2, s.y2, s.x1, s.y1
		}
		key := a.String() + ":" + b.String() + ":" + c.String()
		lineBuckets[key] = append(lineBuckets[key], colSegItem{
			a: a, b: b, c: c,
			ux: s.ux, uy: s.uy,
			t1: t1, t2: t2,
			x1: xLo, y1: yLo, x2: xHi, y2: yHi,
			nonShov: s.nonShov,
		})
	}

	type mergedSeg struct {
		a, b, c *big.Int
		ux, uy  float64
		t1, t2  float64
		length  float64
		nonShov bool
	}
	var mergedSegs []mergedSeg
	for _, items := range lineBuckets {
		sort.Slice(items, func(i, j int) bool {
			return items[i].t1 < items[j].t1
		})
		cur := mergedSeg{
			a: items[0].a, b: items[0].b, c: items[0].c,
			ux: items[0].ux, uy: items[0].uy,
			t1: items[0].t1, t2: items[0].t2,
			nonShov: items[0].nonShov,
		}
		for i := 1; i < len(items); i++ {
			if items[i].t1 <= cur.t2+1e-6 {
				if items[i].t2 > cur.t2 {
					cur.t2 = items[i].t2
				}
				cur.nonShov = cur.nonShov && items[i].nonShov
			} else {
				cur.length = cur.t2 - cur.t1
				mergedSegs = append(mergedSegs, cur)
				cur = mergedSeg{
					a: items[i].a, b: items[i].b, c: items[i].c,
					ux: items[i].ux, uy: items[i].uy,
					t1: items[i].t1, t2: items[i].t2,
					nonShov: items[i].nonShov,
				}
			}
		}
		cur.length = cur.t2 - cur.t1
		mergedSegs = append(mergedSegs, cur)
	}
	if len(mergedSegs) < 2 {
		return day07IntPoint{}, false, nil
	}

	sort.Slice(mergedSegs, func(i, j int) bool {
		return mergedSegs[i].length > mergedSegs[j].length
	})
	lengths := make([]float64, len(allSegs))
	for i, s := range allSegs {
		lengths[i] = s.length
	}
	sort.Float64s(lengths)
	p75Len := 0.0
	if len(allSegs) >= 4 {
		p75Len = lengths[(len(lengths)*3)/4]
	}
	minStandout := math.Max(20.0, 4.0*p75Len)

	type crossCand struct {
		cx, cy  *big.Int
		minLen  float64
		nonShov bool
	}
	var crossCands []crossCand
	limit := len(mergedSegs)
	if limit > 80 {
		limit = 80
	}
	for i := 0; i < limit; i++ {
		s1 := mergedSegs[i]
		if s1.length < minStandout {
			break
		}
		for j := i + 1; j < limit; j++ {
			s2 := mergedSegs[j]
			if s2.length < minStandout {
				break
			}
			if math.Abs(s1.ux*s2.ux+s1.uy*s2.uy) > 0.9397 {
				continue
			}
			ml := math.Min(s1.length, s2.length)
			mx := math.Max(s1.length, s2.length)
			if ml < 0.35*mx {
				continue
			}
			// Exact line intersection: a1*x + b1*y = c1, a2*x + b2*y = c2
			det := new(big.Int).Sub(new(big.Int).Mul(s1.a, s2.b), new(big.Int).Mul(s2.a, s1.b))
			if det.Sign() == 0 {
				continue
			}
			cxNum := new(big.Int).Sub(new(big.Int).Mul(s1.c, s2.b), new(big.Int).Mul(s2.c, s1.b))
			cyNum := new(big.Int).Sub(new(big.Int).Mul(s1.a, s2.c), new(big.Int).Mul(s2.a, s1.c))
			cxRat := new(big.Rat).SetFrac(cxNum, det)
			cyRat := new(big.Rat).SetFrac(cyNum, det)
			if !cxRat.IsInt() || !cyRat.IsInt() {
				continue
			}
			cxInt, cyInt := cxRat.Num(), cyRat.Num()
			cxF, cyF := day07BigIntFloat64(cxInt), day07BigIntFloat64(cyInt)
			tCross1 := s1.ux*cxF + s1.uy*cyF
			tCross2 := s2.ux*cxF + s2.uy*cyF
			frac1 := (tCross1 - s1.t1) / s1.length
			frac2 := (tCross2 - s2.t1) / s2.length
			if frac1 < 0.30 || frac1 > 0.70 || frac2 < 0.30 || frac2 > 0.70 {
				continue
			}
			crossCands = append(crossCands, crossCand{
				cx:      new(big.Int).Set(cxInt),
				cy:      new(big.Int).Set(cyInt),
				minLen:  ml,
				nonShov: s1.nonShov && s2.nonShov,
			})
		}
	}
	if len(crossCands) > 0 {
		sort.Slice(crossCands, func(i, j int) bool {
			if crossCands[i].nonShov != crossCands[j].nonShov {
				return crossCands[i].nonShov
			}
			return crossCands[i].minLen > crossCands[j].minLen
		})
		if len(crossCands) == 1 || crossCands[1].minLen < 0.6*crossCands[0].minLen ||
			(crossCands[0].cx.Cmp(crossCands[1].cx) == 0 && crossCands[0].cy.Cmp(crossCands[1].cy) == 0) {
			return day07IntPoint{x: crossCands[0].cx, y: crossCands[0].cy}, true, nil
		}
	}

	return day07IntPoint{}, false, nil
}

// --- Layer 2: Multi-Scale Point-Cloud X Detector ---

func day07SubsetDensity(pts []day07ShiftedPt, subset []int, small bool) (rhoGlobal, rhoBase, robustSpan, globalArea float64, sortedX []int) {
	sortedX = make([]int, len(subset))
	copy(sortedX, subset)
	if !small {
		sort.Slice(sortedX, func(i, j int) bool {
			if cmp := pts[sortedX[i]].bx.Cmp(pts[sortedX[j]].bx); cmp != 0 {
				return cmp < 0
			}
			return pts[sortedX[i]].by.Cmp(pts[sortedX[j]].by) < 0
		})
		return 1e-6, 1e-6, 100.0, 1e12, sortedX
	}

	sort.Slice(sortedX, func(i, j int) bool {
		if pts[sortedX[i]].sx != pts[sortedX[j]].sx {
			return pts[sortedX[i]].sx < pts[sortedX[j]].sx
		}
		return pts[sortedX[i]].sy < pts[sortedX[j]].sy
	})

	ys := make([]int64, len(subset))
	for i, id := range subset {
		ys[i] = pts[id].sy
	}
	sort.Slice(ys, func(i, j int) bool { return ys[i] < ys[j] })

	m := len(subset)
	fullDx := math.Max(float64(pts[sortedX[m-1]].sx-pts[sortedX[0]].sx), 1.0)
	fullDy := math.Max(float64(ys[m-1]-ys[0]), 1.0)
	globalArea = math.Max(fullDx*fullDy, 1.0)
	rhoGlobal = float64(m) / globalArea

	if m >= 20 {
		lo := (m * 5) / 100
		hi := (m * 95) / 100
		if hi <= lo {
			lo, hi = 0, m-1
		}
		robDx := math.Max(float64(pts[sortedX[hi]].sx-pts[sortedX[lo]].sx), 1.0)
		robDy := math.Max(float64(ys[hi]-ys[lo]), 1.0)
		robustSpan = math.Max(robDx, robDy)
		rhoCore := float64(hi-lo+1) / math.Max(robDx*robDy, 1.0)
		rhoBase = math.Max(rhoGlobal, rhoCore)
	} else {
		robustSpan = math.Max(fullDx, fullDy)
		rhoBase = rhoGlobal
	}
	if rhoGlobal < 1e-9 {
		rhoGlobal = 1e-9
	}
	if rhoBase < 1e-9 {
		rhoBase = 1e-9
	}
	return rhoGlobal, rhoBase, robustSpan, globalArea, sortedX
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

func day07CandidateTier(c day07XCandidate, subsetLen, globalLen int) int {
	if c.isVoid {
		if c.minArmLLR >= 6.5 {
			return 1 // Tier C: Void-X fallback
		}
		if c.minArmLLR >= 5.0 {
			return 0
		}
		return -1
	}
	effLen := subsetLen
	if globalLen > effLen {
		effLen = globalLen
	}
	if c.minArmLLR < 2.2 || (effLen > 12 && c.minArmLLR < 4.0) {
		return -1
	}
	if c.minArm < 3 && effLen > 16 {
		if !(c.isThinExact && c.minArm >= 2 && c.minArmLLR >= 5.0) {
			return -1
		}
	}
	reqS := 3
	if effLen <= 20 {
		reqS = 2
	}
	if effLen <= 12 {
		reqS = 1
	}
	if c.minArm >= reqS && c.minArmLLR >= 7.5 && c.localPurity >= 0.78 && (c.isExact || c.symmPairedFrac >= 0.75) {
		return 4 // Tier S
	}
	if c.minArm >= 3 && c.minArmLLR >= 9.5 && c.localPurity >= 0.45 {
		return 3 // Tier A
	}
	if c.minArmLLR >= 8.0 {
		return 2 // Strong Tier B
	}
	return 1 // Tier B
}

func day07CandidateBetter(a, b day07XCandidate) bool {
	if a.tier != b.tier {
		return a.tier > b.tier
	}
	effA := a.score * (0.6 + 0.4*a.localPurity)
	effB := b.score * (0.6 + 0.4*b.localPurity)
	if math.Abs(effA-effB) > 1e-6 {
		return effA > effB
	}
	if a.symmRank != b.symmRank {
		return a.symmRank > b.symmRank
	}
	if a.minArm != b.minArm {
		return a.minArm > b.minArm
	}
	if a.totalPts != b.totalPts {
		return a.totalPts > b.totalPts
	}
	if cmp := a.cx.Cmp(b.cx); cmp != 0 {
		return cmp < 0
	}
	return a.cy.Cmp(b.cy) < 0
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
	if math.Abs(vx) < 0.05 || math.Abs(vy) < 0.05 {
		return 0, 0, 0, false, false
	}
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

func day07FitOrthogonalPinned(pts []day07ShiftedPt, ids []int, cx, cy int64, minRatio float64) (float64, float64, float64, bool, bool, bool) {
	if len(ids) < 2 {
		return 0, 0, 0, false, false, false
	}
	var sxx, syy, sxy float64
	fcx, fcy := float64(cx), float64(cy)
	for _, id := range ids {
		dx := float64(pts[id].sx) - fcx
		dy := float64(pts[id].sy) - fcy
		sxx += dx * dx
		syy += dy * dy
		sxy += dx * dy
	}
	if sxx+syy <= 0 {
		return 0, 0, 0, false, false, false
	}
	disc := math.Hypot(sxx-syy, 2*sxy)
	lambdaMax := 0.5 * (sxx + syy + disc)
	lambdaMin := 0.5 * (sxx + syy - disc)
	if lambdaMax < minRatio*math.Max(lambdaMin, 0.1) {
		return 0, 0, 0, false, false, false
	}
	theta := 0.5 * math.Atan2(2*sxy, sxx-syy)
	vx := math.Cos(theta)
	vy := math.Sin(theta)
	if math.Abs(vx) < 0.08 || math.Abs(vy) < 0.08 {
		return 0, 0, 0, false, true, false
	}
	a := -vy
	b := vx
	if a < 0 {
		a = -a
		b = -b
	}
	c := a*fcx + b*fcy
	pos := b < 0
	return a, b, c, pos, false, true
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
	return day07ApproxLine{
		a:      a,
		b:      b,
		c:      c,
		pos:    pos,
		tol:    tol,
		effW:   2.0 * tol,
		pts:    inliers,
		inlier: inSet,
	}
}

func day07ScoreLinesAtCenter(l1, l2 day07CandLine, cxInt, cyInt *big.Int, u1x, u1y, u2x, u2y float64, pts []day07ShiftedPt, subsetLen int, small bool, rhoBase float64, symmPairedFrac float64) (day07XCandidate, bool) {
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

	minReqArm := 3
	if subsetLen <= 12 {
		minReqArm = 1
	} else if (l1.isExact && l2.isExact) || symmPairedFrac >= 0.70 || subsetLen <= 20 {
		minReqArm = 2
	}
	if len(t1L) < minReqArm || len(t1R) < minReqArm || len(t2L) < minReqArm || len(t2R) < minReqArm {
		return day07XCandidate{}, false
	}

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
		if p1L < minReqArm || p1R < minReqArm || p2L < minReqArm || p2R < minReqArm {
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

		minR := math.Min(math.Min(r1L, r1R), math.Min(r2L, r2R))
		maxR := math.Max(math.Max(r1L, r1R), math.Max(r2L, r2R))
		lenBal := math.Min(minR/math.Max(maxR, 1e-9), 1.0)

		minArm := p1L
		maxArm := p1L
		for _, v := range []int{p1R, p2L, p2R} {
			if v < minArm {
				minArm = v
			}
			if v > maxArm {
				maxArm = v
			}
		}
		cntBal := float64(minArm) / math.Max(float64(maxArm), 1.0)
		balFactor := 0.5*lenBal + 0.5*cntBal

		sumLLR := llr1L + llr1R + llr2L + llr2R
		excessLLR := math.Min(sumLLR-4.0*minArmLLR, 4.0*minArmLLR)
		sc := (minArmLLR + 0.15*excessLLR) * balFactor * symmFac

		if !foundBest || sc > bestCand.score {
			foundBest = true
			var ea1, eb1, ea2, eb2 int64
			var h1, h2 bool
			if l1.isExact {
				ea1, eb1 = l1.exact.a, l1.exact.b
				h1 = l1.exact.isHollow
			}
			if l2.isExact {
				ea2, eb2 = l2.exact.a, l2.exact.b
				h2 = l2.exact.isHollow
			}
			bestCand = day07XCandidate{
				score:          sc,
				minArmLLR:      minArmLLR,
				minArm:         minArm,
				symmRank:       symmRank,
				symmFac:        symmFac,
				symmPairedFrac: symmPairedFrac,
				totalPts:       p1L + p1R + p2L + p2R,
				bestR:          r,
				cx:             new(big.Int).Set(cxInt),
				cy:             new(big.Int).Set(cyInt),
				cxS:            cxF,
				cyS:            cyF,
				k1L:            p1L,
				k1R:            p1R,
				k2L:            p2L,
				k2R:            p2R,
				w1Eff:          l1.effW,
				w2Eff:          l2.effW,
				u1x:            u1x,
				u1y:            u1y,
				u2x:            u2x,
				u2y:            u2y,
				isExact:        l1.isExact && l2.isExact,
				isThinExact:    l1.isExact && l2.isExact && !l1.exact.isBand && !l2.exact.isBand,
				isExact1:       l1.isExact,
				isExact2:       l2.isExact,
				ea1:            ea1,
				eb1:            eb1,
				ea2:            ea2,
				eb2:            eb2,
				isHollow1:      h1,
				isHollow2:      h2,
				balFactor:      balFactor,
				localPurity:    1.0,
				l1Set:          l1.inSet,
				l2Set:          l2.inSet,
			}
		}
	}

	return bestCand, foundBest
}

func day07TrySymmetrySnap(pts []day07ShiftedPt, posArmIDs, negArmIDs []int, cx0, cy0 int64, maxOffset float64) (int64, int64, bool) {
	if len(posArmIDs) < 2 || len(negArmIDs) < 2 {
		return 0, 0, false
	}
	if len(posArmIDs) > 80 {
		posArmIDs = posArmIDs[:80]
	}
	if len(negArmIDs) > 80 {
		negArmIDs = negArmIDs[:80]
	}
	votes := make(map[day07Int2]int)
	addVotes := func(ids []int) {
		for i := 0; i < len(ids); i++ {
			p1 := pts[ids[i]]
			for j := i + 1; j < len(ids); j++ {
				p2 := pts[ids[j]]
				sx := p1.sx + p2.sx
				sy := p1.sy + p2.sy
				if (sx&1) != 0 || (sy&1) != 0 {
					continue
				}
				mx, my := sx>>1, sy>>1
				if math.Hypot(float64(mx-cx0), float64(my-cy0)) <= maxOffset {
					votes[day07Int2{x: mx, y: my}]++
				}
			}
		}
	}
	addVotes(posArmIDs)
	addVotes(negArmIDs)
	if len(votes) == 0 {
		return 0, 0, false
	}
	var bestC day07Int2
	bestV := 0
	bestD := math.Inf(1)
	for c, v := range votes {
		d := math.Hypot(float64(c.x-cx0), float64(c.y-cy0))
		if v > bestV || (v == bestV && d < bestD) {
			bestV = v
			bestC = c
			bestD = d
		}
	}
	if bestV < 3 {
		return 0, 0, false
	}
	return bestC.x, bestC.y, true
}

func day07SnapUniqueCenterPoint(pts []day07ShiftedPt, sortedX []int, cx, cy, maxDist float64, l1, l2 *day07CandLine) (int64, int64, bool) {
	if len(sortedX) == 0 || maxDist <= 0 {
		return 0, 0, false
	}
	searchR := maxDist * 3.5
	candIDs := day07ExtractBoxSortedX(pts, sortedX, cx-searchR, cx+searchR, cy-searchR, cy+searchR)
	if len(candIDs) == 0 {
		return 0, 0, false
	}
	bestID := -1
	d1 := math.Inf(1)
	d2 := math.Inf(1)
	for _, id := range candIDs {
		d := math.Hypot(float64(pts[id].sx)-cx, float64(pts[id].sy)-cy)
		if d < d1 {
			d2 = d1
			d1 = d
			bestID = id
		} else if d < d2 {
			d2 = d
		}
	}
	if bestID < 0 || d1 > maxDist {
		return 0, 0, false
	}
	if !math.IsInf(d2, 1) && d2 < 3.0*math.Max(d1, 0.5) {
		return 0, 0, false
	}
	pt := pts[bestID]
	if l1 != nil && !l1.isExact {
		dev1 := math.Abs(l1.approx.a*float64(pt.sx) + l1.approx.b*float64(pt.sy) - l1.approx.c)
		if dev1 > math.Max(1.5, 0.6*l1.effW) {
			return 0, 0, false
		}
	}
	if l2 != nil && !l2.isExact {
		dev2 := math.Abs(l2.approx.a*float64(pt.sx) + l2.approx.b*float64(pt.sy) - l2.approx.c)
		if dev2 > math.Max(1.5, 0.6*l2.effW) {
			return 0, 0, false
		}
	}
	return pt.sx, pt.sy, true
}

func day07EvalCandPair(l1, l2 day07CandLine, pts []day07ShiftedPt, sortedX []int, subsetLen int, small bool, rhoBase float64) (day07XCandidate, bool) {
	if math.Abs(l1.ux) < 0.05 || math.Abs(l1.uy) < 0.05 || math.Abs(l2.ux) < 0.05 || math.Abs(l2.uy) < 0.05 {
		return day07XCandidate{}, false
	}
	if math.Abs(l1.ux*l2.ux+l1.uy*l2.uy) > 0.9397 {
		return day07XCandidate{}, false
	}

	if l1.isExact && l2.isExact {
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
		} else if small {
			cxF, _ := new(big.Float).SetRat(cx).Float64()
			cyF, _ := new(big.Float).SetRat(cy).Float64()
			if ux, uy, okPt := day07SnapUniqueCenterPoint(pts, sortedX, cxF, cyF, 1.0, nil, nil); okPt {
				cxInt = big.NewInt(ux)
				cyInt = big.NewInt(uy)
			} else {
				return day07XCandidate{}, false
			}
		} else {
			return day07XCandidate{}, false
		}
		return day07ScoreLinesAtCenter(l1, l2, cxInt, cyInt, l1.ux, l1.uy, l2.ux, l2.uy, pts, subsetLen, small, rhoBase, 0)
	}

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
	initCand, initOK := day07ScoreLinesAtCenter(l1, l2, big.NewInt(cx0), big.NewInt(cy0), u1x, u1y, u2x, u2y, pts, subsetLen, small, rhoBase, 0)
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
		ra1, rb1, rc1, rPos1, ok1 := day07FitOrthogonalTrimmed(pts, local1, 4.0)
		ra2, rb2, rc2, rPos2, ok2 := day07FitOrthogonalTrimmed(pts, local2, 4.0)
		if ok1 && ok2 && rPos1 == l1.approx.pos && rPos2 == l2.approx.pos {
			ru1x, ru1y := -rb1, ra1
			if ru1x < 0 {
				ru1x, ru1y = -ru1x, -ru1y
			}
			ru2x, ru2y := -rb2, ra2
			if ru2x < 0 {
				ru2x, ru2y = -ru2x, -ru2y
			}
			if math.Abs(ru1x) >= 0.05 && math.Abs(ru1y) >= 0.05 && math.Abs(ru2x) >= 0.05 && math.Abs(ru2y) >= 0.05 &&
				math.Abs(ru1x*ru2x+ru1y*ru2y) <= 0.9397 {
				det1 := ra1*rb2 - ra2*rb1
				if math.Abs(det1) >= 1e-9 {
					rx := int64(math.Round((rc1*rb2 - rc2*rb1) / det1))
					ry := int64(math.Round((ra1*rc2 - ra2*rc1) / det1))
					if cand1, okC1 := day07ScoreLinesAtCenter(l1, l2, big.NewInt(rx), big.NewInt(ry), ru1x, ru1y, ru2x, ru2y, pts, subsetLen, small, rhoBase, 0); okC1 {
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
		if snapCand, okSnap := day07ScoreLinesAtCenter(l1, l2, big.NewInt(mx), big.NewInt(my), u1x, u1y, u2x, u2y, pts, subsetLen, small, rhoBase, 0); okSnap &&
			snapCand.minArm >= 2 && snapCand.score >= bestCand.score*0.92 {
			bestCand = snapCand
		}
	} else if !l1.isExact && !l2.isExact {
		snapMax := math.Max(2.0, 0.25*(l1.effW+l2.effW))
		if ux, uy, okPt := day07SnapUniqueCenterPoint(pts, sortedX, float64(cx1), float64(cy1), snapMax, &l1, &l2); okPt {
			if snapCand, okSnap := day07ScoreLinesAtCenter(l1, l2, big.NewInt(ux), big.NewInt(uy), u1x, u1y, u2x, u2y, pts, subsetLen, small, rhoBase, 0); okSnap &&
				snapCand.minArm >= 2 && snapCand.score >= bestCand.score*0.92 {
				bestCand = snapCand
			}
		}
	}

	return bestCand, true
}

// Detector 1: Exact collinear lines & parallel bands (solid or hollow 2-border).
func detectExactLinesX(ctx context.Context, pts []day07ShiftedPt, subset []int, sortedX []int, small bool) ([]day07ExactLine, []day07ExactLine, error) {
	m := len(subset)
	minLinePts := 3
	if m <= 12 {
		minLinePts = 2
	}

	linesBySlope := make(map[day07Slope][]day07ExactLine)
	scannedSlopes := make(map[day07Slope]bool)

	groupSlope := func(sl day07Slope) {
		if scannedSlopes[sl] {
			return
		}
		scannedSlopes[sl] = true

		norm := math.Hypot(float64(sl.a), float64(sl.b))
		effW := 1.0 / norm
		var cands []day07ExactLine
		ux, uy := day07LineDir(sl.a, sl.b)

		if small {
			groups := make(map[int64][]int, m/4+1)
			for _, id := range subset {
				c := sl.a*pts[id].sx + sl.b*pts[id].sy
				groups[c] = append(groups[c], id)
			}
			for cVal, ids := range groups {
				if len(ids) < minLinePts {
					continue
				}
				var tMin, tMax int64
				for idx, id := range ids {
					t := ux*pts[id].sx + uy*pts[id].sy
					if idx == 0 || t < tMin {
						tMin = t
					}
					if idx == 0 || t > tMax {
						tMax = t
					}
				}
				cands = append(cands, day07ExactLine{
					a:    sl.a,
					b:    sl.b,
					cNum: big.NewInt(cVal),
					cDen: 1,
					pts:  ids,
					tMin: big.NewInt(tMin),
					tMax: big.NewInt(tMax),
					span: big.NewInt(tMax - tMin),
					effW: effW,
				})
			}
		} else {
			type cGroup struct {
				cVal *big.Int
				ids  []int
			}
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
				if len(g.ids) < minLinePts {
					continue
				}
				var tMin, tMax *big.Int
				for _, id := range g.ids {
					t := day07DotT(pts[id], ux, uy, false)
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
					effW: effW,
				})
			}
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
		if len(cands) > 40 {
			cands = cands[:40]
		}
		linesBySlope[sl] = cands
	}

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

	discoveredSlopes := make(map[day07Slope]bool)
	if m <= 1000 {
		counts := make(map[day07Slope]int, m)
		for i := 0; i < m; i++ {
			if i&63 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, nil, err
				}
			}
			p1 := pts[subset[i]]
			clear(counts)
			for j := i + 1; j < m; j++ {
				sl, ok := normalizeSlopePair(p1, pts[subset[j]])
				if !ok || scannedSlopes[sl] {
					continue
				}
				counts[sl]++
				if counts[sl]+1 >= 3 {
					discoveredSlopes[sl] = true
				}
			}
		}
	} else if small {
		hits := make(map[day07Slope]map[int64]int)
		recordPair := func(p1, p2 day07ShiftedPt) {
			sl, ok := normalizeSlopePair(p1, p2)
			if !ok || scannedSlopes[sl] {
				return
			}
			cVal := sl.a*p1.sx + sl.b*p1.sy
			lh := hits[sl]
			if lh == nil {
				lh = make(map[int64]int)
				hits[sl] = lh
			}
			lh[cVal]++
			if lh[cVal] >= 3 {
				discoveredSlopes[sl] = true
			}
		}
		rng := rand.New(rand.NewSource(20260702))
		perm := make([]int, m)
		copy(perm, subset)
		rng.Shuffle(len(perm), func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })
		const sampleLimit = 500
		if len(perm) > sampleLimit {
			perm = perm[:sampleLimit]
		}
		for i := 0; i < len(perm); i++ {
			p1 := pts[perm[i]]
			for j := i + 1; j < len(perm); j++ {
				recordPair(p1, pts[perm[j]])
			}
		}
		for i := 0; i < len(sortedX); i++ {
			p1 := pts[sortedX[i]]
			lim := i + 24
			if lim > len(sortedX) {
				lim = len(sortedX)
			}
			for j := i + 1; j < lim; j++ {
				recordPair(p1, pts[sortedX[j]])
			}
		}
	}

	var extraSlopes []day07Slope
	for sl := range discoveredSlopes {
		extraSlopes = append(extraSlopes, sl)
	}
	sort.Slice(extraSlopes, func(i, j int) bool {
		if extraSlopes[i].a != extraSlopes[j].a {
			return extraSlopes[i].a < extraSlopes[j].a
		}
		return extraSlopes[i].b < extraSlopes[j].b
	})
	for _, sl := range extraSlopes {
		groupSlope(sl)
	}

	var posCands, negCands []day07ExactLine
	var allSlopes []day07Slope
	for sl := range linesBySlope {
		allSlopes = append(allSlopes, sl)
	}
	sort.Slice(allSlopes, func(i, j int) bool {
		if allSlopes[i].a != allSlopes[j].a {
			return allSlopes[i].a < allSlopes[j].a
		}
		return allSlopes[i].b < allSlopes[j].b
	})

	for _, sl := range allSlopes {
		lines := linesBySlope[sl]
		for _, l := range lines {
			if sl.b < 0 {
				posCands = append(posCands, l)
			} else {
				negCands = append(negCands, l)
			}
		}
		if len(lines) < 2 {
			continue
		}

		// Merge parallel bands & hollow 2-border bands up to 0.35 * span.
		lMax := lines[0]
		if len(lMax.pts) < 3 || lMax.span.Sign() <= 0 {
			continue
		}
		two := big.NewInt(2)
		three := big.NewInt(3)
		var siblings []day07ExactLine
		for _, l := range lines {
			if len(l.pts) < 2 || len(l.pts)*3 < len(lMax.pts) {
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
			if new(big.Int).Mul(overlap, two).Cmp(unionSpan) < 0 {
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

		// Allow band width up to 0.35 * span (100*w <= 35*span).
		thirtyFive := big.NewInt(35)
		hundred := big.NewInt(100)
		lo, hi := anchorIdx, anchorIdx
		for {
			expanded := false
			if lo > 0 {
				w := new(big.Int).Sub(siblings[hi].cNum, siblings[lo-1].cNum)
				if new(big.Int).Mul(hundred, w).Cmp(new(big.Int).Mul(thirtyFive, lMax.span)) <= 0 {
					lo--
					expanded = true
				}
			}
			if hi+1 < len(siblings) {
				w := new(big.Int).Sub(siblings[hi+1].cNum, siblings[lo].cNum)
				if new(big.Int).Mul(hundred, w).Cmp(new(big.Int).Mul(thirtyFive, lMax.span)) <= 0 {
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

		// Lattice guard: reject band merging if flanking lines outside [lo..hi] exist at regular spacing.
		bandStep := new(big.Int).Sub(siblings[hi].cNum, siblings[lo].cNum)
		if hi-lo > 1 {
			bandStep.Quo(bandStep, big.NewInt(int64(hi-lo)))
		}
		twoStep := new(big.Int).Mul(bandStep, two)
		avgSibPts := 0
		for i := lo; i <= hi; i++ {
			avgSibPts += len(siblings[i].pts)
		}
		avgSibPts /= (hi - lo + 1)

		flankLattice := false
		if lo > 0 {
			gap := new(big.Int).Sub(siblings[lo].cNum, siblings[lo-1].cNum)
			if gap.Cmp(twoStep) <= 0 && len(siblings[lo-1].pts)*2 >= avgSibPts {
				flankLattice = true
			}
		}
		if !flankLattice && hi+1 < len(siblings) {
			gap := new(big.Int).Sub(siblings[hi+1].cNum, siblings[hi].cNum)
			if gap.Cmp(twoStep) <= 0 && len(siblings[hi+1].pts)*2 >= avgSibPts {
				flankLattice = true
			}
		}
		if flankLattice {
			continue
		}
		_ = three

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

		if small {
			cLo := siblings[lo].cNum.Int64()
			cHi := siblings[hi].cNum.Int64()
			flankSpan := cHi - cLo
			if step64 := bandStep.Int64(); step64 > flankSpan {
				flankSpan = step64
			}
			if flankSpan < 2 {
				flankSpan = 2
			}
			ux, uy := day07LineDir(sl.a, sl.b)
			tLo := tMin.Int64()
			tHi := tMax.Int64()
			leftFlank, rightFlank := 0, 0
			for _, id := range subset {
				c := sl.a*pts[id].sx + sl.b*pts[id].sy
				if c >= cLo-flankSpan && c < cLo {
					t := ux*pts[id].sx + uy*pts[id].sy
					if t >= tLo && t <= tHi {
						leftFlank++
					}
				} else if c > cHi && c <= cHi+flankSpan {
					t := ux*pts[id].sx + uy*pts[id].sy
					if t >= tLo && t <= tHi {
						rightFlank++
					}
				}
			}
			if leftFlank*5 >= len(unionPts)*2 || rightFlank*5 >= len(unionPts)*2 {
				continue
			}
		}

		norm := math.Hypot(float64(sl.a), float64(sl.b))
		cDiff := new(big.Int).Sub(siblings[hi].cNum, siblings[lo].cNum)
		width := day07BigIntFloat64(cDiff) / norm
		isHollow := false
		effW := width + 1.0/norm

		if hi-lo == 1 && small && width > 1.5/norm {
			cLo := siblings[lo].cNum.Int64()
			cHi := siblings[hi].cNum.Int64()
			ux, uy := day07LineDir(sl.a, sl.b)
			tLo := tMin.Int64()
			tHi := tMax.Int64()
			interiorCount := 0
			for _, id := range subset {
				if ptSet[id] {
					continue
				}
				c := sl.a*pts[id].sx + sl.b*pts[id].sy
				if c > cLo && c < cHi {
					t := ux*pts[id].sx + uy*pts[id].sy
					if t >= tLo && t <= tHi {
						interiorCount++
					}
				}
			}
			if interiorCount*2 <= len(unionPts) {
				isHollow = true
				effW = 2.0 / norm
			}
		}

		cSum := new(big.Int).Add(siblings[lo].cNum, siblings[hi].cNum)
		cDen := int64(2)
		if cSum.Bit(0) == 0 {
			cSum.Rsh(cSum, 1)
			cDen = 1
		}
		bandLine := day07ExactLine{
			a:        sl.a,
			b:        sl.b,
			cNum:     cSum,
			cDen:     cDen,
			pts:      unionPts,
			tMin:     tMin,
			tMax:     tMax,
			span:     new(big.Int).Sub(tMax, tMin),
			effW:     effW,
			isBand:   true,
			isHollow: isHollow,
		}
		if sl.b < 0 {
			posCands = append(posCands, bandLine)
		} else {
			negCands = append(negCands, bandLine)
		}
	}

	// Keep up to 200 lines with >= 4 pts plus top 120 lines with <= 3 pts.
	filterSortCands := func(cands []day07ExactLine) []day07ExactLine {
		var ge4, lt4 []day07ExactLine
		for _, c := range cands {
			if len(c.pts) >= 4 {
				ge4 = append(ge4, c)
			} else {
				lt4 = append(lt4, c)
			}
		}
		sortLineSlice := func(s []day07ExactLine) {
			sort.Slice(s, func(i, j int) bool {
				if len(s[i].pts) != len(s[j].pts) {
					return len(s[i].pts) > len(s[j].pts)
				}
				if cmp := s[i].span.Cmp(s[j].span); cmp != 0 {
					return cmp > 0
				}
				if s[i].a != s[j].a {
					return s[i].a < s[j].a
				}
				if s[i].b != s[j].b {
					return s[i].b < s[j].b
				}
				return s[i].cNum.Cmp(s[j].cNum) < 0
			})
		}
		sortLineSlice(ge4)
		sortLineSlice(lt4)
		if len(ge4) > 60 {
			ge4 = ge4[:60]
		}
		if len(lt4) > 40 {
			lt4 = lt4[:40]
		}
		return append(ge4, lt4...)
	}
	return filterSortCands(posCands), filterSortCands(negCands), nil
}

// Detector 2: Direct Point-Centered & Symmetry-Centered Polar/Ray X Detector.
func detectPolarCenterX(ctx context.Context, pts []day07ShiftedPt, subset []int, sortedX []int, rhoBase float64, insertTop func(day07XCandidate)) error {
	m := len(subset)
	if m < 4 {
		return nil
	}

	ptSet := make(map[day07Int2]int, m)
	for _, id := range subset {
		ptSet[day07Int2{x: pts[id].sx, y: pts[id].sy}] = id
	}

	// Symmetry voting centers (exact 180-degree midpoint & +-1 coarse + 4-way axis reflection).
	const symBits = 18
	const symMask = (1 << symBits) - 1
	counts := make([]uint16, 1<<symBits)

	hashCenter := func(mx, my int64) uint32 {
		h := (uint64(mx) * 0x9e3779b97f4a7c15) ^ (uint64(my) * 0xbf58476d1ce4e5b9)
		h ^= h >> 30
		return uint32(h) & symMask
	}

	sampleIDs := subset
	if m > 900 {
		const targetN = 550
		sampled := make([]int, 0, targetN)
		step := float64(m) / float64(targetN)
		for i := 0; i < targetN; i++ {
			sampled = append(sampled, subset[int(float64(i)*step)])
		}
		sampleIDs = sampled
	}

	var sortedY []int
	if m > 900 {
		sortedY = make([]int, m)
		copy(sortedY, subset)
		sort.Slice(sortedY, func(i, j int) bool {
			if pts[sortedY[i]].sy != pts[sortedY[j]].sy {
				return pts[sortedY[i]].sy < pts[sortedY[j]].sy
			}
			return pts[sortedY[i]].sx < pts[sortedY[j]].sx
		})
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
		if m > 900 {
			const win = 48
			for _, ord := range [][]int{sortedX, sortedY} {
				for i := 0; i < m; i++ {
					if i&1023 == 0 {
						if err := ctx.Err(); err != nil {
							return err
						}
					}
					p1 := pts[ord[i]]
					lim := i + win
					if lim > m {
						lim = m
					}
					for j := i + 1; j < lim; j++ {
						visit(p1, pts[ord[j]])
					}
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

	minPairs := 4
	if m < 20 {
		minPairs = 2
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

	byY := make(map[int64][]int64)
	byX := make(map[int64][]int64)
	for _, id := range subset {
		p := pts[id]
		byY[p.sy] = append(byY[p.sy], p.sx)
		byX[p.sx] = append(byX[p.sx], p.sy)
	}
	cxVotes := make(map[int64]int)
	for _, xs := range byY {
		if len(xs) < 2 || len(xs) > 120 {
			continue
		}
		for i := 0; i < len(xs); i++ {
			for j := i + 1; j < len(xs); j++ {
				sum := xs[i] + xs[j]
				if (sum & 1) == 0 {
					cxVotes[sum>>1]++
				}
			}
		}
	}
	cyVotes := make(map[int64]int)
	for _, ys := range byX {
		if len(ys) < 2 || len(ys) > 120 {
			continue
		}
		for i := 0; i < len(ys); i++ {
			for j := i + 1; j < len(ys); j++ {
				sum := ys[i] + ys[j]
				if (sum & 1) == 0 {
					cyVotes[sum>>1]++
				}
			}
		}
	}
	type axisVote struct {
		coord int64
		votes int
	}
	topAxis := func(votes map[int64]int) []axisVote {
		out := make([]axisVote, 0, len(votes))
		for k, v := range votes {
			if v >= 2 {
				out = append(out, axisVote{coord: k, votes: v})
			}
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].votes != out[j].votes {
				return out[i].votes > out[j].votes
			}
			return out[i].coord < out[j].coord
		})
		if len(out) > 15 {
			out = out[:15]
		}
		return out
	}
	topCX := topAxis(cxVotes)
	topCY := topAxis(cyVotes)

	type symCenter struct {
		c     day07Int2
		votes int
		isSym bool
	}
	centerMap := make(map[day07Int2]int)
	for k, v := range exactVotes {
		if v >= minPairs {
			centerMap[k] = v * 2
		}
	}
	for _, vx := range topCX {
		for _, vy := range topCY {
			c := day07Int2{x: vx.coord, y: vy.coord}
			v := vx.votes + vy.votes
			if cur, ok := centerMap[c]; !ok || v > cur {
				centerMap[c] = v
			}
		}
	}

	// Coarse +-1 bucket midpoint voting for small/compact subsets when jitter shifts midpoints by 1.
	if m <= 200 {
		coarseVotes := make(map[day07Int2]int)
		for i := 0; i < m; i++ {
			p1 := pts[subset[i]]
			for j := i + 1; j < m; j++ {
				p2 := pts[subset[j]]
				mx := (p1.sx + p2.sx) / 2
				my := (p1.sy + p2.sy) / 2
				bx := mx >> 1
				by := my >> 1
				coarseVotes[day07Int2{x: bx, y: by}]++
			}
		}
		type bucketHit struct {
			b day07Int2
			v int
		}
		var bh []bucketHit
		for b, v := range coarseVotes {
			if v >= 4 {
				bh = append(bh, bucketHit{b: b, v: v})
			}
		}
		sort.Slice(bh, func(i, j int) bool {
			if bh[i].v != bh[j].v {
				return bh[i].v > bh[j].v
			}
			if bh[i].b.x != bh[j].b.x {
				return bh[i].b.x < bh[j].b.x
			}
			return bh[i].b.y < bh[j].b.y
		})
		if len(bh) > 6 {
			bh = bh[:6]
		}
		for _, h := range bh {
			c := day07Int2{x: h.b.x * 2, y: h.b.y * 2}
			if _, exists := centerMap[c]; !exists {
				centerMap[c] = h.v
			}
		}
	}

	symCenters := make([]symCenter, 0, len(centerMap))
	for k, v := range centerMap {
		symCenters = append(symCenters, symCenter{c: k, votes: v, isSym: true})
	}
	sort.Slice(symCenters, func(i, j int) bool {
		if symCenters[i].votes != symCenters[j].votes {
			return symCenters[i].votes > symCenters[j].votes
		}
		if symCenters[i].c.x != symCenters[j].c.x {
			return symCenters[i].c.x < symCenters[j].c.x
		}
		return symCenters[i].c.y < symCenters[j].c.y
	})
	if len(symCenters) > 40 {
		symCenters = symCenters[:40]
	}

	// Path A: 180-degree symmetric X checks on symCenters (hollow block-letter, curved, pixel-art X).
	diagAngle := math.Pi/2.0 - 2.0*math.Atan(0.35)
	cardAngle := 2.0 * math.Atan(0.35)
	for _, sc := range symCenters {
		if err := ctx.Err(); err != nil {
			return err
		}
		cx, cy := sc.c.x, sc.c.y

		var s180, posIDs, negIDs []int
		type quadStats struct {
			ids  []int
			minR float64
			maxR float64
		}
		var qNE, qSW, qNW, qSE quadStats

		for _, id := range subset {
			p := pts[id]
			dx := p.sx - cx
			dy := p.sy - cy
			if dx == 0 && dy == 0 {
				continue
			}
			ref := day07Int2{x: 2*cx - p.sx, y: 2*cy - p.sy}
			if _, ok := ptSet[ref]; !ok {
				continue
			}
			s180 = append(s180, id)
			if dx*dy > 0 {
				posIDs = append(posIDs, id)
			} else if dx*dy < 0 {
				negIDs = append(negIDs, id)
			}

			adx := math.Abs(float64(dx))
			ady := math.Abs(float64(dy))
			if adx > 0.35*ady && ady > 0.35*adx {
				r := math.Hypot(adx, ady)
				var qs *quadStats
				if dx > 0 && dy > 0 {
					qs = &qNE
				} else if dx < 0 && dy < 0 {
					qs = &qSW
				} else if dx < 0 && dy > 0 {
					qs = &qNW
				} else {
					qs = &qSE
				}
				if len(qs.ids) == 0 || r < qs.minR {
					qs.minR = r
				}
				if len(qs.ids) == 0 || r > qs.maxR {
					qs.maxR = r
				}
				qs.ids = append(qs.ids, id)
			}
		}

		if len(s180) < 4 {
			continue
		}
		pairedFrac := float64(len(s180)) / float64(m)

		// Path A1: Fit pinned orthogonal lines through C on NE+SW and NW+SE.
		if len(posIDs) >= 2 && len(negIDs) >= 2 {
			pa, pb, pc, pPos, _, ok1 := day07FitOrthogonalPinned(pts, posIDs, cx, cy, 3.0)
			na, nb, nc, nPos, _, ok2 := day07FitOrthogonalPinned(pts, negIDs, cx, cy, 3.0)
			if ok1 && ok2 && pPos && !nPos {
				ap1 := day07BuildApproxLineFromPts(true, pa, pb, pc, pts, posIDs, 2.0)
				ap2 := day07BuildApproxLineFromPts(false, na, nb, nc, pts, negIDs, 2.0)
				if len(ap1.pts) >= 2 && len(ap2.pts) >= 2 {
					u1x, u1y := -ap1.b, ap1.a
					if u1x < 0 {
						u1x, u1y = -u1x, -u1y
					}
					u2x, u2y := -ap2.b, ap2.a
					if u2x < 0 {
						u2x, u2y = -u2x, -u2y
					}
					l1 := day07CandLine{isExact: false, approx: ap1, ux: u1x, uy: u1y, effW: ap1.effW, pts: ap1.pts, inSet: ap1.inlier}
					l2 := day07CandLine{isExact: false, approx: ap2, ux: u2x, uy: u2y, effW: ap2.effW, pts: ap2.pts, inSet: ap2.inlier}
					if cand, ok := day07ScoreLinesAtCenter(l1, l2, big.NewInt(cx), big.NewInt(cy), u1x, u1y, u2x, u2y, pts, m, true, rhoBase, pairedFrac); ok {
						insertTop(cand)
					}
				}
			}
		}

		// Path A2: Shape-agnostic 4-quadrant symmetric X (hollow block-letter / curved / pixel-art X).
		if len(qNE.ids) >= 2 && len(qSW.ids) >= 2 && len(qNW.ids) >= 2 && len(qSE.ids) >= 2 {
			maxOuterR := math.Max(math.Max(qNE.maxR, qSW.maxR), math.Max(qNW.maxR, qSE.maxR))
			if maxOuterR <= 0 {
				continue
			}

			localIDs := day07ExtractBoxSortedX(pts, sortedX, float64(cx)-maxOuterR, float64(cx)+maxOuterR, float64(cy)-maxOuterR, float64(cy)+maxOuterR)
			cardCount := 0
			for _, id := range localIDs {
				dx := float64(pts[id].sx - cx)
				dy := float64(pts[id].sy - cy)
				r := math.Hypot(dx, dy)
				if r < 0.45*maxOuterR || r > maxOuterR {
					continue
				}
				adx, ady := math.Abs(dx), math.Abs(dy)
				if adx <= 0.35*ady || ady <= 0.35*adx {
					cardCount++
				}
			}

			radialSpreadOK := qNE.maxR >= 1.4*qNE.minR && qSW.maxR >= 1.4*qSW.minR &&
				qNW.maxR >= 1.4*qNW.minR && qSE.maxR >= 1.4*qSE.minR
			tightCornerSpreadOK := cardCount <= 2 &&
				qNE.maxR >= 1.08*qNE.minR && qSW.maxR >= 1.08*qSW.minR &&
				qNW.maxR >= 1.08*qNW.minR && qSE.maxR >= 1.08*qSE.minR
			if !radialSpreadOK && !tightCornerSpreadOK {
				continue
			}

			diagTotal := len(qNE.ids) + len(qSW.ids) + len(qNW.ids) + len(qSE.ids)
			cardArea := 4.0 * 0.5 * cardAngle * (maxOuterR*maxOuterR - (0.45*maxOuterR)*(0.45*maxOuterR))
			diagSectorArea := 0.5 * diagAngle * maxOuterR * maxOuterR
			rhoCard := float64(cardCount) / math.Max(cardArea, 1.0)
			if cardCount == 0 {
				rhoCard = 0.15 / math.Max(cardArea, 1.0)
			}
			rhoEff := math.Max(rhoBase, rhoCard)
			lamDiag := rhoEff * diagSectorArea

			llrNE := day07PoissonLLR(float64(len(qNE.ids)), lamDiag)
			llrSW := day07PoissonLLR(float64(len(qSW.ids)), lamDiag)
			llrNW := day07PoissonLLR(float64(len(qNW.ids)), lamDiag)
			llrSE := day07PoissonLLR(float64(len(qSE.ids)), lamDiag)
			minQuadLLR := math.Min(math.Min(llrNE, llrSW), math.Min(llrNW, llrSE))
			if minQuadLLR < 3.8 {
				continue
			}

			minArm := len(qNE.ids)
			maxArm := len(qNE.ids)
			for _, k := range []int{len(qSW.ids), len(qNW.ids), len(qSE.ids)} {
				if k < minArm {
					minArm = k
				}
				if k > maxArm {
					maxArm = k
				}
			}
			minR := math.Min(math.Min(qNE.maxR, qSW.maxR), math.Min(qNW.maxR, qSE.maxR))
			balFactor := 0.5*(minR/maxOuterR) + 0.5*(float64(minArm)/float64(maxArm))
			sumLLR := llrNE + llrSW + llrNW + llrSE
			excessLLR := math.Min(sumLLR-4.0*minQuadLLR, 4.0*minQuadLLR)

			l1Set := make(map[int]bool, len(qNE.ids)+len(qSW.ids))
			for _, id := range qNE.ids {
				l1Set[id] = true
			}
			for _, id := range qSW.ids {
				l1Set[id] = true
			}
			l2Set := make(map[int]bool, len(qNW.ids)+len(qSE.ids))
			for _, id := range qNW.ids {
				l2Set[id] = true
			}
			for _, id := range qSE.ids {
				l2Set[id] = true
			}

			wSector := diagSectorArea / maxOuterR
			insertTop(day07XCandidate{
				score:          (minQuadLLR + 0.15*excessLLR) * balFactor * 1.15,
				minArmLLR:      minQuadLLR,
				minArm:         minArm,
				symmRank:       2,
				symmFac:        1.15,
				symmPairedFrac: pairedFrac,
				totalPts:       diagTotal,
				bestR:          maxOuterR,
				cx:             big.NewInt(cx),
				cy:             big.NewInt(cy),
				cxS:            float64(cx),
				cyS:            float64(cy),
				k1L:            len(qSW.ids),
				k1R:            len(qNE.ids),
				k2L:            len(qNW.ids),
				k2R:            len(qSE.ids),
				w1Eff:          wSector,
				w2Eff:          wSector,
				isSymmShape:    true,
				balFactor:      balFactor,
				localPurity:    1.0,
				l1Set:          l1Set,
				l2Set:          l2Set,
			})
		}
	}

	// Path B: Direct Point-Centered & Symmetry-Centered Polar 4-Arm Ray X Detector.
	seenCenter := make(map[day07Int2]bool, m+len(symCenters))
	var polarCenters []day07Int2
	for _, sc := range symCenters {
		if !seenCenter[sc.c] {
			seenCenter[sc.c] = true
			polarCenters = append(polarCenters, sc.c)
		}
	}
	if m <= 600 {
		for _, id := range sortedX {
			c := day07Int2{x: pts[id].sx, y: pts[id].sy}
			if !seenCenter[c] {
				seenCenter[c] = true
				polarCenters = append(polarCenters, c)
			}
		}
	} else {
		step := float64(m) / 250.0
		for i := 0; i < 250; i++ {
			id := sortedX[int(float64(i)*step)]
			c := day07Int2{x: pts[id].sx, y: pts[id].sy}
			if !seenCenter[c] {
				seenCenter[c] = true
				polarCenters = append(polarCenters, c)
			}
		}
	}

	const numBins = 72
	const binWidthRad = 2.0 * math.Pi / float64(numBins)
	const maxRing = 41
	var ringBins [maxRing + 1][numBins]uint16
	var ringTots [maxRing + 1]uint16
	var cumBins [maxRing + 1][numBins]int
	var cumTots [maxRing + 1]int

	evalPolarAxisPair := func(cx, cy int64, R float64, ang1, ang2, halfConeRad float64, localIDs []int) {
		u1x, u1y := math.Cos(ang1), math.Sin(ang1)
		if u1x < 0 || (u1x == 0 && u1y < 0) {
			u1x, u1y = -u1x, -u1y
		}
		u2x, u2y := math.Cos(ang2), math.Sin(ang2)
		if u2x < 0 || (u2x == 0 && u2y < 0) {
			u2x, u2y = -u2x, -u2y
		}
		if math.Abs(u1x) < 0.05 || math.Abs(u1y) < 0.05 || math.Abs(u2x) < 0.05 || math.Abs(u2y) < 0.05 {
			return
		}
		if math.Abs(u1x*u2x+u1y*u2y) > 0.9397 {
			return
		}

		sinCone := math.Sin(halfConeRad)
		var arm1IDs, arm2IDs []int
		for _, id := range localIDs {
			dx := float64(pts[id].sx - cx)
			dy := float64(pts[id].sy - cy)
			if math.Abs(dx) <= 0.08*math.Abs(dy) || math.Abs(dy) <= 0.08*math.Abs(dx) {
				continue
			}
			r := math.Hypot(dx, dy)
			if r <= 1.0 || r > R {
				continue
			}
			d1 := math.Abs(-u1y*dx + u1x*dy)
			d2 := math.Abs(-u2y*dx + u2x*dy)
			tol1 := math.Max(1.8, r*sinCone)
			tol2 := math.Max(1.8, r*sinCone)
			in1 := d1 <= tol1
			in2 := d2 <= tol2
			if in1 && (!in2 || d1 <= d2) {
				arm1IDs = append(arm1IDs, id)
			} else if in2 {
				arm2IDs = append(arm2IDs, id)
			}
		}
		if len(arm1IDs) < 2 || len(arm2IDs) < 2 {
			return
		}

		fitArm := func(ids []int, ux, uy float64) (day07CandLine, bool) {
			a, b, c, pos, isCard, ok := day07FitOrthogonalPinned(pts, ids, cx, cy, 2.5)
			if isCard {
				return day07CandLine{}, false
			}
			if !ok {
				a = -uy
				b = ux
				if a < 0 {
					a, b = -a, -b
				}
				c = a*float64(cx) + b*float64(cy)
				pos = b < 0
			}
			maxDev := 0.0
			for _, id := range ids {
				d := math.Abs(a*float64(pts[id].sx) + b*float64(pts[id].sy) - c)
				if d > maxDev {
					maxDev = d
				}
			}
			tol := math.Max(1.5, math.Min(maxDev+0.5, R*0.35))
			ap := day07BuildApproxLineFromPts(pos, a, b, c, pts, ids, tol)
			if len(ap.pts) < 2 {
				return day07CandLine{}, false
			}
			fux, fuy := -ap.b, ap.a
			if fux < 0 {
				fux, fuy = -fux, -fuy
			}
			return day07CandLine{
				isExact: false,
				approx:  ap,
				ux:      fux,
				uy:      fuy,
				effW:    ap.effW,
				pts:     ap.pts,
				inSet:   ap.inlier,
			}, true
		}

		l1, ok1 := fitArm(arm1IDs, u1x, u1y)
		l2, ok2 := fitArm(arm2IDs, u2x, u2y)
		if !ok1 || !ok2 {
			return
		}
		if math.Abs(l1.ux) < 0.05 || math.Abs(l1.uy) < 0.05 || math.Abs(l2.ux) < 0.05 || math.Abs(l2.uy) < 0.05 {
			return
		}
		if math.Abs(l1.ux*l2.ux+l1.uy*l2.uy) > 0.9397 {
			return
		}
		if cand, ok := day07ScoreLinesAtCenter(l1, l2, big.NewInt(cx), big.NewInt(cy), l1.ux, l1.uy, l2.ux, l2.uy, pts, m, true, rhoBase, 0); ok {
			insertTop(cand)
		}
	}

	isNonCardinalBin := func(b int) bool {
		mod := b % 18
		return mod >= 1 && mod <= 16
	}

	for cIdx, center := range polarCenters {
		if cIdx&31 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		cx, cy := center.x, center.y

		for r := 0; r <= maxRing; r++ {
			if ringTots[r] != 0 {
				ringTots[r] = 0
				clear(ringBins[r][:])
			}
		}

		var scanIDs []int
		if m <= 600 {
			scanIDs = subset
		} else {
			// For large clouds, restrict to local box around center if dense, or subset.
			scanIDs = subset
		}

		highestRing := 0
		for _, id := range scanIDs {
			dx := float64(pts[id].sx - cx)
			dy := float64(pts[id].sy - cy)
			if math.Abs(dx) <= 0.08*math.Abs(dy) || math.Abs(dy) <= 0.08*math.Abs(dx) {
				continue
			}
			r := math.Hypot(dx, dy)
			ring := int(math.Floor(2.0 * math.Log2(math.Max(r, 1.0))))
			if ring < 0 {
				ring = 0
			} else if ring > maxRing {
				ring = maxRing
			}
			if ring > highestRing {
				highestRing = ring
			}
			ang := math.Atan2(dy, dx)
			if ang < 0 {
				ang += 2.0 * math.Pi
			}
			b := int(ang/binWidthRad) % numBins
			if ringBins[ring][b] < 65535 {
				ringBins[ring][b]++
			}
			if ringTots[ring] < 65535 {
				ringTots[ring]++
			}
		}

		runningTot := 0
		for r := 0; r <= highestRing; r++ {
			runningTot += int(ringTots[r])
			cumTots[r] = runningTot
			if r == 0 {
				for b := 0; b < numBins; b++ {
					cumBins[0][b] = int(ringBins[0][b])
				}
			} else {
				for b := 0; b < numBins; b++ {
					cumBins[r][b] = cumBins[r-1][b] + int(ringBins[r][b])
				}
			}
		}

		type polarHit struct {
			ring     int
			b1, b2   int
			halfSpan int
			score    float64
		}
		var bestHit polarHit
		foundHit := false

		for r := 1; r <= highestRing; r++ {
			if ringTots[r] == 0 {
				continue
			}
			tot := cumTots[r]
			if tot < 8 {
				continue
			}
			minArmReq := 3
			if tot <= 24 {
				minArmReq = 2
			}

			for _, hs := range []int{1, 2} {
				var w [numBins]int
				for b := 0; b < numBins; b++ {
					s := 0
					for d := -hs; d <= hs; d++ {
						s += cumBins[r][(b+d+numBins)%numBins]
					}
					w[b] = s
				}
				sectorFrac := float64(2*hs+1) / float64(numBins)
				expectedArm := float64(tot) * sectorFrac
				for b1 := 0; b1 < 36; b1++ {
					if !isNonCardinalBin(b1) {
						continue
					}
					m1 := w[b1]
					if w[b1+36] < m1 {
						m1 = w[b1+36]
					}
					if m1 < minArmReq || float64(m1) <= 2.2*expectedArm {
						continue
					}
					for b2 := b1 + 4; b2 <= b1+32; b2++ {
						b2Mod := b2 % 36
						if !isNonCardinalBin(b2Mod) {
							continue
						}
						m2 := w[b2Mod]
						if w[b2Mod+36] < m2 {
							m2 = w[b2Mod+36]
						}
						if m2 < minArmReq || float64(m2) <= 2.2*expectedArm {
							continue
						}
						minArm := m1
						if m2 < minArm {
							minArm = m2
						}
						sc := float64(minArm) / math.Max(expectedArm, 0.2)
						if hs == 1 {
							sc *= 1.2
						}
						if !foundHit || sc > bestHit.score {
							foundHit = true
							bestHit = polarHit{ring: r, b1: b1, b2: b2Mod, halfSpan: hs, score: sc}
						}
					}
				}
			}
		}

		if foundHit {
			R := math.Pow(2.0, float64(bestHit.ring+1)/2.0) * 1.05
			localIDs := day07ExtractBoxSortedX(pts, sortedX, float64(cx)-R, float64(cx)+R, float64(cy)-R, float64(cy)+R)
			ang1 := (float64(bestHit.b1) + 0.5) * binWidthRad
			ang2 := (float64(bestHit.b2) + 0.5) * binWidthRad
			halfCone := float64(bestHit.halfSpan)*binWidthRad + 0.5*binWidthRad
			evalPolarAxisPair(cx, cy, R, ang1, ang2, halfCone, localIDs)
		}
	}

	return nil
}

// Detector 3: Approximate / jittered / Bresenham / rotated line sweep + multi-scale RANSAC.
func detectApproxLinesX(ctx context.Context, pts []day07ShiftedPt, subset []int, robustSpan float64) ([]day07ApproxLine, []day07ApproxLine, error) {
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
		key := fmt.Sprintf("%v:%.3f:%.3f:%.1f:%.1f:%d", cand.pos, cand.a, cand.b, cand.c, tol, len(cand.pts))
		if seenKey[key] {
			return
		}
		seenKey[key] = true
		allCands = append(allCands, cand)
	}

	tols := []float64{1.0}
	if robustSpan >= 16 {
		tols = append(tols, 2.0)
	}
	if robustSpan >= 32 {
		tols = append(tols, 4.0)
	}
	if robustSpan >= 64 {
		tols = append(tols, 8.0)
	}
	if robustSpan > 150 {
		capTol := math.Min(0.15*robustSpan, 400.0)
		for _, frac := range []float64{0.01, 0.025, 0.05, 0.08, 0.12} {
			t := math.Min(frac*robustSpan, capTol)
			if t > 9.0 {
				tols = append(tols, t)
			}
		}
	}

	type projDir struct {
		an, bn float64
		pos    bool
	}
	var dirs []projDir
	seenAngle := make(map[int]bool)
	addDir := func(an, bn float64, pos bool) {
		if an < 0 {
			an, bn = -an, -bn
		}
		angKey := int(math.Round(math.Atan2(an, bn) * 10000.0))
		if pos {
			angKey += 1000000
		}
		if seenAngle[angKey] {
			return
		}
		seenAngle[angKey] = true
		dirs = append(dirs, projDir{an: an, bn: bn, pos: pos})
	}
	// 2-degree angle sweep across 6..84 deg and -84..-6 deg plus common rational slopes.
	if len(subset) >= 12 {
		for deg := 6; deg <= 84; deg += 2 {
			rad := float64(deg) * math.Pi / 180.0
			an := math.Sin(rad)
			bn := math.Cos(rad)
			addDir(an, -bn, true)
			addDir(an, bn, false)
		}
		rationalSlopes := [][2]float64{
			{1, 2}, {2, 1}, {2, 3}, {3, 2}, {3, 4}, {4, 3},
			{1, 3}, {3, 1}, {2, 5}, {5, 2}, {3, 5}, {5, 3},
		}
		for _, rs := range rationalSlopes {
			norm := math.Hypot(rs[0], rs[1])
			an := rs[1] / norm
			bn := rs[0] / norm
			addDir(an, -bn, true)
			addDir(an, bn, false)
		}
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
				l, r, cnt int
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
				if fa, fb, fc, fPos, ok := day07FitOrthogonalWithRatio(pts, ids, 4.5); ok && fPos == dir.pos {
					for _, tightTol := range []float64{1.0, 2.0, 4.0, 8.0} {
						if tightTol < tol {
							addCand(day07BuildApproxLineFromPts(dir.pos, fa, fb, fc, pts, subset, tightTol), tightTol)
						}
					}
					addCand(day07BuildApproxLineFromPts(dir.pos, fa, fb, fc, pts, subset, tol), tol)
				}
				kept++
				if kept >= 4 {
					break
				}
			}
		}
	}

	// Deterministic multi-scale pair-seeded RANSAC (both compact and large separation).
	if len(subset) >= 8 && robustSpan > 0 {
		m := len(subset)
		maxPairs := 4000
		if m > 800 {
			maxPairs = 2000
		}
		minSepCompact := math.Max(4.0, 0.01*robustSpan)
		minSepLarge := math.Max(12.0, 0.08*robustSpan)
		rng := rand.New(rand.NewSource(20260703))
		type ransacHit struct {
			a, b, c float64
			pos     bool
			cnt     int
			tol     float64
		}
		var posHits15, negHits15, posHits35, negHits35 []ransacHit
		seenModel := make(map[string]bool)

		evalPair := func(p1, p2 day07ShiftedPt, minSep float64) {
			dx := float64(p2.sx - p1.sx)
			dy := float64(p2.sy - p1.sy)
			dist := math.Hypot(dx, dy)
			if dist < minSep {
				return
			}
			ux, uy := math.Abs(dx)/dist, math.Abs(dy)/dist
			if ux < 0.05 || uy < 0.05 {
				return
			}
			a := -dy / dist
			b := dx / dist
			if a < 0 {
				a, b = -a, -b
			}
			c := a*float64(p1.sx) + b*float64(p1.sy)
			pos := b < 0
			mKey := fmt.Sprintf("%v:%d:%d:%d", pos, int(math.Round(a*200)), int(math.Round(b*200)), int(math.Round(c/4.0)))
			if seenModel[mKey] {
				return
			}
			seenModel[mKey] = true

			c15, c35 := 0, 0
			for _, id := range subset {
				pt := pts[id]
				dev := math.Abs(a*float64(pt.sx) + b*float64(pt.sy) - c)
				if dev <= 3.5 {
					c35++
					if dev <= 1.5 {
						c15++
					}
				}
			}
			if c15 >= 4 {
				h := ransacHit{a: a, b: b, c: c, pos: pos, cnt: c15, tol: 1.5}
				if pos {
					posHits15 = append(posHits15, h)
				} else {
					negHits15 = append(negHits15, h)
				}
			}
			if c35 >= 4 {
				h := ransacHit{a: a, b: b, c: c, pos: pos, cnt: c35, tol: 3.5}
				if pos {
					posHits35 = append(posHits35, h)
				} else {
					negHits35 = append(negHits35, h)
				}
			}
		}

		totalPairs := m * (m - 1) / 2
		if totalPairs <= maxPairs {
			for i := 0; i < m; i++ {
				if i&63 == 0 {
					if err := ctx.Err(); err != nil {
						return nil, nil, err
					}
				}
				for j := i + 1; j < m; j++ {
					evalPair(pts[subset[i]], pts[subset[j]], minSepCompact)
				}
			}
		} else {
			halfPairs := maxPairs / 2
			for p := 0; p < halfPairs; p++ {
				if p&255 == 0 {
					if err := ctx.Err(); err != nil {
						return nil, nil, err
					}
				}
				i := rng.Intn(m)
				j := rng.Intn(m)
				if i != j {
					evalPair(pts[subset[i]], pts[subset[j]], minSepLarge)
				}
			}
			// Also sample local neighbor pairs in X for compact X's.
			sortedLocal := make([]int, m)
			copy(sortedLocal, subset)
			sort.Slice(sortedLocal, func(i, j int) bool {
				return pts[sortedLocal[i]].sx < pts[sortedLocal[j]].sx
			})
			for p := 0; p < halfPairs; p++ {
				if p&255 == 0 {
					if err := ctx.Err(); err != nil {
						return nil, nil, err
					}
				}
				i := rng.Intn(m)
				off := 1 + rng.Intn(24)
				if i+off < m {
					evalPair(pts[sortedLocal[i]], pts[sortedLocal[i+off]], minSepCompact)
				}
			}
		}

		emitRansac := func(hits []ransacHit) {
			sort.Slice(hits, func(i, j int) bool {
				return hits[i].cnt > hits[j].cnt
			})
			limit := len(hits)
			if limit > 8 {
				limit = 8
			}
			for _, h := range hits[:limit] {
				ap := day07BuildApproxLineFromPts(h.pos, h.a, h.b, h.c, pts, subset, h.tol)
				if fa, fb, fc, fPos, ok := day07FitOrthogonalTrimmed(pts, ap.pts, 4.0); ok && fPos == h.pos {
					addCand(day07BuildApproxLineFromPts(fPos, fa, fb, fc, pts, subset, h.tol), h.tol)
				} else {
					addCand(ap, h.tol)
				}
			}
		}
		emitRansac(posHits15)
		emitRansac(negHits15)
		emitRansac(posHits35)
		emitRansac(negHits35)
	}

	var posApprox, negApprox []day07ApproxLine
	for _, c := range allCands {
		if c.pos {
			posApprox = append(posApprox, c)
		} else {
			negApprox = append(negApprox, c)
		}
	}
	sortApprox := func(lines []day07ApproxLine) []day07ApproxLine {
		sort.Slice(lines, func(i, j int) bool {
			if len(lines[i].pts) != len(lines[j].pts) {
				return len(lines[i].pts) > len(lines[j].pts)
			}
			return lines[i].tol < lines[j].tol
		})
		if len(lines) > 36 {
			return lines[:36]
		}
		return lines
	}
	return sortApprox(posApprox), sortApprox(negApprox), nil
}

// Detector 4 & 5: Multi-Scale 2D Raster X-Template & Void-X Peak Finder.
type day07TemplatePeak struct {
	cx0, cy0 float64
	rx, ry   float64
	strokeW  float64
	score    float64
}

type day07VoidPeak struct {
	cx0, cy0   float64
	rx, ry     float64
	ax, ay     int
	strokeW    float64
	minArmDepl float64
	score      float64
}

func detect2DTemplateX(ctx context.Context, pts []day07ShiftedPt, subset []int, sortedX []int, rhoGlobal float64, insertTop func(day07XCandidate)) ([]day07VoidPeak, error) {
	m := len(subset)
	if m < 16 {
		return nil, nil
	}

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
	halfWidths := []int{1, 2, 3, 5}
	type aspectSpec struct {
		ax, ay int
	}
	aspects := []aspectSpec{{1, 1}, {2, 3}, {3, 2}, {1, 2}, {2, 1}, {3, 1}, {1, 3}, {5, 2}, {2, 5}}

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
		}

		var rowPref [gridSize][gridSize + 1]int
		var colPref [gridSize][gridSize + 1]int
		var pref2D [gridSize + 1][gridSize + 1]int
		for y := 0; y < gridSize; y++ {
			rSum := 0
			for x := 0; x < gridSize; x++ {
				rSum += grid[y][x]
				rowPref[y][x+1] = rSum
				pref2D[y+1][x+1] = pref2D[y][x+1] + rSum
			}
		}
		for x := 0; x < gridSize; x++ {
			cSum := 0
			for y := 0; y < gridSize; y++ {
				cSum += grid[y][x]
				colPref[x][y+1] = cSum
			}
		}

		boxSum := func(x0, y0, x1, y1 int) int {
			return pref2D[y1+1][x1+1] - pref2D[y0][x1+1] - pref2D[y1+1][x0] + pref2D[y0][x0]
		}
		rowSum := func(y, x0, x1 int) int {
			return rowPref[y][x1+1] - rowPref[y][x0]
		}
		colSum := func(x, y0, y1 int) int {
			return colPref[x][y1+1] - colPref[x][y0]
		}

		recordPosPeak := func(cx, cy, aNE, aSW, aNW, aSE, bgPts, bgCells, armCells, rxCells, ryCells, t int) {
			if aNE <= 0 || aSW <= 0 || aNW <= 0 || aSE <= 0 {
				return
			}
			if bgPts < 0 {
				bgPts = 0
			}
			rhoWedge := float64(bgPts) / float64(bgCells)
			lamArm := math.Max(rhoWedge, rhoFloorCell) * float64(armCells)
			llrNE := day07PoissonLLR(float64(aNE), lamArm)
			llrSW := day07PoissonLLR(float64(aSW), lamArm)
			llrNW := day07PoissonLLR(float64(aNW), lamArm)
			llrSE := day07PoissonLLR(float64(aSE), lamArm)
			minArmLLR := math.Min(math.Min(llrNE, llrSW), math.Min(llrNW, llrSE))
			if minArmLLR > 2.0 {
				sumLLR := llrNE + llrSW + llrNW + llrSE
				peaks = append(peaks, day07TemplatePeak{
					cx0:     originX + float64(cx)*cellW,
					cy0:     originY + float64(cy)*cellW,
					rx:      float64(rxCells) * cellW,
					ry:      float64(ryCells) * cellW,
					strokeW: float64(2*t+1) * cellW,
					score:   minArmLLR + 0.1*(sumLLR-4.0*minArmLLR),
				})
			}
		}

		recordVoidPeak := func(cx, cy, center, aNE, aSW, aNW, aSE, wN, wS, wE, wW, wedgeNS, wedgeEW, armCells, rxCells, ryCells, t int, asp aspectSpec) {
			if wedgeNS <= 0 || wedgeEW <= 0 {
				return
			}
			minWedge := wN
			for _, w := range []int{wS, wE, wW} {
				if w < minWedge {
					minWedge = w
				}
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
			if minRho <= 0 || minRho*4.0 < maxRho {
				return
			}
			lamArm := minRho * float64(armCells)
			lamCenter := minRho * float64((2*t+1)*(2*t+1))
			if float64(center) > math.Max(1.0, 0.35*lamCenter) {
				return
			}
			if float64(aNE) > 0.35*lamArm || float64(aSW) > 0.35*lamArm ||
				float64(aNW) > 0.35*lamArm || float64(aSE) > 0.35*lamArm {
				return
			}
			dNE := day07PoissonDepletionLLR(float64(aNE), lamArm)
			dSW := day07PoissonDepletionLLR(float64(aSW), lamArm)
			dNW := day07PoissonDepletionLLR(float64(aNW), lamArm)
			dSE := day07PoissonDepletionLLR(float64(aSE), lamArm)
			minArmDepl := math.Min(math.Min(dNE, dSW), math.Min(dNW, dSE))
			if minArmDepl >= 4.0 {
				sumDepl := dNE + dSW + dNW + dSE
				voidPeaks = append(voidPeaks, day07VoidPeak{
					cx0:        originX + float64(cx)*cellW,
					cy0:        originY + float64(cy)*cellW,
					rx:         float64(rxCells) * cellW,
					ry:         float64(ryCells) * cellW,
					ax:         asp.ax,
					ay:         asp.ay,
					strokeW:    float64(2*t+1) * cellW,
					minArmDepl: minArmDepl,
					score:      minArmDepl + 0.1*(sumDepl-4.0*minArmDepl),
				})
			}
		}

		for _, r := range radii {
			if err := ctx.Err(); err != nil {
				return err
			}
			for _, t := range halfWidths {
				if t == 0 && r < 8 {
					continue
				}
				if r <= 5 && t > 1 {
					continue
				}
				if t > (r*4)/10 {
					continue
				}
				step := 1
				if r >= 7 {
					step = 2
				}
				for _, asp := range aspects {
					rx, ry := r, r
					if asp.ay > asp.ax {
						rx = (r*asp.ax + asp.ay/2) / asp.ay
						if rx < t+2 {
							continue
						}
					} else if asp.ax > asp.ay {
						ry = (r*asp.ay + asp.ax/2) / asp.ax
						if ry < t+2 {
							continue
						}
					}
					if rx+t >= gridSize/2 || ry+t >= gridSize/2 {
						continue
					}

					var armCells, bgCells, wedgeNS, wedgeEW int
					if asp.ax == 1 && asp.ay == 1 {
						armCells = (r - t) * (2*t + 1)
						bgCells = (2*r+1)*(2*r+1) - (2*t+1)*(2*t+1) - 4*armCells
						wedgeNS = (r - t) * (r - t)
						wedgeEW = wedgeNS
					} else if asp.ay > asp.ax {
						armCells = (r - t) * (2*t + 1)
						bgCells = (2*rx+1)*(2*r+1) - (2*t+1)*(2*t+1) - 4*armCells
						wedgeNS = (r - t) * (rx - t)
						wedgeEW = wedgeNS
					} else {
						armCells = (r - t) * (2*t + 1)
						bgCells = (2*r+1)*(2*ry+1) - (2*t+1)*(2*t+1) - 4*armCells
						wedgeNS = (r - t) * (ry - t)
						wedgeEW = wedgeNS
					}
					if bgCells <= 0 {
						continue
					}

					for cy := ry + t; cy < gridSize-ry-t; cy += step {
						for cx := rx + t; cx < gridSize-rx-t; cx += step {
							tot := boxSum(cx-rx, cy-ry, cx+rx, cy+ry)
							if tot < 4 {
								continue
							}
							center := boxSum(cx-t, cy-t, cx+t, cy+t)
							aNE, aSW, aNW, aSE := 0, 0, 0, 0
							if asp.ax == 1 && asp.ay == 1 {
								for k := t + 1; k <= r; k++ {
									aNE += rowSum(cy+k, cx+k-t, cx+k+t)
									aSW += rowSum(cy-k, cx-k-t, cx-k+t)
									aNW += rowSum(cy+k, cx-k-t, cx-k+t)
									aSE += rowSum(cy-k, cx+k-t, cx+k+t)
								}
							} else if asp.ay > asp.ax {
								for ky := t + 1; ky <= r; ky++ {
									kx := (ky*asp.ax + asp.ay/2) / asp.ay
									aNE += rowSum(cy+ky, cx+kx-t, cx+kx+t)
									aSW += rowSum(cy-ky, cx-kx-t, cx-kx+t)
									aNW += rowSum(cy+ky, cx-kx-t, cx-kx+t)
									aSE += rowSum(cy-ky, cx+kx-t, cx+kx+t)
								}
							} else {
								for kx := t + 1; kx <= r; kx++ {
									ky := (kx*asp.ay + asp.ax/2) / asp.ax
									aNE += colSum(cx+kx, cy+ky-t, cy+ky+t)
									aSW += colSum(cx-kx, cy-ky-t, cy-ky+t)
									aNW += colSum(cx-kx, cy+ky-t, cy+ky+t)
									aSE += colSum(cx+kx, cy-ky-t, cy-ky+t)
								}
							}

							if t >= 1 {
								bgPts := tot - center - (aNE + aSW + aNW + aSE)
								recordPosPeak(cx, cy, aNE, aSW, aNW, aSE, bgPts, bgCells, armCells, rx, ry, t)
							}

							if t <= 3 && wedgeNS > 0 && wedgeEW > 0 && float64(center) <= 1.0+0.12*float64(tot) {
								wN, wS, wE, wW := 0, 0, 0, 0
								if asp.ax == 1 && asp.ay == 1 {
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
								} else if asp.ay > asp.ax {
									for ky := t + 1; ky <= r; ky++ {
										kx := (ky*asp.ax + asp.ay/2) / asp.ay
										lo := cx - kx + t + 1
										hi := cx + kx - t - 1
										if lo <= hi {
											wN += rowSum(cy+ky, lo, hi)
											wS += rowSum(cy-ky, lo, hi)
										}
									}
									for kx := t + 1; kx <= rx; kx++ {
										ky := (kx*asp.ay + asp.ax/2) / asp.ax
										ylo := cy - ky + t + 1
										yhi := cy + ky - t - 1
										if ylo <= yhi {
											wE += colSum(cx+kx, ylo, yhi)
											wW += colSum(cx-kx, ylo, yhi)
										}
									}
								} else {
									for ky := t + 1; ky <= ry; ky++ {
										kx := (ky*asp.ax + asp.ay/2) / asp.ay
										lo := cx - kx + t + 1
										hi := cx + kx - t - 1
										if lo <= hi {
											wN += rowSum(cy+ky, lo, hi)
											wS += rowSum(cy-ky, lo, hi)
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
									}
								}
								recordVoidPeak(cx, cy, center, aNE, aSW, aNW, aSE, wN, wS, wE, wW, wedgeNS, wedgeEW, armCells, rx, ry, t, asp)
							}
						}
					}
				}
			}
		}
		return nil
	}

	if err := scanBox(xMin, xMax, yMin, yMax); err != nil {
		return nil, err
	}
	if m >= 20 {
		lo := (m * 5) / 100
		hi := (m * 95) / 100
		if hi > lo {
			cxMin := float64(pts[sortedX[lo]].sx)
			cxMax := float64(pts[sortedX[hi]].sx)
			cyMin := ys[lo]
			cyMax := ys[hi]
			fullSpan := math.Max(xMax-xMin, yMax-yMin)
			coreSpan := math.Max(cxMax-cxMin, cyMax-cyMin)
			if coreSpan > 0 && coreSpan < 0.75*fullSpan {
				if err := scanBox(cxMin, cxMax, cyMin, cyMax); err != nil {
					return nil, err
				}
			}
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
				sep := math.Max(0.5*math.Max(math.Max(vp.rx, vp.ry), math.Max(kept.rx, kept.ry)), 10.0)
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
			sep := math.Max(0.5*math.Max(math.Max(pk.rx, pk.ry), math.Max(kept.rx, kept.ry)), 10.0)
			if math.Abs(pk.cx0-kept.cx0) <= sep && math.Abs(pk.cy0-kept.cy0) <= sep {
				tooClose = true
				break
			}
		}
		if !tooClose {
			distinct = append(distinct, pk)
			if len(distinct) >= 10 {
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

		if peakIdx < 4 && len(localIDs) < m && len(localIDs) <= 800 {
			posL, negL, err := detectExactLinesX(ctx, pts, localIDs, localIDs, true)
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
					if cand, ok := day07EvalCandPair(l1, l2, pts, localIDs, m, true, rhoGlobal); ok {
						insertTop(cand)
					}
				}
			}
		}

		crossHalfX := math.Min(math.Max(2.0, pk.strokeW*0.7), 0.25*pk.rx)
		crossHalfY := math.Min(math.Max(2.0, pk.strokeW*0.7), 0.25*pk.ry)
		slope := pk.ry / math.Max(pk.rx, 1.0)
		if slope < 0.25 {
			slope = 0.25
		} else if slope > 4.0 {
			slope = 4.0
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
		tol := math.Max(2.0, math.Min(pk.strokeW*1.1, 0.25*maxR))
		var posLine, negLine day07CandLine
		hasPosLine, hasNegLine := false, false
		if len(posArmIDs) >= 4 {
			if fa, fb, fc, fPos, ok := day07FitOrthogonalTrimmed(pts, posArmIDs, 2.5); ok && fPos {
				ap := day07BuildApproxLineFromPts(true, fa, fb, fc, pts, localIDs, tol)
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
			if fa, fb, fc, fPos, ok := day07FitOrthogonalTrimmed(pts, negArmIDs, 2.5); ok && !fPos {
				ap := day07BuildApproxLineFromPts(false, fa, fb, fc, pts, localIDs, tol)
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
			if cand, ok := day07EvalCandPair(posLine, negLine, pts, localIDs, m, true, rhoGlobal); ok && cand.minArm >= 2 {
				insertTop(cand)
			}
			if mx, my, snapped := day07TrySymmetrySnap(pts, posArmIDs, negArmIDs, int64(math.Round(pk.cx0)), int64(math.Round(pk.cy0)), math.Max(15.0, 0.25*maxR)); snapped {
				if snapCand, okSnap := day07ScoreLinesAtCenter(posLine, negLine, big.NewInt(mx), big.NewInt(my), posLine.ux, posLine.uy, negLine.ux, negLine.uy, pts, m, true, rhoGlobal, 0); okSnap && snapCand.minArm >= 2 {
					insertTop(snapCand)
				}
			}
		}

		// Continuous 2D-shape X evaluation (handles solid thick/bold and hollow wide-border X).
		if len(localIDs) >= 12 {
			rx := math.Max(pk.rx, 4.0)
			ry := math.Max(pk.ry, 4.0)
			rBox := math.Max(rx, ry)
			armSlope := math.Min(math.Max(ry/rx, 0.25), 4.0)
			diagNorm := math.Hypot(armSlope, 1.0)
			halfStroke := math.Max(1.5, 0.5*pk.strokeW)
			step2D := math.Max(1.0, math.Min(halfStroke*0.5, rBox*0.04))
			armLen := math.Hypot(rx, ry)
			boxArea := (2.3 * rx) * (2.3 * ry)
			bgArea := math.Max(boxArea-4.0*armLen*(2.0*halfStroke), 1.0)

			eval2DCenter := func(cxF, cyF float64) (day07XCandidate, bool) {
				var kNE, kSW, kNW, kSE, bgPts, cardPts int
				l1Set := make(map[int]bool)
				l2Set := make(map[int]bool)
				for _, id := range localIDs {
					dx := float64(pts[id].sx) - cxF
					dy := float64(pts[id].sy) - cyF
					if math.Abs(dx) > 1.15*rx || math.Abs(dy) > 1.15*ry {
						continue
					}
					if math.Abs(dx) <= halfStroke && math.Abs(dy) <= halfStroke {
						continue
					}
					uDist := math.Abs(dy-armSlope*dx) / diagNorm
					vDist := math.Abs(dy+armSlope*dx) / diagNorm
					inU := uDist <= halfStroke
					inV := vDist <= halfStroke
					if inU && !inV {
						l1Set[id] = true
						if dx > 0 {
							kNE++
						} else {
							kSW++
						}
					} else if inV && !inU {
						l2Set[id] = true
						if dx < 0 {
							kNW++
						} else {
							kSE++
						}
					} else if inU && inV {
						if dx*dy >= 0 {
							l1Set[id] = true
							if dx > 0 {
								kNE++
							} else {
								kSW++
							}
						} else {
							l2Set[id] = true
							if dx < 0 {
								kNW++
							} else {
								kSE++
							}
						}
					} else {
						bgPts++
						rr := math.Hypot(dx, dy)
						if rr >= 0.25*rBox && rr <= rBox {
							adx, ady := math.Abs(dx), math.Abs(dy)
							if adx <= 0.35*ady || ady <= 0.35*adx {
								cardPts++
							}
						}
					}
				}
				minArm := kNE
				maxArm := kNE
				for _, v := range []int{kSW, kNW, kSE} {
					if v < minArm {
						minArm = v
					}
					if v > maxArm {
						maxArm = v
					}
				}
				diagTot := kNE + kSW + kNW + kSE
				if minArm < 3 || diagTot < 2*cardPts {
					return day07XCandidate{}, false
				}
				rhoBg := math.Max(float64(bgPts)/bgArea, rhoGlobal)
				lamArm := rhoBg * armLen * (2.0 * halfStroke)
				llrNE := day07PoissonLLR(float64(kNE), lamArm)
				llrSW := day07PoissonLLR(float64(kSW), lamArm)
				llrNW := day07PoissonLLR(float64(kNW), lamArm)
				llrSE := day07PoissonLLR(float64(kSE), lamArm)
				minArmLLR := math.Min(math.Min(llrNE, llrSW), math.Min(llrNW, llrSE))
				if minArmLLR < 5.0 {
					return day07XCandidate{}, false
				}
				sumLLR := llrNE + llrSW + llrNW + llrSE
				excessLLR := math.Min(sumLLR-4.0*minArmLLR, 4.0*minArmLLR)
				balFactor := float64(minArm) / math.Max(float64(maxArm), 1.0)
				symmRank, symmFac := 1, 1.08
				if math.Abs(armSlope-1.0) < 0.08 {
					symmRank, symmFac = 2, 1.15
				}
				u1x := 1.0 / diagNorm
				u1y := armSlope / diagNorm
				u2x := 1.0 / diagNorm
				u2y := -armSlope / diagNorm
				cxI := int64(math.Round(cxF))
				cyI := int64(math.Round(cyF))
				return day07XCandidate{
					score:       (minArmLLR + 0.15*excessLLR) * balFactor * symmFac,
					minArmLLR:   minArmLLR,
					minArm:      minArm,
					symmRank:    symmRank,
					symmFac:     symmFac,
					totalPts:    diagTot,
					bestR:       rBox,
					cx:          big.NewInt(cxI),
					cy:          big.NewInt(cyI),
					cxS:         float64(cxI),
					cyS:         float64(cyI),
					k1L:         kSW,
					k1R:         kNE,
					k2L:         kNW,
					k2R:         kSE,
					w1Eff:       2.0 * halfStroke,
					w2Eff:       2.0 * halfStroke,
					u1x:         u1x,
					u1y:         u1y,
					u2x:         u2x,
					u2y:         u2y,
					balFactor:   balFactor,
					localPurity: 1.0,
					l1Set:       l1Set,
					l2Set:       l2Set,
				}, true
			}

			var best2D day07XCandidate
			found2D := false
			for dyStep := -2; dyStep <= 2; dyStep++ {
				for dxStep := -2; dxStep <= 2; dxStep++ {
					cand, ok := eval2DCenter(pk.cx0+float64(dxStep)*step2D, pk.cy0+float64(dyStep)*step2D)
					if ok && (!found2D || cand.minArmLLR > best2D.minArmLLR+1e-6 || (math.Abs(cand.minArmLLR-best2D.minArmLLR) <= 1e-6 && cand.score > best2D.score)) {
						best2D = cand
						found2D = true
					}
				}
			}
			if found2D {
				if mx, my, snapped := day07TrySymmetrySnap(pts, posArmIDs, negArmIDs, best2D.cx.Int64(), best2D.cy.Int64(), math.Max(15.0, 0.25*rBox)); snapped {
					if snap2D, okSnap := eval2DCenter(float64(mx), float64(my)); okSnap && snap2D.minArmLLR >= best2D.minArmLLR*0.90 {
						best2D = snap2D
					}
				} else if ux, uy, okPt := day07SnapUniqueCenterPoint(pts, sortedX, best2D.cxS, best2D.cyS, math.Max(2.0, 0.08*rBox), nil, nil); okPt {
					if snap2D, okSnap := eval2DCenter(float64(ux), float64(uy)); okSnap && snap2D.minArmLLR >= best2D.minArmLLR*0.90 {
						best2D = snap2D
					}
				}
				insertTop(best2D)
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
	localIDs := day07ExtractBoxSortedX(pts, sortedX, vp.cx0-2.0*vp.rx, vp.cx0+2.0*vp.rx, vp.cy0-2.0*vp.ry, vp.cy0+2.0*vp.ry)
	if len(localIDs) < 20 {
		return 0, 0, 0, false
	}

	var uTopLeft, uBotRight []float64
	var vTopRight, vBotLeft []float64
	maxX := 1.15 * vp.rx
	maxY := 1.15 * vp.ry
	minAbs := math.Max(0.25*vp.strokeW, 0.5)
	for _, id := range localIDs {
		dx := float64(pts[id].sx) - vp.cx0
		dy := float64(pts[id].sy) - vp.cy0
		if math.Abs(dx) > maxX || math.Abs(dy) > maxY {
			continue
		}
		u := dy - slope*dx
		v := dy + slope*dx
		if math.Abs(u) > minAbs {
			if u > 0 {
				uTopLeft = append(uTopLeft, u)
			} else {
				uBotRight = append(uBotRight, u)
			}
		}
		if math.Abs(v) > minAbs {
			if v > 0 {
				vTopRight = append(vTopRight, v)
			} else {
				vBotLeft = append(vBotLeft, v)
			}
		}
	}
	if len(uTopLeft) < 4 || len(uBotRight) < 4 || len(vTopRight) < 4 || len(vBotLeft) < 4 {
		return 0, 0, 0, false
	}
	sort.Float64s(uTopLeft)
	sort.Float64s(uBotRight)
	sort.Float64s(vTopRight)
	sort.Float64s(vBotLeft)

	uPos := uTopLeft[0]
	uNeg := uBotRight[len(uBotRight)-1]
	vPos := vTopRight[0]
	vNeg := vBotLeft[len(vBotLeft)-1]
	uMid := 0.5 * (uPos + uNeg)
	vMid := 0.5 * (vPos + vNeg)
	dxC := (vMid - uMid) / (2.0 * slope)
	dyC := 0.5 * (vMid + uMid)
	cx := int64(math.Round(vp.cx0 + dxC))
	cy := int64(math.Round(vp.cy0 + dyC))

	halfW := 0.5 * vp.strokeW
	if halfW < 0.7 {
		halfW = 0.7
	}
	diagNorm := math.Hypot(slope, 1.0)
	halfU := math.Max(0.4*(uPos-uNeg), halfW*diagNorm)
	halfV := math.Max(0.4*(vPos-vNeg), halfW*diagNorm)
	if halfU > 0.35*vp.ry*diagNorm || halfV > 0.35*vp.ry*diagNorm {
		return 0, 0, 0, false
	}

	rxLim := math.Max(vp.rx, 4.0)
	ryLim := math.Max(vp.ry, 4.0)
	armLen := math.Hypot(rxLim, ryLim)
	bandW := (halfU + halfV) / diagNorm
	armArea := math.Max(armLen*bandW, 1.0)
	boxArea := (2.0 * rxLim) * (2.0 * ryLim)
	wedgeArea := math.Max((boxArea-4.0*armArea)/4.0, 1.0)

	localSet := make(map[day07Int2]struct{}, len(localIDs))
	for _, id := range localIDs {
		localSet[day07Int2{x: pts[id].sx, y: pts[id].sy}] = struct{}{}
	}

	evalVoidCenter := func(tx, ty int64) (float64, int, int, bool) {
		var wN, wS, wE, wW int
		var aNE, aSW, aNW, aSE, centerCnt int
		for _, id := range localIDs {
			dx := float64(pts[id].sx - tx)
			dy := float64(pts[id].sy - ty)
			if math.Abs(dx) > rxLim || math.Abs(dy) > ryLim {
				continue
			}
			u := dy - slope*dx
			v := dy + slope*dx
			inU := math.Abs(u) <= halfU
			inV := math.Abs(v) <= halfV
			if inU && inV {
				centerCnt++
			} else if inU {
				if dx > 0 {
					aNE++
				} else {
					aSW++
				}
			} else if inV {
				if dx < 0 {
					aNW++
				} else {
					aSE++
				}
			} else {
				if u > halfU && v > halfV {
					wN++
				} else if u < -halfU && v < -halfV {
					wS++
				} else if u < -halfU && v > halfV {
					wE++
				} else if u > halfU && v < -halfV {
					wW++
				}
			}
		}

		minW := wN
		maxW := wN
		for _, w := range []int{wS, wE, wW} {
			if w < minW {
				minW = w
			}
			if w > maxW {
				maxW = w
			}
		}
		if minW < 4 || maxW > 4*minW {
			return 0, 0, 0, false
		}

		rhoWedge := float64(minW) / wedgeArea
		lamArm := rhoWedge * armArea
		if float64(centerCnt) > math.Max(1.0, 0.35*rhoWedge*bandW*bandW) {
			return 0, 0, 0, false
		}
		if float64(aNE) > 0.35*lamArm || float64(aSW) > 0.35*lamArm ||
			float64(aNW) > 0.35*lamArm || float64(aSE) > 0.35*lamArm {
			return 0, 0, 0, false
		}
		dNE := day07PoissonDepletionLLR(float64(aNE), lamArm)
		dSW := day07PoissonDepletionLLR(float64(aSW), lamArm)
		dNW := day07PoissonDepletionLLR(float64(aNW), lamArm)
		dSE := day07PoissonDepletionLLR(float64(aSE), lamArm)
		minArmDepl := math.Min(math.Min(dNE, dSW), math.Min(dNW, dSE))
		if minArmDepl < 5.0 {
			return 0, 0, 0, false
		}

		symmMatches := 0
		symmRx := 0.85 * rxLim
		symmRy := 0.85 * ryLim
		for _, id := range localIDs {
			p := pts[id]
			if math.Abs(float64(p.sx-tx)) > symmRx || math.Abs(float64(p.sy-ty)) > symmRy {
				continue
			}
			if _, ok := localSet[day07Int2{x: 2*tx - p.sx, y: 2*ty - p.sy}]; ok {
				symmMatches++
			}
		}
		armPts := centerCnt + aNE + aSW + aNW + aSE
		imbal := wN - wS
		if imbal < 0 {
			imbal = -imbal
		}
		imbalEW := wE - wW
		if imbalEW < 0 {
			imbalEW = -imbalEW
		}
		return minArmDepl, symmMatches*10000 - armPts*100000, imbal + imbalEW, true
	}

	bestX, bestY := cx, cy
	bestDepl := 0.0
	bestRank := math.MinInt32
	bestImbal := math.MaxInt32
	found := false
	for dy := int64(-3); dy <= 3; dy++ {
		for dx := int64(-3); dx <= 3; dx++ {
			tx, ty := cx+dx, cy+dy
			depl, rank, imbal, ok := evalVoidCenter(tx, ty)
			if !ok {
				continue
			}
			if !found || rank > bestRank || (rank == bestRank && (depl > bestDepl+1e-6 || (math.Abs(depl-bestDepl) <= 1e-6 && imbal < bestImbal))) {
				bestX, bestY = tx, ty
				bestDepl = depl
				bestRank = rank
				bestImbal = imbal
				found = true
			}
		}
	}
	return bestX, bestY, bestDepl, found
}

// Unified 4-Wedge Local Background Scorer & Regular-Lattice Guard.
func day07LocalLatticeStep(pts []day07ShiftedPt, bgIDs []int, a, b int64) float64 {
	if len(bgIDs) < 6 {
		return 1.0
	}
	seen := make(map[int64]bool, len(bgIDs))
	vals := make([]int64, 0, len(bgIDs))
	for _, id := range bgIDs {
		c := a*pts[id].sx + b*pts[id].sy
		if !seen[c] {
			seen[c] = true
			vals = append(vals, c)
		}
	}
	if len(vals) < 4 {
		return 1.0
	}
	sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
	diffs := make([]int64, 0, len(vals)-1)
	for i := 1; i < len(vals); i++ {
		if d := vals[i] - vals[i-1]; d > 0 {
			diffs = append(diffs, d)
		}
	}
	if len(diffs) < 3 {
		return 1.0
	}
	g := diffs[0]
	for i := 1; i < len(diffs); i++ {
		g = gcd64(g, diffs[i])
		if g == 1 {
			break
		}
	}
	if g >= 2 {
		return float64(g)
	}
	counts := make(map[int64]int, len(diffs))
	var modeStep int64
	modeCount := 0
	for _, d := range diffs {
		c := counts[d] + 1
		counts[d] = c
		if c > modeCount || (c == modeCount && d < modeStep) {
			modeCount = c
			modeStep = d
		}
	}
	if modeStep >= 2 && modeCount*2 >= len(diffs) {
		multCount := 0
		for _, d := range diffs {
			if d%modeStep == 0 {
				multCount++
			}
		}
		if multCount*4 >= len(diffs)*3 {
			return float64(modeStep)
		}
	}
	return 1.0
}

func day07ParallelLineBaseline(pts []day07ShiftedPt, bgIDs []int, a, b int64, cxS, cyS, ux, uy, r, rhoEff float64) (float64, float64) {
	if len(bgIDs) < 12 {
		return 0, 0
	}
	norm := math.Hypot(float64(a), float64(b))
	lamBin := rhoEff * r * (1.0 / math.Max(norm, 1.0))
	cCenter := float64(a)*cxS + float64(b)*cyS
	tCenter := ux*cxS + uy*cyS
	leftCounts := make(map[int64]int)
	rightCounts := make(map[int64]int)
	for _, id := range bgIDs {
		px, py := float64(pts[id].sx), float64(pts[id].sy)
		if math.Abs(float64(a)*px+float64(b)*py-cCenter) <= 0.5 {
			continue
		}
		t := ux*px + uy*py - tCenter
		if math.Abs(t) > r {
			continue
		}
		c := a*pts[id].sx + b*pts[id].sy
		if t < 0 {
			leftCounts[c]++
		} else if t > 0 {
			rightCounts[c]++
		}
	}
	thirdLargest := func(m map[int64]int) float64 {
		if len(m) < 3 {
			return 0
		}
		vals := make([]int, 0, len(m))
		for _, v := range m {
			vals = append(vals, v)
		}
		sort.Ints(vals)
		v := float64(vals[len(vals)-3])
		if v < 3 || day07PoissonLLR(v, math.Max(lamBin, 1e-6)) <= 4.0+math.Log(float64(len(m))) {
			return 0
		}
		return v
	}
	return thirdLargest(leftCounts), thirdLargest(rightCounts)
}

func scoreDay07CandidateWedge(cand day07XCandidate, pts []day07ShiftedPt, sortedX []int, globalArea float64, globalN int, globalBoxArea float64, globalRho float64) (day07XCandidate, bool) {
	r := math.Max(cand.bestR, 1.0)
	halfOuter := 1.5 * r
	halfWedge := 1.15 * r

	xLo, xHi := cand.cxS-halfOuter, cand.cxS+halfOuter
	yLo, yHi := cand.cyS-halfOuter, cand.cyS+halfOuter
	xWLo, xWHi := cand.cxS-halfWedge, cand.cxS+halfWedge
	yWLo, yWHi := cand.cyS-halfWedge, cand.cyS+halfWedge

	hasAxes := !cand.isSymmShape && (cand.u1x != 0 || cand.u1y != 0) && (cand.u2x != 0 || cand.u2y != 0)
	if hasAxes && !cand.isVoid {
		if math.Abs(cand.u1x) < 0.08 || math.Abs(cand.u1y) < 0.08 || math.Abs(cand.u2x) < 0.08 || math.Abs(cand.u2y) < 0.08 {
			return day07XCandidate{}, false
		}
		cardArmPts := 0
		seenArm := make(map[int]bool, len(cand.l1Set)+len(cand.l2Set))
		checkArmMap := func(m map[int]bool) {
			for id := range m {
				if seenArm[id] {
					continue
				}
				seenArm[id] = true
				dx := math.Abs(float64(pts[id].sx) - cand.cxS)
				dy := math.Abs(float64(pts[id].sy) - cand.cyS)
				if (dx == 0 && dy == 0) || dx <= 0.08*dy || dy <= 0.08*dx {
					cardArmPts++
				}
			}
		}
		checkArmMap(cand.l1Set)
		checkArmMap(cand.l2Set)
		if len(seenArm) > 0 && cardArmPts*2 >= len(seenArm) {
			return day07XCandidate{}, false
		}
	}
	n1x, n1y := -cand.u1y, cand.u1x
	n2x, n2y := -cand.u2y, cand.u2x
	hw1 := 0.5*cand.w1Eff + math.Max(2.0, 0.35*cand.w1Eff)
	hw2 := 0.5*cand.w2Eff + math.Max(2.0, 0.35*cand.w2Eff)

	startIdx := sort.Search(len(sortedX), func(i int) bool {
		return float64(pts[sortedX[i]].sx) >= xLo
	})
	nBgOuter := 0
	nBgWedge := 0
	cardBg := 0
	var bgWedgeIDs []int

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
		dx := px - cand.cxS
		dy := py - cand.cyS
		if cand.isSymmShape {
			if math.Hypot(dx, dy) < 0.45*r {
				continue
			}
		} else if hasAxes {
			// Exclude arm safety bands so jittered/thick arm neighbors never pollute background density.
			d1 := math.Abs(n1x*dx + n1y*dy)
			d2 := math.Abs(n2x*dx + n2y*dy)
			if d1 <= hw1 || d2 <= hw2 {
				continue
			}
		}
		nBgOuter++
		if px >= xWLo && px <= xWHi && py >= yWLo && py <= yWHi {
			nBgWedge++
			bgWedgeIDs = append(bgWedgeIDs, id)
			rr := math.Hypot(dx, dy)
			if rr >= 0.25*r && rr <= r {
				adx, ady := math.Abs(dx), math.Abs(dy)
				if adx <= 0.35*ady || ady <= 0.35*adx {
					cardBg++
				}
			}
		}
	}

	nTotalBg := len(sortedX) - cand.totalPts
	if cand.isSymmShape && len(sortedX) <= 32 {
		innerWaistPts := 0
		for _, id := range sortedX {
			if cand.l1Set[id] || cand.l2Set[id] {
				continue
			}
			if math.Hypot(float64(pts[id].sx)-cand.cxS, float64(pts[id].sy)-cand.cyS) < 0.45*r {
				innerWaistPts++
			}
		}
		nTotalBg -= innerWaistPts
	}
	var rhoGlobalBg float64
	if nTotalBg <= 0 {
		rhoGlobalBg = 0.05 / math.Max(globalArea, 1.0)
	} else {
		rhoGlobalBg = float64(nTotalBg) / math.Max(globalArea, 1.0)
	}
	if rhoGlobalBg < 1e-12 {
		rhoGlobalBg = 1e-12
	}

	w1Eff := cand.w1Eff
	w2Eff := cand.w2Eff
	if cand.isExact1 && len(bgWedgeIDs) >= 6 {
		norm1 := math.Hypot(float64(cand.ea1), float64(cand.eb1))
		if norm1 > 0 {
			step1 := day07LocalLatticeStep(pts, bgWedgeIDs, cand.ea1, cand.eb1)
			mult1 := 1.0
			if cand.isHollow1 {
				mult1 = 2.0
			}
			w1Eff = math.Max(w1Eff, mult1*step1/norm1)
		}
	}
	if cand.isExact2 && len(bgWedgeIDs) >= 6 {
		norm2 := math.Hypot(float64(cand.ea2), float64(cand.eb2))
		if norm2 > 0 {
			step2 := day07LocalLatticeStep(pts, bgWedgeIDs, cand.ea2, cand.eb2)
			mult2 := 1.0
			if cand.isHollow2 {
				mult2 = 2.0
			}
			w2Eff = math.Max(w2Eff, mult2*step2/norm2)
		}
	}

	areaOuter := math.Max(9.0*r*r-4.0*r*(hw1+hw2), 0.15*9.0*r*r)
	areaWedge := math.Max(5.29*r*r-3.2*r*(hw1+hw2), 0.15*5.29*r*r)
	rhoLocal := math.Max(float64(nBgOuter)/areaOuter, float64(nBgWedge)/areaWedge)

	// Cardinal contamination guard (rejects circles, squares, and + clutter without hurting uniform noise).
	if cardBg >= 4 {
		cardArea := 4.0 * 0.5 * (2.0 * math.Atan(0.35)) * (r*r - (0.25*r)*(0.25*r))
		if rc := float64(cardBg) / math.Max(cardArea, 1.0); rc > rhoLocal {
			rhoLocal = rc
		}
	}

	rhoGlobalAllBg := 0.0
	if globalN > cand.totalPts && globalBoxArea > 0 {
		rhoGlobalAllBg = float64(globalN-cand.totalPts) / globalBoxArea
	}
	rhoEff := math.Max(math.Max(rhoGlobalBg, rhoGlobalAllBg), rhoLocal)
	lam1L := rhoEff * r * w1Eff
	lam1R := lam1L
	lam2L := rhoEff * r * w2Eff
	lam2R := lam2L

	if cand.isExact1 && len(bgWedgeIDs) >= 12 {
		p3L, p3R := day07ParallelLineBaseline(pts, bgWedgeIDs, cand.ea1, cand.eb1, cand.cxS, cand.cyS, cand.u1x, cand.u1y, r, rhoEff)
		lam1L = math.Max(lam1L, p3L)
		lam1R = math.Max(lam1R, p3R)
	}
	if cand.isExact2 && len(bgWedgeIDs) >= 12 {
		p3L, p3R := day07ParallelLineBaseline(pts, bgWedgeIDs, cand.ea2, cand.eb2, cand.cxS, cand.cyS, cand.u2x, cand.u2y, r, rhoEff)
		lam2L = math.Max(lam2L, p3L)
		lam2R = math.Max(lam2R, p3R)
	}
	if hasAxes && len(bgWedgeIDs) >= 12 {
		stripBaseline := func(ux, uy, wEff float64) (float64, float64) {
			nx, ny := -uy, ux
			binW := math.Max(wEff, 1.5)
			lamBin := rhoEff * r * binW
			halfW := 0.5 * wEff
			leftBins := make(map[int]int)
			rightBins := make(map[int]int)
			for _, id := range bgWedgeIDs {
				dx := float64(pts[id].sx) - cand.cxS
				dy := float64(pts[id].sy) - cand.cyS
				t := ux*dx + uy*dy
				if math.Abs(t) > r {
					continue
				}
				d := nx*dx + ny*dy
				if math.Abs(d) <= halfW {
					continue
				}
				b := int(math.Floor((math.Abs(d) - halfW) / binW))
				if d < 0 {
					b = -(b + 1)
				} else {
					b = b + 1
				}
				if t < 0 {
					leftBins[b]++
				} else if t > 0 {
					rightBins[b]++
				}
			}
			secondOrThird := func(m map[int]int) float64 {
				if len(m) < 2 {
					return 0
				}
				vals := make([]int, 0, len(m))
				for _, v := range m {
					vals = append(vals, v)
				}
				sort.Ints(vals)
				var v float64
				if len(vals) >= 3 {
					v = float64(vals[len(vals)-3])
				} else {
					v = float64(vals[len(vals)-2]) * 0.75
				}
				if v < 3 || day07PoissonLLR(v, math.Max(lamBin, 1e-6)) <= 4.0+math.Log(float64(len(m))) {
					return 0
				}
				return v
			}
			return secondOrThird(leftBins), secondOrThird(rightBins)
		}
		s1L, s1R := stripBaseline(cand.u1x, cand.u1y, w1Eff)
		lam1L = math.Max(lam1L, s1L)
		lam1R = math.Max(lam1R, s1R)
		s2L, s2R := stripBaseline(cand.u2x, cand.u2y, w2Eff)
		lam2L = math.Max(lam2L, s2L)
		lam2R = math.Max(lam2R, s2R)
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
	excessLLR := math.Min(sumLLR-4.0*minArmLLR, 4.0*minArmLLR)

	effN := len(sortedX)
	if globalN > effN {
		effN = globalN
	}
	effArea := math.Max(globalArea, globalBoxArea)
	adjMin := minArmLLR
	if effN >= 30 && effArea > 0 {
		lePen := 0.25 * math.Log(math.Max(effArea/math.Max(4.0*r*r, 1.0), 1.0))
		adjMin = math.Max(minArmLLR-lePen, 0.01*minArmLLR)
	}

	cand.w1Eff = w1Eff
	cand.w2Eff = w2Eff
	cand.minArmLLR = adjMin
	cand.score = (adjMin + 0.15*excessLLR) * cand.balFactor * cand.symmFac
	cand.localPurity = float64(cand.totalPts) / math.Max(float64(cand.totalPts+nBgWedge), 1.0)
	cand.tier = day07CandidateTier(cand, len(sortedX), globalN)
	if cand.tier < 0 {
		return day07XCandidate{}, false
	}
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
	bucketCounts := make(map[day07Int2]int)
	out := make([]day07XCandidate, 0, maxTotal)
	for _, c := range cands {
		b := day07Int2{x: c.cx.Int64() / fixedBSize, y: c.cy.Int64() / fixedBSize}
		if bucketCounts[b] >= maxPerBucket {
			continue
		}
		bucketCounts[b]++
		out = append(out, c)
		if len(out) >= maxTotal {
			break
		}
	}
	return out
}

func day07DetectXOnSubset(ctx context.Context, pts []day07ShiftedPt, subset []int, small bool, globalN int, globalBoxArea, globalRho float64) (day07XCandidate, bool, error) {
	m := len(subset)
	if m < 4 {
		return day07XCandidate{}, false, nil
	}

	rhoGlobal, rhoBase, robustSpan, globalArea, sortedX := day07SubsetDensity(pts, subset, small)
	effRhoBase := rhoBase
	if m < globalN && globalN > 30 {
		effRhoBase = math.Max(rhoBase, globalRho)
	}
	fixedBSize := int64(robustSpan / 24.0)
	if fixedBSize < 20 {
		fixedBSize = 20
	}

	// Detector 1: Exact collinear lines & parallel bands.
	posExact, negExact, err := detectExactLinesX(ctx, pts, subset, sortedX, small)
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

	posExactW := make([]day07CandLine, len(posExact))
	for i, l := range posExact {
		posExactW[i] = toExactCand(l)
	}
	negExactW := make([]day07CandLine, len(negExact))
	for i, l := range negExact {
		negExactW[i] = toExactCand(l)
	}

	var topCands []day07XCandidate
	insertTop := func(cand day07XCandidate) {
		if cand.minArmLLR <= 0 {
			return
		}
		cand.tier = day07CandidateTier(cand, m, globalN)
		if cand.tier < 0 {
			cand.tier = 0
		}
		topCands = append(topCands, cand)
		if len(topCands) > 400 {
			topCands = day07SpatialDedupCands(topCands, small, fixedBSize, 3, 240)
		}
	}

	for _, l1 := range posExactW {
		if err := ctx.Err(); err != nil {
			return day07XCandidate{}, false, err
		}
		for _, l2 := range negExactW {
			if cand, ok := day07EvalCandPair(l1, l2, pts, sortedX, m, small, effRhoBase); ok {
				insertTop(cand)
			}
		}
	}

	pairSameSign := func(cands []day07CandLine, minArmReq int, maxCos float64) error {
		limit := len(cands)
		if limit > 15 {
			limit = 15
		}
		for i := 0; i < limit; i++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			l1 := cands[i]
			for j := i + 1; j < limit; j++ {
				l2 := cands[j]
				if math.Abs(l1.ux*l2.ux+l1.uy*l2.uy) > maxCos {
					continue
				}
				if cand, ok := day07EvalCandPair(l1, l2, pts, sortedX, m, small, effRhoBase); ok && cand.minArm >= minArmReq {
					insertTop(cand)
				}
			}
		}
		return nil
	}
	if err := pairSameSign(posExactW, 0, 0.9397); err != nil {
		return day07XCandidate{}, false, err
	}
	if err := pairSameSign(negExactW, 0, 0.9397); err != nil {
		return day07XCandidate{}, false, err
	}

	var voidPeaks []day07VoidPeak
	if small {
		// Detector 2: Point-centered & symmetry-centered polar/ray X detector.
		if err := detectPolarCenterX(ctx, pts, subset, sortedX, effRhoBase, insertTop); err != nil {
			return day07XCandidate{}, false, err
		}

		// Detector 3: Approximate / jittered / Bresenham / rotated line sweep + multi-scale RANSAC.
		if m >= 12 {
			posApprox, negApprox, err := detectApproxLinesX(ctx, pts, subset, robustSpan)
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
			posApproxW := make([]day07CandLine, len(posApprox))
			for i, l := range posApprox {
				posApproxW[i] = toApproxCand(l)
			}
			negApproxW := make([]day07CandLine, len(negApprox))
			for i, l := range negApprox {
				negApproxW[i] = toApproxCand(l)
			}
			for _, l1 := range posApproxW {
				if err := ctx.Err(); err != nil {
					return day07XCandidate{}, false, err
				}
				for _, l2 := range negApproxW {
					if cand, ok := day07EvalCandPair(l1, l2, pts, sortedX, m, true, effRhoBase); ok && cand.minArm >= 2 {
						insertTop(cand)
					}
				}
			}
			if err := pairSameSign(posApproxW, 2, 0.9397); err != nil {
				return day07XCandidate{}, false, err
			}
			if err := pairSameSign(negApproxW, 2, 0.9397); err != nil {
				return day07XCandidate{}, false, err
			}

			// Detector 4 & 5: Multi-scale 2D X-template & Void-X peaks.
			if m >= 16 {
				rhoFloor := rhoGlobal
				if m < globalN && globalN > 30 {
					rhoFloor = math.Max(rhoGlobal, globalRho)
				}
				voidPeaks, err = detect2DTemplateX(ctx, pts, subset, sortedX, rhoFloor, insertTop)
				if err != nil {
					return day07XCandidate{}, false, err
				}
			}
		}
	}

	var best day07XCandidate
	found := false

	if len(topCands) > 0 {
		toRescore := day07SpatialDedupCands(topCands, small, fixedBSize, 3, 200)
		for _, cand := range toRescore {
			rescored := cand
			if small {
				var ok bool
				rescored, ok = scoreDay07CandidateWedge(cand, pts, sortedX, globalArea, globalN, globalBoxArea, globalRho)
				if !ok {
					continue
				}
			} else {
				rescored.tier = day07CandidateTier(rescored, m, globalN)
				if rescored.tier < 0 {
					continue
				}
			}
			if !found || day07CandidateBetter(rescored, best) {
				best = rescored
				found = true
			}
		}
	}

	// Void-X fallback (used only when no Tier S/A/Strong-B positive X exists).
	if !found || best.tier < 2 {
		for _, vp := range voidPeaks {
			if vx, vy, minArmDepl, ok := day07RefineVoidX(pts, sortedX, vp); ok && minArmDepl >= 5.0 {
				symmRank, symmFac := 1, 1.08
				if vp.ax == vp.ay {
					symmRank, symmFac = 2, 1.15
				}
				tier := 0
				if minArmDepl >= 6.5 {
					tier = 1
				}
				voidCand := day07XCandidate{
					score:       minArmDepl * symmFac,
					minArmLLR:   minArmDepl,
					minArm:      4,
					symmRank:    symmRank,
					symmFac:     symmFac,
					totalPts:    16,
					bestR:       math.Max(vp.rx, vp.ry),
					cx:          big.NewInt(vx),
					cy:          big.NewInt(vy),
					cxS:         float64(vx),
					cyS:         float64(vy),
					isVoid:      true,
					localPurity: 0.90,
					tier:        tier,
				}
				if !found || day07CandidateBetter(voidCand, best) {
					best = voidCand
					found = true
				}
			}
		}
	}

	return best, found, nil
}

// Multi-Scale Spatial Clustering + k-NN Density Windows.
func extractDay07MultiScaleClusters(ctx context.Context, pts []day07ShiftedPt, parentIDs []int) ([][]int, error) {
	m := len(parentIDs)
	if m < 16 {
		return nil, nil
	}

	sortedX := make([]int, m)
	copy(sortedX, parentIDs)
	sort.Slice(sortedX, func(i, j int) bool {
		if pts[sortedX[i]].sx != pts[sortedX[j]].sx {
			return pts[sortedX[i]].sx < pts[sortedX[j]].sx
		}
		return pts[sortedX[i]].sy < pts[sortedX[j]].sy
	})

	ys := make([]int64, m)
	for i, id := range parentIDs {
		ys[i] = pts[id].sy
	}
	sort.Slice(ys, func(i, j int) bool { return ys[i] < ys[j] })
	robustSpan := math.Max(float64(pts[sortedX[m-1]].sx-pts[sortedX[0]].sx), float64(ys[m-1]-ys[0]))
	if m >= 20 {
		lo := (m * 5) / 100
		hi := (m * 95) / 100
		if hi > lo {
			robustSpan = math.Max(float64(pts[sortedX[hi]].sx-pts[sortedX[lo]].sx), float64(ys[hi]-ys[lo]))
		}
	}

	nnDists := make([]float64, m)
	kTarget := 10
	if m-1 < kTarget {
		kTarget = m - 1
	}
	knnDists := make([]float64, m)
	topK := make([]float64, 0, kTarget)

	for i := 0; i < m; i++ {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		pi := pts[sortedX[i]]
		bestD := math.Inf(1)
		topK = topK[:0]
		kthD := math.Inf(1)

		insertK := func(d float64) {
			if d < bestD {
				bestD = d
			}
			if len(topK) < kTarget {
				topK = append(topK, d)
				if len(topK) == kTarget {
					sort.Float64s(topK)
					kthD = topK[kTarget-1]
				}
			} else if d < kthD {
				topK[kTarget-1] = d
				for p := kTarget - 1; p > 0 && topK[p] < topK[p-1]; p-- {
					topK[p], topK[p-1] = topK[p-1], topK[p]
				}
				kthD = topK[kTarget-1]
			}
		}

		for j := i + 1; j < m; j++ {
			dx := float64(pts[sortedX[j]].sx - pi.sx)
			if dx >= kthD {
				break
			}
			dy := float64(pts[sortedX[j]].sy - pi.sy)
			insertK(math.Hypot(dx, dy))
		}
		for j := i - 1; j >= 0; j-- {
			dx := float64(pi.sx - pts[sortedX[j]].sx)
			if dx >= kthD {
				break
			}
			dy := float64(pts[sortedX[j]].sy - pi.sy)
			insertK(math.Hypot(dx, dy))
		}
		nnDists[i] = bestD
		if len(topK) > 0 {
			knnDists[i] = topK[len(topK)-1]
		}
	}

	sortedD := make([]float64, m)
	copy(sortedD, nnDists)
	sort.Float64s(sortedD)
	minNN := math.Max(1.0, sortedD[0])
	medNN := sortedD[m/2]

	// Dense geometric radius ladder from minNN to 2.5*medNN (factor 1.8x).
	var rawThreshs []float64
	rawThreshs = append(rawThreshs, 2.5, 5.0)
	maxR := math.Max(2.5*medNN, minNN*2.0)
	for r := minNN; r <= maxR*1.01; r *= 1.8 {
		rawThreshs = append(rawThreshs, r)
	}
	sort.Float64s(rawThreshs)
	var threshs []float64
	for _, r := range rawThreshs {
		if r <= 0 {
			continue
		}
		if len(threshs) == 0 || r > threshs[len(threshs)-1]*1.25 {
			threshs = append(threshs, r)
			if len(threshs) >= 8 {
				break
			}
		}
	}

	var geoClusters [][]int
	var knnClusters [][]int
	ufParent := make([]int, m)

	var findUF func(int) int
	findUF = func(x int) int {
		for ufParent[x] != x {
			ufParent[x] = ufParent[ufParent[x]]
			x = ufParent[x]
		}
		return x
	}
	unionUF := func(a, b int) {
		ra, rb := findUF(a), findUF(b)
		if ra != rb {
			ufParent[rb] = ra
		}
	}

	for _, R := range threshs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for i := 0; i < m; i++ {
			ufParent[i] = i
		}
		cell := math.Max(R*0.70710678, 1.0)
		grid := make(map[day07Int2][]int, m)
		for i, id := range sortedX {
			gx := int64(math.Floor(float64(pts[id].sx) / cell))
			gy := int64(math.Floor(float64(pts[id].sy) / cell))
			key := day07Int2{x: gx, y: gy}
			grid[key] = append(grid[key], i)
		}

		for _, members := range grid {
			for k := 1; k < len(members); k++ {
				unionUF(members[0], members[k])
			}
		}

		r2 := R * R
		for key, members := range grid {
			repA := members[0]
			for dx := -2; dx <= 2; dx++ {
				for dy := -2; dy <= 2; dy++ {
					if dx < 0 || (dx == 0 && dy <= 0) {
						continue
					}
					nMembers, ok := grid[day07Int2{x: key.x + int64(dx), y: key.y + int64(dy)}]
					if !ok {
						continue
					}
					repB := nMembers[0]
					if findUF(repA) == findUF(repB) {
						continue
					}
					connected := false
					for _, ia := range members {
						pa := pts[sortedX[ia]]
						for _, ib := range nMembers {
							pb := pts[sortedX[ib]]
							ddx := float64(pa.sx - pb.sx)
							ddy := float64(pa.sy - pb.sy)
							if ddx*ddx+ddy*ddy <= r2 {
								connected = true
								break
							}
						}
						if connected {
							break
						}
					}
					if connected {
						unionUF(repA, repB)
					}
				}
			}
		}

		compMap := make(map[int][]int)
		for i, id := range sortedX {
			root := findUF(i)
			compMap[root] = append(compMap[root], id)
		}
		var compList [][]int
		for _, comp := range compMap {
			if len(comp) >= 8 && len(comp)*100 < m*85 {
				sort.Ints(comp)
				compList = append(compList, comp)
			}
		}
		sort.Slice(compList, func(i, j int) bool {
			if len(compList[i]) != len(compList[j]) {
				return len(compList[i]) > len(compList[j])
			}
			return compList[i][0] < compList[j][0]
		})
		if len(compList) > 3 {
			compList = compList[:3]
		}
		geoClusters = append(geoClusters, compList...)
	}

	// Top-6 spatially separated k-NN local density windows (isolating compact X's inside large fields).
	if m >= 20 && robustSpan > 0 {
		type knnPeak struct {
			sx, sy int64
			r10    float64
		}
		var peaks []knnPeak
		for i, id := range sortedX {
			if knnDists[i] > 0 && knnDists[i] < 0.35*robustSpan {
				peaks = append(peaks, knnPeak{sx: pts[id].sx, sy: pts[id].sy, r10: knnDists[i]})
			}
		}
		sort.Slice(peaks, func(i, j int) bool {
			if peaks[i].r10 != peaks[j].r10 {
				return peaks[i].r10 < peaks[j].r10
			}
			if peaks[i].sx != peaks[j].sx {
				return peaks[i].sx < peaks[j].sx
			}
			return peaks[i].sy < peaks[j].sy
		})
		var kept []knnPeak
		for _, pk := range peaks {
			tooClose := false
			for _, prev := range kept {
				sep := math.Max(2.0*math.Max(pk.r10, prev.r10), 10.0)
				if math.Hypot(float64(pk.sx-prev.sx), float64(pk.sy-prev.sy)) < sep {
					tooClose = true
					break
				}
			}
			if !tooClose {
				kept = append(kept, pk)
				if len(kept) >= 6 {
					break
				}
			}
		}
		for _, pk := range kept {
			for _, mult := range []float64{3.0, 6.0} {
				rad := mult * pk.r10
				win := day07ExtractBoxSortedX(pts, sortedX, float64(pk.sx)-rad, float64(pk.sx)+rad, float64(pk.sy)-rad, float64(pk.sy)+rad)
				if len(win) >= 10 && len(win)*100 < m*85 {
					sort.Ints(win)
					knnClusters = append(knnClusters, win)
				}
			}
		}
	}

	clusters := make([][]int, 0, 16)
	clusters = append(clusters, knnClusters...)
	for _, gc := range geoClusters {
		if len(clusters) >= 16 {
			break
		}
		clusters = append(clusters, gc)
	}
	return clusters, nil
}

func findDay07PointCloudX(ctx context.Context, allPoints []day07IntPoint, structuralSubsets [][]day07IntPoint) (day07XCandidate, bool, error) {
	if len(allPoints) < 4 {
		return day07XCandidate{}, false, nil
	}

	origin := allPoints[0]
	small := true
	const maxSmallCoord = 100_000_000
	limit := big.NewInt(maxSmallCoord)

	pts := make([]day07ShiftedPt, len(allPoints))
	ptIndex := make(map[string]int, len(allPoints))
	for i, p := range allPoints {
		bx := new(big.Int).Sub(p.x, origin.x)
		by := new(big.Int).Sub(p.y, origin.y)
		if small && (new(big.Int).Abs(bx).Cmp(limit) > 0 || new(big.Int).Abs(by).Cmp(limit) > 0) {
			small = false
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
	globalN := len(allIDs)
	globalRho, _, _, globalBoxArea, _ := day07SubsetDensity(pts, allIDs, small)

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

	seenSubsets := make(map[string]bool)
	subsetFingerprint := func(ids []int) string {
		var sb strings.Builder
		fmt.Fprintf(&sb, "%d:", len(ids))
		for _, id := range ids {
			fmt.Fprintf(&sb, "%d,", id)
		}
		return sb.String()
	}

	chosen, chosenFound, err := day07DetectXOnSubset(ctx, pts, allIDs, small, globalN, globalBoxArea, globalRho)
	if err != nil {
		return day07XCandidate{}, false, err
	}
	seenSubsets[subsetFingerprint(allIDs)] = true

	considerSubset := func(subIDs []int) error {
		if len(subIDs) < 4 || len(subIDs) >= len(allIDs) {
			return nil
		}
		fp := subsetFingerprint(subIDs)
		if seenSubsets[fp] {
			return nil
		}
		seenSubsets[fp] = true

		subBest, subFound, err := day07DetectXOnSubset(ctx, pts, subIDs, small, globalN, globalBoxArea, globalRho)
		if err != nil {
			return err
		}
		if !subFound {
			return nil
		}
		if !chosenFound || day07CandidateBetter(subBest, chosen) {
			chosen = subBest
			chosenFound = true
		}
		return nil
	}

	var sinkIDs []int
	for idx, sub := range structuralSubsets {
		ids := mapSubsetIDs(sub)
		if idx == 0 || (len(sinkIDs) == 0 && len(ids) > 0) {
			sinkIDs = ids
		}
		if err := considerSubset(ids); err != nil {
			return day07XCandidate{}, false, err
		}
	}

	if small && !(chosenFound && chosen.tier >= 4 && chosen.minArmLLR >= 12.0 && chosen.localPurity >= 0.85) {
		if clusters, err := extractDay07MultiScaleClusters(ctx, pts, allIDs); err != nil {
			return day07XCandidate{}, false, err
		} else {
			for _, cl := range clusters {
				if err := considerSubset(cl); err != nil {
					return day07XCandidate{}, false, err
				}
			}
		}
		if len(sinkIDs) >= 16 && len(sinkIDs)*10 < len(allIDs)*9 {
			if sinkClusters, err := extractDay07MultiScaleClusters(ctx, pts, sinkIDs); err != nil {
				return day07XCandidate{}, false, err
			} else {
				for _, cl := range sinkClusters {
					if err := considerSubset(cl); err != nil {
						return day07XCandidate{}, false, err
					}
				}
			}
		}
	}

	if !chosenFound {
		return day07XCandidate{}, false, nil
	}
	chosen.cx = new(big.Int).Add(chosen.cx, origin.x)
	chosen.cy = new(big.Int).Add(chosen.cy, origin.y)
	return chosen, true, nil
}

// Edge-Sampled Polyline X Fallback (for non-shovel connected components of 4..200 edges).
func detectDay07EdgePolylineX(ctx context.Context, data day07ResolvedData) (day07XCandidate, bool, error) {
	getInt := func(name string) (int64, int64, bool) {
		pt, ok := data.known[name]
		if !ok || !pt.x.IsInt() || !pt.y.IsInt() {
			return 0, 0, false
		}
		x, y := pt.x.Num(), pt.y.Num()
		if !x.IsInt64() || !y.IsInt64() {
			return 0, 0, false
		}
		return x.Int64(), y.Int64(), true
	}

	type polyEdge struct {
		x1, y1, x2, y2 int64
	}
	compEdges := make(map[int][]polyEdge)
	compSeen := make(map[int]map[string]bool)
	compVerts := make(map[int]map[day07Int2]bool)

	addEdge := func(n1, n2 string) {
		if n1 == "" || n2 == "" || n1 == n2 {
			return
		}
		if len(data.shovelVars) > 0 && (data.shovelVars[n1] || data.shovelVars[n2]) {
			return
		}
		cid := data.compID[n1]
		if cid == 0 || data.compID[n2] != cid {
			return
		}
		x1, y1, ok1 := getInt(n1)
		x2, y2, ok2 := getInt(n2)
		if !ok1 || !ok2 || (x1 == x2 && y1 == y2) {
			return
		}
		if compSeen[cid] == nil {
			compSeen[cid] = make(map[string]bool)
			compVerts[cid] = make(map[day07Int2]bool)
		}
		compVerts[cid][day07Int2{x: x1, y: y1}] = true
		compVerts[cid][day07Int2{x: x2, y: y2}] = true
		eKey := fmt.Sprintf("%d,%d|%d,%d", x1, y1, x2, y2)
		if x1 > x2 || (x1 == x2 && y1 > y2) {
			eKey = fmt.Sprintf("%d,%d|%d,%d", x2, y2, x1, y1)
		}
		if compSeen[cid][eKey] {
			return
		}
		compSeen[cid][eKey] = true
		compEdges[cid] = append(compEdges[cid], polyEdge{x1: x1, y1: y1, x2: x2, y2: y2})
	}

	for _, r := range data.rules {
		switch r.kind {
		case day07Offset:
			addEdge(r.ref1, r.target)
		case day07Between:
			addEdge(r.ref1, r.target)
			addEdge(r.target, r.ref2)
		}
	}

	var cids []int
	for cid, edges := range compEdges {
		if len(edges) >= 4 && len(edges) <= 200 {
			cids = append(cids, cid)
		}
	}
	sort.Ints(cids)

	var bestCand day07XCandidate
	found := false

	for _, cid := range cids {
		if err := ctx.Err(); err != nil {
			return day07XCandidate{}, false, err
		}
		edges := compEdges[cid]
		verts := compVerts[cid]
		var totalLen float64
		for _, e := range edges {
			totalLen += math.Hypot(float64(e.x2-e.x1), float64(e.y2-e.y1))
		}
		avgLen := totalLen / float64(len(edges))
		stepLen := math.Max(1.0, avgLen/8.0)

		ptMap := make(map[day07Int2]bool)
		var samplePts []day07IntPoint
		addSample := func(x, y int64) {
			k := day07Int2{x: x, y: y}
			if ptMap[k] {
				return
			}
			ptMap[k] = true
			samplePts = append(samplePts, day07IntPoint{x: big.NewInt(x), y: big.NewInt(y)})
		}
		for _, e := range edges {
			L := math.Hypot(float64(e.x2-e.x1), float64(e.y2-e.y1))
			steps := int(math.Ceil(L / stepLen))
			if steps < 2 {
				steps = 2
			}
			if steps > 16 {
				steps = 16
			}
			for s := 0; s <= steps; s++ {
				t := float64(s) / float64(steps)
				px := int64(math.Round(float64(e.x1) + t*float64(e.x2-e.x1)))
				py := int64(math.Round(float64(e.y1) + t*float64(e.y2-e.y1)))
				addSample(px, py)
			}
		}
		sort.Slice(samplePts, func(i, j int) bool {
			if cmp := samplePts[i].x.Cmp(samplePts[j].x); cmp != 0 {
				return cmp < 0
			}
			return samplePts[i].y.Cmp(samplePts[j].y) < 0
		})
		cand, ok, err := findDay07PointCloudX(ctx, samplePts, nil)
		if err != nil {
			return day07XCandidate{}, false, err
		}
		if !ok || cand.tier < 1 {
			continue
		}

		// Snap center to exact integer midpoint symmetry center of component vertices if close.
		vertList := make([]day07Int2, 0, len(verts))
		for v := range verts {
			vertList = append(vertList, v)
		}
		cx, cy := cand.cx.Int64(), cand.cy.Int64()
		snapR := math.Max(2.0, 0.12*cand.bestR)
		midVotes := make(map[day07Int2]int)
		for i := 0; i < len(vertList); i++ {
			for j := i + 1; j < len(vertList); j++ {
				sx := vertList[i].x + vertList[j].x
				sy := vertList[i].y + vertList[j].y
				if (sx&1) != 0 || (sy&1) != 0 {
					continue
				}
				mx, my := sx>>1, sy>>1
				if math.Hypot(float64(mx-cx), float64(my-cy)) <= snapR {
					midVotes[day07Int2{x: mx, y: my}]++
				}
			}
		}
		bestVotes := 0
		bestDist := math.Inf(1)
		for mv, v := range midVotes {
			d := math.Hypot(float64(mv.x-cx), float64(mv.y-cy))
			if v >= 2 && (v > bestVotes || (v == bestVotes && d < bestDist)) {
				bestVotes = v
				bestDist = d
				cand.cx = big.NewInt(mv.x)
				cand.cy = big.NewInt(mv.y)
			}
		}

		if !found || day07CandidateBetter(cand, bestCand) {
			bestCand = cand
			found = true
		}
	}

	return bestCand, found, nil
}

func buildDay07Subsets(data day07ResolvedData, rounded bool) ([]day07IntPoint, [][]day07IntPoint) {
	dedup := func(filter func(name string) bool) []day07IntPoint {
		seen := make(map[string]bool)
		var out []day07IntPoint
		for name, pt := range data.known {
			if filter != nil && !filter(name) {
				continue
			}
			var xi, yi *big.Int
			if rounded {
				xi = day07RoundRatToBigInt(pt.x)
				yi = day07RoundRatToBigInt(pt.y)
			} else {
				if !pt.x.IsInt() || !pt.y.IsInt() {
					continue
				}
				xi = new(big.Int).Set(pt.x.Num())
				yi = new(big.Int).Set(pt.y.Num())
			}
			key := xi.String() + "," + yi.String()
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, day07IntPoint{x: xi, y: yi})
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

	addSubset(dedup(func(name string) bool { return data.sinks[name] }), false)
	if len(data.shovelVars) > 0 {
		addSubset(dedup(func(name string) bool { return data.sinks[name] && !data.shovelVars[name] }), false)
		addSubset(dedup(func(name string) bool { return !data.shovelVars[name] }), false)
	}
	addSubset(dedup(func(name string) bool { return data.atVars[name] }), true)
	addSubset(dedup(func(name string) bool { return data.fromVars[name] }), true)
	addSubset(dedup(func(name string) bool { return data.betweenVars[name] }), true)
	addSubset(dedup(func(name string) bool { return !data.atVars[name] }), true)

	ptNameCounts := make(map[string]int)
	for _, pt := range data.known {
		var key string
		if rounded {
			key = day07RoundRatToBigInt(pt.x).String() + "," + day07RoundRatToBigInt(pt.y).String()
		} else {
			if !pt.x.IsInt() || !pt.y.IsInt() {
				continue
			}
			key = pt.x.Num().String() + "," + pt.y.Num().String()
		}
		ptNameCounts[key]++
	}
	var multiPts []day07IntPoint
	multiSeen := make(map[string]bool)
	for _, pt := range data.known {
		var xi, yi *big.Int
		if rounded {
			xi = day07RoundRatToBigInt(pt.x)
			yi = day07RoundRatToBigInt(pt.y)
		} else {
			if !pt.x.IsInt() || !pt.y.IsInt() {
				continue
			}
			xi = new(big.Int).Set(pt.x.Num())
			yi = new(big.Int).Set(pt.y.Num())
		}
		key := xi.String() + "," + yi.String()
		if ptNameCounts[key] >= 2 && !multiSeen[key] {
			multiSeen[key] = true
			multiPts = append(multiPts, day07IntPoint{x: xi, y: yi})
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

	compPtCounts := make(map[int]map[string]bool)
	for name, pt := range data.known {
		if len(data.shovelVars) > 0 && data.shovelVars[name] {
			continue
		}
		cid := data.compID[name]
		if cid == 0 {
			continue
		}
		var key string
		if rounded {
			key = day07RoundRatToBigInt(pt.x).String() + "," + day07RoundRatToBigInt(pt.y).String()
		} else {
			if !pt.x.IsInt() || !pt.y.IsInt() {
				continue
			}
			key = pt.x.Num().String() + "," + pt.y.Num().String()
		}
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
		if len(ptsMap) >= 4 {
			rankedComps = append(rankedComps, compRank{cid: cid, cnt: len(ptsMap)})
		}
	}
	sort.Slice(rankedComps, func(i, j int) bool {
		if rankedComps[i].cnt != rankedComps[j].cnt {
			return rankedComps[i].cnt > rankedComps[j].cnt
		}
		return rankedComps[i].cid < rankedComps[j].cid
	})
	for _, rc := range rankedComps {
		cid := rc.cid
		addSubset(dedup(func(name string) bool {
			return (len(data.shovelVars) == 0 || !data.shovelVars[name]) && data.compID[name] == cid
		}), false)
	}

	if len(data.shovelVars) > 0 {
		addSubset(dedup(func(name string) bool { return data.shovelVars[name] }), true)
	}

	return allPoints, subsets
}

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	rules, err := parseDay07Rules(ctx, input)
	if err != nil {
		return "", err
	}

	data, err := solveAllDay07LocationsV3(ctx, rules)
	if err != nil {
		return "", err
	}

	// Layer 0: Direct symbolic name check.
	if pt, ok := checkDay07SymbolicName(data); ok {
		return fmt.Sprintf("%s,%s", pt.x.String(), pt.y.String()), nil
	}

	// Layer 1: Exact Graph & Segment X (shared-midpoint between, 4-way opposite star, standout crossing segments).
	if pt, ok, err := detectDay07GraphSegmentX(ctx, data); err != nil {
		return "", err
	} else if ok {
		return fmt.Sprintf("%s,%s", pt.x.String(), pt.y.String()), nil
	}

	// Layer 2: Clean-slate multi-scale point-cloud X detection.
	allPoints, subsets := buildDay07Subsets(data, false)
	cand, found, err := findDay07PointCloudX(ctx, allPoints, subsets)
	if err != nil {
		return "", err
	}

	// Edge-sampled polyline fallback when vertex-only point cloud found nothing >= Tier 2.
	if !found || cand.tier < 2 {
		if polyCand, polyOK, err := detectDay07EdgePolylineX(ctx, data); err != nil {
			return "", err
		} else if polyOK && (!found || day07CandidateBetter(polyCand, cand)) {
			cand = polyCand
			found = true
		}
	}

	if found {
		return fmt.Sprintf("%s,%s", cand.cx.String(), cand.cy.String()), nil
	}

	// Layer 3: Non-integer rounded fallback across all structural subsets + connected components.
	hasNonInt := false
	for _, pt := range data.known {
		if !pt.x.IsInt() || !pt.y.IsInt() {
			hasNonInt = true
			break
		}
	}
	if hasNonInt {
		roundedAll, roundedSubsets := buildDay07Subsets(data, true)
		if rCand, rOK, err := findDay07PointCloudX(ctx, roundedAll, roundedSubsets); err != nil {
			return "", err
		} else if rOK {
			return fmt.Sprintf("%s,%s", rCand.cx.String(), rCand.cy.String()), nil
		}
	}

	return "", fmt.Errorf("y2026 day07: no giant X found among %d locations", len(allPoints))
}
