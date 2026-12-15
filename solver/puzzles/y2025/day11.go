package y2025

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 11, 1, solveDay11Part1)
	registry.Register(2025, 11, 2, solveDay11Part2)
}

func parseDay11Graph(ctx context.Context, input string) (map[string][]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	graph := make(map[string][]string, len(lines))
	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		left, right, ok := strings.Cut(trimmed, ":")
		if !ok {
			return nil, fmt.Errorf("y2025 day11: line %d: expected \"device: outputs\" format, got %q", i+1, trimmed)
		}

		name := strings.TrimSpace(left)
		if name == "" || strings.ContainsAny(name, " \t") {
			return nil, fmt.Errorf("y2025 day11: line %d: invalid device name %q", i+1, left)
		}

		if _, exists := graph[name]; exists {
			return nil, fmt.Errorf("y2025 day11: line %d: duplicate device %q", i+1, name)
		}

		graph[name] = strings.Fields(right)
	}

	if len(graph) == 0 {
		return nil, fmt.Errorf("y2025 day11: empty input")
	}

	return graph, nil
}

func countDay11Paths(ctx context.Context, graph map[string][]string, start, target string) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if start == target {
		return big.NewInt(1), nil
	}

	forward := map[string]bool{start: true}
	rev := make(map[string][]string)
	queue := []string{start}

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		u := queue[head]
		if u == target {
			continue
		}

		for _, v := range graph[u] {
			rev[v] = append(rev[v], u)
			if !forward[v] {
				forward[v] = true
				queue = append(queue, v)
			}
		}
	}

	if !forward[target] {
		return big.NewInt(0), nil
	}

	relevant := map[string]bool{target: true}
	backQueue := []string{target}
	for head := 0; head < len(backQueue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		v := backQueue[head]
		for _, u := range rev[v] {
			if !relevant[u] {
				relevant[u] = true
				backQueue = append(backQueue, u)
			}
		}
	}

	inDegree := make(map[string]int, len(relevant))
	for u := range relevant {
		if _, ok := inDegree[u]; !ok {
			inDegree[u] = 0
		}
		if u == target {
			continue
		}
		for _, v := range graph[u] {
			if relevant[v] {
				inDegree[v]++
			}
		}
	}

	topoQueue := make([]string, 0, len(relevant))
	for u, deg := range inDegree {
		if deg == 0 {
			topoQueue = append(topoQueue, u)
		}
	}

	ways := make(map[string]*big.Int, len(relevant))
	ways[start] = big.NewInt(1)
	processed := 0

	for head := 0; head < len(topoQueue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		u := topoQueue[head]
		processed++
		if u == target {
			continue
		}

		wu := ways[u]
		for _, v := range graph[u] {
			if !relevant[v] {
				continue
			}
			if wu != nil {
				if ways[v] == nil {
					ways[v] = new(big.Int)
				}
				ways[v].Add(ways[v], wu)
			}
			inDegree[v]--
			if inDegree[v] == 0 {
				topoQueue = append(topoQueue, v)
			}
		}
	}

	if processed != len(relevant) {
		return nil, fmt.Errorf("y2025 day11: cycle detected on path from %q to %q", start, target)
	}

	if ways[target] == nil {
		return big.NewInt(0), nil
	}

	return ways[target], nil
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	graph, err := parseDay11Graph(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := countDay11Paths(ctx, graph, "you", "out")
	if err != nil {
		return "", err
	}

	return count.String(), nil
}

type day11State struct {
	node string
	mask uint8
}

func countDay11PathsWithRequired(ctx context.Context, graph map[string][]string, start, target, reqA, reqB string) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	nodeMask := func(node string) uint8 {
		var m uint8
		if node == reqA {
			m |= 1
		}
		if node == reqB {
			m |= 2
		}
		return m
	}

	targetMask := nodeMask(reqA) | nodeMask(reqB)
	startState := day11State{node: start, mask: nodeMask(start)}
	targetState := day11State{node: target, mask: targetMask}

	if start == target {
		if startState == targetState {
			return big.NewInt(1), nil
		}
		return big.NewInt(0), nil
	}

	forward := map[day11State]bool{startState: true}
	rev := make(map[day11State][]day11State)
	queue := []day11State{startState}

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		s := queue[head]
		if s.node == target {
			continue
		}

		for _, v := range graph[s.node] {
			next := day11State{node: v, mask: s.mask | nodeMask(v)}
			rev[next] = append(rev[next], s)
			if !forward[next] {
				forward[next] = true
				queue = append(queue, next)
			}
		}
	}

	if !forward[targetState] {
		return big.NewInt(0), nil
	}

	relevant := map[day11State]bool{targetState: true}
	backQueue := []day11State{targetState}
	for head := 0; head < len(backQueue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		next := backQueue[head]
		for _, prev := range rev[next] {
			if !relevant[prev] {
				relevant[prev] = true
				backQueue = append(backQueue, prev)
			}
		}
	}

	inDegree := make(map[day11State]int, len(relevant))
	for s := range relevant {
		if _, ok := inDegree[s]; !ok {
			inDegree[s] = 0
		}
		if s.node == target {
			continue
		}
		for _, v := range graph[s.node] {
			next := day11State{node: v, mask: s.mask | nodeMask(v)}
			if relevant[next] {
				inDegree[next]++
			}
		}
	}

	topoQueue := make([]day11State, 0, len(relevant))
	for s, deg := range inDegree {
		if deg == 0 {
			topoQueue = append(topoQueue, s)
		}
	}

	ways := make(map[day11State]*big.Int, len(relevant))
	ways[startState] = big.NewInt(1)
	processed := 0

	for head := 0; head < len(topoQueue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		s := topoQueue[head]
		processed++
		if s.node == target {
			continue
		}

		ws := ways[s]
		for _, v := range graph[s.node] {
			next := day11State{node: v, mask: s.mask | nodeMask(v)}
			if !relevant[next] {
				continue
			}
			if ws != nil {
				if ways[next] == nil {
					ways[next] = new(big.Int)
				}
				ways[next].Add(ways[next], ws)
			}
			inDegree[next]--
			if inDegree[next] == 0 {
				topoQueue = append(topoQueue, next)
			}
		}
	}

	if processed != len(relevant) {
		return nil, fmt.Errorf("y2025 day11: cycle detected on path from %q to %q visiting %q and %q", start, target, reqA, reqB)
	}

	if ways[targetState] == nil {
		return big.NewInt(0), nil
	}

	return ways[targetState], nil
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	graph, err := parseDay11Graph(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := countDay11PathsWithRequired(ctx, graph, "svr", "out", "dac", "fft")
	if err != nil {
		return "", err
	}

	return count.String(), nil
}
