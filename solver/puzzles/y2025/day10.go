package y2025

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/big"
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 10, 1, solveDay10Part1)
	registry.Register(2025, 10, 2, solveDay10Part2)
}

type day10Machine struct {
	numLights     int
	target        []uint64
	buttonIndices [][]int
	joltages      []int64
	hasJoltage    bool
}

func day10WordCount(numBits int) int {
	return (numBits + 63) / 64
}

func day10SetBit(words []uint64, bit int) {
	words[bit>>6] |= uint64(1) << (uint(bit) & 63)
}

func day10ToggleBit(words []uint64, bit int) {
	words[bit>>6] ^= uint64(1) << (uint(bit) & 63)
}

func day10GetBit(words []uint64, bit int) bool {
	return (words[bit>>6] & (uint64(1) << (uint(bit) & 63))) != 0
}

func day10XorInto(dst, src []uint64) {
	for i := range dst {
		dst[i] ^= src[i]
	}
}

func day10Popcount(words []uint64) int {
	total := 0
	for _, w := range words {
		total += bits.OnesCount64(w)
	}
	return total
}

func day10IsZero(words []uint64) bool {
	for _, w := range words {
		if w != 0 {
			return false
		}
	}
	return true
}

func day10BitsetKey(words []uint64) string {
	buf := make([]byte, len(words)*8)
	for i, w := range words {
		binary.LittleEndian.PutUint64(buf[i*8:], w)
	}
	return string(buf)
}

func parseDay10Machines(ctx context.Context, input string) ([]day10Machine, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	machines := make([]day10Machine, 0, len(lines))
	for i, line := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		m, err := parseDay10MachineLine(i+1, trimmed)
		if err != nil {
			return nil, err
		}
		machines = append(machines, m)
	}

	if len(machines) == 0 {
		return nil, fmt.Errorf("y2025 day10: empty input")
	}
	return machines, nil
}

func parseDay10MachineLine(lineNum int, s string) (day10Machine, error) {
	if !strings.HasPrefix(s, "[") {
		return day10Machine{}, fmt.Errorf("y2025 day10: line %d: expected '[' at start of diagram", lineNum)
	}
	closeBracket := strings.IndexByte(s, ']')
	if closeBracket < 0 {
		return day10Machine{}, fmt.Errorf("y2025 day10: line %d: missing ']'", lineNum)
	}

	diagram := s[1:closeBracket]
	numLights := len(diagram)
	if numLights == 0 {
		return day10Machine{}, fmt.Errorf("y2025 day10: line %d: empty indicator diagram", lineNum)
	}

	lightWords := day10WordCount(numLights)
	target := make([]uint64, lightWords)
	for idx := 0; idx < numLights; idx++ {
		switch diagram[idx] {
		case '.':
		case '#':
			day10SetBit(target, idx)
		default:
			return day10Machine{}, fmt.Errorf("y2025 day10: line %d: invalid diagram character %q", lineNum, diagram[idx])
		}
	}

	rest := strings.TrimSpace(s[closeBracket+1:])
	var buttonIndices [][]int
	var joltages []int64
	hasJoltage := false

	for len(rest) > 0 {
		switch rest[0] {
		case '(':
			if hasJoltage {
				return day10Machine{}, fmt.Errorf("y2025 day10: line %d: unexpected button after joltage specification", lineNum)
			}
			closeParen := strings.IndexByte(rest, ')')
			if closeParen < 0 {
				return day10Machine{}, fmt.Errorf("y2025 day10: line %d: missing ')' in button schematic", lineNum)
			}
			inner := strings.TrimSpace(rest[1:closeParen])
			if inner == "" {
				return day10Machine{}, fmt.Errorf("y2025 day10: line %d: empty button schematic", lineNum)
			}

			parts := strings.Split(inner, ",")
			indices := make([]int, 0, len(parts))
			for _, part := range parts {
				tok := strings.TrimSpace(part)
				if tok == "" {
					return day10Machine{}, fmt.Errorf("y2025 day10: line %d: empty index in button schematic", lineNum)
				}
				idx, err := strconv.Atoi(tok)
				if err != nil {
					return day10Machine{}, fmt.Errorf("y2025 day10: line %d: invalid button index %q: %w", lineNum, tok, err)
				}
				if idx < 0 {
					return day10Machine{}, fmt.Errorf("y2025 day10: line %d: negative button index %d", lineNum, idx)
				}
				indices = append(indices, idx)
			}

			buttonIndices = append(buttonIndices, indices)
			rest = strings.TrimSpace(rest[closeParen+1:])

		case '{':
			if hasJoltage {
				return day10Machine{}, fmt.Errorf("y2025 day10: line %d: multiple joltage specifications", lineNum)
			}
			closeBrace := strings.IndexByte(rest, '}')
			if closeBrace < 0 {
				return day10Machine{}, fmt.Errorf("y2025 day10: line %d: missing '}' in joltage specification", lineNum)
			}
			inner := strings.TrimSpace(rest[1:closeBrace])
			if inner == "" {
				return day10Machine{}, fmt.Errorf("y2025 day10: line %d: empty joltage specification", lineNum)
			}
			parts := strings.Split(inner, ",")
			joltages = make([]int64, 0, len(parts))
			for _, part := range parts {
				tok := strings.TrimSpace(part)
				if tok == "" {
					return day10Machine{}, fmt.Errorf("y2025 day10: line %d: empty entry in joltage specification", lineNum)
				}
				val, err := strconv.ParseInt(tok, 10, 64)
				if err != nil {
					return day10Machine{}, fmt.Errorf("y2025 day10: line %d: invalid joltage value %q: %w", lineNum, tok, err)
				}
				if val < 0 {
					return day10Machine{}, fmt.Errorf("y2025 day10: line %d: negative joltage value %d", lineNum, val)
				}
				joltages = append(joltages, val)
			}
			hasJoltage = true
			rest = strings.TrimSpace(rest[closeBrace+1:])

		default:
			return day10Machine{}, fmt.Errorf("y2025 day10: line %d: unexpected token near %q", lineNum, rest)
		}
	}

	if len(buttonIndices) == 0 {
		return day10Machine{}, fmt.Errorf("y2025 day10: line %d: machine has no buttons", lineNum)
	}

	return day10Machine{
		numLights:     numLights,
		target:        target,
		buttonIndices: buttonIndices,
		joltages:      joltages,
		hasJoltage:    hasJoltage,
	}, nil
}

