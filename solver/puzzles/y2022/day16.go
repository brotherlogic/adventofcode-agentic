package y2022

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day16Part1TimeLimit = 30
	day16StartValve     = "AA"
	day16MaxSeenStates  = 500_000
)

func init() {
	registry.Register(2022, 16, 1, solveDay16Part1)
}

type day16Valve struct {
	name      string
	flowRate  int64
	neighbors []int
}

type day16ParsedValve struct {
	name          string
	flowRate      int64
	neighborNames []string
}

type day16StateKey struct {
	cur      int
	timeLeft int
	mask     uint64
}

func solveDay16Part1(ctx context.Context, input string) (string, error) {
	valves, startRawIdx, err := parseDay16Valves(ctx, input)
	if err != nil {
		return "", err
	}

	distFromStart := bfsDay16Distances(valves, startRawIdx)

	type posValve struct {
		rawIdx   int
		name     string
		flowRate int64
	}
	var posValves []posValve
	for i, v := range valves {
		if v.flowRate > 0 && distFromStart[i] >= 0 && distFromStart[i]+1 < day16Part1TimeLimit {
			posValves = append(posValves, posValve{
				rawIdx:   i,
				name:     v.name,
				flowRate: v.flowRate,
			})
		}
	}

	if len(posValves) == 0 {
		return "0", nil
	}
	if len(posValves) > 64 {
		return "", fmt.Errorf("y2022 day16: %d reachable positive-flow valves exceeds 64-bit mask limit", len(posValves))
	}

	slices.SortFunc(posValves, func(a, b posValve) int {
		if c := cmp.Compare(b.flowRate, a.flowRate); c != 0 {
			return c
		}
		return cmp.Compare(a.name, b.name)
	})

	k := len(posValves)
	flows := make([]int64, k)
	rawIndices := make([]int, k, k+1)
	startCompressed := -1
	for i, pv := range posValves {
		flows[i] = pv.flowRate
		rawIndices[i] = pv.rawIdx
		if pv.rawIdx == startRawIdx {
			startCompressed = i
		}
	}
	if startCompressed == -1 {
		startCompressed = k
		rawIndices = append(rawIndices, startRawIdx)
	}

	numCompressed := len(rawIndices)
	dist := make([][]int, numCompressed)
	for u := 0; u < numCompressed; u++ {
		rawDist := bfsDay16Distances(valves, rawIndices[u])
		row := make([]int, k)
		for v := 0; v < k; v++ {
			row[v] = rawDist[rawIndices[v]]
		}
		dist[u] = row
	}

	var (
		best      int64
		steps     uint64
		searchErr error
	)
	seen := make(map[day16StateKey]int64)

	var dfs func(cur, timeLeft int, mask uint64, pressure int64)
	dfs = func(cur, timeLeft int, mask uint64, pressure int64) {
		if searchErr != nil {
			return
		}
		steps++
		if steps&4095 == 0 {
			if err := ctx.Err(); err != nil {
				searchErr = err
				return
			}
		}

		if pressure > best {
			best = pressure
		}

		optTime := timeLeft - 2
		if cur < k && (mask&(uint64(1)<<cur)) == 0 {
			optTime = timeLeft - 1
		}
		maxPossible := pressure
		for i := 0; i < k && optTime > 0; i++ {
			if mask&(uint64(1)<<i) != 0 {
				continue
			}
			d := dist[cur][i]
			if d < 0 || timeLeft-d-1 <= 0 {
				continue
			}
			maxPossible += flows[i] * int64(optTime)
			optTime -= 2
		}
		if maxPossible <= best {
			return
		}

		key := day16StateKey{cur: cur, timeLeft: timeLeft, mask: mask}
		if prev, ok := seen[key]; ok {
			if pressure <= prev {
				return
			}
			seen[key] = pressure
		} else if len(seen) < day16MaxSeenStates {
			seen[key] = pressure
		}

		for next := 0; next < k; next++ {
			bit := uint64(1) << next
			if mask&bit != 0 {
				continue
			}
			d := dist[cur][next]
			if d < 0 {
				continue
			}
			rem := timeLeft - d - 1
			if rem <= 0 {
				continue
			}
			dfs(next, rem, mask|bit, pressure+int64(rem)*flows[next])
			if searchErr != nil {
				return
			}
		}
	}

	dfs(startCompressed, day16Part1TimeLimit, 0, 0)
	if searchErr != nil {
		return "", searchErr
	}

	return strconv.FormatInt(best, 10), nil
}

