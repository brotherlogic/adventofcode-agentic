package y2023

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 20, 1, solveDay20Part1)
	registry.Register(2023, 20, 2, solveDay20Part2)
}

type day20Kind uint8

const (
	day20Untyped day20Kind = iota
	day20Broadcaster
	day20FlipFlop
	day20Conjunction
)

type day20Module struct {
	name      string
	kind      day20Kind
	dests     []int
	flipOn    bool
	memory    map[int]bool
	highCount int
}

type day20Network struct {
	modules       []day20Module
	broadcasterID int
}

type day20Pulse struct {
	from int
	to   int
	high bool
}

type day20ParsedSpec struct {
	name  string
	kind  day20Kind
	dests []string
}

// solveDay20Part1 simulates 1000 button presses on the pulse propagation network
// and returns the product of total low and high pulses sent.
func solveDay20Part1(ctx context.Context, input string) (string, error) {
	net, err := parseDay20Input(ctx, input)
	if err != nil {
		return "", err
	}

	lowCount, highCount, err := simulateDay20Part1(ctx, net, 1000)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(lowCount*highCount, 10), nil
}

func parseDay20Input(ctx context.Context, input string) (*day20Network, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	var specs []day20ParsedSpec
	seen := make(map[string]struct{})
	broadcasterIdx := -1

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		spec, err := parseDay20Line(line)
		if err != nil {
			return nil, err
		}
		if _, exists := seen[spec.name]; exists {
			return nil, fmt.Errorf("y2023 day20: duplicate module %q", spec.name)
		}
		seen[spec.name] = struct{}{}
		if spec.kind == day20Broadcaster {
			broadcasterIdx = len(specs)
		}
		specs = append(specs, spec)
	}

	if len(specs) == 0 {
		return nil, fmt.Errorf("y2023 day20: empty input")
	}
	if broadcasterIdx < 0 {
		return nil, fmt.Errorf("y2023 day20: missing broadcaster module")
	}

	modules := make([]day20Module, len(specs))
	ids := make(map[string]int, len(specs))
	for i, spec := range specs {
		ids[spec.name] = i
		var memory map[int]bool
		if spec.kind == day20Conjunction {
			memory = make(map[int]bool)
		}
		modules[i] = day20Module{
			name:   spec.name,
			kind:   spec.kind,
			memory: memory,
		}
	}

	for srcID, spec := range specs {
		destIDs := make([]int, len(spec.dests))
		for j, destName := range spec.dests {
			destID, ok := ids[destName]
			if !ok {
				destID = len(modules)
				ids[destName] = destID
				modules = append(modules, day20Module{
					name: destName,
					kind: day20Untyped,
				})
			}
			destIDs[j] = destID
			if modules[destID].kind == day20Conjunction {
				modules[destID].memory[srcID] = false
			}
		}
		modules[srcID].dests = destIDs
	}

	return &day20Network{
		modules:       modules,
		broadcasterID: broadcasterIdx,
	}, nil
}

func parseDay20Line(line string) (day20ParsedSpec, error) {
	lhsRaw, rhsRaw, ok := strings.Cut(line, "->")
	if !ok {
		return day20ParsedSpec{}, fmt.Errorf("y2023 day20: missing '->' in line %q", line)
	}
	if strings.Contains(rhsRaw, "->") {
		return day20ParsedSpec{}, fmt.Errorf("y2023 day20: extra '->' in line %q", line)
	}

	lhs := strings.TrimSpace(lhsRaw)
	kind, name, err := parseDay20ModuleHeader(lhs)
	if err != nil {
		return day20ParsedSpec{}, err
	}

	destParts := strings.Split(rhsRaw, ",")
	dests := make([]string, 0, len(destParts))
	for _, part := range destParts {
		dest := strings.TrimSpace(part)
		if dest == "" {
			return day20ParsedSpec{}, fmt.Errorf("y2023 day20: empty destination in line %q", line)
		}
		if hasDay20Whitespace(dest) {
			return day20ParsedSpec{}, fmt.Errorf("y2023 day20: whitespace in destination %q", dest)
		}
		dests = append(dests, dest)
	}

	return day20ParsedSpec{
		name:  name,
		kind:  kind,
		dests: dests,
	}, nil
}

