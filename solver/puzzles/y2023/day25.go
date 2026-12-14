package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 25, 1, solveDay25Part1)
}

type day25Graph struct {
	numNodes int
	numEdges int
	adj      [][]int
	arcTo    []int
}

// solveDay25Part1 parses an undirected component wiring diagram, locates the
// 3-wire cut partitioning the graph into two connected components, and returns
// the product of the two component sizes.
func solveDay25Part1(ctx context.Context, input string) (string, error) {
	graph, err := parseDay25Input(ctx, input)
	if err != nil {
		return "", err
	}

	product, err := findDay25ThreeCutProduct(ctx, graph)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(product, 10), nil
}

func parseDay25Input(ctx context.Context, input string) (*day25Graph, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	nodeIDs := make(map[string]int)
	getID := func(name string) int {
		if id, ok := nodeIDs[name]; ok {
			return id
		}
		id := len(nodeIDs)
		nodeIDs[name] = id
		return id
	}

	seenEdges := make(map[[2]int]struct{})
	var edgePairs [][2]int

	nonEmptyLines := 0
	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		nonEmptyLines++

		if strings.Count(line, ":") != 1 {
			return nil, fmt.Errorf("y2023 day25: line %d: expected exactly one ':'", i+1)
		}

		parts := strings.SplitN(line, ":", 2)
		left := strings.TrimSpace(parts[0])
		if left == "" || len(strings.Fields(left)) != 1 {
			return nil, fmt.Errorf("y2023 day25: line %d: invalid component name", i+1)
		}

		neighbors := strings.Fields(parts[1])
		if len(neighbors) == 0 {
			return nil, fmt.Errorf("y2023 day25: line %d: missing neighbor list", i+1)
		}

		u := getID(left)
		for _, nbr := range neighbors {
			v := getID(nbr)
			if u == v {
				continue
			}
			a, b := u, v
			if a > b {
				a, b = b, a
			}
			pair := [2]int{a, b}
			if _, exists := seenEdges[pair]; exists {
				continue
			}
			seenEdges[pair] = struct{}{}
			edgePairs = append(edgePairs, pair)
		}
	}

	if nonEmptyLines == 0 {
		return nil, fmt.Errorf("y2023 day25: empty input")
	}

	numNodes := len(nodeIDs)
	numEdges := len(edgePairs)
	adj := make([][]int, numNodes)
	arcTo := make([]int, 2*numEdges)

	for k, e := range edgePairs {
		fwd := 2 * k
		rev := fwd + 1
		u, v := e[0], e[1]
		arcTo[fwd] = v
		arcTo[rev] = u
		adj[u] = append(adj[u], fwd)
		adj[v] = append(adj[v], rev)
	}

	return &day25Graph{
		numNodes: numNodes,
		numEdges: numEdges,
		adj:      adj,
		arcTo:    arcTo,
	}, nil
}

func findDay25ThreeCutProduct(ctx context.Context, g *day25Graph) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	n := g.numNodes
	if n < 2 || g.numEdges < 3 {
		return 0, fmt.Errorf("y2023 day25: graph too small for 3-edge cut (nodes=%d, edges=%d)", n, g.numEdges)
	}

	const source = 0
	vis := make([]int, n)
	visToken := 1
	order := make([]int, 0, n)
	vis[source] = visToken
	order = append(order, source)

	for head := 0; head < len(order); head++ {
		u := order[head]
		for _, arc := range g.adj[u] {
			v := g.arcTo[arc]
			if vis[v] != visToken {
				vis[v] = visToken
				order = append(order, v)
			}
		}
	}

	if len(order) != n {
		return 0, fmt.Errorf("y2023 day25: graph is disconnected (%d/%d reachable)", len(order), n)
	}

	cap := make([]int8, 2*g.numEdges)
	for i := range cap {
		cap[i] = 1
	}

	queue := make([]int, 0, n)
	parentNode := make([]int, n)
	parentArc := make([]int, n)
	dirty := make([]int, 0, 256)

	resetDirty := func() {
		for _, arc := range dirty {
			cap[arc] = 1
		}
		dirty = dirty[:0]
	}

	// Iterate candidate targets in reverse BFS order so distant nodes are tried first.
	for idx := n - 1; idx >= 1; idx-- {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		target := order[idx]
		flow := 0

		for flow < 4 {
			visToken++
			vis[source] = visToken
			queue = queue[:0]
			queue = append(queue, source)
			found := false

			for head := 0; head < len(queue) && !found; head++ {
				u := queue[head]
				for _, arc := range g.adj[u] {
					if cap[arc] <= 0 {
						continue
					}
					v := g.arcTo[arc]
					if vis[v] == visToken {
						continue
					}
					vis[v] = visToken
					parentNode[v] = u
					parentArc[v] = arc
					queue = append(queue, v)
					if v == target {
						found = true
						break
					}
				}
			}

			if !found {
				break
			}

			flow++
			if flow == 4 {
				break
			}

			for cur := target; cur != source; cur = parentNode[cur] {
				arc := parentArc[cur]
				cap[arc]--
				cap[arc^1]++
				dirty = append(dirty, arc, arc^1)
			}
		}

		if flow < 3 {
			resetDirty()
			return 0, fmt.Errorf("y2023 day25: graph has cut of size %d (< 3)", flow)
		}

		if flow == 3 {
			inR := make([]bool, n)
			sizeA := 0
			for u := 0; u < n; u++ {
				if vis[u] == visToken {
					inR[u] = true
					sizeA++
				}
			}
			sizeB := n - sizeA
			resetDirty()

			if sizeA == 0 || sizeB == 0 {
				return 0, fmt.Errorf("y2023 day25: degenerate cut (%d, %d)", sizeA, sizeB)
			}

			crossing := countDay25CrossingEdges(g, inR)
			if crossing != 3 {
				return 0, fmt.Errorf("y2023 day25: expected 3 crossing edges, got %d", crossing)
			}

			if !isDay25SideConnected(g, inR, true, source, sizeA) ||
				!isDay25SideConnected(g, inR, false, target, sizeB) {
				return 0, fmt.Errorf("y2023 day25: cut does not produce two connected components")
			}

			return int64(sizeA) * int64(sizeB), nil
		}

		resetDirty()
	}

	return 0, fmt.Errorf("y2023 day25: no 3-edge cut found")
}

func countDay25CrossingEdges(g *day25Graph, inR []bool) int {
	crossing := 0
	for u, side := range inR {
		if !side {
			continue
		}
		for _, arc := range g.adj[u] {
			if !inR[g.arcTo[arc]] {
				crossing++
			}
		}
	}
	return crossing
}

func isDay25SideConnected(g *day25Graph, inR []bool, wantSide bool, start int, wantCount int) bool {
	if inR[start] != wantSide {
		return false
	}
	visited := make([]bool, g.numNodes)
	queue := make([]int, 0, wantCount)
	visited[start] = true
	queue = append(queue, start)

	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for _, arc := range g.adj[u] {
			v := g.arcTo[arc]
			if inR[v] == wantSide && !visited[v] {
				visited[v] = true
				queue = append(queue, v)
			}
		}
	}

	return len(queue) == wantCount
}
