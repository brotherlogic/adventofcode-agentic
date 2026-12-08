package y2017

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 7, 1, solveDay07Part1)
	registry.Register(2017, 7, 2, solveDay07Part2)
}

type programNode struct {
	name     string
	weight   int
	children []string
}

func parseProgramLine(lineNum int, line string) (programNode, error) {
	left, right, hasArrow := strings.Cut(line, "->")
	fields := strings.Fields(left)
	if len(fields) != 2 {
		return programNode{}, fmt.Errorf("y2017 day07: line %d: malformed program header %q", lineNum, left)
	}

	name := fields[0]
	weightToken := fields[1]
	if len(weightToken) < 3 || weightToken[0] != '(' || weightToken[len(weightToken)-1] != ')' {
		return programNode{}, fmt.Errorf("y2017 day07: line %d: malformed weight %q", lineNum, weightToken)
	}
	weight, err := strconv.Atoi(weightToken[1 : len(weightToken)-1])
	if err != nil {
		return programNode{}, fmt.Errorf("y2017 day07: line %d: invalid weight %q: %w", lineNum, weightToken, err)
	}
	if weight < 0 {
		return programNode{}, fmt.Errorf("y2017 day07: line %d: negative weight %d", lineNum, weight)
	}

	var children []string
	if hasArrow {
		if strings.Contains(right, "->") {
			return programNode{}, fmt.Errorf("y2017 day07: line %d: unexpected extra arrow", lineNum)
		}
		trimmedRight := strings.TrimSpace(right)
		if trimmedRight == "" {
			return programNode{}, fmt.Errorf("y2017 day07: line %d: trailing arrow without children", lineNum)
		}
		parts := strings.Split(trimmedRight, ",")
		children = make([]string, 0, len(parts))
		for _, part := range parts {
			child := strings.TrimSpace(part)
			if child == "" || len(strings.Fields(child)) != 1 {
				return programNode{}, fmt.Errorf("y2017 day07: line %d: malformed child entry %q", lineNum, part)
			}
			children = append(children, child)
		}
	}

	return programNode{
		name:     name,
		weight:   weight,
		children: children,
	}, nil
}

func parseProgramTower(ctx context.Context, input string) (map[string]programNode, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	nodes := make(map[string]programNode)
	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		node, err := parseProgramLine(i+1, line)
		if err != nil {
			return nil, err
		}
		if _, exists := nodes[node.name]; exists {
			return nil, fmt.Errorf("y2017 day07: line %d: duplicate program %q", i+1, node.name)
		}
		nodes[node.name] = node
	}

	if len(nodes) == 0 {
		return nil, fmt.Errorf("y2017 day07: empty input")
	}

	return nodes, nil
}

func findBottomProgram(ctx context.Context, nodes map[string]programNode) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	hasParent := make(map[string]bool, len(nodes))
	step := 0
	for _, node := range nodes {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		step++

		for _, child := range node.children {
			if _, exists := nodes[child]; !exists {
				return "", fmt.Errorf("y2017 day07: program %q references undefined child %q", node.name, child)
			}
			if child == node.name {
				return "", fmt.Errorf("y2017 day07: program %q references itself", node.name)
			}
			if hasParent[child] {
				return "", fmt.Errorf("y2017 day07: program %q has multiple parents", child)
			}
			hasParent[child] = true
		}
	}

	var roots []string
	for name := range nodes {
		if !hasParent[name] {
			roots = append(roots, name)
		}
	}

	if len(roots) == 0 {
		return "", fmt.Errorf("y2017 day07: no bottom program found")
	}
	if len(roots) > 1 {
		slices.Sort(roots)
		return "", fmt.Errorf("y2017 day07: multiple bottom programs found: %s", strings.Join(roots, ", "))
	}

	return roots[0], nil
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	nodes, err := parseProgramTower(ctx, input)
	if err != nil {
		return "", err
	}
	return findBottomProgram(ctx, nodes)
}

// computeTowerMetrics computes total subtree weights and balance status for all nodes
// reachable from root using a 3-color DFS, optionally overriding one node's weight.
func computeTowerMetrics(
	ctx context.Context,
	nodes map[string]programNode,
	root string,
	overrideName string,
	overrideWeight int,
) (map[string]int, map[string]bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	totalWeight := make(map[string]int, len(nodes))
	subtreeBalanced := make(map[string]bool, len(nodes))
	state := make(map[string]uint8, len(nodes)) // 0: unvisited, 1: visiting, 2: visited
	steps := 0

	var dfs func(name string) error
	dfs = func(name string) error {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		steps++

		switch state[name] {
		case 1:
			return fmt.Errorf("y2017 day07: cycle detected at program %q", name)
		case 2:
			return nil
		}

		node, ok := nodes[name]
		if !ok {
			return fmt.Errorf("y2017 day07: undefined program %q", name)
		}

		state[name] = 1
		w := node.weight
		if overrideName != "" && name == overrideName {
			w = overrideWeight
		}

		total := w
		balanced := true
		var expectedChildWeight int
		for idx, child := range node.children {
			if err := dfs(child); err != nil {
				return err
			}
			cw := totalWeight[child]
			total += cw
			if !subtreeBalanced[child] {
				balanced = false
			}
			if idx == 0 {
				expectedChildWeight = cw
			} else if cw != expectedChildWeight {
				balanced = false
			}
		}

		totalWeight[name] = total
		subtreeBalanced[name] = balanced
		state[name] = 2
		return nil
	}

	if err := dfs(root); err != nil {
		return nil, nil, err
	}

	if len(totalWeight) != len(nodes) {
		return nil, nil, fmt.Errorf("y2017 day07: unreachable programs detected (%d visited of %d)", len(totalWeight), len(nodes))
	}

	return totalWeight, subtreeBalanced, nil
}

