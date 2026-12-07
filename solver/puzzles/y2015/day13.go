package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const maxDay13Guests = 20

func init() {
	registry.Register(2015, 13, 1, solveDay13Part1)
	registry.Register(2015, 13, 2, solveDay13Part2)
}

type day13Graph struct {
	n       int
	weight  [][]int
	hasEdge [][]bool
}

type day13DirectedEdge struct {
	u, v  int
	delta int
}

func parseDay13Line(line string, lineNum int) (personA, personB string, delta int, err error) {
	trimmed, ok := strings.CutSuffix(line, ".")
	if !ok {
		return "", "", 0, fmt.Errorf("y2015 day13: line %d: missing trailing period", lineNum)
	}

	wouldParts := strings.Split(trimmed, " would ")
	if len(wouldParts) != 2 {
		return "", "", 0, fmt.Errorf("y2015 day13: line %d: expected '<personA> would ...'", lineNum)
	}

	phraseParts := strings.Split(wouldParts[1], " happiness units by sitting next to ")
	if len(phraseParts) != 2 {
		return "", "", 0, fmt.Errorf("y2015 day13: line %d: expected '<gain|lose> <n> happiness units by sitting next to <personB>'", lineNum)
	}

	personA = strings.TrimSpace(wouldParts[0])
	personB = strings.TrimSpace(phraseParts[1])
	if personA == "" || personB == "" {
		return "", "", 0, fmt.Errorf("y2015 day13: line %d: empty person name", lineNum)
	}
	if personA == personB {
		return "", "", 0, fmt.Errorf("y2015 day13: line %d: self-edge on %q", lineNum, personA)
	}

	fields := strings.Fields(phraseParts[0])
	if len(fields) != 2 {
		return "", "", 0, fmt.Errorf("y2015 day13: line %d: expected '<gain|lose> <amount>'", lineNum)
	}

	var sign int
	switch fields[0] {
	case "gain":
		sign = 1
	case "lose":
		sign = -1
	default:
		return "", "", 0, fmt.Errorf("y2015 day13: line %d: invalid verb %q", lineNum, fields[0])
	}

	amount, convErr := strconv.Atoi(fields[1])
	if convErr != nil || amount < 0 {
		return "", "", 0, fmt.Errorf("y2015 day13: line %d: invalid non-negative amount %q", lineNum, fields[1])
	}

	return personA, personB, sign * amount, nil
}

func parseDay13Graph(ctx context.Context, input string) (*day13Graph, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	guestIndex := make(map[string]int)
	getIndex := func(name string) (int, error) {
		if idx, ok := guestIndex[name]; ok {
			return idx, nil
		}
		if len(guestIndex) >= maxDay13Guests {
			return 0, fmt.Errorf("too many guests (max %d)", maxDay13Guests)
		}
		idx := len(guestIndex)
		guestIndex[name] = idx
		return idx, nil
	}

	var edges []day13DirectedEdge
	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		personA, personB, delta, err := parseDay13Line(line, i+1)
		if err != nil {
			return nil, err
		}

		u, err := getIndex(personA)
		if err != nil {
			return nil, fmt.Errorf("y2015 day13: line %d: %w", i+1, err)
		}
		v, err := getIndex(personB)
		if err != nil {
			return nil, fmt.Errorf("y2015 day13: line %d: %w", i+1, err)
		}

		edges = append(edges, day13DirectedEdge{u: u, v: v, delta: delta})
	}

	if len(edges) == 0 {
		return nil, fmt.Errorf("y2015 day13: empty input")
	}

	n := len(guestIndex)

	dir := make([][]int, n)
	hasDir := make([][]bool, n)
	weight := make([][]int, n)
	hasEdge := make([][]bool, n)
	for i := range n {
		dir[i] = make([]int, n)
		hasDir[i] = make([]bool, n)
		weight[i] = make([]int, n)
		hasEdge[i] = make([]bool, n)
	}

	for _, e := range edges {
		if hasDir[e.u][e.v] {
			if dir[e.u][e.v] != e.delta {
				return nil, fmt.Errorf("y2015 day13: conflicting happiness change for edge (%d, %d): %d vs %d", e.u, e.v, dir[e.u][e.v], e.delta)
			}
			continue
		}
		hasDir[e.u][e.v] = true
		dir[e.u][e.v] = e.delta
	}

	for u := range n {
		for v := u + 1; v < n; v++ {
			if hasDir[u][v] && hasDir[v][u] {
				pairWeight := dir[u][v] + dir[v][u]
				weight[u][v] = pairWeight
				weight[v][u] = pairWeight
				hasEdge[u][v] = true
				hasEdge[v][u] = true
			}
		}
	}

	return &day13Graph{
		n:       n,
		weight:  weight,
		hasEdge: hasEdge,
	}, nil
}

