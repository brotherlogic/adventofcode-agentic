package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 12, 1, solveDay12Part1)
	registry.Register(2017, 12, 2, solveDay12Part2)
}

func parseNonNegativeInt(s string) (int, error) {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if v < 0 {
		return 0, fmt.Errorf("negative program ID %d", v)
	}
	return v, nil
}

func parseDay12Graph(ctx context.Context, input string) (map[int][]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	adj := make(map[int][]int)
	lines := strings.Split(input, "\n")
	nonEmptyCount := 0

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
		nonEmptyCount++

		parts := strings.Split(line, "<->")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2017 day12: malformed line %d: expected '<->' separator", i+1)
		}

		leftStr := strings.TrimSpace(parts[0])
		if leftStr == "" {
			return nil, fmt.Errorf("y2017 day12: missing left program ID on line %d", i+1)
		}
		id, err := parseNonNegativeInt(leftStr)
		if err != nil {
			return nil, fmt.Errorf("y2017 day12: invalid left program ID %q on line %d: %w", leftStr, i+1, err)
		}
		if _, ok := adj[id]; !ok {
			adj[id] = nil
		}

		rightStr := strings.TrimSpace(parts[1])
		if rightStr == "" {
			return nil, fmt.Errorf("y2017 day12: missing neighbor list on line %d", i+1)
		}

		neighbors := strings.Split(rightStr, ",")
		for _, rawNeighbor := range neighbors {
			neighborStr := strings.TrimSpace(rawNeighbor)
			if neighborStr == "" {
				return nil, fmt.Errorf("y2017 day12: empty neighbor token on line %d", i+1)
			}
			neighbor, err := parseNonNegativeInt(neighborStr)
			if err != nil {
				return nil, fmt.Errorf("y2017 day12: invalid neighbor ID %q on line %d: %w", neighborStr, i+1, err)
			}
			adj[id] = append(adj[id], neighbor)
			adj[neighbor] = append(adj[neighbor], id)
		}
	}

	if nonEmptyCount == 0 {
		return nil, fmt.Errorf("y2017 day12: empty input")
	}

	return adj, nil
}

func bfsMarkComponent(ctx context.Context, adj map[int][]int, start int, visited map[int]struct{}) (int, error) {
	visited[start] = struct{}{}
	queue := []int{start}
	count := 1
	steps := 0

	for len(queue) > 0 {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		steps++

		curr := queue[0]
		queue = queue[1:]

		for _, next := range adj[curr] {
			if _, seen := visited[next]; seen {
				continue
			}
			visited[next] = struct{}{}
			queue = append(queue, next)
			count++
		}
	}

	return count, nil
}

func solveDay12Part1(ctx context.Context, input string) (string, error) {
	adj, err := parseDay12Graph(ctx, input)
	if err != nil {
		return "", err
	}

	if _, ok := adj[0]; !ok {
		return "", fmt.Errorf("y2017 day12: program 0 not found")
	}

	visited := make(map[int]struct{})
	count, err := bfsMarkComponent(ctx, adj, 0, visited)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(count), nil
}

func solveDay12Part2(ctx context.Context, input string) (string, error) {
	adj, err := parseDay12Graph(ctx, input)
	if err != nil {
		return "", err
	}

	visited := make(map[int]struct{}, len(adj))
	groups := 0
	iters := 0
	for node := range adj {
		if iters&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		iters++

		if _, seen := visited[node]; seen {
			continue
		}
		if _, err := bfsMarkComponent(ctx, adj, node, visited); err != nil {
			return "", err
		}
		groups++
	}

	return strconv.Itoa(groups), nil
}
