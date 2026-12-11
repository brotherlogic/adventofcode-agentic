package y2020

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 19, 1, solveDay19Part1)
	registry.Register(2020, 19, 2, solveDay19Part2)
}

type day19Rule struct {
	literal string
	alts    [][]int
}

type day19Grammar struct {
	rules   []day19Rule
	rule0   int
	idToIdx map[int]int
}

type day19RawRule struct {
	id      int
	literal string
	alts    [][]int
}

func parseDay19Input(input string) (day19Grammar, []string, error) {
	lines := strings.Split(input, "\n")
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}

	var rawRules []day19RawRule
	seenIDs := make(map[int]struct{})
	for i < len(lines) {
		line := strings.TrimSpace(lines[i])
		i++
		if line == "" {
			break
		}

		idPart, bodyPart, ok := strings.Cut(line, ":")
		if !ok {
			return day19Grammar{}, nil, fmt.Errorf("y2020 day19: invalid rule line %q", line)
		}

		idStr := strings.TrimSpace(idPart)
		ruleID, err := strconv.Atoi(idStr)
		if err != nil || ruleID < 0 {
			return day19Grammar{}, nil, fmt.Errorf("y2020 day19: invalid rule id %q", idStr)
		}
		if _, dup := seenIDs[ruleID]; dup {
			return day19Grammar{}, nil, fmt.Errorf("y2020 day19: duplicate rule id %d", ruleID)
		}
		seenIDs[ruleID] = struct{}{}

		body := strings.TrimSpace(bodyPart)
		if body == "" {
			return day19Grammar{}, nil, fmt.Errorf("y2020 day19: empty body for rule %d", ruleID)
		}

		if strings.HasPrefix(body, "\"") || strings.HasSuffix(body, "\"") {
			if len(body) < 3 || body[0] != '"' || body[len(body)-1] != '"' || strings.Contains(body[1:len(body)-1], "\"") {
				return day19Grammar{}, nil, fmt.Errorf("y2020 day19: malformed literal rule %d: %q", ruleID, body)
			}
			rawRules = append(rawRules, day19RawRule{
				id:      ruleID,
				literal: body[1 : len(body)-1],
			})
			continue
		}

		altParts := strings.Split(body, "|")
		alts := make([][]int, 0, len(altParts))
		for _, altPart := range altParts {
			fields := strings.Fields(altPart)
			if len(fields) == 0 {
				return day19Grammar{}, nil, fmt.Errorf("y2020 day19: empty alternative in rule %d", ruleID)
			}
			seq := make([]int, 0, len(fields))
			for _, f := range fields {
				subID, err := strconv.Atoi(f)
				if err != nil || subID < 0 {
					return day19Grammar{}, nil, fmt.Errorf("y2020 day19: invalid subrule id %q in rule %d", f, ruleID)
				}
				seq = append(seq, subID)
			}
			alts = append(alts, seq)
		}
		rawRules = append(rawRules, day19RawRule{
			id:   ruleID,
			alts: alts,
		})
	}

	if len(rawRules) == 0 {
		return day19Grammar{}, nil, fmt.Errorf("y2020 day19: no rules found")
	}

	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}

	var messages []string
	for i < len(lines) {
		line := strings.TrimSpace(lines[i])
		i++
		if line == "" {
			continue
		}
		messages = append(messages, line)
	}
	if len(messages) == 0 {
		return day19Grammar{}, nil, fmt.Errorf("y2020 day19: no messages found")
	}

	idToIdx := make(map[int]int, len(rawRules))
	for idx, r := range rawRules {
		idToIdx[r.id] = idx
	}

	rule0, hasRule0 := idToIdx[0]
	if !hasRule0 {
		return day19Grammar{}, nil, fmt.Errorf("y2020 day19: missing rule 0")
	}

	rules := make([]day19Rule, len(rawRules))
	for idx, r := range rawRules {
		if r.literal != "" {
			rules[idx] = day19Rule{literal: r.literal}
			continue
		}
		alts := make([][]int, len(r.alts))
		for aIdx, seq := range r.alts {
			mapped := make([]int, len(seq))
			for sIdx, subID := range seq {
				subIdx, ok := idToIdx[subID]
				if !ok {
					return day19Grammar{}, nil, fmt.Errorf("y2020 day19: rule %d references undefined rule %d", r.id, subID)
				}
				mapped[sIdx] = subIdx
			}
			alts[aIdx] = mapped
		}
		rules[idx] = day19Rule{alts: alts}
	}

	return day19Grammar{rules: rules, rule0: rule0, idToIdx: idToIdx}, messages, nil
}

