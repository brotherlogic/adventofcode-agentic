package y2024

import (
	"context"
	"fmt"
	"math/big"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 24, 1, solveDay24Part1)
	registry.Register(2024, 24, 2, solveDay24Part2)
}

type day24Gate struct {
	in1 string
	op  string
	in2 string
	out string
}

type day24Circuit struct {
	initial map[string]uint8
	gates   []day24Gate
}

func parseDay24Circuit(ctx context.Context, input string) (*day24Circuit, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	initial := make(map[string]uint8)
	gateOutputs := make(map[string]struct{})
	var gates []day24Gate
	nonEmptyLines := 0

	checkDuplicateWire := func(name string, lineNum int) error {
		if _, exists := initial[name]; exists {
			return fmt.Errorf("y2024 day24: duplicate wire definition %q on line %d", name, lineNum)
		}
		if _, exists := gateOutputs[name]; exists {
			return fmt.Errorf("y2024 day24: duplicate wire definition %q on line %d", name, lineNum)
		}
		return nil
	}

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
		nonEmptyLines++
		lineNum := i + 1

		hasArrow := strings.Contains(trimmed, "->")
		hasColon := strings.Contains(trimmed, ":")
		if hasArrow && hasColon {
			return nil, fmt.Errorf("y2024 day24: invalid line %d containing both ':' and '->'", lineNum)
		}

		if hasArrow {
			parts := strings.Split(trimmed, "->")
			if len(parts) != 2 {
				return nil, fmt.Errorf("y2024 day24: invalid gate %q on line %d", trimmed, lineNum)
			}

			lhs := strings.Fields(parts[0])
			rhs := strings.Fields(parts[1])
			if len(lhs) != 3 || len(rhs) != 1 {
				return nil, fmt.Errorf("y2024 day24: invalid gate %q on line %d", trimmed, lineNum)
			}

			in1, op, in2 := lhs[0], lhs[1], lhs[2]
			out := rhs[0]
			switch op {
			case "AND", "OR", "XOR":
			default:
				return nil, fmt.Errorf("y2024 day24: unknown gate operator %q on line %d", op, lineNum)
			}

			if err := checkDuplicateWire(out, lineNum); err != nil {
				return nil, err
			}

			gateOutputs[out] = struct{}{}
			gates = append(gates, day24Gate{
				in1: in1,
				op:  op,
				in2: in2,
				out: out,
			})
			continue
		}

		if hasColon {
			parts := strings.Split(trimmed, ":")
			if len(parts) != 2 {
				return nil, fmt.Errorf("y2024 day24: invalid initial wire %q on line %d", trimmed, lineNum)
			}

			nameFields := strings.Fields(parts[0])
			if len(nameFields) != 1 {
				return nil, fmt.Errorf("y2024 day24: invalid initial wire name %q on line %d", trimmed, lineNum)
			}
			name := nameFields[0]

			valStr := strings.TrimSpace(parts[1])
			var val uint8
			switch valStr {
			case "0":
				val = 0
			case "1":
				val = 1
			default:
				return nil, fmt.Errorf("y2024 day24: invalid initial value %q on line %d", valStr, lineNum)
			}

			if err := checkDuplicateWire(name, lineNum); err != nil {
				return nil, err
			}

			initial[name] = val
			continue
		}

		return nil, fmt.Errorf("y2024 day24: unrecognized line %d: %q", lineNum, trimmed)
	}

	if nonEmptyLines == 0 {
		return nil, fmt.Errorf("y2024 day24: empty input")
	}

	return &day24Circuit{
		initial: initial,
		gates:   gates,
	}, nil
}

func evalDay24Gate(op string, v1, v2 uint8) uint8 {
	switch op {
	case "AND":
		return v1 & v2
	case "OR":
		return v1 | v2
	case "XOR":
		return v1 ^ v2
	default:
		return 0
	}
}