func parseDay20ModuleHeader(lhs string) (day20Kind, string, error) {
	if lhs == "broadcaster" {
		return day20Broadcaster, lhs, nil
	}
	if len(lhs) == 0 {
		return day20Untyped, "", fmt.Errorf("y2023 day20: empty module name")
	}

	var kind day20Kind
	switch lhs[0] {
	case '%':
		kind = day20FlipFlop
	case '&':
		kind = day20Conjunction
	default:
		return day20Untyped, "", fmt.Errorf("y2023 day20: invalid module definition %q", lhs)
	}

	name := lhs[1:]
	if name == "" {
		return day20Untyped, "", fmt.Errorf("y2023 day20: empty module name in %q", lhs)
	}
	if hasDay20Whitespace(name) {
		return day20Untyped, "", fmt.Errorf("y2023 day20: whitespace in module name %q", name)
	}
	return kind, name, nil
}

func hasDay20Whitespace(s string) bool {
	return strings.IndexFunc(s, unicode.IsSpace) >= 0
}

func simulateDay20Part1(ctx context.Context, net *day20Network, presses int) (int64, int64, error) {
	var lowCount, highCount int64
	var queue []day20Pulse

	for press := 0; press < presses; press++ {
		if err := ctx.Err(); err != nil {
			return 0, 0, err
		}

		var low, high int64
		var err error
		queue, low, high, _, err = stepDay20Press(ctx, net, queue, -1, -1, nil, nil)
		if err != nil {
			return 0, 0, err
		}
		lowCount += low
		highCount += high
	}

	return lowCount, highCount, nil
}

const (
	maxDay20Part2Presses      int64 = 1_000_000
	maxDay20CRTCombinations   int   = 100_000
)

// solveDay20Part2 finds the fewest button presses needed to deliver a single
// low pulse to the module named "rx", using independent cycle decomposition
// and generalized CRT when possible and full-network cycle detection otherwise.
func solveDay20Part2(ctx context.Context, input string) (string, error) {
	net, err := parseDay20Input(ctx, input)
	if err != nil {
		return "", err
	}

	rxID := -1
	for i := range net.modules {
		if net.modules[i].name == "rx" {
			rxID = i
			break
		}
	}
	if rxID < 0 {
		return "", fmt.Errorf("y2023 day20: missing rx module")
	}

	incoming := buildDay20Incoming(net)
	if len(incoming[rxID]) == 0 {
		return "", fmt.Errorf("y2023 day20: rx module has no incoming modules")
	}

	feederID := findDay20FeederConjunction(net, incoming, rxID)
	if feederID >= 0 {
		feederInputs := incoming[feederID]
		compNodes, disjoint := decomposeDay20Components(net, incoming, feederID, feederInputs)
		if disjoint {
			return solveDay20Part2Disjoint(ctx, net, incoming, rxID, feederID, feederInputs, compNodes)
		}
		return solveDay20Part2Fallback(ctx, net, incoming, rxID, feederID, feederInputs)
	}

	return solveDay20Part2Fallback(ctx, net, incoming, rxID, -1, nil)
}

func buildDay20Incoming(net *day20Network) [][]int {
	incoming := make([][]int, len(net.modules))
	seenEdge := make([]map[int]struct{}, len(net.modules))
	for srcID := range net.modules {
		for _, dstID := range net.modules[srcID].dests {
			if seenEdge[dstID] == nil {
				seenEdge[dstID] = make(map[int]struct{})
			}
			if _, ok := seenEdge[dstID][srcID]; ok {
				continue
			}
			seenEdge[dstID][srcID] = struct{}{}
			incoming[dstID] = append(incoming[dstID], srcID)
		}
	}
	for i := range incoming {
		sort.Ints(incoming[i])
	}
	return incoming
}