func minDay10Part1Presses(ctx context.Context, m day10Machine) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	lightWords := day10WordCount(m.numLights)
	rawButtons := make([][]uint64, len(m.buttonIndices))
	for bi, indices := range m.buttonIndices {
		btn := make([]uint64, lightWords)
		for _, idx := range indices {
			if idx < 0 || idx >= m.numLights {
				return 0, fmt.Errorf("y2025 day10: button index %d out of range [0, %d)", idx, m.numLights)
			}
			day10ToggleBit(btn, idx)
		}
		rawButtons[bi] = btn
	}

	if day10IsZero(m.target) {
		return 0, nil
	}

	// Deduplicate buttons and drop no-op buttons; pressing any button more than once cancels mod 2.
	seen := make(map[string]struct{}, len(rawButtons))
	unique := make([][]uint64, 0, len(rawButtons))
	for _, b := range rawButtons {
		if day10IsZero(b) {
			continue
		}
		key := day10BitsetKey(b)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, b)
	}
	if len(unique) == 0 {
		return 0, fmt.Errorf("y2025 day10: unsolvable machine (no effective buttons)")
	}

	numButtons := len(unique)
	numLights := m.numLights
	rowWords := day10WordCount(numButtons + 1)

	rows := make([][]uint64, numLights)
	for l := 0; l < numLights; l++ {
		row := make([]uint64, rowWords)
		for b := 0; b < numButtons; b++ {
			if day10GetBit(unique[b], l) {
				day10SetBit(row, b)
			}
		}
		if day10GetBit(m.target, l) {
			day10SetBit(row, numButtons)
		}
		rows[l] = row
	}

	// Gauss-Jordan elimination over GF(2) to Reduced Row Echelon Form (RREF).
	pivotCols := make([]int, 0, min(numLights, numButtons))
	isPivotCol := make([]bool, numButtons)
	pivotRow := 0

	for col := 0; col < numButtons && pivotRow < numLights; col++ {
		found := -1
		for r := pivotRow; r < numLights; r++ {
			if day10GetBit(rows[r], col) {
				found = r
				break
			}
		}
		if found < 0 {
			continue
		}
		if found != pivotRow {
			rows[pivotRow], rows[found] = rows[found], rows[pivotRow]
		}
		for r := 0; r < numLights; r++ {
			if r != pivotRow && day10GetBit(rows[r], col) {
				day10XorInto(rows[r], rows[pivotRow])
			}
		}
		pivotCols = append(pivotCols, col)
		isPivotCol[col] = true
		pivotRow++
	}

	for r := pivotRow; r < numLights; r++ {
		if day10GetBit(rows[r], numButtons) {
			return 0, fmt.Errorf("y2025 day10: unsolvable machine")
		}
	}

	solWords := day10WordCount(numButtons)
	x0 := make([]uint64, solWords)
	for r, pcol := range pivotCols {
		if day10GetBit(rows[r], numButtons) {
			day10SetBit(x0, pcol)
		}
	}

	freeCols := make([]int, 0, numButtons-len(pivotCols))
	for col := 0; col < numButtons; col++ {
		if !isPivotCol[col] {
			freeCols = append(freeCols, col)
		}
	}

	numFree := len(freeCols)
	if numFree == 0 {
		return day10Popcount(x0), nil
	}

	basis := make([][]uint64, numFree)
	for fi, fcol := range freeCols {
		vec := make([]uint64, solWords)
		day10SetBit(vec, fcol)
		for r, pcol := range pivotCols {
			if day10GetBit(rows[r], fcol) {
				day10SetBit(vec, pcol)
			}
		}
		basis[fi] = vec
	}

	if numFree <= 22 && (numFree <= numLights || numLights > 22) {
		return minWeightGrayCode(ctx, x0, basis)
	}
	if numLights <= 22 {
		return minPressesBFS(ctx, numLights, uint32(m.target[0]), unique)
	}
	return minWeightBranchAndBound(ctx, x0, basis)
}