func simulateDay24(ctx context.Context, input string) (map[string]uint8, error) {
	c, err := parseDay24Circuit(ctx, input)
	if err != nil {
		return nil, err
	}

	values := make(map[string]uint8, len(c.initial)+len(c.gates))
	ready := make([]string, 0, len(c.initial)+len(c.gates))
	for wire, val := range c.initial {
		values[wire] = val
		ready = append(ready, wire)
	}
	slices.Sort(ready)

	consumers := make(map[string][]int, len(c.gates)*2)
	for idx, g := range c.gates {
		consumers[g.in1] = append(consumers[g.in1], idx)
		if g.in2 != g.in1 {
			consumers[g.in2] = append(consumers[g.in2], idx)
		}
	}

	evaluated := make([]bool, len(c.gates))
	evaluatedCount := 0

	for head := 0; head < len(ready); head++ {
		if head&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		wire := ready[head]
		for _, idx := range consumers[wire] {
			if evaluated[idx] {
				continue
			}

			g := c.gates[idx]
			v1, ok1 := values[g.in1]
			if !ok1 {
				continue
			}
			v2, ok2 := values[g.in2]
			if !ok2 {
				continue
			}

			outVal := evalDay24Gate(g.op, v1, v2)
			evaluated[idx] = true
			evaluatedCount++
			values[g.out] = outVal
			ready = append(ready, g.out)
		}
	}

	if evaluatedCount != len(c.gates) {
		return nil, fmt.Errorf("y2024 day24: %d unresolved gates (cycle or missing input wire)", len(c.gates)-evaluatedCount)
	}

	return values, nil
}

func parseDay24IndexedWire(name string, prefix byte) (int, error) {
	if len(name) < 2 || name[0] != prefix {
		return 0, fmt.Errorf("y2024 day24: invalid %c wire %q", prefix, name)
	}
	suffix := name[1:]
	for i := 0; i < len(suffix); i++ {
		if suffix[i] < '0' || suffix[i] > '9' {
			return 0, fmt.Errorf("y2024 day24: invalid %c wire %q", prefix, name)
		}
	}
	bitIdx, err := strconv.Atoi(suffix)
	if err != nil {
		return 0, fmt.Errorf("y2024 day24: invalid %c wire %q: %w", prefix, name, err)
	}
	return bitIdx, nil
}

func parseDay24ZBitIndex(name string) (int, error) {
	suffix := name[1:]
	if suffix == "" {
		return 0, fmt.Errorf("y2024 day24: invalid z output wire %q", name)
	}
	for i := 0; i < len(suffix); i++ {
		if suffix[i] < '0' || suffix[i] > '9' {
			return 0, fmt.Errorf("y2024 day24: invalid z output wire %q", name)
		}
	}
	bitIdx, err := strconv.Atoi(suffix)
	if err != nil {
		return 0, fmt.Errorf("y2024 day24: invalid z output wire %q: %w", name, err)
	}
	return bitIdx, nil
}

func solveDay24Part1(ctx context.Context, input string) (string, error) {
	values, err := simulateDay24(ctx, input)
	if err != nil {
		return "", err
	}

	result := new(big.Int)
	seenBits := make(map[int]string)
	zCount := 0

	i := 0
	for wire, val := range values {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		i++

		if !strings.HasPrefix(wire, "z") {
			continue
		}
		bitIdx, err := parseDay24ZBitIndex(wire)
		if err != nil {
			return "", err
		}
		if prev, exists := seenBits[bitIdx]; exists {
			return "", fmt.Errorf("y2024 day24: duplicate z bit index %d (%q and %q)", bitIdx, prev, wire)
		}
		seenBits[bitIdx] = wire
		zCount++

		if val == 1 {
			result.SetBit(result, bitIdx, 1)
		}
	}

	if zCount == 0 {
		return "", fmt.Errorf("y2024 day24: no z output wires found")
	}

	return result.String(), nil
}

type day24WirePair struct {
	a string
	b string
}

