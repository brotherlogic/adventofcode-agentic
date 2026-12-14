package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 19, 1, solveDay19Part1)
	registry.Register(2023, 19, 2, solveDay19Part2)
}

type day19Rule struct {
	hasCond bool
	cat     int
	op      byte
	val     int64
	target  string
}

type day19Workflow struct {
	rules []day19Rule
}

type day19Part [4]int64

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	workflows, parts, err := parseDay19Input(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for i, part := range parts {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		accepted, err := evaluateDay19Part(workflows, part)
		if err != nil {
			return "", err
		}
		if accepted {
			total += part[0] + part[1] + part[2] + part[3]
		}
	}

	return strconv.FormatInt(total, 10), nil
}

func parseDay19Input(ctx context.Context, input string) (map[string]day19Workflow, []day19Part, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	workflows := make(map[string]day19Workflow)
	var parts []day19Part

	// States: 0 = leading blanks, 1 = reading workflows, 2 = separator blanks, 3 = reading parts, 4 = trailing blanks.
	state := 0
	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			switch state {
			case 1:
				state = 2
			case 3:
				state = 4
			}
			continue
		}

		switch state {
		case 0:
			if strings.HasPrefix(line, "{") {
				return nil, nil, fmt.Errorf("y2023 day19: missing workflows section")
			}
			state = 1
			fallthrough
		case 1:
			if strings.HasPrefix(line, "{") {
				return nil, nil, fmt.Errorf("y2023 day19: missing blank-line separator before parts")
			}
			name, wf, err := parseDay19WorkflowLine(line)
			if err != nil {
				return nil, nil, err
			}
			if _, exists := workflows[name]; exists {
				return nil, nil, fmt.Errorf("y2023 day19: duplicate workflow %q", name)
			}
			workflows[name] = wf
		case 2:
			state = 3
			fallthrough
		case 3:
			part, err := parseDay19PartLine(line)
			if err != nil {
				return nil, nil, err
			}
			parts = append(parts, part)
		case 4:
			return nil, nil, fmt.Errorf("y2023 day19: unexpected blank line inside parts section")
		}
	}

	if len(workflows) == 0 {
		return nil, nil, fmt.Errorf("y2023 day19: empty workflows section")
	}
	if len(parts) == 0 {
		return nil, nil, fmt.Errorf("y2023 day19: missing parts section")
	}
	if err := validateDay19Workflows(workflows); err != nil {
		return nil, nil, err
	}

	return workflows, parts, nil
}

func parseDay19Workflows(ctx context.Context, input string) (map[string]day19Workflow, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	workflows := make(map[string]day19Workflow)
	inWorkflows := false

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			if inWorkflows {
				break
			}
			continue
		}

		if !inWorkflows {
			if strings.HasPrefix(line, "{") {
				return nil, fmt.Errorf("y2023 day19: missing workflows section")
			}
			inWorkflows = true
		}

		if strings.HasPrefix(line, "{") {
			return nil, fmt.Errorf("y2023 day19: missing blank-line separator before parts")
		}

		name, wf, err := parseDay19WorkflowLine(line)
		if err != nil {
			return nil, err
		}
		if _, exists := workflows[name]; exists {
			return nil, fmt.Errorf("y2023 day19: duplicate workflow %q", name)
		}
		workflows[name] = wf
	}

	if len(workflows) == 0 {
		return nil, fmt.Errorf("y2023 day19: empty workflows section")
	}
	if err := validateDay19Workflows(workflows); err != nil {
		return nil, err
	}

	return workflows, nil
}

func validateDay19Workflows(workflows map[string]day19Workflow) error {
	if _, ok := workflows["in"]; !ok {
		return fmt.Errorf("y2023 day19: missing %q workflow", "in")
	}

	for name, wf := range workflows {
		for _, r := range wf.rules {
			if r.target != "A" && r.target != "R" {
				if _, ok := workflows[r.target]; !ok {
					return fmt.Errorf("y2023 day19: workflow %q references unknown target %q", name, r.target)
				}
			}
		}
	}

	return nil
}

