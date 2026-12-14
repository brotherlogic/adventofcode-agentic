package y2023

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day21Part1Steps       = 64
	day21Part2Steps int64 = 26501365
)

func init() {
	registry.Register(2023, 21, 1, solveDay21Part1)
	registry.Register(2023, 21, 2, solveDay21Part2)
}

type day21Grid struct {
	rows   int
	cols   int
	rocks  []bool
	startR int
	startC int
}

// solveDay21Part1 counts how many garden plots can be reached in exactly 64 steps
// from the starting plot S on a rectangular garden grid.
func solveDay21Part1(ctx context.Context, input string) (string, error) {
	g, err := parseDay21Input(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := countDay21Reachable(ctx, g, day21Part1Steps)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

func parseDay21Input(ctx context.Context, input string) (day21Grid, error) {
	if err := ctx.Err(); err != nil {
		return day21Grid{}, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	var rows int
	var cols int
	var rocks []bool
	startR, startC := -1, -1
	startCount := 0

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day21Grid{}, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if rows == 0 {
			cols = len(line)
			if cols == 0 {
				return day21Grid{}, fmt.Errorf("y2023 day21: line %d: empty row", i+1)
			}
		} else if len(line) != cols {
			return day21Grid{}, fmt.Errorf("y2023 day21: line %d: expected width %d, got %d", i+1, cols, len(line))
		}

		for c := 0; c < cols; c++ {
			switch line[c] {
			case '.':
				rocks = append(rocks, false)
			case '#':
				rocks = append(rocks, true)
			case 'S':
				rocks = append(rocks, false)
				startR, startC = rows, c
				startCount++
				if startCount > 1 {
					return day21Grid{}, fmt.Errorf("y2023 day21: multiple start positions")
				}
			default:
				return day21Grid{}, fmt.Errorf("y2023 day21: line %d col %d: invalid tile %q", i+1, c+1, line[c])
			}
		}
		rows++
	}

	if rows == 0 {
		return day21Grid{}, fmt.Errorf("y2023 day21: empty input")
	}
	if startCount == 0 {
		return day21Grid{}, fmt.Errorf("y2023 day21: missing start position S")
	}

	return day21Grid{
		rows:   rows,
		cols:   cols,
		rocks:  rocks,
		startR: startR,
		startC: startC,
	}, nil
}

func countDay21Reachable(ctx context.Context, g day21Grid, steps int) (int, error) {
	if steps < 0 {
		return 0, fmt.Errorf("y2023 day21: negative step count %d", steps)
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if steps == 0 {
		return 1, nil
	}

	total := g.rows * g.cols
	dist := make([]int, total)
	for i := range dist {
		dist[i] = -1
	}

	startIdx := g.startR*g.cols + g.startC
	dist[startIdx] = 0
	queue := make([]int, 1, total)
	queue[0] = startIdx

	targetParity := steps % 2
	visitedCount := 1
	reachable := 0
	if targetParity == 0 {
		reachable = 1
	}

	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		u := queue[head]
		du := dist[u]
		if du == steps {
			continue
		}

		r := u / g.cols
		c := u % g.cols
		nd := du + 1

		for _, d := range dirs {
			nr, nc := r+d[0], c+d[1]
			if nr < 0 || nr >= g.rows || nc < 0 || nc >= g.cols {
				continue
			}
			v := nr*g.cols + nc
			if g.rocks[v] || dist[v] != -1 {
				continue
			}
			dist[v] = nd
			visitedCount++
			if nd%2 == targetParity {
				reachable++
			}
			queue = append(queue, v)
		}
	}

	// If S has no walkable neighbors, no step can be taken when steps > 0.
	if visitedCount == 1 {
		return 0, nil
	}

	return reachable, nil
}

// solveDay21Part2 counts how many garden plots can be reached in exactly 26501365
// steps from S on an infinitely repeating garden grid.
func solveDay21Part2(ctx context.Context, input string) (string, error) {
	g, err := parseDay21Input(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := countDay21InfiniteReachable(ctx, g, day21Part2Steps)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(count, 10), nil
}

type day21Offset struct {
	dr int32
	dc int32
}

func day21ModPos(x, m int) int {
	r := x % m
	if r < 0 {
		r += m
	}
	return r
}

func day21GCD(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func day21LCM(a, b int64) int64 {
	if a == 0 || b == 0 {
		return 0
	}
	return (a / day21GCD(a, b)) * b
}

// day21ExpectedQuadraticD2 computes the asymptotic second finite difference of
// reachable plots sampled every `period` steps when the grid has both a rock-free
// row and a rock-free column reachable from S on the torus.
func day21ExpectedQuadraticD2(g day21Grid, period int64, steps int64) (int64, bool) {
	clearRow := -1
	for r := 0; r < g.rows; r++ {
		clear := true
		rowBase := r * g.cols
		for c := 0; c < g.cols; c++ {
			if g.rocks[rowBase+c] {
				clear = false
				break
			}
		}
		if clear {
			clearRow = r
			break
		}
	}
	if clearRow == -1 {
		return 0, false
	}

	clearCol := -1
	for c := 0; c < g.cols; c++ {
		clear := true
		for r := 0; r < g.rows; r++ {
			if g.rocks[r*g.cols+c] {
				clear = false
				break
			}
		}
		if clear {
			clearCol = c
			break
		}
	}
	if clearCol == -1 {
		return 0, false
	}

	total := g.rows * g.cols
	visited := make([]bool, total)
	startIdx := g.startR*g.cols + g.startC
	visited[startIdx] = true
	queue := make([]int, 1, total)
	queue[0] = startIdx

	var cntAll int64
	var cntParity [2]int64
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for head := 0; head < len(queue); head++ {
		u := queue[head]
		r := u / g.cols
		c := u % g.cols
		cntAll++
		cntParity[(r+c)&1]++

		for _, d := range dirs {
			nr := day21ModPos(r+d[0], g.rows)
			nc := day21ModPos(c+d[1], g.cols)
			v := nr*g.cols + nc
			if g.rocks[v] || visited[v] {
				continue
			}
			visited[v] = true
			queue = append(queue, v)
		}
	}

	if !visited[clearRow*g.cols+clearCol] {
		return 0, false
	}

	scale := (period / int64(g.rows)) * (period / int64(g.cols))
	if g.rows%2 == 0 && g.cols%2 == 0 {
		targetMod := (g.startR + g.startC + int(steps&1)) & 1
		return 4 * scale * cntParity[targetMod], true
	}
	return 2 * scale * cntAll, true
}

func evalDay21Quadratic(y0, d1, d2, t int64) (int64, error) {
	bigT := big.NewInt(t)
	bigTm1 := big.NewInt(t - 1)

	quad := new(big.Int).Mul(bigT, bigTm1)
	quad.Rsh(quad, 1)
	quad.Mul(quad, big.NewInt(d2))

	lin := new(big.Int).Mul(bigT, big.NewInt(d1))

	res := big.NewInt(y0)
	res.Add(res, lin)
	res.Add(res, quad)

	if !res.IsInt64() {
		return 0, fmt.Errorf("y2023 day21: reachable count overflows int64")
	}
	return res.Int64(), nil
}

func countDay21InfiniteReachable(ctx context.Context, g day21Grid, steps int64) (int64, error) {
	if steps < 0 {
		return 0, fmt.Errorf("y2023 day21: negative step count %d", steps)
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if steps == 0 {
		return 1, nil
	}

	period := day21LCM(int64(g.rows), int64(g.cols))
	rem := steps % period
	expectedD2, hasExpectedD2 := day21ExpectedQuadraticD2(g, period, steps)

	initRad := int64(64)
	if candidate := rem + 4*period; candidate > initRad {
		if candidate > 1024 {
			candidate = 1024
		}
		initRad = candidate
	}
	if steps < initRad {
		initRad = steps
	}

	rad := int(initRad)
	side := 2*rad + 1
	visited := make([]bool, side*side)
	visited[rad*side+rad] = true

	growVisited := func(minRad int64) {
		newRad64 := int64(rad) * 2
		if newRad64 < minRad {
			newRad64 = minRad
		}
		if steps < newRad64 {
			newRad64 = steps
		}
		newRad := int(newRad64)
		newSide := 2*newRad + 1
		newVisited := make([]bool, newSide*newSide)
		shift := newRad - rad
		for r := 0; r < side; r++ {
			dstStart := (r+shift)*newSide + shift
			srcStart := r * side
			copy(newVisited[dstStart:dstStart+side], visited[srcStart:srcStart+side])
		}
		visited = newVisited
		rad = newRad
		side = newSide
	}

	counts := [2]int64{1, 0}
	curr := []day21Offset{{0, 0}}
	next := make([]day21Offset, 0, 16)
	vals := make([]int64, 0, 8)
	if rem == 0 {
		vals = append(vals, 1)
	}

	dirs := [4]day21Offset{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for d := int64(1); ; d++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if d > int64(rad) {
			growVisited(d)
		}

		next = next[:0]
		for i, u := range curr {
			if i&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return 0, err
				}
			}
			for _, dir := range dirs {
				ndr := u.dr + dir.dr
				ndc := u.dc + dir.dc
				vIdx := (int(ndr)+rad)*side + (int(ndc) + rad)
				if visited[vIdx] {
					continue
				}
				r := day21ModPos(g.startR+int(ndr), g.rows)
				c := day21ModPos(g.startC+int(ndc), g.cols)
				if g.rocks[r*g.cols+c] {
					continue
				}
				visited[vIdx] = true
				next = append(next, day21Offset{ndr, ndc})
			}
		}

		counts[d&1] += int64(len(next))
		curr, next = next, curr

		if len(curr) == 0 {
			if counts[1] == 0 {
				return 0, nil
			}
			return counts[steps&1], nil
		}
		if d == steps {
			return counts[d&1], nil
		}

		if d >= rem && (d-rem)%period == 0 {
			vals = append(vals, counts[d&1])
			n := len(vals)
			if hasExpectedD2 && n >= 4 {
				d2Prev := vals[n-2] - 2*vals[n-3] + vals[n-4]
				d2Curr := vals[n-1] - 2*vals[n-2] + vals[n-3]
				if d2Prev == expectedD2 && d2Curr == expectedD2 {
					k0 := int64(n - 4)
					t := (steps / period) - k0
					return evalDay21Quadratic(vals[n-4], vals[n-3]-vals[n-4], expectedD2, t)
				}
			} else if !hasExpectedD2 && n >= 5 {
				d2A := vals[n-3] - 2*vals[n-4] + vals[n-5]
				d2B := vals[n-2] - 2*vals[n-3] + vals[n-4]
				d2C := vals[n-1] - 2*vals[n-2] + vals[n-3]
				if d2A == d2B && d2B == d2C {
					k0 := int64(n - 5)
					t := (steps / period) - k0
					return evalDay21Quadratic(vals[n-5], vals[n-4]-vals[n-5], d2C, t)
				}
			}
		}
	}
}