func makeDay24WirePair(w1, w2 string) day24WirePair {
	if w1 <= w2 {
		return day24WirePair{a: w1, b: w2}
	}
	return day24WirePair{a: w2, b: w1}
}

type day24TwinPair struct {
	xorIdx int
	andIdx int
	inA    string
	inB    string
}

type day24GateSwap struct {
	g1 int
	g2 int
}

type day24AdderRepair struct {
	numBits   int
	gates     []day24Gate
	xNames    []string
	yNames    []string
	zNames    []string
	xyXOR     []int
	xyAND     []int
	twinPairs []day24TwinPair
	orGates   []int
	outs      []string
	gateByOut map[string]int
	swapped   []bool
	locked    []bool
	usedTwin  []bool
	usedOR    []bool
	swaps     []day24GateSwap
	maxSwaps  int
	calls     int
}

func (r *day24AdderRepair) applySwap(g1, g2 int) bool {
	if g1 == g2 || len(r.swaps) >= r.maxSwaps {
		return false
	}
	if r.swapped[g1] || r.swapped[g2] || r.locked[g1] || r.locked[g2] {
		return false
	}
	w1, w2 := r.outs[g1], r.outs[g2]
	r.outs[g1], r.outs[g2] = w2, w1
	r.gateByOut[w1] = g2
	r.gateByOut[w2] = g1
	r.swapped[g1] = true
	r.swapped[g2] = true
	r.swaps = append(r.swaps, day24GateSwap{g1: g1, g2: g2})
	return true
}

func (r *day24AdderRepair) rollback(cp int) {
	for len(r.swaps) > cp {
		last := r.swaps[len(r.swaps)-1]
		r.swaps = r.swaps[:len(r.swaps)-1]
		w1, w2 := r.outs[last.g1], r.outs[last.g2]
		r.outs[last.g1], r.outs[last.g2] = w2, w1
		r.gateByOut[w1] = last.g2
		r.gateByOut[w2] = last.g1
		r.swapped[last.g1] = false
		r.swapped[last.g2] = false
	}
}

func (r *day24AdderRepair) ensureGateOut(g int, targetWire string) bool {
	if r.outs[g] == targetWire {
		return true
	}
	gTarget, ok := r.gateByOut[targetWire]
	if !ok {
		return false
	}
	return r.applySwap(g, gTarget)
}

func (r *day24AdderRepair) matchPairOrientations(gA, gB int, u, v string) [][2]string {
	outA, outB := r.outs[gA], r.outs[gB]
	if (outA == u && outB == v) || (outA == v && outB == u) {
		return [][2]string{{outA, outB}}
	}
	if outA == u || outB == v {
		return [][2]string{{u, v}}
	}
	if outA == v || outB == u {
		return [][2]string{{v, u}}
	}
	return [][2]string{{u, v}, {v, u}}
}

func (r *day24AdderRepair) pairSwapCost(gA, gB int, u, v string) int {
	outA, outB := r.outs[gA], r.outs[gB]
	if (outA == u && outB == v) || (outA == v && outB == u) {
		return 0
	}
	if outA == u || outA == v || outB == u || outB == v {
		return 1
	}
	return 2
}