func findDay20FeederConjunction(net *day20Network, incoming [][]int, rxID int) int {
	cur := rxID
	wantHigh := false
	visited := make([]bool, len(net.modules))

	for {
		if visited[cur] || len(incoming[cur]) != 1 {
			return -1
		}
		visited[cur] = true
		pred := incoming[cur][0]
		if net.modules[pred].kind != day20Conjunction {
			return -1
		}
		numInputs := len(net.modules[pred].memory)
		if !wantHigh && numInputs >= 2 {
			return pred
		}
		if numInputs == 1 {
			wantHigh = !wantHigh
			cur = pred
			continue
		}
		return -1
	}
}

func decomposeDay20Components(net *day20Network, incoming [][]int, feederID int, feederInputs []int) ([][]int, bool) {
	compNodes := make([][]int, len(feederInputs))
	owner := make([]int, len(net.modules))
	for i := range owner {
		owner[i] = -1
	}

	for j, inID := range feederInputs {
		if inID == net.broadcasterID {
			continue
		}

		visited := make([]bool, len(net.modules))
		queue := []int{inID}
		visited[inID] = true
		var nodes []int

		for head := 0; head < len(queue); head++ {
			u := queue[head]
			if u == feederID {
				return nil, false
			}
			if owner[u] != -1 {
				return nil, false
			}
			owner[u] = j
			nodes = append(nodes, u)

			for _, prev := range incoming[u] {
				if prev == net.broadcasterID || visited[prev] {
					continue
				}
				visited[prev] = true
				queue = append(queue, prev)
			}
		}

		sort.Ints(nodes)
		compNodes[j] = nodes
	}

	return compNodes, true
}

func solveDay20Part2Disjoint(
	ctx context.Context,
	net *day20Network,
	incoming [][]int,
	rxID int,
	feederID int,
	feederInputs []int,
	compNodes [][]int,
) (string, error) {
	k := len(feederInputs)
	feederInputIdx := make(map[int]int, k)
	for j, inID := range feederInputs {
		feederInputIdx[inID] = j
	}

	seenState := make([]map[string]int64, k)
	closed := make([]bool, k)
	cycleStart := make([]int64, k)
	cycleLen := make([]int64, k)
	activePresses := make([][]int64, k)
	for j := 0; j < k; j++ {
		seenState[j] = map[string]int64{
			encodeDay20CompState(net, incoming, feederID, feederInputs[j], compNodes[j]): 0,
		}
	}

	closedCount := 0
	sentHigh := make([]bool, k)
	var queue []day20Pulse
	var lastPress int64

	for press := int64(1); press <= maxDay20Part2Presses; press++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		clear(sentHigh)

		var rxGotLow bool
		var err error
		queue, _, _, rxGotLow, err = stepDay20Press(ctx, net, queue, rxID, feederID, feederInputIdx, sentHigh)
		if err != nil {
			return "", err
		}
		if rxGotLow {
			return strconv.FormatInt(press, 10), nil
		}

		lastPress = press
		for j := 0; j < k; j++ {
			if closed[j] {
				continue
			}
			if sentHigh[j] || net.modules[feederID].memory[feederInputs[j]] {
				activePresses[j] = append(activePresses[j], press)
			}
			st := encodeDay20CompState(net, incoming, feederID, feederInputs[j], compNodes[j])
			if prev, ok := seenState[j][st]; ok {
				closed[j] = true
				cycleStart[j] = prev
				cycleLen[j] = press - prev
				closedCount++
			} else {
				seenState[j][st] = press
			}
		}

		if closedCount == k {
			break
		}
	}

	if closedCount != k {
		return "", fmt.Errorf("y2023 day20: exceeded press limit without closing all component cycles")
	}

	residues := make([][]int64, k)
	for j := 0; j < k; j++ {
		for _, t := range activePresses[j] {
			if t > cycleStart[j] {
				residues[j] = append(residues[j], t)
			}
		}
		if len(residues[j]) == 0 {
			return "", fmt.Errorf("y2023 day20: rx never receives a low pulse")
		}
	}

	ans, ok, err := solveDay20CRTMinimum(residues, cycleLen, lastPress+1)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("y2023 day20: rx never receives a low pulse")
	}
	return ans.String(), nil
}

