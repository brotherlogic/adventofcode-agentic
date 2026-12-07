package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 19, 1, solveDay19Part1)
	registry.Register(2015, 19, 2, solveDay19Part2)
}

type day19Rule struct {
	from string
	to   string
}

type day19Input struct {
	rules    []day19Rule
	molecule string
}

func parseDay19Input(ctx context.Context, input string) (day19Input, error) {
	if err := ctx.Err(); err != nil {
		return day19Input{}, err
	}

	var rules []day19Rule
	var molecule string

	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return day19Input{}, err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if strings.Contains(line, "=>") {
			if molecule != "" {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: replacement rule after molecule", i+1)
			}
			from, to, _ := strings.Cut(line, "=>")
			if strings.Contains(to, "=>") {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: multiple replacement separators", i+1)
			}
			from = strings.TrimSpace(from)
			to = strings.TrimSpace(to)
			if from == "" || to == "" {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: empty replacement side", i+1)
			}
			if strings.ContainsAny(from, " \t") || strings.ContainsAny(to, " \t") {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: whitespace inside replacement token", i+1)
			}
			rules = append(rules, day19Rule{from: from, to: to})
		} else {
			if molecule != "" {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: multiple molecule lines", i+1)
			}
			if strings.ContainsAny(line, " \t") {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: whitespace inside molecule", i+1)
			}
			molecule = line
		}
	}

	if len(rules) == 0 {
		return day19Input{}, fmt.Errorf("y2015 day19: missing replacement rules")
	}
	if molecule == "" {
		return day19Input{}, fmt.Errorf("y2015 day19: missing medicine molecule")
	}

	return day19Input{rules: rules, molecule: molecule}, nil
}

