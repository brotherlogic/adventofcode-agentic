package y2026

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 10, 1, solveDay10Part1)
}

type day10Pos struct {
	r int
	c int
}

type day10BFSNode struct {
	r int
	c int
	d int
}

type day10Region struct {
	grid     [][]byte
	robots   []day10Pos
	shelters []day10Pos
}

var day10Dirs = [4]day10Pos{
	{r: -1, c: 0},
	{r: 1, c: 0},
	{r: 0, c: -1},
	{r: 0, c: 1},
}

func parseDay10Regions(ctx context.Context, input string) ([]day10Region, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	var regions []day10Region
	var curLines []string

	flushRegion := func() error {
		if len(curLines) == 0 {
			return nil
		}
		regIdx := len(regions) + 1
		grid := make([][]byte, len(curLines))
		var robots []day10Pos
		var shelters []day10Pos

		for r, line := range curLines {
			if r&63 == 0 {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			row := make([]byte, len(line))
			for c := 0; c < len(line); c++ {
				ch := line[c]
				switch ch {
				case '.', '#':
				case '@':
					robots = append(robots, day10Pos{r: r, c: c})
				case 'S':
					shelters = append(shelters, day10Pos{r: r, c: c})
				default:
					return fmt.Errorf("y2026 day10: region %d line %d col %d: invalid character %q", regIdx, r+1, c+1, ch)
				}
				row[c] = ch
			}
			grid[r] = row
		}

		if len(robots) == 0 {
			return fmt.Errorf("y2026 day10: region %d has no robots", regIdx)
		}
		if len(shelters) < len(robots) {
			return fmt.Errorf("y2026 day10: region %d has %d robots but only %d shelters", regIdx, len(robots), len(shelters))
		}

		regions = append(regions, day10Region{
			grid:     grid,
			robots:   robots,
			shelters: shelters,
		})
		curLines = nil
		return nil
	}

	for i, line := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if strings.TrimSpace(line) == "" {
			if err := flushRegion(); err != nil {
				return nil, err
			}
			continue
		}
		curLines = append(curLines, line)
	}
	if err := flushRegion(); err != nil {
		return nil, err
	}

	if len(regions) == 0 {
		return nil, fmt.Errorf("y2026 day10: empty input (no regions found)")
	}

	return regions, nil
}

func solveDay10Region(ctx context.Context, reg day10Region) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	rows := len(reg.grid)
	compVisited := make([][]bool, rows)
	visitStamp := make([][]int, rows)
	shelterIdx := make([][]int, rows)
	for r := 0; r < rows; r++ {
		cols := len(reg.grid[r])
		compVisited[r] = make([]bool, cols)
		visitStamp[r] = make([]int, cols)
		shelterIdx[r] = make([]int, cols)
		for c := 0; c < cols; c++ {
			shelterIdx[r][c] = -1
		}
	}

	stamp := 0
	var ffQueue []day10Pos
	var bfsQueue []day10BFSNode
	var compRobots []day10Pos
	var compShelters []day10Pos
	var totalCost int64

	for _, startRobot := range reg.robots {
		if compVisited[startRobot.r][startRobot.c] {
			continue
		}
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		compRobots = compRobots[:0]
		compShelters = compShelters[:0]
		ffQueue = ffQueue[:0]

		compVisited[startRobot.r][startRobot.c] = true
		ffQueue = append(ffQueue, startRobot)

		for head := 0; head < len(ffQueue); head++ {
			if head&255 == 0 {
				if err := ctx.Err(); err != nil {
					return 0, err
				}
			}
			cur := ffQueue[head]
			switch reg.grid[cur.r][cur.c] {
			case '@':
				compRobots = append(compRobots, cur)
			case 'S':
				shelterIdx[cur.r][cur.c] = len(compShelters)
				compShelters = append(compShelters, cur)
			}

			for _, d := range day10Dirs {
				nr, nc := cur.r+d.r, cur.c+d.c
				if nr < 0 || nr >= rows || nc < 0 || nc >= len(reg.grid[nr]) {
					continue
				}
				if compVisited[nr][nc] || reg.grid[nr][nc] == '#' {
					continue
				}
				compVisited[nr][nc] = true
				ffQueue = append(ffQueue, day10Pos{r: nr, c: nc})
			}
		}

		k := len(compRobots)
		m := len(compShelters)
		if k == 0 {
			continue
		}
		if k > m {
			return 0, fmt.Errorf("y2026 day10: connected component has %d robots but only %d shelters", k, m)
		}

		if k == 1 {
			stamp++
			bfsQueue = bfsQueue[:0]
			sr := compRobots[0]
			visitStamp[sr.r][sr.c] = stamp
			bfsQueue = append(bfsQueue, day10BFSNode{r: sr.r, c: sr.c, d: 0})

			found := false
			for head := 0; head < len(bfsQueue); head++ {
				if head&255 == 0 {
					if err := ctx.Err(); err != nil {
						return 0, err
					}
				}
				cur := bfsQueue[head]
				if reg.grid[cur.r][cur.c] == 'S' {
					totalCost += int64(cur.d)
					found = true
					break
				}
				for _, d := range day10Dirs {
					nr, nc := cur.r+d.r, cur.c+d.c
					if nr < 0 || nr >= rows || nc < 0 || nc >= len(reg.grid[nr]) {
						continue
					}
					if visitStamp[nr][nc] == stamp || reg.grid[nr][nc] == '#' {
						continue
					}
					visitStamp[nr][nc] = stamp
					bfsQueue = append(bfsQueue, day10BFSNode{r: nr, c: nc, d: cur.d + 1})
				}
			}
			if !found {
				return 0, fmt.Errorf("y2026 day10: robot at (%d,%d) cannot reach any shelter", sr.r, sr.c)
			}
			continue
		}

		cost := make([][]int, k)
		for i, sr := range compRobots {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
			cost[i] = make([]int, m)
			stamp++
			bfsQueue = bfsQueue[:0]
			visitStamp[sr.r][sr.c] = stamp
			bfsQueue = append(bfsQueue, day10BFSNode{r: sr.r, c: sr.c, d: 0})

			foundShelters := 0
			for head := 0; head < len(bfsQueue) && foundShelters < m; head++ {
				if head&255 == 0 {
					if err := ctx.Err(); err != nil {
						return 0, err
					}
				}
				cur := bfsQueue[head]
				if reg.grid[cur.r][cur.c] == 'S' {
					sIdx := shelterIdx[cur.r][cur.c]
					cost[i][sIdx] = cur.d
					foundShelters++
					if foundShelters == m {
						break
					}
				}
				for _, d := range day10Dirs {
					nr, nc := cur.r+d.r, cur.c+d.c
					if nr < 0 || nr >= rows || nc < 0 || nc >= len(reg.grid[nr]) {
						continue
					}
					if visitStamp[nr][nc] == stamp || reg.grid[nr][nc] == '#' {
						continue
					}
					visitStamp[nr][nc] = stamp
					bfsQueue = append(bfsQueue, day10BFSNode{r: nr, c: nc, d: cur.d + 1})
				}
			}
			if foundShelters != m {
				return 0, fmt.Errorf("y2026 day10: robot at (%d,%d) reached %d of %d component shelters", sr.r, sr.c, foundShelters, m)
			}
		}

		compCost, err := minWeightMatching(ctx, cost)
		if err != nil {
			return 0, err
		}
		totalCost += compCost
	}

	return totalCost, nil
}