// findCorrectedWeight locates the single program with an incorrect weight and returns
// the corrected weight needed to balance the entire tower.
func findCorrectedWeight(ctx context.Context, nodes map[string]programNode, root string) (int, error) {
	totalWeight, subtreeBalanced, err := computeTowerMetrics(ctx, nodes, root, "", 0)
	if err != nil {
		return 0, err
	}

	cur := root
	hasDelta := false
	delta := 0
	var targetName string
	var newWeight int

	for {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		children := nodes[cur].children
		byWeight := make(map[int][]string, len(children))
		weights := make([]int, 0, 2)
		for _, child := range children {
			cw := totalWeight[child]
			if _, seen := byWeight[cw]; !seen {
				weights = append(weights, cw)
			}
			byWeight[cw] = append(byWeight[cw], child)
		}

		if len(byWeight) <= 1 {
			var unbalanced []string
			for _, child := range children {
				if !subtreeBalanced[child] {
					unbalanced = append(unbalanced, child)
				}
			}
			if len(unbalanced) == 1 && len(children) == 1 {
				cur = unbalanced[0]
				continue
			}
			if len(unbalanced) > 0 {
				return 0, fmt.Errorf("y2017 day07: cannot resolve imbalance inside balanced disc %q", cur)
			}
			if !hasDelta {
				return 0, fmt.Errorf("y2017 day07: tower is already balanced")
			}
			targetName = cur
			newWeight = nodes[cur].weight + delta
			break
		}

		if len(byWeight) != 2 {
			return 0, fmt.Errorf("y2017 day07: program %q has %d distinct child weights", cur, len(byWeight))
		}

		w1, w2 := weights[0], weights[1]
		g1, g2 := byWeight[w1], byWeight[w2]
		if len(g1) > len(g2) {
			w1, w2 = w2, w1
			g1, g2 = g2, g1
		}

		if len(g1) == 1 && len(g2) > 1 {
			neededDelta := w2 - w1
			if hasDelta && neededDelta != delta {
				return 0, fmt.Errorf("y2017 day07: inconsistent weight delta at %q (%d != %d)", cur, neededDelta, delta)
			}
			cur = g1[0]
			hasDelta = true
			delta = neededDelta
			continue
		}

		if len(g1) == 1 && len(g2) == 1 {
			c1, c2 := g1[0], g2[0]
			if hasDelta {
				if w1+delta == w2 {
					cur = c1
				} else if w2+delta == w1 {
					cur = c2
				} else {
					return 0, fmt.Errorf("y2017 day07: neither child of %q matches expected delta %d", cur, delta)
				}
				continue
			}
			if !subtreeBalanced[c1] && subtreeBalanced[c2] {
				cur = c1
				hasDelta = true
				delta = w2 - w1
			} else if subtreeBalanced[c1] && !subtreeBalanced[c2] {
				cur = c2
				hasDelta = true
				delta = w1 - w2
			} else {
				return 0, fmt.Errorf("y2017 day07: ambiguous 2-child imbalance at %q", cur)
			}
			continue
		}

		return 0, fmt.Errorf("y2017 day07: multiple mismatched subtowers at %q", cur)
	}

	if newWeight < 0 {
		return 0, fmt.Errorf("y2017 day07: corrected weight for %q would be negative (%d)", targetName, newWeight)
	}

	_, verifiedBalanced, err := computeTowerMetrics(ctx, nodes, root, targetName, newWeight)
	if err != nil {
		return 0, err
	}
	if !verifiedBalanced[root] {
		return 0, fmt.Errorf("y2017 day07: adjusting %q to %d did not balance tower", targetName, newWeight)
	}

	return newWeight, nil
}

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	nodes, err := parseProgramTower(ctx, input)
	if err != nil {
		return "", err
	}
	root, err := findBottomProgram(ctx, nodes)
	if err != nil {
		return "", err
	}
	weight, err := findCorrectedWeight(ctx, nodes, root)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(weight), nil
}