func minWeightGrayCode(ctx context.Context, x0 []uint64, basis [][]uint64) (int, error) {
	cur := slices.Clone(x0)
	best := day10Popcount(cur)
	if best <= 1 {
		return best, nil
	}

	total := uint64(1) << len(basis)
	for step := uint64(1); step < total; step++ {
		if step&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		flipIdx := bits.TrailingZeros64(step)
		day10XorInto(cur, basis[flipIdx])
		w := day10Popcount(cur)
		if w < best {
			best = w
			if best == 1 {
				break
			}
		}
	}
	return best, nil
}

func minPressesBFS(ctx context.Context, numLights int, targetMask uint32, unique [][]uint64) (int, error) {
	btnMasks := make([]uint32, len(unique))
	for i, b := range unique {
		btnMasks[i] = uint32(b[0])
	}

	// dist stores distance+1 so zero-initialized entries represent unvisited states.
	dist := make([]int32, 1<<numLights)
	dist[0] = 1
	queue := make([]uint32, 1, 1024)
	queue[0] = 0

	for head := 0; head < len(queue); head++ {
		if head&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		u := queue[head]
		nextSteps := dist[u]
		for _, bm := range btnMasks {
			v := u ^ bm
			if v == targetMask {
				return int(nextSteps), nil
			}
			if dist[v] == 0 {
				dist[v] = nextSteps + 1
				queue = append(queue, v)
			}
		}
	}

	return 0, fmt.Errorf("y2025 day10: unsolvable machine")
}

func minWeightBranchAndBound(ctx context.Context, x0 []uint64, basis [][]uint64) (int, error) {
	cur := slices.Clone(x0)
	best := day10Popcount(cur)
	if best <= 1 {
		return best, nil
	}

	numFree := len(basis)
	var steps uint64

	var dfs func(idx, freeChosen int) error
	dfs = func(idx, freeChosen int) error {
		steps++
		if steps&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if freeChosen >= best {
			return nil
		}
		if idx == numFree {
			w := day10Popcount(cur)
			if w < best {
				best = w
			}
			return nil
		}

		if err := dfs(idx+1, freeChosen); err != nil {
			return err
		}
		if freeChosen+1 < best {
			day10XorInto(cur, basis[idx])
			err := dfs(idx+1, freeChosen+1)
			day10XorInto(cur, basis[idx])
			if err != nil {
				return err
			}
		}
		return nil
	}

	if err := dfs(0, 0); err != nil {
		return 0, err
	}
	return best, nil
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	machines, err := parseDay10Machines(ctx, input)
	if err != nil {
		return "", err
	}

	var total uint64
	for i, m := range machines {
		presses, err := minDay10Part1Presses(ctx, m)
		if err != nil {
			return "", fmt.Errorf("y2025 day10: machine %d: %w", i+1, err)
		}
		total += uint64(presses)
	}

	return strconv.FormatUint(total, 10), nil
}

func day10FloorRat(q *big.Rat) *big.Int {
	num := new(big.Int).Set(q.Num())
	den := q.Denom()
	quo, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	if rem.Sign() < 0 {
		quo.Sub(quo, big.NewInt(1))
	}
	return quo
}

func day10CeilRat(q *big.Rat) *big.Int {
	num := new(big.Int).Set(q.Num())
	den := q.Denom()
	quo, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	if rem.Sign() > 0 {
		quo.Add(quo, big.NewInt(1))
	}
	return quo
}

func day10LCMBig(a, b *big.Int) *big.Int {
	if a.Sign() == 0 || b.Sign() == 0 {
		return big.NewInt(0)
	}
	g := new(big.Int).GCD(nil, nil, a, b)
	res := new(big.Int).Div(a, g)
	res.Mul(res, b)
	return res.Abs(res)
}

func day10ButtonsKey(indices []int) string {
	var sb strings.Builder
	for i, idx := range indices {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.Itoa(idx))
	}
	return sb.String()
}

