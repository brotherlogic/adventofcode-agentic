package y2025

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 10, 1, solveDay10Part1)
}

type day10Machine struct {
	numLights int
	target    []uint64
	buttons   [][]uint64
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
	var buttons [][]uint64
	seenJoltage := false

	for len(rest) > 0 {
		switch rest[0] {
		case '(':
			if seenJoltage {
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

			btn := make([]uint64, lightWords)
			parts := strings.Split(inner, ",")
			for _, part := range parts {
				tok := strings.TrimSpace(part)
				if tok == "" {
					return day10Machine{}, fmt.Errorf("y2025 day10: line %d: empty index in button schematic", lineNum)
				}
				idx, err := strconv.Atoi(tok)
				if err != nil {
					return day10Machine{}, fmt.Errorf("y2025 day10: line %d: invalid button index %q: %w", lineNum, tok, err)
				}
				if idx < 0 || idx >= numLights {
					return day10Machine{}, fmt.Errorf("y2025 day10: line %d: button index %d out of range [0, %d)", lineNum, idx, numLights)
				}
				day10ToggleBit(btn, idx)
			}

			buttons = append(buttons, btn)
			rest = strings.TrimSpace(rest[closeParen+1:])

		case '{':
			if seenJoltage {
				return day10Machine{}, fmt.Errorf("y2025 day10: line %d: multiple joltage specifications", lineNum)
			}
			closeBrace := strings.IndexByte(rest, '}')
			if closeBrace < 0 {
				return day10Machine{}, fmt.Errorf("y2025 day10: line %d: missing '}' in joltage specification", lineNum)
			}
			seenJoltage = true
			rest = strings.TrimSpace(rest[closeBrace+1:])

		default:
			return day10Machine{}, fmt.Errorf("y2025 day10: line %d: unexpected token near %q", lineNum, rest)
		}
	}

	if len(buttons) == 0 {
		return day10Machine{}, fmt.Errorf("y2025 day10: line %d: machine has no buttons", lineNum)
	}

	return day10Machine{
		numLights: numLights,
		target:    target,
		buttons:   buttons,
	}, nil
}

func minDay10Part1Presses(ctx context.Context, m day10Machine) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if day10IsZero(m.target) {
		return 0, nil
	}

	// Deduplicate buttons and drop no-op buttons; pressing any button more than once cancels mod 2.
	seen := make(map[string]struct{}, len(m.buttons))
	unique := make([][]uint64, 0, len(m.buttons))
	for _, b := range m.buttons {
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