func distinctDay19Replacements(ctx context.Context, in day19Input) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	seen := make(map[string]struct{})
	for _, rule := range in.rules {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		for offset := 0; offset <= len(in.molecule)-len(rule.from); {
			idx := strings.Index(in.molecule[offset:], rule.from)
			if idx < 0 {
				break
			}
			pos := offset + idx
			candidate := in.molecule[:pos] + rule.to + in.molecule[pos+len(rule.from):]
			seen[candidate] = struct{}{}
			offset = pos + 1
		}
	}

	return len(seen), nil
}

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	parsed, err := parseDay19Input(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := distinctDay19Replacements(ctx, parsed)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

type day19UnaryEdge struct {
	parent int
	cost   int32
}

type day19BinaryRule struct {
	right  int
	parent int
	cost   int32
}

type day19CYKEntry struct {
	sym  int
	cost int32
}

type day19CFG struct {
	startID     int
	numOrig     int
	numSyms     int
	target      []int
	unaryFrom   [][]day19UnaryEdge
	rulesByLeft [][]day19BinaryRule
	isRight     []bool
}

func tokenizeDay19ElementString(s string) ([]string, bool) {
	if s == "e" {
		return []string{"e"}, true
	}
	if s == "" {
		return nil, false
	}

	var tokens []string
	for i := 0; i < len(s); {
		if s[i] < 'A' || s[i] > 'Z' {
			return nil, false
		}
		j := i + 1
		for j < len(s) && s[j] >= 'a' && s[j] <= 'z' {
			j++
		}
		tokens = append(tokens, s[i:j])
		i = j
	}
	return tokens, true
}

func deduplicateDay19Rules(rules []day19Rule) []day19Rule {
	seen := make(map[day19Rule]struct{}, len(rules))
	unique := make([]day19Rule, 0, len(rules))
	for _, r := range rules {
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		unique = append(unique, r)
	}
	return unique
}

func tryBuildDay19CFG(parsed day19Input) (day19CFG, bool) {
	targetToks, ok := tokenizeDay19ElementString(parsed.molecule)
	if !ok {
		return day19CFG{}, false
	}

	rules := deduplicateDay19Rules(parsed.rules)

	type parsedRule struct {
		lhs string
		rhs []string
	}
	parsedRules := make([]parsedRule, 0, len(rules))
	nonELHS := make([]string, 0, len(rules))
	allToks := make([]string, 0, len(targetToks)+len(rules)*2)
	allToks = append(allToks, targetToks...)

	for _, r := range rules {
		lhsToks, ok := tokenizeDay19ElementString(r.from)
		if !ok || len(lhsToks) != 1 {
			return day19CFG{}, false
		}
		if r.to == "e" {
			return day19CFG{}, false
		}
		rhsToks, ok := tokenizeDay19ElementString(r.to)
		if !ok {
			return day19CFG{}, false
		}
		if lhsToks[0] != "e" {
			nonELHS = append(nonELHS, lhsToks[0])
		}
		allToks = append(allToks, rhsToks...)
		parsedRules = append(parsedRules, parsedRule{lhs: lhsToks[0], rhs: rhsToks})
	}

	// Ensure no non-"e" LHS token can match as a proper prefix inside another token.
	for _, lhs := range nonELHS {
		for _, tok := range allToks {
			if tok != lhs && strings.HasPrefix(tok, lhs) {
				return day19CFG{}, false
			}
		}
	}

	symID := make(map[string]int)
	intern := func(tok string) int {
		if id, exists := symID[tok]; exists {
			return id
		}
		id := len(symID)
		symID[tok] = id
		return id
	}

	startID := intern("e")
	targetIDs := make([]int, len(targetToks))
	for i, tok := range targetToks {
		targetIDs[i] = intern(tok)
	}
	for _, pr := range parsedRules {
		intern(pr.lhs)
		for _, tok := range pr.rhs {
			intern(tok)
		}
	}
	numOrig := len(symID)

	unaryAdj := make([][]int, numOrig)
	unarySeen := make([]map[int]struct{}, numOrig)
	addUnary := func(child, parent int) {
		if child == parent {
			return
		}
		if unarySeen[child] == nil {
			unarySeen[child] = make(map[int]struct{})
		}
		if _, ok := unarySeen[child][parent]; ok {
			return
		}
		unarySeen[child][parent] = struct{}{}
		unaryAdj[child] = append(unaryAdj[child], parent)
	}

	type rawBinaryRule struct {
		left   int
		right  int
		parent int
		cost   int32
	}
	var rawBinary []rawBinaryRule
	helpers := make(map[[2]int]int)
	nextSym := numOrig

	getOrCreateHelper := func(left, right int) int {
		key := [2]int{left, right}
		if id, ok := helpers[key]; ok {
			return id
		}
		id := nextSym
		nextSym++
		helpers[key] = id
		rawBinary = append(rawBinary, rawBinaryRule{
			left:   left,
			right:  right,
			parent: id,
			cost:   0,
		})
		return id
	}

	for _, pr := range parsedRules {
		lhsID := intern(pr.lhs)
		rhsIDs := make([]int, len(pr.rhs))
		for i, tok := range pr.rhs {
			rhsIDs[i] = intern(tok)
		}

		switch len(rhsIDs) {
		case 1:
			addUnary(rhsIDs[0], lhsID)
		case 2:
			rawBinary = append(rawBinary, rawBinaryRule{
				left:   rhsIDs[0],
				right:  rhsIDs[1],
				parent: lhsID,
				cost:   1,
			})
		default:
			right := rhsIDs[len(rhsIDs)-1]
			for idx := len(rhsIDs) - 2; idx >= 1; idx-- {
				right = getOrCreateHelper(rhsIDs[idx], right)
			}
			rawBinary = append(rawBinary, rawBinaryRule{
				left:   rhsIDs[0],
				right:  right,
				parent: lhsID,
				cost:   1,
			})
		}
	}

	type binKey struct {
		left   int
		right  int
		parent int
	}
	dedupBin := make(map[binKey]int32, len(rawBinary))
	for _, br := range rawBinary {
		k := binKey{left: br.left, right: br.right, parent: br.parent}
		if prev, ok := dedupBin[k]; !ok || br.cost < prev {
			dedupBin[k] = br.cost
		}
	}

	rulesByLeft := make([][]day19BinaryRule, nextSym)
	isRight := make([]bool, nextSym)
	for k, cost := range dedupBin {
		rulesByLeft[k.left] = append(rulesByLeft[k.left], day19BinaryRule{
			right:  k.right,
			parent: k.parent,
			cost:   cost,
		})
		isRight[k.right] = true
	}

	unaryFrom := make([][]day19UnaryEdge, numOrig)
	dist := make([]int32, numOrig)
	queue := make([]int, 0, numOrig)
	for b := 0; b < numOrig; b++ {
		if len(unaryAdj[b]) == 0 {
			continue
		}
		for i := range dist {
			dist[i] = -1
		}
		dist[b] = 0
		queue = queue[:0]
		queue = append(queue, b)
		for head := 0; head < len(queue); head++ {
			u := queue[head]
			nextCost := dist[u] + 1
			for _, p := range unaryAdj[u] {
				if dist[p] == -1 {
					dist[p] = nextCost
					queue = append(queue, p)
					unaryFrom[b] = append(unaryFrom[b], day19UnaryEdge{
						parent: p,
						cost:   nextCost,
					})
				}
			}
		}
	}

	return day19CFG{
		startID:     startID,
		numOrig:     numOrig,
		numSyms:     nextSym,
		target:      targetIDs,
		unaryFrom:   unaryFrom,
		rulesByLeft: rulesByLeft,
		isRight:     isRight,
	}, true
}

func solveDay19CYK(ctx context.Context, cfg day19CFG) (int, error) {
	const inf = int32(1 << 28)

	n := len(cfg.target)
	infTemplate := make([]int32, cfg.numSyms)
	for i := range infTemplate {
		infTemplate[i] = inf
	}

	dpDense := make([][][]int32, n)
	leftEntries := make([][][]day19CYKEntry, n)
	for i := 0; i < n; i++ {
		dpDense[i] = make([][]int32, n+1)
		leftEntries[i] = make([][]day19CYKEntry, n+1)
	}
	nonEmptyLeft := make([][]int, n)

	cur := make([]int32, cfg.numSyms)
	copy(cur, infTemplate)
	touched := make([]int, 0, cfg.numSyms)

	relax := func(sym int, cost int32) {
		if cur[sym] == inf {
			touched = append(touched, sym)
		}
		if cost < cur[sym] {
			cur[sym] = cost
		}
	}

	for spanLen := 1; spanLen <= n; spanLen++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		for i := 0; i+spanLen <= n; i++ {
			j := i + spanLen
			if spanLen == 1 {
				relax(cfg.target[i], 0)
			} else {
				for _, k := range nonEmptyLeft[i] {
					rightCosts := dpDense[k][j]
					if rightCosts == nil {
						continue
					}
					for _, le := range leftEntries[i][k] {
						for _, rule := range cfg.rulesByLeft[le.sym] {
							if rc := rightCosts[rule.right]; rc < inf {
								relax(rule.parent, le.cost+rc+rule.cost)
							}
						}
					}
				}
			}

			origLen := len(touched)
			for idx := 0; idx < origLen; idx++ {
				sym := touched[idx]
				if sym >= cfg.numOrig {
					continue
				}
				base := cur[sym]
				for _, ue := range cfg.unaryFrom[sym] {
					relax(ue.parent, base+ue.cost)
				}
			}

			if spanLen == n {
				ans := cur[cfg.startID]
				if ans >= inf {
					return 0, fmt.Errorf("y2015 day19: target molecule unreachable from e")
				}
				return int(ans), nil
			}

			needDense := false
			var entries []day19CYKEntry
			for _, sym := range touched {
				if cfg.isRight[sym] {
					needDense = true
				}
				if len(cfg.rulesByLeft[sym]) > 0 {
					entries = append(entries, day19CYKEntry{sym: sym, cost: cur[sym]})
				}
			}

			if needDense {
				row := make([]int32, cfg.numSyms)
				copy(row, infTemplate)
				for _, sym := range touched {
					row[sym] = cur[sym]
				}
				dpDense[i][j] = row
			}
			if len(entries) > 0 {
				leftEntries[i][j] = entries
				nonEmptyLeft[i] = append(nonEmptyLeft[i], j)
			}

			for _, sym := range touched {
				cur[sym] = inf
			}
			touched = touched[:0]
		}
	}

	return 0, fmt.Errorf("y2015 day19: target molecule unreachable from e")
}

