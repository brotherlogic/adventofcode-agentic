package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day21Part1DirRobots = 2
	day21Part2DirRobots = 25
)

func init() {
	registry.Register(2024, 21, 1, solveDay21Part1)
	registry.Register(2024, 21, 2, solveDay21Part2)
}

type day21Coord struct {
	r int
	c int
}

var (
	day21NumGap = day21Coord{r: 3, c: 0}
	day21NumPos = map[byte]day21Coord{
		'7': {0, 0}, '8': {0, 1}, '9': {0, 2},
		'4': {1, 0}, '5': {1, 1}, '6': {1, 2},
		'1': {2, 0}, '2': {2, 1}, '3': {2, 2},
		'0': {3, 1}, 'A': {3, 2},
	}

	day21DirGap = day21Coord{r: 0, c: 0}
	day21DirPos = map[byte]day21Coord{
		'^': {0, 1}, 'A': {0, 2},
		'<': {1, 0}, 'v': {1, 1}, '>': {1, 2},
	}
)

type day21Code struct {
	raw    string
	numVal int64
}

type day21MemoKey struct {
	from  byte
	to    byte
	depth int
}

// parseDay21Codes parses and validates door codes from input.
func parseDay21Codes(ctx context.Context, input string) ([]day21Code, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	codes := make([]day21Code, 0, len(lines))
	for i, raw := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if len(trimmed) < 2 || trimmed[len(trimmed)-1] != 'A' {
			return nil, fmt.Errorf("y2024 day21: invalid code %q on line %d", trimmed, i+1)
		}
		digits := trimmed[:len(trimmed)-1]
		for j := 0; j < len(digits); j++ {
			if digits[j] < '0' || digits[j] > '9' {
				return nil, fmt.Errorf("y2024 day21: invalid character %q in code %q", digits[j], trimmed)
			}
		}
		numVal, err := strconv.ParseInt(digits, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2024 day21: invalid numeric part in code %q: %w", trimmed, err)
		}
		codes = append(codes, day21Code{raw: trimmed, numVal: numVal})
	}

	if len(codes) == 0 {
		return nil, fmt.Errorf("y2024 day21: empty input")
	}

	return codes, nil
}

// day21ShortestPaths enumerates all shortest Manhattan paths from `from` to `to`
// avoiding `gap`, each terminated with 'A'.
func day21ShortestPaths(from, to, gap day21Coord) []string {
	var paths []string
	buf := make([]byte, 0, 8)

	var dfs func(r, c int)
	dfs = func(r, c int) {
		if r == to.r && c == to.c {
			paths = append(paths, string(buf)+"A")
			return
		}
		if r != to.r {
			dr := 1
			ch := byte('v')
			if to.r < r {
				dr = -1
				ch = '^'
			}
			nr := r + dr
			if nr != gap.r || c != gap.c {
				buf = append(buf, ch)
				dfs(nr, c)
				buf = buf[:len(buf)-1]
			}
		}
		if c != to.c {
			dc := 1
			ch := byte('>')
			if to.c < c {
				dc = -1
				ch = '<'
			}
			nc := c + dc
			if r != gap.r || nc != gap.c {
				buf = append(buf, ch)
				dfs(r, nc)
				buf = buf[:len(buf)-1]
			}
		}
	}

	dfs(from.r, from.c)
	return paths
}

func day21DirMoveCost(from, to byte, depth int, memo map[day21MemoKey]int64) int64 {
	if depth == 0 {
		return 1
	}
	key := day21MemoKey{from: from, to: to, depth: depth}
	if v, ok := memo[key]; ok {
		return v
	}

	paths := day21ShortestPaths(day21DirPos[from], day21DirPos[to], day21DirGap)
	best := int64(-1)
	for _, p := range paths {
		cost := day21DirSeqCost(p, depth-1, memo)
		if best == -1 || cost < best {
			best = cost
		}
	}

	memo[key] = best
	return best
}

func day21DirSeqCost(seq string, depth int, memo map[day21MemoKey]int64) int64 {
	if depth == 0 {
		return int64(len(seq))
	}

	var total int64
	cur := byte('A')
	for i := 0; i < len(seq); i++ {
		total += day21DirMoveCost(cur, seq[i], depth, memo)
		cur = seq[i]
	}
	return total
}

func day21CodeLength(code string, dirRobots int, memo map[day21MemoKey]int64) int64 {
	var total int64
	cur := byte('A')
	for i := 0; i < len(code); i++ {
		next := code[i]
		paths := day21ShortestPaths(day21NumPos[cur], day21NumPos[next], day21NumGap)
		best := int64(-1)
		for _, p := range paths {
			cost := day21DirSeqCost(p, dirRobots, memo)
			if best == -1 || cost < best {
				best = cost
			}
		}
		total += best
		cur = next
	}
	return total
}

func solveDay21(ctx context.Context, input string, dirRobots int) (string, error) {
	codes, err := parseDay21Codes(ctx, input)
	if err != nil {
		return "", err
	}

	memo := make(map[day21MemoKey]int64)
	var total int64
	for _, c := range codes {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		total += day21CodeLength(c.raw, dirRobots, memo) * c.numVal
	}

	return strconv.FormatInt(total, 10), nil
}

func solveDay21Part1(ctx context.Context, input string) (string, error) {
	return solveDay21(ctx, input, day21Part1DirRobots)
}

func solveDay21Part2(ctx context.Context, input string) (string, error) {
	return solveDay21(ctx, input, day21Part2DirRobots)
}