// checkDay19Acyclic verifies via 3-color DFS that the rule graph has no cycles,
// optionally allowing direct self-recursion on allowSelfA and allowSelfB.
func checkDay19Acyclic(rules []day19Rule, rule0, allowSelfA, allowSelfB int) error {
	state := make([]uint8, len(rules))
	var visit func(idx int) error
	visit = func(idx int) error {
		switch state[idx] {
		case 1:
			return fmt.Errorf("y2020 day19: cyclic rule reference detected")
		case 2:
			return nil
		}
		state[idx] = 1
		for _, seq := range rules[idx].alts {
			for _, subIdx := range seq {
				if subIdx == idx && (idx == allowSelfA || idx == allowSelfB) {
					continue
				}
				if err := visit(subIdx); err != nil {
					return err
				}
			}
		}
		state[idx] = 2
		return nil
	}

	if err := visit(rule0); err != nil {
		return err
	}
	for idx := range rules {
		if state[idx] == 0 {
			if err := visit(idx); err != nil {
				return err
			}
		}
	}
	return nil
}

type day19Matcher struct {
	rules    []day19Rule
	msg      string
	stride   int
	memo     [][]int
	computed []bool
}

func (m *day19Matcher) match(ruleIdx, pos int) []int {
	if pos > len(m.msg) {
		return nil
	}
	slot := ruleIdx*m.stride + pos
	if m.computed[slot] {
		return m.memo[slot]
	}
	m.computed[slot] = true

	r := m.rules[ruleIdx]
	if r.literal != "" {
		if strings.HasPrefix(m.msg[pos:], r.literal) {
			res := []int{pos + len(r.literal)}
			m.memo[slot] = res
			return res
		}
		return nil
	}

	var outSeen []bool
	var res []int

	for _, seq := range r.alts {
		cur := []int{pos}
		for _, subIdx := range seq {
			if len(cur) == 0 {
				break
			}
			var next []int
			var stepSeen []bool
			for _, p := range cur {
				ends := m.match(subIdx, p)
				if len(ends) == 0 {
					continue
				}
				if stepSeen == nil {
					stepSeen = make([]bool, m.stride)
				}
				for _, e := range ends {
					if !stepSeen[e] {
						stepSeen[e] = true
						next = append(next, e)
					}
				}
			}
			cur = next
		}
		if len(cur) == 0 {
			continue
		}
		if outSeen == nil {
			outSeen = make([]bool, m.stride)
		}
		for _, e := range cur {
			if !outSeen[e] {
				outSeen[e] = true
				res = append(res, e)
			}
		}
	}

	m.memo[slot] = res
	return res
}

func (g day19Grammar) matches(msg string) bool {
	stride := len(msg) + 1
	m := day19Matcher{
		rules:    g.rules,
		msg:      msg,
		stride:   stride,
		memo:     make([][]int, len(g.rules)*stride),
		computed: make([]bool, len(g.rules)*stride),
	}
	return slices.Contains(m.match(g.rule0, 0), len(msg))
}

func countDay19Matches(ctx context.Context, grammar day19Grammar, messages []string) (string, error) {
	count := 0
	for i, msg := range messages {
		if i&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if grammar.matches(msg) {
			count++
		}
	}

	return strconv.Itoa(count), nil
}

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grammar, messages, err := parseDay19Input(input)
	if err != nil {
		return "", err
	}

	if err := checkDay19Acyclic(grammar.rules, grammar.rule0, -1, -1); err != nil {
		return "", err
	}

	return countDay19Matches(ctx, grammar, messages)
}

func solveDay19Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grammar, messages, err := parseDay19Input(input)
	if err != nil {
		return "", err
	}

	idx8, ok8 := grammar.idToIdx[8]
	idx11, ok11 := grammar.idToIdx[11]
	idx42, ok42 := grammar.idToIdx[42]
	idx31, ok31 := grammar.idToIdx[31]
	if !ok8 || !ok11 || !ok42 || !ok31 {
		return "", fmt.Errorf("y2020 day19: part 2 requires rules 8, 11, 42, and 31")
	}

	grammar.rules[idx8] = day19Rule{alts: [][]int{{idx42}, {idx42, idx8}}}
	grammar.rules[idx11] = day19Rule{alts: [][]int{{idx42, idx31}, {idx42, idx11, idx31}}}

	if err := checkDay19Acyclic(grammar.rules, grammar.rule0, idx8, idx11); err != nil {
		return "", err
	}

	return countDay19Matches(ctx, grammar, messages)
}
