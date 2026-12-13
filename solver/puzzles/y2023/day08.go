package y2023

import (
	"context"
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 8, 1, solveDay08Part1)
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