// day13MaxCircularHappiness computes the maximum-weight Hamiltonian cycle using Held-Karp bitmask DP,
// fixing vertex 0 as the cycle origin to eliminate rotational symmetry.
func day13MaxCircularHappiness(ctx context.Context, g *day13Graph) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if g.n < 3 {
		return 0, fmt.Errorf("y2015 day13: need at least 3 attendees for circular seating, got %d", g.n)
	}

	m := g.n - 1
	totalMasks := 1 << m

	dp := make([]int, totalMasks*m)
	reachable := make([]bool, totalMasks*m)

	for i := range m {
		if g.hasEdge[0][i+1] {
			idx := (1<<i)*m + i
			dp[idx] = g.weight[0][i+1]
			reachable[idx] = true
		}
	}

	for mask := 1; mask < totalMasks; mask++ {
		if mask&255 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		base := mask * m
		for i := range m {
			if mask&(1<<i) == 0 || !reachable[base+i] {
				continue
			}
			u := i + 1
			cur := dp[base+i]
			for j := range m {
				if mask&(1<<j) != 0 {
					continue
				}
				v := j + 1
				if !g.hasEdge[u][v] {
					continue
				}
				nextIdx := (mask|(1<<j))*m + j
				cand := cur + g.weight[u][v]
				if !reachable[nextIdx] || cand > dp[nextIdx] {
					dp[nextIdx] = cand
					reachable[nextIdx] = true
				}
			}
		}
	}

	fullMaskBase := (totalMasks - 1) * m
	found := false
	best := 0
	for i := range m {
		if !reachable[fullMaskBase+i] || !g.hasEdge[i+1][0] {
			continue
		}
		total := dp[fullMaskBase+i] + g.weight[i+1][0]
		if !found || total > best {
			best = total
			found = true
		}
	}
	if !found {
		return 0, fmt.Errorf("y2015 day13: no valid circular seating arrangement")
	}

	return best, nil
}

func day13AddSelf(g *day13Graph) *day13Graph {
	n := g.n + 1
	weight := make([][]int, n)
	hasEdge := make([][]bool, n)
	for i := range n {
		weight[i] = make([]int, n)
		hasEdge[i] = make([]bool, n)
	}

	// Vertex 0 is the neutral self-attendee with zero-weight edges to all guests.
	for i := 1; i < n; i++ {
		hasEdge[0][i] = true
		hasEdge[i][0] = true
	}

	for u := range g.n {
		for v := range g.n {
			weight[u+1][v+1] = g.weight[u][v]
			hasEdge[u+1][v+1] = g.hasEdge[u][v]
		}
	}

	return &day13Graph{
		n:       n,
		weight:  weight,
		hasEdge: hasEdge,
	}
}

func solveDay13Part1(ctx context.Context, input string) (string, error) {
	g, err := parseDay13Graph(ctx, input)
	if err != nil {
		return "", err
	}

	best, err := day13MaxCircularHappiness(ctx, g)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(best), nil
}

func solveDay13Part2(ctx context.Context, input string) (string, error) {
	g, err := parseDay13Graph(ctx, input)
	if err != nil {
		return "", err
	}

	best, err := day13MaxCircularHappiness(ctx, day13AddSelf(g))
	if err != nil {
		return "", err
	}

	return strconv.Itoa(best), nil
}