func (r *day24AdderRepair) dfs(ctx context.Context, bit, prevCarryGate int) (bool, error) {
	r.calls++
	if r.calls&255 == 0 {
		if err := ctx.Err(); err != nil {
			return false, err
		}
	}

	if bit == 0 {
		cp := len(r.swaps)
		g0 := r.xyXOR[0]
		if !r.ensureGateOut(g0, r.zNames[0]) {
			r.rollback(cp)
			return false, nil
		}
		r.locked[g0] = true
		ok, err := r.dfs(ctx, 1, r.xyAND[0])
		r.locked[g0] = false
		if err != nil || ok {
			return ok, err
		}
		r.rollback(cp)
		return false, nil
	}

	if bit == r.numBits {
		cp := len(r.swaps)
		if !r.ensureGateOut(prevCarryGate, r.zNames[r.numBits]) {
			r.rollback(cp)
			return false, nil
		}
		if len(r.swaps) != r.maxSwaps {
			r.rollback(cp)
			return false, nil
		}
		valid, err := verifyDay24Adder(ctx, r.gates, r.outs, r.xNames, r.yNames, r.zNames)
		if err != nil || valid {
			return valid, err
		}
		r.rollback(cp)
		return false, nil
	}

	gS := r.xyXOR[bit]
	gG := r.xyAND[bit]
	remSwaps := r.maxSwaps - len(r.swaps)

	type candidate struct {
		idx  int
		cost int
	}
	var twinCandidates []candidate
	for tIdx, tp := range r.twinPairs {
		if r.usedTwin[tIdx] {
			continue
		}
		cost := r.pairSwapCost(gS, prevCarryGate, tp.inA, tp.inB)
		if r.outs[tp.xorIdx] != r.zNames[bit] {
			cost++
		}
		if cost <= remSwaps {
			twinCandidates = append(twinCandidates, candidate{idx: tIdx, cost: cost})
		}
	}
	sort.Slice(twinCandidates, func(i, j int) bool {
		if twinCandidates[i].cost != twinCandidates[j].cost {
			return twinCandidates[i].cost < twinCandidates[j].cost
		}
		return twinCandidates[i].idx < twinCandidates[j].idx
	})

	for _, tc := range twinCandidates {
		tIdx := tc.idx
		tp := r.twinPairs[tIdx]
		r.usedTwin[tIdx] = true

		for _, orient := range r.matchPairOrientations(gS, prevCarryGate, tp.inA, tp.inB) {
			cp1 := len(r.swaps)
			if !r.ensureGateOut(gS, orient[0]) || !r.ensureGateOut(prevCarryGate, orient[1]) {
				r.rollback(cp1)
				continue
			}

			r.locked[gS] = true
			r.locked[prevCarryGate] = true

			if !r.ensureGateOut(tp.xorIdx, r.zNames[bit]) {
				r.locked[gS] = false
				r.locked[prevCarryGate] = false
				r.rollback(cp1)
				continue
			}

			r.locked[tp.xorIdx] = true
			remAfterZ := r.maxSwaps - len(r.swaps)

			var orCandidates []candidate
			for oIdx, ogIdx := range r.orGates {
				if r.usedOR[oIdx] {
					continue
				}
				og := r.gates[ogIdx]
				cost := r.pairSwapCost(gG, tp.andIdx, og.in1, og.in2)
				if cost <= remAfterZ {
					orCandidates = append(orCandidates, candidate{idx: oIdx, cost: cost})
				}
			}
			sort.Slice(orCandidates, func(i, j int) bool {
				if orCandidates[i].cost != orCandidates[j].cost {
					return orCandidates[i].cost < orCandidates[j].cost
				}
				return orCandidates[i].idx < orCandidates[j].idx
			})

			for _, oc := range orCandidates {
				oIdx := oc.idx
				ogIdx := r.orGates[oIdx]
				og := r.gates[ogIdx]
				r.usedOR[oIdx] = true

				for _, orOrient := range r.matchPairOrientations(gG, tp.andIdx, og.in1, og.in2) {
					cp2 := len(r.swaps)
					if !r.ensureGateOut(gG, orOrient[0]) || !r.ensureGateOut(tp.andIdx, orOrient[1]) {
						r.rollback(cp2)
						continue
					}
					r.locked[gG] = true
					r.locked[tp.andIdx] = true

					ok, err := r.dfs(ctx, bit+1, ogIdx)
					if err != nil || ok {
						return ok, err
					}

					r.locked[gG] = false
					r.locked[tp.andIdx] = false
					r.rollback(cp2)
				}

				r.usedOR[oIdx] = false
			}

			r.locked[tp.xorIdx] = false
			r.locked[gS] = false
			r.locked[prevCarryGate] = false
			r.rollback(cp1)
		}

		r.usedTwin[tIdx] = false
	}

	return false, nil
}