func day10PreparePart2(m day10Machine) ([][]int, []int64, bool, error) {
	if !m.hasJoltage || len(m.joltages) == 0 {
		return nil, nil, false, fmt.Errorf("y2025 day10: missing joltage specification")
	}

	numCounters := len(m.joltages)
	allZero := true
	for _, v := range m.joltages {
		if v < 0 {
			return nil, nil, false, fmt.Errorf("y2025 day10: negative joltage %d", v)
		}
		if v > 0 {
			allZero = false
		}
	}

	seen := make(map[string]struct{}, len(m.buttonIndices))
	uniqueButtons := make([][]int, 0, len(m.buttonIndices))
	naturalUB := make([]int64, 0, len(m.buttonIndices))

	for _, raw := range m.buttonIndices {
		sorted := slices.Clone(raw)
		for _, idx := range sorted {
			if idx < 0 || idx >= numCounters {
				return nil, nil, false, fmt.Errorf("y2025 day10: button index %d out of joltage range [0, %d)", idx, numCounters)
			}
		}
		slices.Sort(sorted)
		sorted = slices.Compact(sorted)
		if len(sorted) == 0 {
			continue
		}

		ub := m.joltages[sorted[0]]
		for _, idx := range sorted[1:] {
			if m.joltages[idx] < ub {
				ub = m.joltages[idx]
			}
		}
		if ub == 0 {
			continue
		}

		key := day10ButtonsKey(sorted)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		uniqueButtons = append(uniqueButtons, sorted)
		naturalUB = append(naturalUB, ub)
	}

	if allZero {
		return nil, nil, true, nil
	}

	covered := make([]bool, numCounters)
	for _, btn := range uniqueButtons {
		for _, idx := range btn {
			covered[idx] = true
		}
	}
	for i, target := range m.joltages {
		if target > 0 && !covered[i] {
			return nil, nil, false, fmt.Errorf("y2025 day10: unsolvable machine (counter %d uncovered)", i)
		}
	}
	if len(uniqueButtons) == 0 {
		return nil, nil, false, fmt.Errorf("y2025 day10: unsolvable machine (no effective buttons)")
	}

	return uniqueButtons, naturalUB, false, nil
}

func day10RREF(numCounters int, buttons [][]int, joltages []int64) ([][]*big.Rat, []int, []int, error) {
	numButtons := len(buttons)
	mat := make([][]*big.Rat, numCounters)
	for i := 0; i < numCounters; i++ {
		row := make([]*big.Rat, numButtons+1)
		for j := 0; j < numButtons; j++ {
			row[j] = new(big.Rat)
		}
		row[numButtons] = new(big.Rat).SetInt64(joltages[i])
		mat[i] = row
	}
	for j, btn := range buttons {
		for _, i := range btn {
			mat[i][j].SetInt64(1)
		}
	}

	pivotCols := make([]int, 0, min(numCounters, numButtons))
	isPivot := make([]bool, numButtons)
	pivotRow := 0
	tmp := new(big.Rat)
	inv := new(big.Rat)

	for col := 0; col < numButtons && pivotRow < numCounters; col++ {
		found := -1
		for r := pivotRow; r < numCounters; r++ {
			if mat[r][col].Sign() != 0 {
				found = r
				break
			}
		}
		if found < 0 {
			continue
		}
		if found != pivotRow {
			mat[pivotRow], mat[found] = mat[found], mat[pivotRow]
		}

		inv.Inv(mat[pivotRow][col])
		for c := col; c <= numButtons; c++ {
			if mat[pivotRow][c].Sign() != 0 {
				mat[pivotRow][c].Mul(mat[pivotRow][c], inv)
			}
		}

		for r := 0; r < numCounters; r++ {
			if r == pivotRow || mat[r][col].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Set(mat[r][col])
			for c := col; c <= numButtons; c++ {
				if mat[pivotRow][c].Sign() == 0 {
					continue
				}
				tmp.Mul(factor, mat[pivotRow][c])
				mat[r][c].Sub(mat[r][c], tmp)
			}
		}

		pivotCols = append(pivotCols, col)
		isPivot[col] = true
		pivotRow++
	}

	for r := pivotRow; r < numCounters; r++ {
		if mat[r][numButtons].Sign() != 0 {
			return nil, nil, nil, fmt.Errorf("y2025 day10: unsolvable machine (inconsistent equations)")
		}
	}

	freeCols := make([]int, 0, numButtons-len(pivotCols))
	for col := 0; col < numButtons; col++ {
		if !isPivot[col] {
			freeCols = append(freeCols, col)
		}
	}

	return mat[:pivotRow], pivotCols, freeCols, nil
}

