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
