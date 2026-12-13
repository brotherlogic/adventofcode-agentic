package y2023

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 8, 1, solveDay08Part1)
	registry.Register(2023, 8, 2, solveDay08Part2)
}

type day08Node struct {
	name  string
	left  string
	right string
}

type day08Network struct {
	instructions string
	nodes        []day08Node
	nameToID     map[string]int
	leftID       []int
	rightID      []int
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	net, err := parseDay08Network(ctx, input)
	if err != nil {
		return "", err
	}

	startID, ok := net.nameToID["AAA"]
	if !ok {
		return "", fmt.Errorf("y2023 day08: missing start node AAA")
	}
	targetID, ok := net.nameToID["ZZZ"]
	if !ok {
		return "", fmt.Errorf("y2023 day08: missing target node ZZZ")
	}

	// By the pigeonhole principle, any walk on N nodes with L instructions must
	// repeat a (node, instrIdx) state within N*L steps if ZZZ is unreachable.
	hi, maxSteps := bits.Mul64(uint64(len(net.nodes)), uint64(len(net.instructions)))
	if hi > 0 {
		maxSteps = math.MaxUint64
	}

	cur := startID
	instrIdx := 0
	var steps uint64
	for cur != targetID {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if steps >= maxSteps {
			return "", fmt.Errorf("y2023 day08: target node ZZZ unreachable (cycle detected after %d steps)", steps)
		}
		if cur < 0 || cur >= len(net.leftID) {
			return "", fmt.Errorf("y2023 day08: undefined node referenced during walk")
		}

		if net.instructions[instrIdx] == 'L' {
			cur = net.leftID[cur]
		} else {
			cur = net.rightID[cur]
		}
		steps++
		instrIdx++
		if instrIdx == len(net.instructions) {
			instrIdx = 0
		}
	}

	return strconv.FormatUint(steps, 10), nil
}

func parseDay08Network(ctx context.Context, input string) (*day08Network, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	var instructions string
	nodes := make([]day08Node, 0, len(lines))
	nameToID := make(map[string]int, len(lines))

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" {
			continue
		}

		if instructions == "" {
			for j := 0; j < len(line); j++ {
				if line[j] != 'L' && line[j] != 'R' {
					return nil, fmt.Errorf("y2023 day08: invalid instruction %q in %q", line[j], line)
				}
			}
			instructions = line
			continue
		}

		node, err := parseDay08NodeLine(line)
		if err != nil {
			return nil, err
		}
		if _, exists := nameToID[node.name]; exists {
			return nil, fmt.Errorf("y2023 day08: duplicate node %q", node.name)
		}
		nameToID[node.name] = len(nodes)
		nodes = append(nodes, node)
	}

	if instructions == "" {
		return nil, fmt.Errorf("y2023 day08: missing instruction line")
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("y2023 day08: no nodes in input")
	}

	leftID := make([]int, len(nodes))
	rightID := make([]int, len(nodes))
	resolveTarget := func(name string) int {
		if id, ok := nameToID[name]; ok {
			return id
		}
		if name == "ZZZ" {
			// Allow synthetic inputs where ZZZ is only referenced as a sink target.
			zzzID := len(nodes)
			nameToID["ZZZ"] = zzzID
			return zzzID
		}
		return -1
	}

	for i, node := range nodes {
		leftID[i] = resolveTarget(node.left)
		rightID[i] = resolveTarget(node.right)
	}

	return &day08Network{
		instructions: instructions,
		nodes:        nodes,
		nameToID:     nameToID,
		leftID:       leftID,
		rightID:      rightID,
	}, nil
}

func parseDay08NodeLine(line string) (day08Node, error) {
	lhs, rhs, ok := strings.Cut(line, "=")
	if !ok || strings.Contains(rhs, "=") {
		return day08Node{}, fmt.Errorf("y2023 day08: malformed node line %q", line)
	}

	name := strings.TrimSpace(lhs)
	if !isValidDay08NodeName(name) {
		return day08Node{}, fmt.Errorf("y2023 day08: invalid node name %q in line %q", name, line)
	}

	rhs = strings.TrimSpace(rhs)
	if !strings.HasPrefix(rhs, "(") || !strings.HasSuffix(rhs, ")") {
		return day08Node{}, fmt.Errorf("y2023 day08: expected parenthesized targets in line %q", line)
	}

	inner := rhs[1 : len(rhs)-1]
	leftRaw, rightRaw, ok := strings.Cut(inner, ",")
	if !ok || strings.Contains(rightRaw, ",") {
		return day08Node{}, fmt.Errorf("y2023 day08: expected two targets in line %q", line)
	}

	left := strings.TrimSpace(leftRaw)
	right := strings.TrimSpace(rightRaw)
	if !isValidDay08NodeName(left) || !isValidDay08NodeName(right) {
		return day08Node{}, fmt.Errorf("y2023 day08: invalid target name in line %q", line)
	}

	return day08Node{
		name:  name,
		left:  left,
		right: right,
	}, nil
}

