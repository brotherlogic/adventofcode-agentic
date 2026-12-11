package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 6, 1, solveDay06Part1)
	registry.Register(2019, 6, 2, solveDay06Part2)
}

func parseDay06Orbits(ctx context.Context, input string) (map[string]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	parent := make(map[string]string, len(lines))

	for i, rawLine := range lines {
		if i&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		parts := strings.Split(line, ")")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2019 day06: invalid orbit line %q", line)
		}

		center := strings.TrimSpace(parts[0])
		orbiter := strings.TrimSpace(parts[1])
		if center == "" || orbiter == "" {
			return nil, fmt.Errorf("y2019 day06: empty object name in %q", line)
		}

		if _, exists := parent[orbiter]; exists {
			return nil, fmt.Errorf("y2019 day06: duplicate orbiter %q", orbiter)
		}
		parent[orbiter] = center
	}

	if len(parent) == 0 {
		return nil, fmt.Errorf("y2019 day06: empty input")
	}

	return parent, nil
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	parent, err := parseDay06Orbits(ctx, input)
	if err != nil {
		return "", err
	}

	depths := make(map[string]int, len(parent))
	inPath := make(map[string]bool)
	var path []string

	processed := 0
	for obj := range parent {
		if processed&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		processed++

		if _, ok := depths[obj]; ok {
			continue
		}

		cur := obj
		var baseDepth int
		for {
			if d, ok := depths[cur]; ok {
				baseDepth = d
				break
			}
			if inPath[cur] {
				return "", fmt.Errorf("y2019 day06: cycle detected involving %q", cur)
			}
			p, hasParent := parent[cur]
			if !hasParent {
				depths[cur] = 0
				baseDepth = 0
				break
			}
			inPath[cur] = true
			path = append(path, cur)
			cur = p
		}

		for i := len(path) - 1; i >= 0; i-- {
			baseDepth++
			depths[path[i]] = baseDepth
			delete(inPath, path[i])
		}
		path = path[:0]
	}

	var total int64
	for obj := range parent {
		total += int64(depths[obj])
	}

	return strconv.FormatInt(total, 10), nil
}

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	parent, err := parseDay06Orbits(ctx, input)
	if err != nil {
		return "", err
	}

	youParent, ok := parent["YOU"]
	if !ok {
		return "", fmt.Errorf("y2019 day06: YOU not found in orbit map")
	}

	sanParent, ok := parent["SAN"]
	if !ok {
		return "", fmt.Errorf("y2019 day06: SAN not found in orbit map")
	}

	youDist := make(map[string]int)
	cur := youParent
	for dist := 0; ; dist++ {
		if dist&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if _, seen := youDist[cur]; seen {
			return "", fmt.Errorf("y2019 day06: cycle detected involving %q", cur)
		}
		youDist[cur] = dist
		next, hasParent := parent[cur]
		if !hasParent {
			break
		}
		cur = next
	}

	sanVisited := make(map[string]bool)
	cur = sanParent
	for dist := 0; ; dist++ {
		if dist&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if youSteps, found := youDist[cur]; found {
			return strconv.Itoa(youSteps + dist), nil
		}
		if sanVisited[cur] {
			return "", fmt.Errorf("y2019 day06: cycle detected involving %q", cur)
		}
		sanVisited[cur] = true
		next, hasParent := parent[cur]
		if !hasParent {
			break
		}
		cur = next
	}

	return "", fmt.Errorf("y2019 day06: no transfer path between YOU and SAN")
}