func parseDay19WorkflowLine(line string) (string, day19Workflow, error) {
	openIdx := strings.IndexByte(line, '{')
	if openIdx <= 0 || !strings.HasSuffix(line, "}") {
		return "", day19Workflow{}, fmt.Errorf("y2023 day19: invalid workflow line %q", line)
	}

	name := strings.TrimSpace(line[:openIdx])
	if name == "" || name == "A" || name == "R" || strings.ContainsAny(name, " \t{}") {
		return "", day19Workflow{}, fmt.Errorf("y2023 day19: invalid workflow name %q", name)
	}

	body := line[openIdx+1 : len(line)-1]
	if body == "" {
		return "", day19Workflow{}, fmt.Errorf("y2023 day19: workflow %q has no rules", name)
	}

	rawRules := strings.Split(body, ",")
	rules := make([]day19Rule, 0, len(rawRules))
	for _, rawRule := range rawRules {
		rule, err := parseDay19Rule(rawRule)
		if err != nil {
			return "", day19Workflow{}, fmt.Errorf("y2023 day19: workflow %q: %w", name, err)
		}
		rules = append(rules, rule)
	}

	return name, day19Workflow{rules: rules}, nil
}

func parseDay19Rule(raw string) (day19Rule, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return day19Rule{}, fmt.Errorf("empty rule")
	}

	cond, target, hasCond := strings.Cut(s, ":")
	if !hasCond {
		if strings.ContainsAny(s, "<> \t") {
			return day19Rule{}, fmt.Errorf("invalid unconditional rule %q", raw)
		}
		return day19Rule{target: s}, nil
	}

	target = strings.TrimSpace(target)
	if target == "" || strings.ContainsAny(target, " \t:<>") {
		return day19Rule{}, fmt.Errorf("invalid rule target %q", target)
	}

	if len(cond) < 3 {
		return day19Rule{}, fmt.Errorf("invalid rule condition %q", cond)
	}

	cat, ok := day19CategoryIndex(cond[0])
	if !ok {
		return day19Rule{}, fmt.Errorf("unknown category %q in rule %q", cond[0], raw)
	}

	op := cond[1]
	if op != '<' && op != '>' {
		return day19Rule{}, fmt.Errorf("invalid operator %q in rule %q", op, raw)
	}

	val, err := strconv.ParseInt(cond[2:], 10, 64)
	if err != nil {
		return day19Rule{}, fmt.Errorf("invalid threshold in rule %q: %w", raw, err)
	}

	return day19Rule{
		hasCond: true,
		cat:     cat,
		op:      op,
		val:     val,
		target:  target,
	}, nil
}

func parseDay19PartLine(line string) (day19Part, error) {
	var part day19Part
	if len(line) < 2 || line[0] != '{' || line[len(line)-1] != '}' {
		return part, fmt.Errorf("y2023 day19: invalid part line %q", line)
	}

	fields := strings.Split(line[1:len(line)-1], ",")
	if len(fields) != 4 {
		return part, fmt.Errorf("y2023 day19: part %q must have 4 ratings", line)
	}

	var seen uint8
	for _, field := range fields {
		k, v, ok := strings.Cut(strings.TrimSpace(field), "=")
		if !ok || len(k) != 1 {
			return day19Part{}, fmt.Errorf("y2023 day19: invalid rating %q in part %q", field, line)
		}
		idx, validCat := day19CategoryIndex(k[0])
		if !validCat {
			return day19Part{}, fmt.Errorf("y2023 day19: unknown category %q in part %q", k, line)
		}
		bit := uint8(1) << idx
		if seen&bit != 0 {
			return day19Part{}, fmt.Errorf("y2023 day19: duplicate category %q in part %q", k, line)
		}
		seen |= bit

		val, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil {
			return day19Part{}, fmt.Errorf("y2023 day19: invalid value for %q in part %q: %w", k, line, err)
		}
		part[idx] = val
	}

	if seen != 0x0f {
		return day19Part{}, fmt.Errorf("y2023 day19: part %q missing categories", line)
	}

	return part, nil
}

func day19CategoryIndex(c byte) (int, bool) {
	switch c {
	case 'x':
		return 0, true
	case 'm':
		return 1, true
	case 'a':
		return 2, true
	case 's':
		return 3, true
	default:
		return 0, false
	}
}