func isValidDay08NodeName(name string) bool {
	if name == "" {
		return false
	}
	return !strings.ContainsFunc(name, unicode.IsSpace)
}

type day08GhostCycle struct {
	cycleStart uint64
	cycleLen   uint64
	preCycleZ  []uint64
	cycleZ     []uint64
	preSet     map[uint64]struct{}
	cycleSet   map[uint64]struct{}
}

type day08State struct {
	node  int
	instr int
}

func solveDay08Part2(ctx context.Context, input string) (string, error) {
	net, err := parseDay08Network(ctx, input)
	if err != nil {
		return "", err
	}

	var startIDs []int
	isZ := make([]bool, len(net.nodes))
	for i, node := range net.nodes {
		if strings.HasSuffix(node.name, "A") {
			startIDs = append(startIDs, i)
		}
		if strings.HasSuffix(node.name, "Z") {
			isZ[i] = true
		}
	}
	if len(startIDs) == 0 {
		return "", fmt.Errorf("y2023 day08: no start nodes ending with A")
	}

	ghosts := make([]day08GhostCycle, len(startIDs))
	var maxCycleStart uint64
	for i, startID := range startIDs {
		g, err := analyzeDay08GhostCycle(ctx, net, isZ, startID)
		if err != nil {
			return "", err
		}
		ghosts[i] = g
		if g.cycleStart > maxCycleStart {
			maxCycleStart = g.cycleStart
		}
	}

	if maxCycleStart > 1 {
		step, found, err := findDay08PreCycleHit(ctx, ghosts, maxCycleStart)
		if err != nil {
			return "", err
		}
		if found {
			return strconv.FormatUint(step, 10), nil
		}
	}

	minStep := maxCycleStart
	if minStep < 1 {
		minStep = 1
	}
	return solveDay08CycleCRT(ctx, ghosts, new(big.Int).SetUint64(minStep))
}

func analyzeDay08GhostCycle(ctx context.Context, net *day08Network, isZ []bool, startID int) (day08GhostCycle, error) {
	instrCount := len(net.instructions)
	hi, totalStates := bits.Mul64(uint64(len(net.nodes)), uint64(instrCount))
	useFlat := hi == 0 && totalStates <= 4_000_000

	var flatVisited []int64
	var mapVisited map[day08State]uint64
	if useFlat {
		flatVisited = make([]int64, totalStates)
		for i := range flatVisited {
			flatVisited[i] = -1
		}
		flatVisited[uint64(startID)*uint64(instrCount)] = 0
	} else {
		mapVisited = make(map[day08State]uint64)
		mapVisited[day08State{node: startID, instr: 0}] = 0
	}

	cur := startID
	instrIdx := 0
	var step uint64
	var zSteps []uint64
	var cycleStart, cycleLen uint64

	for {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day08GhostCycle{}, err
			}
		}
		if cur < 0 || cur >= len(net.leftID) {
			return day08GhostCycle{}, fmt.Errorf("y2023 day08: undefined node referenced during walk")
		}

		if net.instructions[instrIdx] == 'L' {
			cur = net.leftID[cur]
		} else {
			cur = net.rightID[cur]
		}
		step++
		instrIdx++
		if instrIdx == instrCount {
			instrIdx = 0
		}

		if cur < 0 || cur >= len(net.nodes) {
			return day08GhostCycle{}, fmt.Errorf("y2023 day08: undefined node referenced during walk")
		}

		if useFlat {
			key := uint64(cur)*uint64(instrCount) + uint64(instrIdx)
			if prev := flatVisited[key]; prev >= 0 {
				cycleStart = uint64(prev)
				cycleLen = step - cycleStart
				break
			}
			flatVisited[key] = int64(step)
		} else {
			st := day08State{node: cur, instr: instrIdx}
			if prev, ok := mapVisited[st]; ok {
				cycleStart = prev
				cycleLen = step - cycleStart
				break
			}
			mapVisited[st] = step
		}

		if isZ[cur] {
			zSteps = append(zSteps, step)
		}
	}

	g := day08GhostCycle{
		cycleStart: cycleStart,
		cycleLen:   cycleLen,
		preSet:     make(map[uint64]struct{}),
		cycleSet:   make(map[uint64]struct{}),
	}
	for _, z := range zSteps {
		if z < cycleStart {
			g.preCycleZ = append(g.preCycleZ, z)
			g.preSet[z] = struct{}{}
		} else {
			g.cycleZ = append(g.cycleZ, z)
			g.cycleSet[z] = struct{}{}
		}
	}

	if len(g.preCycleZ) == 0 && len(g.cycleZ) == 0 {
		return day08GhostCycle{}, fmt.Errorf("y2023 day08: start node %q cannot reach any Z node", net.nodes[startID].name)
	}
	return g, nil
}

func day08GhostHitsAt(g day08GhostCycle, t uint64) bool {
	if t < g.cycleStart {
		_, ok := g.preSet[t]
		return ok
	}
	pos := g.cycleStart + (t-g.cycleStart)%g.cycleLen
	_, ok := g.cycleSet[pos]
	return ok
}