func day10FastF0(eqRows [][]*big.Rat, numButtons int) (int64, error) {
	total := new(big.Int)
	for _, row := range eqRows {
		rhs := row[numButtons]
		if !rhs.IsInt() || rhs.Sign() < 0 {
			return 0, fmt.Errorf("y2025 day10: unsolvable machine (non-integer or negative unique solution)")
		}
		total.Add(total, rhs.Num())
	}
	if !total.IsInt64() {
		return 0, fmt.Errorf("y2025 day10: solution exceeds int64 range")
	}
	return total.Int64(), nil
}

func day10FastF1(ctx context.Context, eqRows [][]*big.Rat, numButtons, fcol int, ub int64) (int64, bool, error) {
	lo := big.NewInt(0)
	hi := big.NewInt(ub)
	ratio := new(big.Rat)
	slope := big.NewRat(1, 1)
	period := big.NewInt(1)

	for _, row := range eqRows {
		c := row[numButtons]
		coeff := row[fcol]
		switch coeff.Sign() {
		case 0:
			if !c.IsInt() || c.Sign() < 0 {
				return 0, true, fmt.Errorf("y2025 day10: unsolvable machine")
			}
		case 1:
			ratio.Quo(c, coeff)
			bound := day10FloorRat(ratio)
			if bound.Cmp(hi) < 0 {
				hi = bound
			}
		case -1:
			ratio.Quo(c, coeff)
			bound := day10CeilRat(ratio)
			if bound.Cmp(lo) > 0 {
				lo = bound
			}
		}
		slope.Sub(slope, coeff)
		period = day10LCMBig(period, coeff.Denom())
	}

	if lo.Cmp(hi) > 0 {
		return 0, true, fmt.Errorf("y2025 day10: unsolvable machine (empty f=1 bounds)")
	}

	span := new(big.Int).Sub(hi, lo)
	span.Add(span, big.NewInt(1))
	const maxFastScan = 100000
	limit := big.NewInt(maxFastScan)
	if span.Cmp(limit) > 0 && period.Cmp(limit) > 0 {
		return 0, false, nil
	}

	steps := span
	if period.Cmp(steps) < 0 {
		steps = new(big.Int).Set(period)
	}
	maxSteps := steps.Int64()

	dir := int64(1)
	curY := new(big.Int).Set(lo)
	if slope.Sign() < 0 {
		dir = -1
		curY.Set(hi)
	}

	yRat := new(big.Rat)
	val := new(big.Rat)
	tmp := new(big.Rat)
	sum := new(big.Int)

	for step := int64(0); step < maxSteps; step++ {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, true, err
			}
		}
		yRat.SetInt(curY)
		sum.Set(curY)
		ok := true
		for _, row := range eqRows {
			tmp.Mul(row[fcol], yRat)
			val.Sub(row[numButtons], tmp)
			if !val.IsInt() || val.Sign() < 0 {
				ok = false
				break
			}
			sum.Add(sum, val.Num())
		}
		if ok {
			if !sum.IsInt64() {
				return 0, true, fmt.Errorf("y2025 day10: solution exceeds int64 range")
			}
			return sum.Int64(), true, nil
		}
		curY.Add(curY, big.NewInt(dir))
	}

	return 0, true, fmt.Errorf("y2025 day10: unsolvable machine (no integer solution for f=1)")
}

func day10PropagateBounds(rowButtons [][]int, joltages []int64, lb, ub []int64) bool {
	for {
		changed := false
		for i, btns := range rowButtons {
			if len(btns) == 0 {
				if joltages[i] != 0 {
					return false
				}
				continue
			}
			var minSum, maxSum int64
			for _, j := range btns {
				minSum += lb[j]
				maxSum += ub[j]
			}
			target := joltages[i]
			if minSum > target || maxSum < target {
				return false
			}
			for _, j := range btns {
				newUB := target - (minSum - lb[j])
				if newUB < ub[j] {
					if newUB < lb[j] {
						return false
					}
					maxSum -= ub[j] - newUB
					ub[j] = newUB
					changed = true
				}
			}
			for _, j := range btns {
				newLB := target - (maxSum - ub[j])
				if newLB > lb[j] {
					if newLB > ub[j] {
						return false
					}
					minSum += newLB - lb[j]
					lb[j] = newLB
					changed = true
				}
			}
		}
		if !changed {
			return true
		}
	}
}

