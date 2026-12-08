package y2016

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 22, 1, solveDay22Part1)
}

type gridNode struct {
	x      int
	y      int
	size   int
	used   int
	avail  int
	usePct int
}

const day22NodePrefix = "/dev/grid/node-x"

// parseDay22NonNegInt parses a base-10 non-negative integer.
func parseDay22NonNegInt(s string) (int, error) {
	if s == "" {
		return 0, errors.New("empty integer")
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if v < 0 {
		return 0, fmt.Errorf("negative integer %d", v)
	}
	return v, nil
}

// parseDay22SuffixedInt parses a non-negative integer followed by a required suffix.
func parseDay22SuffixedInt(s, suffix string) (int, error) {
	numStr, ok := strings.CutSuffix(s, suffix)
	if !ok {
		return 0, fmt.Errorf("missing %q suffix in %q", suffix, s)
	}
	return parseDay22NonNegInt(numStr)
}

// parseDay22NodeName parses "/dev/grid/node-x<X>-y<Y>" into non-negative (x, y) coordinates.
func parseDay22NodeName(name string) (int, int, error) {
	coords, ok := strings.CutPrefix(name, day22NodePrefix)
	if !ok {
		return 0, 0, fmt.Errorf("invalid node path %q", name)
	}
	xStr, yStr, ok := strings.Cut(coords, "-y")
	if !ok {
		return 0, 0, fmt.Errorf("missing -y coordinate in %q", name)
	}
	x, err := parseDay22NonNegInt(xStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid x coordinate in %q: %w", name, err)
	}
	y, err := parseDay22NonNegInt(yStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid y coordinate in %q: %w", name, err)
	}
	return x, y, nil
}

// parseDay22Nodes parses df output lines into a slice of storage grid nodes.
func parseDay22Nodes(input string) ([]gridNode, error) {
	lines := strings.Split(input, "\n")
	nodes := make([]gridNode, 0, len(lines))
	seen := make(map[[2]int]struct{}, len(lines))

	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.Contains(line, "# df") || strings.HasPrefix(line, "root@") || strings.HasPrefix(line, "Filesystem") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 5 {
			return nil, fmt.Errorf("y2016 day22: expected 5 fields on line %d, got %d (%q)", i+1, len(fields), line)
		}

		x, y, err := parseDay22NodeName(fields[0])
		if err != nil {
			return nil, fmt.Errorf("y2016 day22: line %d: %w", i+1, err)
		}
		coord := [2]int{x, y}
		if _, dup := seen[coord]; dup {
			return nil, fmt.Errorf("y2016 day22: duplicate coordinates (%d, %d) on line %d", x, y, i+1)
		}
		seen[coord] = struct{}{}

		size, err := parseDay22SuffixedInt(fields[1], "T")
		if err != nil {
			return nil, fmt.Errorf("y2016 day22: invalid size on line %d: %w", i+1, err)
		}
		used, err := parseDay22SuffixedInt(fields[2], "T")
		if err != nil {
			return nil, fmt.Errorf("y2016 day22: invalid used on line %d: %w", i+1, err)
		}
		avail, err := parseDay22SuffixedInt(fields[3], "T")
		if err != nil {
			return nil, fmt.Errorf("y2016 day22: invalid avail on line %d: %w", i+1, err)
		}
		usePct, err := parseDay22SuffixedInt(fields[4], "%")
		if err != nil {
			return nil, fmt.Errorf("y2016 day22: invalid use%% on line %d: %w", i+1, err)
		}

		nodes = append(nodes, gridNode{
			x:      x,
			y:      y,
			size:   size,
			used:   used,
			avail:  avail,
			usePct: usePct,
		})
	}

	if len(nodes) == 0 {
		return nil, errors.New("y2016 day22: empty input")
	}

	return nodes, nil
}

// countViablePairs counts ordered pairs (A, B) with A != B, A.used > 0, and A.used <= B.avail.
func countViablePairs(nodes []gridNode) int64 {
	avails := make([]int, len(nodes))
	for i, n := range nodes {
		avails[i] = n.avail
	}
	slices.Sort(avails)

	var count int64
	for _, n := range nodes {
		if n.used == 0 {
			continue
		}
		idx := sort.SearchInts(avails, n.used)
		matches := len(avails) - idx
		if n.used <= n.avail {
			matches--
		}
		count += int64(matches)
	}
	return count
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	nodes, err := parseDay22Nodes(input)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(countViablePairs(nodes), 10), nil
}