func countDay08PreCycleHits(g day08GhostCycle, maxCycleStart uint64) uint64 {
	count := uint64(len(g.preCycleZ))
	for _, z := range g.cycleZ {
		if z >= maxCycleStart {
			break
		}
		add := 1 + (maxCycleStart-1-z)/g.cycleLen
		sum, carry := bits.Add64(count, add, 0)
		if carry > 0 {
			return math.MaxUint64
		}
		count = sum
	}
	return count
}

func findDay08PreCycleHit(ctx context.Context, ghosts []day08GhostCycle, maxCycleStart uint64) (uint64, bool, error) {
	pivotIdx := 0
	minHits := countDay08PreCycleHits(ghosts[0], maxCycleStart)
	for i := 1; i < len(ghosts); i++ {
		hits := countDay08PreCycleHits(ghosts[i], maxCycleStart)
		if hits < minHits {
			minHits = hits
			pivotIdx = i
		}
	}
	if minHits == 0 {
		return 0, false, nil
	}

	pivot := ghosts[pivotIdx]
	var best uint64
	found := false
	var checked uint64

	testCandidate := func(t uint64) error {
		if checked&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		checked++
		if found && t >= best {
			return nil
		}
		for i := range ghosts {
			if i == pivotIdx {
				continue
			}
			if !day08GhostHitsAt(ghosts[i], t) {
				return nil
			}
		}
		best = t
		found = true
		return nil
	}

	for _, t := range pivot.preCycleZ {
		if t >= 1 && t < maxCycleStart {
			if err := testCandidate(t); err != nil {
				return 0, false, err
			}
		}
	}
	for _, z := range pivot.cycleZ {
		for t := z; t < maxCycleStart; t += pivot.cycleLen {
			if t >= 1 {
				if err := testCandidate(t); err != nil {
					return 0, false, err
				}
			}
		}
	}
	return best, found, nil
}

func solveDay08CycleCRT(ctx context.Context, ghosts []day08GhostCycle, minStep *big.Int) (string, error) {
	sorted := make([]day08GhostCycle, len(ghosts))
	copy(sorted, ghosts)
	for _, g := range sorted {
		if len(g.cycleZ) == 0 {
			return "", fmt.Errorf("y2023 day08: no simultaneous Z state reachable")
		}
	}
	sort.Slice(sorted, func(i, j int) bool {
		if len(sorted[i].cycleZ) != len(sorted[j].cycleZ) {
			return len(sorted[i].cycleZ) < len(sorted[j].cycleZ)
		}
		return sorted[i].cycleLen > sorted[j].cycleLen
	})

	var best *big.Int
	var visits uint64
	one := big.NewInt(1)

	var dfs func(idx int, curRem, curMod *big.Int) error
	dfs = func(idx int, curRem, curMod *big.Int) error {
		if visits&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		visits++

		lb := smallestAtLeast(curRem, curMod, minStep, one)
		if best != nil && lb.Cmp(best) >= 0 {
			return nil
		}
		if idx == len(sorted) {
			best = lb
			return nil
		}

		g := sorted[idx]
		m2 := new(big.Int).SetUint64(g.cycleLen)
		for _, z := range g.cycleZ {
			r2 := new(big.Int).SetUint64(z % g.cycleLen)
			nextRem, nextMod, ok := mergeDay08Congruences(curRem, curMod, r2, m2)
			if !ok {
				continue
			}
			if err := dfs(idx+1, nextRem, nextMod); err != nil {
				return err
			}
		}
		return nil
	}

	if err := dfs(0, big.NewInt(0), big.NewInt(1)); err != nil {
		return "", err
	}
	if best == nil {
		return "", fmt.Errorf("y2023 day08: no simultaneous Z state reachable")
	}
	return best.String(), nil
}

func mergeDay08Congruences(r1, m1, r2, m2 *big.Int) (*big.Int, *big.Int, bool) {
	g := new(big.Int)
	x := new(big.Int)
	y := new(big.Int)
	g.GCD(x, y, m1, m2)

	diff := new(big.Int).Sub(r2, r1)
	q, remDiv := new(big.Int).QuoRem(diff, g, new(big.Int))
	if remDiv.Sign() != 0 {
		return nil, nil, false
	}

	m2DivG := new(big.Int).Quo(m2, g)
	k := new(big.Int).Mul(q, x)
	k.Mod(k, m2DivG)

	lcm := new(big.Int).Mul(m1, m2DivG)
	newRem := new(big.Int).Mul(m1, k)
	newRem.Add(newRem, r1)
	newRem.Mod(newRem, lcm)
	return newRem, lcm, true
}

func smallestAtLeast(rem, mod, minStep, one *big.Int) *big.Int {
	if rem.Cmp(minStep) >= 0 {
		return new(big.Int).Set(rem)
	}
	delta := new(big.Int).Sub(minStep, rem)
	delta.Add(delta, mod)
	delta.Sub(delta, one)
	k := new(big.Int).Quo(delta, mod)
	ans := new(big.Int).Mul(k, mod)
	ans.Add(ans, rem)
	return ans
}