func day10PivotTableau(T [][]*big.Rat, obj []*big.Rat, activeRows []bool, pRow, pCol, totalCols int) {
	rhsCol := len(obj) - 1
	inv := new(big.Rat).Inv(T[pRow][pCol])
	for c := 0; c < totalCols; c++ {
		if T[pRow][c].Sign() != 0 {
			T[pRow][c].Mul(T[pRow][c], inv)
		}
	}
	if T[pRow][rhsCol].Sign() != 0 {
		T[pRow][rhsCol].Mul(T[pRow][rhsCol], inv)
	}

	tmp := new(big.Rat)
	factor := new(big.Rat)
	for r, active := range activeRows {
		if !active || r == pRow || T[r][pCol].Sign() == 0 {
			continue
		}
		factor.Set(T[r][pCol])
		for c := 0; c < totalCols; c++ {
			if T[pRow][c].Sign() == 0 {
				continue
			}
			tmp.Mul(factor, T[pRow][c])
			T[r][c].Sub(T[r][c], tmp)
		}
		if T[pRow][rhsCol].Sign() != 0 {
			tmp.Mul(factor, T[pRow][rhsCol])
			T[r][rhsCol].Sub(T[r][rhsCol], tmp)
		}
	}

	if obj[pCol].Sign() != 0 {
		factor.Set(obj[pCol])
		for c := 0; c < totalCols; c++ {
			if T[pRow][c].Sign() == 0 {
				continue
			}
			tmp.Mul(factor, T[pRow][c])
			obj[c].Sub(obj[c], tmp)
		}
		if T[pRow][rhsCol].Sign() != 0 {
			tmp.Mul(factor, T[pRow][rhsCol])
			obj[rhsCol].Sub(obj[rhsCol], tmp)
		}
	}
}

func day10RunSimplex(ctx context.Context, T [][]*big.Rat, obj []*big.Rat, basis []int, activeRows []bool, numSearchCols int) error {
	rhsCol := len(obj) - 1
	ratio := new(big.Rat)
	bestRatio := new(big.Rat)
	var steps uint64

	for {
		steps++
		if steps&255 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		pCol := -1
		for c := 0; c < numSearchCols; c++ {
			if obj[c].Sign() < 0 {
				pCol = c
				break
			}
		}
		if pCol < 0 {
			return nil
		}

		pRow := -1
		for r, active := range activeRows {
			if !active || T[r][pCol].Sign() <= 0 {
				continue
			}
			ratio.Quo(T[r][rhsCol], T[r][pCol])
			if pRow < 0 {
				pRow = r
				bestRatio.Set(ratio)
				continue
			}
			cmp := ratio.Cmp(bestRatio)
			if cmp < 0 || (cmp == 0 && basis[r] < basis[pRow]) {
				pRow = r
				bestRatio.Set(ratio)
			}
		}
		if pRow < 0 {
			return fmt.Errorf("y2025 day10: unbounded LP")
		}

		day10PivotTableau(T, obj, activeRows, pRow, pCol, numSearchCols)
		basis[pRow] = pCol
	}
}