func solveDay19ReverseBFS(ctx context.Context, parsed day19Input) (int, error) {
	rules := deduplicateDay19Rules(parsed.rules)
	nonShrinking := true
	for _, r := range rules {
		if len(r.to) < len(r.from) {
			nonShrinking = false
			break
		}
	}

	type state struct {
		mol   string
		steps int
	}
	visited := map[string]struct{}{parsed.molecule: {}}
	queue := []state{{mol: parsed.molecule, steps: 0}}
	maxLen := len(parsed.molecule)

	for head := 0; head < len(queue); head++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		cur := queue[head]
		if cur.mol == "e" {
			return cur.steps, nil
		}

		for _, r := range rules {
			for offset := 0; offset <= len(cur.mol)-len(r.to); {
				idx := strings.Index(cur.mol[offset:], r.to)
				if idx < 0 {
					break
				}
				pos := offset + idx
				next := cur.mol[:pos] + r.from + cur.mol[pos+len(r.to):]
				if (!nonShrinking || len(next) <= maxLen) && next != "" {
					if next == "e" {
						return cur.steps + 1, nil
					}
					if _, seen := visited[next]; !seen {
						visited[next] = struct{}{}
						queue = append(queue, state{mol: next, steps: cur.steps + 1})
					}
				}
				offset = pos + 1
			}
		}
	}

	return 0, fmt.Errorf("y2015 day19: target molecule unreachable from e")
}

func solveDay19Part2(ctx context.Context, input string) (string, error) {
	parsed, err := parseDay19Input(ctx, input)
	if err != nil {
		return "", err
	}

	if parsed.molecule == "e" {
		return "0", nil
	}

	if cfg, ok := tryBuildDay19CFG(parsed); ok {
		steps, err := solveDay19CYK(ctx, cfg)
		if err != nil {
			return "", err
		}
		return strconv.Itoa(steps), nil
	}

	steps, err := solveDay19ReverseBFS(ctx, parsed)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(steps), nil
}