func verifyDay24Adder(ctx context.Context, gates []day24Gate, outs, xNames, yNames, zNames []string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	numBits := len(xNames)
	wireID := make(map[string]int, numBits*2+len(gates))
	addWire := func(name string) int {
		if id, exists := wireID[name]; exists {
			return id
		}
		id := len(wireID)
		wireID[name] = id
		return id
	}

	xID := make([]int, numBits)
	yID := make([]int, numBits)
	zID := make([]int, numBits+1)
	for i := 0; i < numBits; i++ {
		xID[i] = addWire(xNames[i])
		yID[i] = addWire(yNames[i])
	}
	for i := 0; i <= numBits; i++ {
		zID[i] = addWire(zNames[i])
	}
	for _, out := range outs {
		addWire(out)
	}

	type compiledGate struct {
		in1 int
		in2 int
		out int
		op  string
	}
	compiled := make([]compiledGate, len(gates))
	consumers := make([][]int, len(wireID))
	inDeg := make([]int, len(gates))

	for i, g := range gates {
		id1, ok1 := wireID[g.in1]
		id2, ok2 := wireID[g.in2]
		if !ok1 || !ok2 {
			return false, nil
		}
		idOut := wireID[outs[i]]
		compiled[i] = compiledGate{in1: id1, in2: id2, out: idOut, op: g.op}
		consumers[id1] = append(consumers[id1], i)
		if id2 != id1 {
			consumers[id2] = append(consumers[id2], i)
			inDeg[i] = 2
		} else {
			inDeg[i] = 1
		}
	}

	order := make([]int, 0, len(gates))
	queue := make([]int, 0, len(wireID))
	for i := 0; i < numBits; i++ {
		queue = append(queue, xID[i], yID[i])
	}
	for head := 0; head < len(queue); head++ {
		w := queue[head]
		for _, gIdx := range consumers[w] {
			inDeg[gIdx]--
			if inDeg[gIdx] == 0 {
				order = append(order, gIdx)
				queue = append(queue, compiled[gIdx].out)
			}
		}
	}
	if len(order) != len(gates) {
		return false, nil
	}

	wireVal := make([]uint64, len(wireID))
	xBatch := make([]uint64, numBits)
	yBatch := make([]uint64, numBits)

	runBatch := func() bool {
		for i := 0; i < numBits; i++ {
			wireVal[xID[i]] = xBatch[i]
			wireVal[yID[i]] = yBatch[i]
		}
		for _, gIdx := range order {
			cg := compiled[gIdx]
			v1 := wireVal[cg.in1]
			v2 := wireVal[cg.in2]
			switch cg.op {
			case "AND":
				wireVal[cg.out] = v1 & v2
			case "OR":
				wireVal[cg.out] = v1 | v2
			case "XOR":
				wireVal[cg.out] = v1 ^ v2
			}
		}
		var carry uint64
		for b := 0; b < numBits; b++ {
			xb := wireVal[xID[b]]
			yb := wireVal[yID[b]]
			if wireVal[zID[b]] != (xb ^ yb ^ carry) {
				return false
			}
			carry = (xb & yb) | (carry & (xb ^ yb))
		}
		return wireVal[zID[numBits]] == carry
	}

	clearBatch := func() {
		clear(xBatch)
		clear(yBatch)
	}

	// Exhaustively test local bit slices and carry propagation across every bit position.
	lane := 0
	flushIfFull := func() (bool, error) {
		if lane < 64 {
			return true, nil
		}
		if err := ctx.Err(); err != nil {
			return false, err
		}
		ok := runBatch()
		clearBatch()
		lane = 0
		return ok, nil
	}

	setBit := func(arr []uint64, bit, l int) {
		arr[bit] |= uint64(1) << l
	}

	for b := 0; b < numBits; b++ {
		for xy := 0; xy < 4; xy++ {
			if xy&1 != 0 {
				setBit(xBatch, b, lane)
			}
			if xy&2 != 0 {
				setBit(yBatch, b, lane)
			}
			lane++
			if ok, err := flushIfFull(); err != nil || !ok {
				return ok, err
			}

			if b > 0 {
				// Immediate carry-in from bit b-1.
				if xy&1 != 0 {
					setBit(xBatch, b, lane)
				}
				if xy&2 != 0 {
					setBit(yBatch, b, lane)
				}
				setBit(xBatch, b-1, lane)
				setBit(yBatch, b-1, lane)
				lane++
				if ok, err := flushIfFull(); err != nil || !ok {
					return ok, err
				}

				// Full ripple carry chain from bit 0 into bit b.
				if xy&1 != 0 {
					setBit(xBatch, b, lane)
				}
				if xy&2 != 0 {
					setBit(yBatch, b, lane)
				}
				for k := 0; k < b; k++ {
					setBit(xBatch, k, lane)
				}
				setBit(yBatch, 0, lane)
				lane++
				if ok, err := flushIfFull(); err != nil || !ok {
					return ok, err
				}
			}
		}
	}

	// Corner cases: 0+0, all-ones+0, 0+all-ones, all-ones+1, 1+all-ones, all-ones+all-ones, alternating patterns.
	addCorner := func(fx, fy func(bit int) bool) (bool, error) {
		for b := 0; b < numBits; b++ {
			if fx(b) {
				setBit(xBatch, b, lane)
			}
			if fy(b) {
				setBit(yBatch, b, lane)
			}
		}
		lane++
		return flushIfFull()
	}

	corners := [][2]func(int) bool{
		{func(int) bool { return false }, func(int) bool { return false }},
		{func(int) bool { return true }, func(int) bool { return false }},
		{func(int) bool { return false }, func(int) bool { return true }},
		{func(int) bool { return true }, func(b int) bool { return b == 0 }},
		{func(b int) bool { return b == 0 }, func(int) bool { return true }},
		{func(int) bool { return true }, func(int) bool { return true }},
		{func(b int) bool { return b%2 == 0 }, func(b int) bool { return b%2 == 1 }},
		{func(b int) bool { return b%2 == 1 }, func(b int) bool { return b%2 == 0 }},
	}
	for _, c := range corners {
		if ok, err := addCorner(c[0], c[1]); err != nil || !ok {
			return ok, err
		}
	}
	if lane > 0 {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		if !runBatch() {
			return false, nil
		}
		clearBatch()
	}

	// 256 deterministic pseudo-random (X, Y) test pairs across 4 batches of 64 lanes.
	state := uint64(0x243f6a8885a308d3)
	nextRand64 := func() uint64 {
		state += 0x9e3779b97f4a7c15
		z := state
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		return z ^ (z >> 31)
	}
	for batch := 0; batch < 4; batch++ {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		for b := 0; b < numBits; b++ {
			xBatch[b] = nextRand64()
			yBatch[b] = nextRand64()
		}
		if !runBatch() {
			return false, nil
		}
	}

	return true, nil
}