func evaluateDay19Part(workflows map[string]day19Workflow, part day19Part) (bool, error) {
	curr := "in"
	limit := len(workflows)

	for steps := 0; ; steps++ {
		if curr == "A" {
			return true, nil
		}
		if curr == "R" {
			return false, nil
		}
		if steps >= limit {
			return false, fmt.Errorf("y2023 day19: workflow cycle detected at %q", curr)
		}

		wf, ok := workflows[curr]
		if !ok {
			return false, fmt.Errorf("y2023 day19: unknown workflow %q", curr)
		}

		matched := false
		for _, r := range wf.rules {
			if !r.hasCond || (r.op == '<' && part[r.cat] < r.val) || (r.op == '>' && part[r.cat] > r.val) {
				curr = r.target
				matched = true
				break
			}
		}
		if !matched {
			return false, fmt.Errorf("y2023 day19: no matching rule in workflow %q", curr)
		}
	}
}

type day19Interval struct {
	lo, hi int64
}

type day19Range [4]day19Interval

func solveDay19Part2(ctx context.Context, input string) (string, error) {
	workflows, err := parseDay19Workflows(ctx, input)
	if err != nil {
		return "", err
	}

	initial := day19Range{
		{lo: 1, hi: 4000},
		{lo: 1, hi: 4000},
		{lo: 1, hi: 4000},
		{lo: 1, hi: 4000},
	}
	visiting := make(map[string]bool, len(workflows))
	steps := 0

	total, err := countDay19Accepted(ctx, workflows, "in", initial, visiting, &steps)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(total, 10), nil
}

func day19RangeVolume(r day19Range) int64 {
	vol := int64(1)
	for _, iv := range r {
		if iv.lo > iv.hi {
			return 0
		}
		vol *= iv.hi - iv.lo + 1
	}
	return vol
}

func countDay19Accepted(
	ctx context.Context,
	workflows map[string]day19Workflow,
	name string,
	cur day19Range,
	visiting map[string]bool,
	steps *int,
) (int64, error) {
	if *steps&255 == 0 {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
	}
	*steps++

	if name == "A" {
		return day19RangeVolume(cur), nil
	}
	if name == "R" {
		return 0, nil
	}
	if visiting[name] {
		return 0, fmt.Errorf("y2023 day19: workflow cycle detected at %q", name)
	}

	wf, ok := workflows[name]
	if !ok {
		return 0, fmt.Errorf("y2023 day19: unknown workflow %q", name)
	}

	visiting[name] = true
	defer delete(visiting, name)

	var total int64
	remaining := true

	for _, r := range wf.rules {
		if !r.hasCond {
			n, err := countDay19Accepted(ctx, workflows, r.target, cur, visiting, steps)
			if err != nil {
				return 0, err
			}
			total += n
			remaining = false
			break
		}

		if r.op == '<' {
			if cur[r.cat].lo < r.val {
				match := cur
				if r.val-1 < match[r.cat].hi {
					match[r.cat].hi = r.val - 1
				}
				n, err := countDay19Accepted(ctx, workflows, r.target, match, visiting, steps)
				if err != nil {
					return 0, err
				}
				total += n
			}
			if r.val > cur[r.cat].lo {
				cur[r.cat].lo = r.val
			}
			if cur[r.cat].lo > cur[r.cat].hi {
				remaining = false
				break
			}
			continue
		}

		if cur[r.cat].hi > r.val {
			match := cur
			if r.val+1 > match[r.cat].lo {
				match[r.cat].lo = r.val + 1
			}
			n, err := countDay19Accepted(ctx, workflows, r.target, match, visiting, steps)
			if err != nil {
				return 0, err
			}
			total += n
		}
		if r.val < cur[r.cat].hi {
			cur[r.cat].hi = r.val
		}
		if cur[r.cat].lo > cur[r.cat].hi {
			remaining = false
			break
		}
	}

	if remaining {
		return 0, fmt.Errorf("y2023 day19: no matching rule in workflow %q", name)
	}

	return total, nil
}