func day10SolveLP(ctx context.Context, eqRows [][]*big.Rat, numButtons int, naturalUB, lb, ub []int64) ([]*big.Rat, *big.Rat, bool, error) {
	activeCols := make([]int, 0, numButtons)
	colToActive := make([]int, numButtons)
	var lbSum int64
	for j := 0; j < numButtons; j++ {
		lbSum += lb[j]
		if lb[j] < ub[j] {
			colToActive[j] = len(activeCols)
			activeCols = append(activeCols, j)
		} else {
			colToActive[j] = -1
		}
	}

	numAct := len(activeCols)
	if numAct == 0 {
		// Verify all equality rows are satisfied by lb.
		tmp := new(big.Rat)
		for _, row := range eqRows {
			lhs := new(big.Rat)
			for j := 0; j < numButtons; j++ {
				if row[j].Sign() != 0 && lb[j] != 0 {
					tmp.Mul(row[j], new(big.Rat).SetInt64(lb[j]))
					lhs.Add(lhs, tmp)
				}
			}
			if lhs.Cmp(row[numButtons]) != 0 {
				return nil, nil, false, nil
			}
		}
		x := make([]*big.Rat, numButtons)
		for j := 0; j < numButtons; j++ {
			x[j] = new(big.Rat).SetInt64(lb[j])
		}
		return x, new(big.Rat).SetInt64(lbSum), true, nil
	}

	// Build substituted equality rows: sum_{a} A[k][a] * y_a = rhs_k.
	type subRow struct {
		coeffs []*big.Rat
		rhs    *big.Rat
	}
	subRows := make([]subRow, 0, len(eqRows))
	tmp := new(big.Rat)
	lbRat := new(big.Rat)
	for _, row := range eqRows {
		rhs := new(big.Rat).Set(row[numButtons])
		for j := 0; j < numButtons; j++ {
			if row[j].Sign() != 0 && lb[j] != 0 {
				lbRat.SetInt64(lb[j])
				tmp.Mul(row[j], lbRat)
				rhs.Sub(rhs, tmp)
			}
		}
		coeffs := make([]*big.Rat, numAct)
		allZero := true
		for a, j := range activeCols {
			coeffs[a] = new(big.Rat).Set(row[j])
			if coeffs[a].Sign() != 0 {
				allZero = false
			}
		}
		if allZero {
			if rhs.Sign() != 0 {
				return nil, nil, false, nil
			}
			continue
		}
		if rhs.Sign() < 0 {
			rhs.Neg(rhs)
			for a := 0; a < numAct; a++ {
				if coeffs[a].Sign() != 0 {
					coeffs[a].Neg(coeffs[a])
				}
			}
		}
		subRows = append(subRows, subRow{coeffs: coeffs, rhs: rhs})
	}

	if len(subRows) == 0 {
		x := make([]*big.Rat, numButtons)
		for j := 0; j < numButtons; j++ {
			x[j] = new(big.Rat).SetInt64(lb[j])
		}
		return x, new(big.Rat).SetInt64(lbSum), true, nil
	}

	ubActive := make([]int, 0, numAct)
	for a, j := range activeCols {
		if ub[j] < naturalUB[j] {
			ubActive = append(ubActive, a)
		}
	}

	numEq := len(subRows)
	numUB := len(ubActive)
	numRows := numEq + numUB
	nonArtCols := numAct + numUB
	totalCols := nonArtCols + numEq
	rhsCol := totalCols

	T := make([][]*big.Rat, numRows)
	basis := make([]int, numRows)
	activeRows := make([]bool, numRows)
	for r := 0; r < numRows; r++ {
		activeRows[r] = true
		row := make([]*big.Rat, totalCols+1)
		for c := 0; c <= totalCols; c++ {
			row[c] = new(big.Rat)
		}
		T[r] = row
	}

	for k, sr := range subRows {
		for a := 0; a < numAct; a++ {
			T[k][a].Set(sr.coeffs[a])
		}
		T[k][nonArtCols+k].SetInt64(1)
		T[k][rhsCol].Set(sr.rhs)
		basis[k] = nonArtCols + k
	}
	for u, a := range ubActive {
		r := numEq + u
		j := activeCols[a]
		T[r][a].SetInt64(1)
		T[r][numAct+u].SetInt64(1)
		T[r][rhsCol].SetInt64(ub[j] - lb[j])
		basis[r] = numAct + u
	}

	// Phase 1: minimize sum of artificial variables.
	obj := make([]*big.Rat, totalCols+1)
	for c := 0; c <= totalCols; c++ {
		obj[c] = new(big.Rat)
	}
	for k := 0; k < numEq; k++ {
		obj[nonArtCols+k].SetInt64(1)
	}
	for k := 0; k < numEq; k++ {
		for c := 0; c <= totalCols; c++ {
			if T[k][c].Sign() != 0 {
				obj[c].Sub(obj[c], T[k][c])
			}
		}
	}

	if err := day10RunSimplex(ctx, T, obj, basis, activeRows, totalCols); err != nil {
		return nil, nil, false, err
	}
	if obj[rhsCol].Sign() < 0 {
		// -obj[rhsCol] > 0 => artificial sum > 0 => infeasible.
		return nil, nil, false, nil
	}

	// Drive out any degenerate artificial variables still in the basis.
	for r := 0; r < numRows; r++ {
		if !activeRows[r] || basis[r] < nonArtCols {
			continue
		}
		pivCol := -1
		for c := 0; c < nonArtCols; c++ {
			if T[r][c].Sign() != 0 {
				pivCol = c
				break
			}
		}
		if pivCol < 0 {
			activeRows[r] = false
			continue
		}
		day10PivotTableau(T, obj, activeRows, r, pivCol, nonArtCols)
		basis[r] = pivCol
	}

	// Phase 2: minimize sum(y_a) over non-artificial columns.
	for c := 0; c <= totalCols; c++ {
		obj[c].SetInt64(0)
	}
	for a := 0; a < numAct; a++ {
		obj[a].SetInt64(1)
	}
	for r, active := range activeRows {
		if !active || basis[r] >= numAct {
			continue
		}
		for c := 0; c < nonArtCols; c++ {
			if T[r][c].Sign() != 0 {
				obj[c].Sub(obj[c], T[r][c])
			}
		}
		if T[r][rhsCol].Sign() != 0 {
			obj[rhsCol].Sub(obj[rhsCol], T[r][rhsCol])
		}
	}

	if err := day10RunSimplex(ctx, T, obj, basis, activeRows, nonArtCols); err != nil {
		return nil, nil, false, err
	}

	x := make([]*big.Rat, numButtons)
	for j := 0; j < numButtons; j++ {
		x[j] = new(big.Rat).SetInt64(lb[j])
	}
	for r, active := range activeRows {
		if active && basis[r] < numAct {
			j := activeCols[basis[r]]
			x[j].Add(x[j], T[r][rhsCol])
		}
	}

	lpObj := new(big.Rat).Neg(obj[rhsCol])
	lpObj.Add(lpObj, new(big.Rat).SetInt64(lbSum))
	return x, lpObj, true, nil
}

