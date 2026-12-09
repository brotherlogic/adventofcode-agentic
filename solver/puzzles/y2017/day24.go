package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 24, 1, solveDay24Part1)
	registry.Register(2017, 24, 2, solveDay24Part2)
}

type day24Component struct {
	a int64
	b int64
}

type day24Edge struct {
	to       int
	edgeID   int
	strength int64
}

type day24EdgeKey struct {
	u int
	v int
}

type day24Graph struct {
	numPorts         int
	hasStart         bool
	startPort        int
	adj              [][]day24Edge
	edgeCount        []int
	selfLoopCount    []int
	selfLoopStrength []int64
}

func parseDay24Port(s string) (int64, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return 0, fmt.Errorf("empty port")
	}
	v, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return 0, err
	}
	if v < 0 {
		return 0, fmt.Errorf("negative port %d", v)
	}
	return v, nil
}

func parseDay24Components(ctx context.Context, input string) ([]day24Component, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	components := make([]day24Component, 0, len(lines))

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

		parts := strings.Split(line, "/")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2017 day24: malformed line %d: expected 'a/b'", i+1)
		}

		a, err := parseDay24Port(parts[0])
		if err != nil {
			return nil, fmt.Errorf("y2017 day24: invalid left port on line %d: %w", i+1, err)
		}
		b, err := parseDay24Port(parts[1])
		if err != nil {
			return nil, fmt.Errorf("y2017 day24: invalid right port on line %d: %w", i+1, err)
		}

		components = append(components, day24Component{a: a, b: b})
	}

	if len(components) == 0 {
		return nil, fmt.Errorf("y2017 day24: empty input")
	}

	return components, nil
}

func buildDay24Graph(components []day24Component) day24Graph {
	portIDs := make(map[int64]int, len(components))
	getPortID := func(val int64) int {
		if id, ok := portIDs[val]; ok {
			return id
		}
		id := len(portIDs)
		portIDs[val] = id
		return id
	}

	for _, c := range components {
		getPortID(c.a)
		getPortID(c.b)
	}

	numPorts := len(portIDs)
	startPort, hasStart := portIDs[0]

	g := day24Graph{
		numPorts:         numPorts,
		hasStart:         hasStart,
		startPort:        startPort,
		adj:              make([][]day24Edge, numPorts),
		selfLoopCount:    make([]int, numPorts),
		selfLoopStrength: make([]int64, numPorts),
	}

	edgeIDByKey := make(map[day24EdgeKey]int, len(components))

	for _, c := range components {
		u := portIDs[c.a]
		v := portIDs[c.b]
		strength := c.a + c.b

		if u == v {
			g.selfLoopCount[u]++
			g.selfLoopStrength[u] += strength
			continue
		}

		lo, hi := u, v
		if lo > hi {
			lo, hi = hi, lo
		}
		key := day24EdgeKey{u: lo, v: hi}
		if edgeID, ok := edgeIDByKey[key]; ok {
			g.edgeCount[edgeID]++
			continue
		}

		edgeID := len(g.edgeCount)
		edgeIDByKey[key] = edgeID
		g.edgeCount = append(g.edgeCount, 1)
		g.adj[u] = append(g.adj[u], day24Edge{to: v, edgeID: edgeID, strength: strength})
		g.adj[v] = append(g.adj[v], day24Edge{to: u, edgeID: edgeID, strength: strength})
	}

	return g
}

func solveDay24Part1(ctx context.Context, input string) (string, error) {
	return solveDay24(ctx, input, false)
}

func solveDay24Part2(ctx context.Context, input string) (string, error) {
	return solveDay24(ctx, input, true)
}

func solveDay24(ctx context.Context, input string, preferLongest bool) (string, error) {
	components, err := parseDay24Components(ctx, input)
	if err != nil {
		return "", err
	}

	g := buildDay24Graph(components)
	if !g.hasStart {
		return "0", nil
	}

	selfLoopUsed := make([]bool, g.numPorts)
	bestLength := 0
	var bestStrength int64
	var nodesVisited uint64
	var cancelErr error

	var dfs func(port int, length int, strength int64)
	dfs = func(port int, length int, strength int64) {
		if cancelErr != nil {
			return
		}
		if nodesVisited&4095 == 0 {
			if err := ctx.Err(); err != nil {
				cancelErr = err
				return
			}
		}
		nodesVisited++

		// Eagerly take all self-loops on first visit to a port (optimal for both length and non-negative strength).
		tookSelfLoop := false
		if !selfLoopUsed[port] && g.selfLoopCount[port] > 0 {
			selfLoopUsed[port] = true
			tookSelfLoop = true
			length += g.selfLoopCount[port]
			strength += g.selfLoopStrength[port]
		}

		if preferLongest {
			if length > bestLength || (length == bestLength && strength > bestStrength) {
				bestLength = length
				bestStrength = strength
			}
		} else if strength > bestStrength {
			bestStrength = strength
		}

		for _, e := range g.adj[port] {
			if g.edgeCount[e.edgeID] > 0 {
				g.edgeCount[e.edgeID]--
				dfs(e.to, length+1, strength+e.strength)
				g.edgeCount[e.edgeID]++
				if cancelErr != nil {
					break
				}
			}
		}

		if tookSelfLoop {
			selfLoopUsed[port] = false
		}
	}

	dfs(g.startPort, 0, 0)
	if cancelErr != nil {
		return "", cancelErr
	}

	return strconv.FormatInt(bestStrength, 10), nil
}