func minWeightMatching(ctx context.Context, cost [][]int) (int64, error) {
	k := len(cost)
	if k == 0 {
		return 0, nil
	}
	m := len(cost[0])
	if k > m {
		return 0, fmt.Errorf("y2026 day10: matching rows %d exceed cols %d", k, m)
	}

	const inf = math.MaxInt64 / 4
	u := make([]int64, k+1)
	v := make([]int64, m+1)
	p := make([]int, m+1)
	way := make([]int, m+1)
	minv := make([]int64, m+1)
	used := make([]bool, m+1)

	for i := 1; i <= k; i++ {
		if i&31 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		p[0] = i
		j0 := 0
		for j := 0; j <= m; j++ {
			minv[j] = inf
			used[j] = false
		}

		for {
			used[j0] = true
			i0 := p[j0]
			delta := int64(inf)
			j1 := 0
			row := cost[i0-1]
			for j := 1; j <= m; j++ {
				if !used[j] {
					cur := int64(row[j-1]) - u[i0] - v[j]
					if cur < minv[j] {
						minv[j] = cur
						way[j] = j0
					}
					if minv[j] < delta {
						delta = minv[j]
						j1 = j
					}
				}
			}
			for j := 0; j <= m; j++ {
				if used[j] {
					u[p[j]] += delta
					v[j] -= delta
				} else {
					minv[j] -= delta
				}
			}
			j0 = j1
			if p[j0] == 0 {
				break
			}
		}

		for {
			j1 := way[j0]
			p[j0] = p[j1]
			j0 = j1
			if j0 == 0 {
				break
			}
		}
	}

	var total int64
	matched := 0
	for j := 1; j <= m; j++ {
		if p[j] > 0 {
			total += int64(cost[p[j]-1][j-1])
			matched++
		}
	}
	if matched != k {
		return 0, fmt.Errorf("y2026 day10: incomplete matching (%d of %d)", matched, k)
	}
	return total, nil
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	regions, err := parseDay10Regions(ctx, input)
	if err != nil {
		return "", err
	}

	product := big.NewInt(1)
	regCostBig := new(big.Int)
	for _, reg := range regions {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		regCost, err := solveDay10Region(ctx, reg)
		if err != nil {
			return "", err
		}
		regCostBig.SetInt64(regCost)
		product.Mul(product, regCostBig)
	}

	return product.String(), nil
}