func bfsDay16Distances(valves []day16Valve, src int) []int {
	dist := make([]int, len(valves))
	for i := range dist {
		dist[i] = -1
	}
	dist[src] = 0

	queue := make([]int, 1, len(valves))
	queue[0] = src
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		nextDist := dist[u] + 1
		for _, v := range valves[u].neighbors {
			if dist[v] == -1 {
				dist[v] = nextDist
				queue = append(queue, v)
			}
		}
	}
	return dist
}

// parseDay16Valves parses valve flow rates and tunnel adjacency lists, returning
// the indexed valve slice and the index of the AA starting valve.
func parseDay16Valves(ctx context.Context, input string) ([]day16Valve, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, -1, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var parsed []day16ParsedValve
	nameToIdx := make(map[string]int)

	for lineIdx, raw := range lines {
		if lineIdx&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, -1, err
			}
		}

		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}

		pv, err := parseDay16Line(trimmed)
		if err != nil {
			return nil, -1, fmt.Errorf("y2022 day16: line %d: %w", lineIdx+1, err)
		}
		if _, exists := nameToIdx[pv.name]; exists {
			return nil, -1, fmt.Errorf("y2022 day16: line %d: duplicate valve %q", lineIdx+1, pv.name)
		}

		nameToIdx[pv.name] = len(parsed)
		parsed = append(parsed, pv)
	}

	if len(parsed) == 0 {
		return nil, -1, fmt.Errorf("y2022 day16: empty input")
	}

	startIdx, ok := nameToIdx[day16StartValve]
	if !ok {
		return nil, -1, fmt.Errorf("y2022 day16: missing start valve %q", day16StartValve)
	}

	valves := make([]day16Valve, len(parsed))
	for i, pv := range parsed {
		neighbors := make([]int, 0, len(pv.neighborNames))
		for _, nbName := range pv.neighborNames {
			nbIdx, exists := nameToIdx[nbName]
			if !exists {
				return nil, -1, fmt.Errorf("y2022 day16: valve %q references unknown neighbor %q", pv.name, nbName)
			}
			neighbors = append(neighbors, nbIdx)
		}
		valves[i] = day16Valve{
			name:      pv.name,
			flowRate:  pv.flowRate,
			neighbors: neighbors,
		}
	}

	return valves, startIdx, nil
}

func parseDay16Line(line string) (day16ParsedValve, error) {
	rest, ok := strings.CutPrefix(line, "Valve ")
	if !ok {
		return day16ParsedValve{}, fmt.Errorf("expected 'Valve ' prefix in %q", line)
	}

	name, rest, ok := strings.Cut(rest, " has flow rate=")
	if !ok {
		return day16ParsedValve{}, fmt.Errorf("expected ' has flow rate=' in %q", line)
	}
	if name == "" || strings.ContainsAny(name, " \t") {
		return day16ParsedValve{}, fmt.Errorf("invalid valve name %q", name)
	}

	flowStr, tunnelClause, ok := strings.Cut(rest, "; ")
	if !ok {
		return day16ParsedValve{}, fmt.Errorf("expected '; ' separator in %q", line)
	}

	flowRate, err := strconv.ParseInt(flowStr, 10, 64)
	if err != nil {
		return day16ParsedValve{}, fmt.Errorf("invalid flow rate %q: %w", flowStr, err)
	}
	if flowRate < 0 {
		return day16ParsedValve{}, fmt.Errorf("negative flow rate %d", flowRate)
	}

	var neighborsRaw string
	if after, matched := strings.CutPrefix(tunnelClause, "tunnels lead to valves "); matched {
		neighborsRaw = after
	} else if after, matched := strings.CutPrefix(tunnelClause, "tunnel leads to valve "); matched {
		neighborsRaw = after
	} else {
		return day16ParsedValve{}, fmt.Errorf("invalid tunnel clause %q", tunnelClause)
	}

	parts := strings.Split(neighborsRaw, ",")
	neighborNames := make([]string, 0, len(parts))
	for _, part := range parts {
		nb := strings.TrimSpace(part)
		if nb == "" || strings.ContainsAny(nb, " \t") {
			return day16ParsedValve{}, fmt.Errorf("invalid neighbor name %q in %q", nb, line)
		}
		neighborNames = append(neighborNames, nb)
	}
	if len(neighborNames) == 0 {
		return day16ParsedValve{}, fmt.Errorf("no neighbors listed in %q", line)
	}

	return day16ParsedValve{
		name:          name,
		flowRate:      flowRate,
		neighborNames: neighborNames,
	}, nil
}
