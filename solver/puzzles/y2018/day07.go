package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 7, 1, solveDay07Part1)
	registry.Register(2018, 7, 2, solveDay07Part2)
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

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	elapsed, err := solveDay07Part2WithConfig(ctx, input, 5, 60)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(elapsed), nil
}

func solveDay07Part2WithConfig(ctx context.Context, input string, numWorkers, baseDuration int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if numWorkers <= 0 {
		return 0, fmt.Errorf("y2018 day07: invalid worker count %d", numWorkers)
	}
	if baseDuration < 0 {
		return 0, fmt.Errorf("y2018 day07: invalid base duration %d", baseDuration)
	}

	g, err := parseDay07Graph(ctx, input)
	if err != nil {
		return 0, err
	}

	type worker struct {
		step     int
		finishAt int
	}

	workers := make([]worker, numWorkers)
	for i := range workers {
		workers[i].step = -1
	}

	inDeg := g.inDegree
	var started [26]bool
	now := 0
	completed := 0

	for completed < g.total {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		for i := range workers {
			if workers[i].step != -1 {
				continue
			}
			next := -1
			for u := 0; u < 26; u++ {
				if g.present[u] && !started[u] && inDeg[u] == 0 {
					next = u
					break
				}
			}
			if next == -1 {
				break
			}
			started[next] = true
			workers[i] = worker{
				step:     next,
				finishAt: now + baseDuration + next + 1,
			}
		}

		nextTime := -1
		for _, w := range workers {
			if w.step != -1 && (nextTime == -1 || w.finishAt < nextTime) {
				nextTime = w.finishAt
			}
		}
		if nextTime == -1 {
			return 0, fmt.Errorf("y2018 day07: dependency cycle detected")
		}

		now = nextTime
		for i := range workers {
			if workers[i].step == -1 || workers[i].finishAt != now {
				continue
			}
			u := workers[i].step
			workers[i].step = -1
			completed++
			for v := 0; v < 26; v++ {
				if g.edges[u][v] {
					inDeg[v]--
				}
			}
		}
	}

	return now, nil
}