func day10BranchAndBound(ctx context.Context, rowButtons [][]int, joltages []int64, eqRows [][]*big.Rat, naturalUB []int64) (int64, error) {
	numButtons := len(naturalUB)
	initLB := make([]int64, numButtons)
	initUB := slices.Clone(naturalUB)

	var best int64
	hasBest := false

	var dfs func(lb, ub []int64) error
	dfs = func(lb, ub []int64) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !day10PropagateBounds(rowButtons, joltages, lb, ub) {
			return nil
		}

		var lbSum int64
		for _, v := range lb {
			lbSum += v
		}
		if hasBest && lbSum >= best {
			return nil
		}

		x, lpObj, feasible, err := day10SolveLP(ctx, eqRows, numButtons, naturalUB, lb, ub)
		if err != nil {
			return err
		}
		if !feasible {
			return nil
		}

		lbCostRat := day10CeilRat(lpObj)
		if !lbCostRat.IsInt64() {
			return nil
		}
		lbCost := lbCostRat.Int64()
		if hasBest && lbCost >= best {
			return nil
		}

		branchCol := -1
		bestDist := new(big.Rat)
		curDist := new(big.Rat)
		remRat := new(big.Rat)
		for j, v := range x {
			if v.IsInt() {
				continue
			}
			fl := day10FloorRat(v)
			remRat.Sub(v, new(big.Rat).SetInt(fl))
			oneMinus := new(big.Rat).Sub(big.NewRat(1, 1), remRat)
			if remRat.Cmp(oneMinus) <= 0 {
				curDist.Set(remRat)
			} else {
				curDist.Set(oneMinus)
			}
			if branchCol < 0 || curDist.Cmp(bestDist) > 0 {
				branchCol = j
				bestDist.Set(curDist)
			}
		}

		if branchCol < 0 {
			best = lbCost
			hasBest = true
			return nil
		}

		fl := day10FloorRat(x[branchCol]).Int64()
		cl := fl + 1
		frac := new(big.Rat).Sub(x[branchCol], big.NewRat(fl, 1))
		leftFirst := frac.Cmp(big.NewRat(1, 2)) < 0

		runLeft := func() error {
			if fl < lb[branchCol] {
				return nil
			}
			nlb := slices.Clone(lb)
			nub := slices.Clone(ub)
			nub[branchCol] = fl
			return dfs(nlb, nub)
		}
		runRight := func() error {
			if cl > ub[branchCol] {
				return nil
			}
			nlb := slices.Clone(lb)
			nub := slices.Clone(ub)
			nlb[branchCol] = cl
			return dfs(nlb, nub)
		}

		if leftFirst {
			if err := runLeft(); err != nil {
				return err
			}
			if hasBest && lbCost >= best {
				return nil
			}
			return runRight()
		}
		if err := runRight(); err != nil {
			return err
		}
		if hasBest && lbCost >= best {
			return nil
		}
		return runLeft()
	}

	if err := dfs(initLB, initUB); err != nil {
		return 0, err
	}
	if !hasBest {
		return 0, fmt.Errorf("y2025 day10: unsolvable machine (no non-negative integer solution)")
	}
	return best, nil
}

func minDay10Part2Presses(ctx context.Context, m day10Machine) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	uniqueButtons, naturalUB, allZero, err := day10PreparePart2(m)
	if err != nil {
		return 0, err
	}
	if allZero {
		return 0, nil
	}

	numCounters := len(m.joltages)
	numButtons := len(uniqueButtons)

	eqRows, _, freeCols, err := day10RREF(numCounters, uniqueButtons, m.joltages)
	if err != nil {
		return 0, err
	}

	switch len(freeCols) {
	case 0:
		return day10FastF0(eqRows, numButtons)
	case 1:
		ans, handled, err := day10FastF1(ctx, eqRows, numButtons, freeCols[0], naturalUB[freeCols[0]])
		if handled {
			return ans, err
		}
	}

	rowButtons := make([][]int, numCounters)
	for j, btn := range uniqueButtons {
		for _, i := range btn {
			rowButtons[i] = append(rowButtons[i], j)
		}
	}

	return day10BranchAndBound(ctx, rowButtons, m.joltages, eqRows, naturalUB)
}

func solveDay10Part2(ctx context.Context, input string) (string, error) {
	machines, err := parseDay10Machines(ctx, input)
	if err != nil {
		return "", err
	}

	var total uint64
	for i, m := range machines {
		presses, err := minDay10Part2Presses(ctx, m)
		if err != nil {
			return "", fmt.Errorf("y2025 day10: machine %d: %w", i+1, err)
		}
		total += uint64(presses)
	}

	return strconv.FormatUint(total, 10), nil
}
