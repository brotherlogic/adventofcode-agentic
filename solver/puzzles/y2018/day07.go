package y2018

import (
	"context"
	"fmt"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 7, 1, solveDay07Part1)
}

type day07Graph struct {
	present  [26]bool
	edges    [26][26]bool
	inDegree [26]int
	total    int
}

func parseDay07Step(raw string) (int, bool) {
	if len(raw) != 1 || raw[0] < 'A' || raw[0] > 'Z' {
		return 0, false
	}
	return int(raw[0] - 'A'), true
}

func parseDay07Graph(ctx context.Context, input string) (*day07Graph, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	g := &day07Graph{}
	lines := strings.Split(input, "\n")
	for i, raw := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		middle, ok := strings.CutPrefix(line, "Step ")
		if !ok {
			return nil, fmt.Errorf("y2018 day07: invalid instruction line %q", line)
		}
		middle, ok = strings.CutSuffix(middle, " can begin.")
		if !ok {
			return nil, fmt.Errorf("y2018 day07: invalid instruction line %q", line)
		}

		rawFrom, rawTo, ok := strings.Cut(middle, " must be finished before step ")
		if !ok {
			return nil, fmt.Errorf("y2018 day07: invalid instruction line %q", line)
		}

		u, okFrom := parseDay07Step(rawFrom)
		v, okTo := parseDay07Step(rawTo)
		if !okFrom || !okTo {
			return nil, fmt.Errorf("y2018 day07: invalid step identifier in %q", line)
		}
		if u == v {
			return nil, fmt.Errorf("y2018 day07: self-dependency on step %c", byte('A'+u))
		}

		g.present[u] = true
		g.present[v] = true
		if !g.edges[u][v] {
			g.edges[u][v] = true
			g.inDegree[v]++
		}
	}

	for _, ok := range g.present {
		if ok {
			g.total++
		}
	}
	if g.total == 0 {
		return nil, fmt.Errorf("y2018 day07: empty input")
	}

	return g, nil
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	g, err := parseDay07Graph(ctx, input)
	if err != nil {
		return "", err
	}

	inDeg := g.inDegree
	var done [26]bool
	order := make([]byte, 0, g.total)

	for step := 0; step < g.total; step++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		next := -1
		for u := 0; u < 26; u++ {
			if g.present[u] && !done[u] && inDeg[u] == 0 {
				next = u
				break
			}
		}
		if next == -1 {
			return "", fmt.Errorf("y2018 day07: dependency cycle detected")
		}

		done[next] = true
		order = append(order, byte('A'+next))
		for v := 0; v < 26; v++ {
			if g.edges[next][v] {
				inDeg[v]--
			}
		}
	}

	return string(order), nil
}
