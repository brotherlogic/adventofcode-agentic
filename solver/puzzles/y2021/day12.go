package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 12, 1, solveDay12Part1)
	registry.Register(2021, 12, 2, solveDay12Part2)
}

type day12Graph struct {
	adj     [][]int
	isBig   []bool
	startID int
	endID   int
}

func isValidDay12CaveName(name string) (isBig bool, ok bool) {
	if len(name) == 0 {
		return false, false
	}

	first := name[0]
	if first >= 'A' && first <= 'Z' {
		for i := 1; i < len(name); i++ {
			if name[i] < 'A' || name[i] > 'Z' {
				return false, false
			}
		}
		return true, true
	}

	if first >= 'a' && first <= 'z' {
		for i := 1; i < len(name); i++ {
			if name[i] < 'a' || name[i] > 'z' {
				return false, false
			}
		}
		return false, true
	}

	return false, false
}

func parseDay12Graph(ctx context.Context, input string) (*day12Graph, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	type edgeKey struct {
		a, b int
	}

	nameToID := make(map[string]int)
	var adj [][]int
	var isBig []bool
	seenEdges := make(map[edgeKey]struct{})

	internCave := func(name string, big bool) int {
		if id, ok := nameToID[name]; ok {
			return id
		}
		id := len(adj)
		nameToID[name] = id
		adj = append(adj, nil)
		isBig = append(isBig, big)
		return id
	}

	lines := strings.Split(input, "\n")
	edgeCount := 0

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

		left, right, ok := strings.Cut(line, "-")
		if !ok || strings.Contains(right, "-") {
			return nil, fmt.Errorf("y2021 day12: line %d invalid edge %q", i+1, line)
		}

		leftBig, leftOK := isValidDay12CaveName(left)
		if !leftOK {
			return nil, fmt.Errorf("y2021 day12: line %d invalid cave name %q", i+1, left)
		}
		rightBig, rightOK := isValidDay12CaveName(right)
		if !rightOK {
			return nil, fmt.Errorf("y2021 day12: line %d invalid cave name %q", i+1, right)
		}

		u := internCave(left, leftBig)
		v := internCave(right, rightBig)
		edgeCount++

		key := edgeKey{a: u, b: v}
		if key.a > key.b {
			key.a, key.b = key.b, key.a
		}
		if _, dup := seenEdges[key]; dup {
			continue
		}
		seenEdges[key] = struct{}{}

		if u == v {
			adj[u] = append(adj[u], u)
		} else {
			adj[u] = append(adj[u], v)
			adj[v] = append(adj[v], u)
		}
	}

	if edgeCount == 0 {
		return nil, fmt.Errorf("y2021 day12: empty input")
	}

	startID, hasStart := nameToID["start"]
	if !hasStart {
		return nil, fmt.Errorf("y2021 day12: missing start cave")
	}
	endID, hasEnd := nameToID["end"]
	if !hasEnd {
		return nil, fmt.Errorf("y2021 day12: missing end cave")
	}

	return &day12Graph{
		adj:     adj,
		isBig:   isBig,
		startID: startID,
		endID:   endID,
	}, nil
}

func countDay12Paths(ctx context.Context, g *day12Graph, allowSmallRevisit bool) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	visitedSmall := make([]bool, len(g.adj))
	visitedSmall[g.startID] = true

	bigGen := make([]int, len(g.adj))
	nextGen := 2
	steps := 0

	var dfs func(u, curGen int, usedDouble bool) (int64, bool, error)
	dfs = func(u, curGen int, usedDouble bool) (int64, bool, error) {
		steps++
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, false, err
			}
		}

		var paths int64
		var sawBigCycle bool

		for _, v := range g.adj[u] {
			if v == g.startID {
				continue
			}
			if v == g.endID {
				paths++
				continue
			}

			if g.isBig[v] {
				if bigGen[v] == curGen {
					sawBigCycle = true
					continue
				}
				prev := bigGen[v]
				bigGen[v] = curGen
				subPaths, subCycle, err := dfs(v, curGen, usedDouble)
				bigGen[v] = prev
				if err != nil {
					return 0, false, err
				}
				paths += subPaths
				if subCycle {
					sawBigCycle = true
				}
			} else {
				if !visitedSmall[v] {
					visitedSmall[v] = true
					childGen := nextGen
					nextGen++
					subPaths, _, err := dfs(v, childGen, usedDouble)
					visitedSmall[v] = false
					if err != nil {
						return 0, false, err
					}
					paths += subPaths
				} else if allowSmallRevisit && !usedDouble {
					// Keep visitedSmall[v] true because the outer visit remains active on the stack.
					childGen := nextGen
					nextGen++
					subPaths, _, err := dfs(v, childGen, true)
					if err != nil {
						return 0, false, err
					}
					paths += subPaths
				}
			}
		}

		if g.isBig[u] {
			if paths > 0 && sawBigCycle {
				return 0, false, fmt.Errorf("y2021 day12: infinite paths via big cave cycle")
			}
			return paths, sawBigCycle, nil
		}

		return paths, false, nil
	}

	paths, _, err := dfs(g.startID, 1, false)
	if err != nil {
		return 0, err
	}
	return paths, nil
}

func solveDay12Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	g, err := parseDay12Graph(ctx, input)
	if err != nil {
		return "", err
	}

	paths, err := countDay12Paths(ctx, g, false)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(paths, 10), nil
}

func solveDay12Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	g, err := parseDay12Graph(ctx, input)
	if err != nil {
		return "", err
	}

	paths, err := countDay12Paths(ctx, g, true)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(paths, 10), nil
}