func solveDay20Part2Fallback(
	ctx context.Context,
	net *day20Network,
	incoming [][]int,
	rxID int,
	feederID int,
	feederInputs []int,
) (string, error) {
	seenFull := map[string]int64{
		encodeDay20FullState(net, incoming): 0,
	}

	var feederInputIdx map[int]int
	var sentHigh []bool
	var highPresses [][]int64
	if feederID >= 0 {
		k := len(feederInputs)
		feederInputIdx = make(map[int]int, k)
		for j, inID := range feederInputs {
			feederInputIdx[inID] = j
		}
		sentHigh = make([]bool, k)
		highPresses = make([][]int64, k)
	}

	var queue []day20Pulse
	for press := int64(1); press <= maxDay20Part2Presses; press++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if feederID >= 0 {
			clear(sentHigh)
		}

		var rxGotLow bool
		var err error
		queue, _, _, rxGotLow, err = stepDay20Press(ctx, net, queue, rxID, feederID, feederInputIdx, sentHigh)
		if err != nil {
			return "", err
		}
		if rxGotLow {
			return strconv.FormatInt(press, 10), nil
		}

		fullSt := encodeDay20FullState(net, incoming)
		if _, ok := seenFull[fullSt]; ok {
			return "", fmt.Errorf("y2023 day20: rx never receives a low pulse")
		}
		seenFull[fullSt] = press

		if feederID >= 0 {
			allPeriodic := true
			for j := range feederInputs {
				if sentHigh[j] {
					highPresses[j] = append(highPresses[j], press)
				}
				hp := highPresses[j]
				if len(hp) < 3 || hp[1]-hp[0] <= 0 || hp[1]-hp[0] != hp[2]-hp[1] {
					allPeriodic = false
				}
			}
			if allPeriodic {
				residues := make([][]int64, len(feederInputs))
				periods := make([]int64, len(feederInputs))
				for j := range feederInputs {
					residues[j] = []int64{highPresses[j][0]}
					periods[j] = highPresses[j][1] - highPresses[j][0]
				}
				ans, ok, err := solveDay20CRTMinimum(residues, periods, press+1)
				if err != nil {
					return "", err
				}
				if ok {
					return ans.String(), nil
				}
			}
		}
	}

	return "", fmt.Errorf("y2023 day20: exceeded press limit without low pulse to rx")
}

func stepDay20Press(
	ctx context.Context,
	net *day20Network,
	queue []day20Pulse,
	rxID int,
	watchTarget int,
	watchFromToIdx map[int]int,
	sentHigh []bool,
) ([]day20Pulse, int64, int64, bool, error) {
	var lowCount, highCount int64
	var rxGotLow bool

	queue = append(queue[:0], day20Pulse{
		from: -1,
		to:   net.broadcasterID,
		high: false,
	})
	lowCount++

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return queue, 0, 0, false, err
			}
		}

		pulse := queue[head]
		if pulse.to == rxID && !pulse.high {
			rxGotLow = true
		}
		if pulse.to == watchTarget && pulse.high {
			if idx, ok := watchFromToIdx[pulse.from]; ok {
				sentHigh[idx] = true
			}
		}

		mod := &net.modules[pulse.to]

		var outHigh bool
		var send bool

		switch mod.kind {
		case day20Broadcaster:
			outHigh = pulse.high
			send = true
		case day20FlipFlop:
			if !pulse.high {
				mod.flipOn = !mod.flipOn
				outHigh = mod.flipOn
				send = true
			}
		case day20Conjunction:
			prev := mod.memory[pulse.from]
			if prev != pulse.high {
				mod.memory[pulse.from] = pulse.high
				if pulse.high {
					mod.highCount++
				} else {
					mod.highCount--
				}
			}
			outHigh = mod.highCount != len(mod.memory)
			send = true
		case day20Untyped:
			// Sink modules absorb pulses without emitting outgoing signals.
		}

		if !send {
			continue
		}

		for _, d := range mod.dests {
			queue = append(queue, day20Pulse{
				from: pulse.to,
				to:   d,
				high: outHigh,
			})
		}
		if outHigh {
			highCount += int64(len(mod.dests))
		} else {
			lowCount += int64(len(mod.dests))
		}
	}

	return queue, lowCount, highCount, rxGotLow, nil
}