func solveDay24Part2(ctx context.Context, input string) (string, error) {
	return solveDay24Part2WithSwaps(ctx, input, 4)
}

func solveDay24Part2WithSwaps(ctx context.Context, input string, numSwaps int) (string, error) {
	if numSwaps < 0 {
		return "", fmt.Errorf("y2024 day24: numSwaps must be non-negative, got %d", numSwaps)
	}
	c, err := parseDay24Circuit(ctx, input)
	if err != nil {
		return "", err
	}

	xMap := make(map[int]string)
	yMap := make(map[int]string)
	for wire := range c.initial {
		if len(wire) == 0 {
			continue
		}
		switch wire[0] {
		case 'x':
			bitIdx, err := parseDay24IndexedWire(wire, 'x')
			if err != nil {
				return "", err
			}
			if prev, exists := xMap[bitIdx]; exists {
				return "", fmt.Errorf("y2024 day24: duplicate x bit index %d (%q and %q)", bitIdx, prev, wire)
			}
			xMap[bitIdx] = wire
		case 'y':
			bitIdx, err := parseDay24IndexedWire(wire, 'y')
			if err != nil {
				return "", err
			}
			if prev, exists := yMap[bitIdx]; exists {
				return "", fmt.Errorf("y2024 day24: duplicate y bit index %d (%q and %q)", bitIdx, prev, wire)
			}
			yMap[bitIdx] = wire
		}
	}

	numBits := len(xMap)
	if numBits == 0 || len(yMap) != numBits {
		return "", fmt.Errorf("y2024 day24: invalid input bit counts (x=%d, y=%d)", len(xMap), len(yMap))
	}

	xNames := make([]string, numBits)
	yNames := make([]string, numBits)
	for i := 0; i < numBits; i++ {
		xn, okX := xMap[i]
		yn, okY := yMap[i]
		if !okX || !okY {
			return "", fmt.Errorf("y2024 day24: missing input wire for bit %d", i)
		}
		xNames[i] = xn
		yNames[i] = yn
	}

	zMap := make(map[int]string)
	for _, g := range c.gates {
		if strings.HasPrefix(g.out, "z") {
			bitIdx, err := parseDay24IndexedWire(g.out, 'z')
			if err != nil {
				return "", err
			}
			if prev, exists := zMap[bitIdx]; exists {
				return "", fmt.Errorf("y2024 day24: duplicate z bit index %d (%q and %q)", bitIdx, prev, g.out)
			}
			zMap[bitIdx] = g.out
		}
	}
	if len(zMap) != numBits+1 {
		return "", fmt.Errorf("y2024 day24: expected %d z output wires, got %d", numBits+1, len(zMap))
	}
	zNames := make([]string, numBits+1)
	for i := 0; i <= numBits; i++ {
		zn, ok := zMap[i]
		if !ok {
			return "", fmt.Errorf("y2024 day24: missing z output wire for bit %d", i)
		}
		zNames[i] = zn
	}

	expectedGates := 5*numBits - 3
	if len(c.gates) != expectedGates {
		return "", fmt.Errorf("y2024 day24: expected %d gates for %d-bit ripple-carry adder, got %d", expectedGates, numBits, len(c.gates))
	}

	xyPairBit := make(map[day24WirePair]int, numBits)
	for i := 0; i < numBits; i++ {
		xyPairBit[makeDay24WirePair(xNames[i], yNames[i])] = i
	}

	xyXOR := make([]int, numBits)
	xyAND := make([]int, numBits)
	for i := 0; i < numBits; i++ {
		xyXOR[i] = -1
		xyAND[i] = -1
	}

	type xorAndPair struct {
		xorIdx int
		andIdx int
	}
	nonXYPairs := make(map[day24WirePair]*xorAndPair)
	var orGates []int
	outs := make([]string, len(c.gates))
	gateByOut := make(map[string]int, len(c.gates))

	for idx, g := range c.gates {
		outs[idx] = g.out
		gateByOut[g.out] = idx
		pair := makeDay24WirePair(g.in1, g.in2)

		if g.op == "OR" {
			orGates = append(orGates, idx)
			continue
		}

		if bit, isXY := xyPairBit[pair]; isXY {
			switch g.op {
			case "XOR":
				if xyXOR[bit] != -1 {
					return "", fmt.Errorf("y2024 day24: duplicate x/y XOR gate for bit %d", bit)
				}
				xyXOR[bit] = idx
			case "AND":
				if xyAND[bit] != -1 {
					return "", fmt.Errorf("y2024 day24: duplicate x/y AND gate for bit %d", bit)
				}
				xyAND[bit] = idx
			}
			continue
		}

		entry, exists := nonXYPairs[pair]
		if !exists {
			entry = &xorAndPair{xorIdx: -1, andIdx: -1}
			nonXYPairs[pair] = entry
		}
		switch g.op {
		case "XOR":
			if entry.xorIdx != -1 {
				return "", fmt.Errorf("y2024 day24: duplicate non-xy XOR gate for pair (%s, %s)", pair.a, pair.b)
			}
			entry.xorIdx = idx
		case "AND":
			if entry.andIdx != -1 {
				return "", fmt.Errorf("y2024 day24: duplicate non-xy AND gate for pair (%s, %s)", pair.a, pair.b)
			}
			entry.andIdx = idx
		}
	}

	for i := 0; i < numBits; i++ {
		if xyXOR[i] == -1 || xyAND[i] == -1 {
			return "", fmt.Errorf("y2024 day24: missing x/y half-adder gate for bit %d", i)
		}
	}
	if len(orGates) != numBits-1 {
		return "", fmt.Errorf("y2024 day24: expected %d OR gates, got %d", numBits-1, len(orGates))
	}

	twinPairs := make([]day24TwinPair, 0, numBits-1)
	for pair, entry := range nonXYPairs {
		if entry.xorIdx == -1 || entry.andIdx == -1 {
			return "", fmt.Errorf("y2024 day24: unmatched non-xy gate pair (%s, %s)", pair.a, pair.b)
		}
		twinPairs = append(twinPairs, day24TwinPair{
			xorIdx: entry.xorIdx,
			andIdx: entry.andIdx,
			inA:    pair.a,
			inB:    pair.b,
		})
	}
	if len(twinPairs) != numBits-1 {
		return "", fmt.Errorf("y2024 day24: expected %d twin gate pairs, got %d", numBits-1, len(twinPairs))
	}
	sort.Slice(twinPairs, func(i, j int) bool {
		if twinPairs[i].inA != twinPairs[j].inA {
			return twinPairs[i].inA < twinPairs[j].inA
		}
		return twinPairs[i].inB < twinPairs[j].inB
	})

	newRepair := func(maxSwaps int) *day24AdderRepair {
		outsCopy := slices.Clone(outs)
		gateByOutCopy := make(map[string]int, len(gateByOut))
		for k, v := range gateByOut {
			gateByOutCopy[k] = v
		}
		return &day24AdderRepair{
			numBits:   numBits,
			gates:     c.gates,
			xNames:    xNames,
			yNames:    yNames,
			zNames:    zNames,
			xyXOR:     xyXOR,
			xyAND:     xyAND,
			twinPairs: twinPairs,
			orGates:   orGates,
			outs:      outsCopy,
			gateByOut: gateByOutCopy,
			swapped:   make([]bool, len(c.gates)),
			locked:    make([]bool, len(c.gates)),
			usedTwin:  make([]bool, len(twinPairs)),
			usedOR:    make([]bool, len(orGates)),
			maxSwaps:  maxSwaps,
		}
	}

	for k := 0; k < numSwaps; k++ {
		checkRepair := newRepair(k)
		ok, err := checkRepair.dfs(ctx, 0, -1)
		if err != nil {
			return "", err
		}
		if ok {
			return "", fmt.Errorf("y2024 day24: circuit is repairable with %d swaps, expected %d", k, numSwaps)
		}
	}

	repair := newRepair(numSwaps)
	ok, err := repair.dfs(ctx, 0, -1)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("y2024 day24: unable to repair ripple-carry adder with %d swaps", numSwaps)
	}

	wires := make([]string, 0, 2*len(repair.swaps))
	for _, s := range repair.swaps {
		wires = append(wires, repair.outs[s.g1], repair.outs[s.g2])
	}
	slices.Sort(wires)
	return strings.Join(wires, ","), nil
}