func encodeDay20CompState(net *day20Network, incoming [][]int, feederID, feederInputID int, nodes []int) string {
	var buf []byte
	if net.modules[feederID].memory[feederInputID] {
		buf = append(buf, '1')
	} else {
		buf = append(buf, '0')
	}
	for _, u := range nodes {
		mod := &net.modules[u]
		switch mod.kind {
		case day20FlipFlop:
			if mod.flipOn {
				buf = append(buf, '1')
			} else {
				buf = append(buf, '0')
			}
		case day20Conjunction:
			for _, src := range incoming[u] {
				if mod.memory[src] {
					buf = append(buf, '1')
				} else {
					buf = append(buf, '0')
				}
			}
		}
	}
	return string(buf)
}

func encodeDay20FullState(net *day20Network, incoming [][]int) string {
	var buf []byte
	for u := range net.modules {
		mod := &net.modules[u]
		switch mod.kind {
		case day20FlipFlop:
			if mod.flipOn {
				buf = append(buf, '1')
			} else {
				buf = append(buf, '0')
			}
		case day20Conjunction:
			for _, src := range incoming[u] {
				if mod.memory[src] {
					buf = append(buf, '1')
				} else {
					buf = append(buf, '0')
				}
			}
		}
	}
	return string(buf)
}

func solveDay20CRTMinimum(residues [][]int64, periods []int64, minPress int64) (*big.Int, bool, error) {
	if len(residues) == 0 {
		return nil, false, nil
	}

	minPressBig := big.NewInt(minPress)
	one := big.NewInt(1)
	periodBigs := make([]*big.Int, len(periods))
	for i, p := range periods {
		if p <= 0 {
			return nil, false, fmt.Errorf("y2023 day20: non-positive cycle period %d", p)
		}
		periodBigs[i] = big.NewInt(p)
	}

	var best *big.Int
	combCount := 0

	var dfs func(idx int, rem, mod *big.Int) error
	dfs = func(idx int, rem, mod *big.Int) error {
		if idx == len(residues) {
			combCount++
			if combCount > maxDay20CRTCombinations {
				return fmt.Errorf("y2023 day20: CRT combination limit exceeded")
			}

			cand := new(big.Int).Set(rem)
			if cand.Cmp(minPressBig) < 0 {
				delta := new(big.Int).Sub(minPressBig, cand)
				steps := new(big.Int).Add(delta, new(big.Int).Sub(mod, one))
				steps.Quo(steps, mod)
				cand.Add(cand, new(big.Int).Mul(steps, mod))
			}
			if best == nil || cand.Cmp(best) < 0 {
				best = cand
			}
			return nil
		}

		p := periodBigs[idx]
		for _, r := range residues[idx] {
			rBig := big.NewInt(r)
			rBig.Mod(rBig, p)
			nextRem, nextMod, ok := combineDay20CRT(rem, mod, rBig, p)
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
		return nil, false, err
	}
	if best == nil {
		return nil, false, nil
	}
	return best, true, nil
}

func combineDay20CRT(rem1, mod1, rem2, mod2 *big.Int) (*big.Int, *big.Int, bool) {
	var x, y big.Int
	g := new(big.Int).GCD(&x, &y, mod1, mod2)
	diff := new(big.Int).Sub(rem2, rem1)

	diffDivG, rem := new(big.Int).QuoRem(diff, g, new(big.Int))
	if rem.Sign() != 0 {
		return nil, nil, false
	}

	m2DivG := new(big.Int).Quo(mod2, g)
	lcm := new(big.Int).Mul(new(big.Int).Quo(mod1, g), mod2)

	k := new(big.Int).Mul(diffDivG, &x)
	k.Mod(k, m2DivG)

	newRem := new(big.Int).Add(rem1, new(big.Int).Mul(mod1, k))
	newRem.Mod(newRem, lcm)

	return newRem, lcm, true
}
