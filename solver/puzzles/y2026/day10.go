package y2026

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"sort"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 10, 1, solveDay10Part1)
	registry.Register(2026, 10, 2, solveDay10Part2)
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

const (
	day10MaxSinglePairPDBEntries = 250_000
	day10MaxTotalPairPDBEntries  = 4_000_000
	day10ExactTwoRobotMaxEntries = 2_000_000
	day10MaxSingleTripleEntries  = 350_000
	day10MaxTotalTripleEntries   = 3_000_000
	day10TriplePDBTriggerPops    = 25_000
)

type day10BroadcastComp struct {
	cells       []day10Pos
	isShelter   []bool
	shelters    []int
	startRobots []int
	move        [][4]int
	dist1       []int
	preds       [4][][2]int
	predCount   [4][]uint8
}

type day10PairPDB struct {
	i    int
	j    int
	nj   int
	dist []int32
}

type day10TriplePDB struct {
	i    int
	j    int
	k    int
	nj   int
	nk   int
	dist []int32
}

type day10SharedGroup struct {
	comp  *day10BroadcastComp
	start int
	count int
}

type day10Part2Solver struct {
	isolated []*day10BroadcastComp
	shared   []day10SharedGroup
	slotComp []*day10BroadcastComp
	pairPDBs []day10PairPDB
	triples  []day10TriplePDB

	// Scratch buffers used during step() for shared components.
	sharedScratch []int
	sharedSettled []bool
	sharedNew     []int
}

func solveDay10Part2(ctx context.Context, input string) (string, error) {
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
		regCost, err := solveDay10RegionPart2(ctx, reg)
		if err != nil {
			return "", err
		}
		regCostBig.SetInt64(regCost)
		product.Mul(product, regCostBig)
	}

	return product.String(), nil
}

func solveDay10RegionPart2(ctx context.Context, reg day10Region) (int64, error) {
	return solveDay10RegionPart2WithTrigger(ctx, reg, day10TriplePDBTriggerPops)
}

func decomposeDay10BroadcastComponents(ctx context.Context, reg day10Region) ([]*day10BroadcastComp, []*day10BroadcastComp, error) {
	rows := len(reg.grid)
	cellID := make([][]int, rows)
	for r := 0; r < rows; r++ {
		cols := len(reg.grid[r])
		cellID[r] = make([]int, cols)
		for c := 0; c < cols; c++ {
			cellID[r][c] = -1
		}
	}

	var isolated []*day10BroadcastComp
	var shared []*day10BroadcastComp
	var ffQueue []day10Pos
	var bfsQueue []day10BFSNode

	for _, startRobot := range reg.robots {
		if cellID[startRobot.r][startRobot.c] >= 0 {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}

		ffQueue = ffQueue[:0]
		cellID[startRobot.r][startRobot.c] = 0
		ffQueue = append(ffQueue, startRobot)

		for head := 0; head < len(ffQueue); head++ {
			if head&255 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, nil, err
				}
			}
			cur := ffQueue[head]
			for _, d := range day10Dirs {
				nr, nc := cur.r+d.r, cur.c+d.c
				if nr < 0 || nr >= rows || nc < 0 || nc >= len(reg.grid[nr]) {
					continue
				}
				if reg.grid[nr][nc] == '#' || cellID[nr][nc] >= 0 {
					continue
				}
				cellID[nr][nc] = len(ffQueue)
				ffQueue = append(ffQueue, day10Pos{r: nr, c: nc})
			}
		}

		n := len(ffQueue)
		cells := make([]day10Pos, n)
		copy(cells, ffQueue)
		isShelter := make([]bool, n)
		var shelters []int
		var startRobots []int

		for id, p := range cells {
			switch reg.grid[p.r][p.c] {
			case '@':
				startRobots = append(startRobots, id)
			case 'S':
				isShelter[id] = true
				shelters = append(shelters, id)
			}
		}

		if len(startRobots) == 0 {
			continue
		}
		if len(startRobots) > len(shelters) {
			return nil, nil, fmt.Errorf("y2026 day10: connected component has %d robots but only %d shelters", len(startRobots), len(shelters))
		}
		sort.Ints(startRobots)

		move := make([][4]int, n)
		for u, p := range cells {
			for dIdx, d := range day10Dirs {
				nr, nc := p.r+d.r, p.c+d.c
				if nr >= 0 && nr < rows && nc >= 0 && nc < len(reg.grid[nr]) && cellID[nr][nc] >= 0 {
					move[u][dIdx] = cellID[nr][nc]
				} else {
					move[u][dIdx] = u
				}
			}
		}

		dist1 := make([]int, n)
		for i := range dist1 {
			dist1[i] = -1
		}
		bfsQueue = bfsQueue[:0]
		for _, s := range shelters {
			dist1[s] = 0
			bfsQueue = append(bfsQueue, day10BFSNode{r: s, d: 0})
		}
		// Compute single-robot distances via backward BFS along move transitions.
		var preds [4][][2]int
		var predCount [4][]uint8
		for dIdx := 0; dIdx < 4; dIdx++ {
			preds[dIdx] = make([][2]int, n)
			predCount[dIdx] = make([]uint8, n)
			for u := 0; u < n; u++ {
				v := move[u][dIdx]
				idx := predCount[dIdx][v]
				preds[dIdx][v][idx] = u
				predCount[dIdx][v] = idx + 1
			}
		}

		for head := 0; head < len(bfsQueue); head++ {
			if head&255 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, nil, err
				}
			}
			cur := bfsQueue[head]
			u := cur.r
			nd := cur.d + 1
			for dIdx := 0; dIdx < 4; dIdx++ {
				cnt := predCount[dIdx][u]
				for k := uint8(0); k < cnt; k++ {
					p := preds[dIdx][u][k]
					if dist1[p] < 0 {
						dist1[p] = nd
						bfsQueue = append(bfsQueue, day10BFSNode{r: p, d: nd})
					}
				}
			}
		}

		for _, rID := range startRobots {
			if dist1[rID] < 0 {
				p := cells[rID]
				return nil, nil, fmt.Errorf("y2026 day10: robot at (%d,%d) cannot reach any shelter", p.r, p.c)
			}
		}

		comp := &day10BroadcastComp{
			cells:       cells,
			isShelter:   isShelter,
			shelters:    shelters,
			startRobots: startRobots,
			move:        move,
			dist1:       dist1,
			preds:       preds,
			predCount:   predCount,
		}
		if len(startRobots) == 1 {
			isolated = append(isolated, comp)
		} else {
			shared = append(shared, comp)
		}
	}

	return isolated, shared, nil
}

func areIsolatedCompsIsomorphic(a, b *day10BroadcastComp) bool {
	n := len(a.cells)
	if n != len(b.cells) || len(a.shelters) != len(b.shelters) {
		return false
	}
	if a.dist1[a.startRobots[0]] != b.dist1[b.startRobots[0]] {
		return false
	}

	mapAtoB := make([]int, n)
	mapBtoA := make([]int, n)
	for i := 0; i < n; i++ {
		mapAtoB[i] = -1
		mapBtoA[i] = -1
	}

	sA := a.startRobots[0]
	sB := b.startRobots[0]
	if a.isShelter[sA] != b.isShelter[sB] {
		return false
	}
	mapAtoB[sA] = sB
	mapBtoA[sB] = sA
	queue := []int{sA}

	for head := 0; head < len(queue); head++ {
		ua := queue[head]
		ub := mapAtoB[ua]
		for d := 0; d < 4; d++ {
			va := a.move[ua][d]
			vb := b.move[ub][d]
			if mapAtoB[va] >= 0 {
				if mapAtoB[va] != vb {
					return false
				}
				continue
			}
			if mapBtoA[vb] >= 0 {
				return false
			}
			if a.isShelter[va] != b.isShelter[vb] {
				return false
			}
			mapAtoB[va] = vb
			mapBtoA[vb] = va
			queue = append(queue, va)
		}
	}

	return len(queue) == n
}

func deduplicateIsolatedComps(isolated []*day10BroadcastComp) []*day10BroadcastComp {
	if len(isolated) <= 1 {
		return isolated
	}
	unique := make([]*day10BroadcastComp, 0, len(isolated))
	for _, cand := range isolated {
		dup := false
		for _, existing := range unique {
			if areIsolatedCompsIsomorphic(existing, cand) {
				dup = true
				break
			}
		}
		if !dup {
			unique = append(unique, cand)
		}
	}
	return unique
}

func buildDay10PairPDB(ctx context.Context, a, b *day10BroadcastComp) ([]int32, error) {
	na := len(a.cells)
	nb := len(b.cells)
	dist := make([]int32, na*nb)
	for i := range dist {
		dist[i] = -1
	}

	queue := make([]int, 0, len(a.shelters)*len(b.shelters)*4)
	for _, sa := range a.shelters {
		base := sa * nb
		for _, sb := range b.shelters {
			idx := base + sb
			dist[idx] = 0
			queue = append(queue, idx)
		}
	}

	for head := 0; head < len(queue); head++ {
		if head&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		idx := queue[head]
		ua := idx / nb
		ub := idx % nb
		nd := dist[idx] + 1
		for d := 0; d < 4; d++ {
			ca := a.predCount[d][ua]
			cb := b.predCount[d][ub]
			for ia := uint8(0); ia < ca; ia++ {
				pa := a.preds[d][ua][ia]
				base := pa * nb
				for ib := uint8(0); ib < cb; ib++ {
					pb := b.preds[d][ub][ib]
					nidx := base + pb
					if dist[nidx] < 0 {
						dist[nidx] = nd
						queue = append(queue, nidx)
					}
				}
			}
		}
	}

	return dist, nil
}

func buildDay10TriplePDB(ctx context.Context, a, b, c *day10BroadcastComp) ([]int32, error) {
	na := len(a.cells)
	nb := len(b.cells)
	nc := len(c.cells)
	nbc := nb * nc
	dist := make([]int32, na*nbc)
	for i := range dist {
		dist[i] = -1
	}

	queue := make([]int, 0, len(a.shelters)*len(b.shelters)*len(c.shelters)*4)
	for _, sa := range a.shelters {
		baseA := sa * nbc
		for _, sb := range b.shelters {
			baseAB := baseA + sb*nc
			for _, sc := range c.shelters {
				idx := baseAB + sc
				dist[idx] = 0
				queue = append(queue, idx)
			}
		}
	}

	for head := 0; head < len(queue); head++ {
		if head&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		idx := queue[head]
		ua := idx / nbc
		rem := idx % nbc
		ub := rem / nc
		uc := rem % nc
		nd := dist[idx] + 1
		for d := 0; d < 4; d++ {
			ca := a.predCount[d][ua]
			cb := b.predCount[d][ub]
			cc := c.predCount[d][uc]
			for ia := uint8(0); ia < ca; ia++ {
				pa := a.preds[d][ua][ia]
				baseA := pa * nbc
				for ib := uint8(0); ib < cb; ib++ {
					pb := b.preds[d][ub][ib]
					baseAB := baseA + pb*nc
					for ic := uint8(0); ic < cc; ic++ {
						pc := c.preds[d][uc][ic]
						nidx := baseAB + pc
						if dist[nidx] < 0 {
							dist[nidx] = nd
							queue = append(queue, nidx)
						}
					}
				}
			}
		}
	}

	return dist, nil
}

func (s *day10Part2Solver) isGoal(pos []int) bool {
	for i, u := range pos {
		if !s.slotComp[i].isShelter[u] {
			return false
		}
	}
	return true
}

func (s *day10Part2Solver) heuristic(pos []int) int {
	h := 0
	for i, u := range pos {
		d := s.slotComp[i].dist1[u]
		if d < 0 {
			return -1
		}
		if d > h {
			h = d
		}
	}
	for idx := range s.pairPDBs {
		p := &s.pairPDBs[idx]
		d := int(p.dist[pos[p.i]*p.nj+pos[p.j]])
		if d < 0 {
			return -1
		}
		if d > h {
			h = d
		}
	}
	for idx := range s.triples {
		tr := &s.triples[idx]
		d := int(tr.dist[(pos[tr.i]*tr.nj+pos[tr.j])*tr.nk+pos[tr.k]])
		if d < 0 {
			return -1
		}
		if d > h {
			h = d
		}
	}
	return h
}

func (s *day10Part2Solver) step(cur []int, dir int, next []int) bool {
	changed := false
	for i, comp := range s.isolated {
		nv := comp.move[cur[i]][dir]
		next[i] = nv
		if nv != cur[i] {
			changed = true
		}
	}

	for gIdx := range s.shared {
		grp := &s.shared[gIdx]
		comp := grp.comp
		off := grp.start
		cnt := grp.count

		ordered := s.sharedScratch[:cnt]
		copy(ordered, cur[off:off+cnt])

		// Sort front-to-back along dir so leading robots vacate cells before trailing ones.
		for a := 1; a < cnt; a++ {
			v := ordered[a]
			pv := comp.cells[v]
			b := a - 1
			for b >= 0 {
				pu := comp.cells[ordered[b]]
				var vBeforeU bool
				switch dir {
				case 0: // up
					vBeforeU = pv.r < pu.r || (pv.r == pu.r && pv.c < pu.c)
				case 1: // down
					vBeforeU = pv.r > pu.r || (pv.r == pu.r && pv.c < pu.c)
				case 2: // left
					vBeforeU = pv.c < pu.c || (pv.c == pu.c && pv.r < pu.r)
				default: // right
					vBeforeU = pv.c > pu.c || (pv.c == pu.c && pv.r < pu.r)
				}
				if !vBeforeU {
					break
				}
				ordered[b+1] = ordered[b]
				b--
			}
			ordered[b+1] = v
		}

		settled := s.sharedSettled
		newPos := s.sharedNew[:cnt]
		for k := 0; k < cnt; k++ {
			u := ordered[k]
			cand := comp.move[u][dir]
			if settled[cand] {
				cand = u
			}
			settled[cand] = true
			newPos[k] = cand
		}
		for k := 0; k < cnt; k++ {
			settled[newPos[k]] = false
		}

		// Canonical ascending sort for indistinguishable robots in the shared component.
		for a := 1; a < cnt; a++ {
			v := newPos[a]
			b := a - 1
			for b >= 0 && newPos[b] > v {
				newPos[b+1] = newPos[b]
				b--
			}
			newPos[b+1] = v
		}

		for k := 0; k < cnt; k++ {
			next[off+k] = newPos[k]
			if newPos[k] != cur[off+k] {
				changed = true
			}
		}
	}

	return changed
}

func runDay10Part2AStar[K comparable](
	ctx context.Context,
	solver *day10Part2Solver,
	startPos []int,
	maxPops int,
	encode func([]int) K,
	decode func(K, []int),
) (int64, bool, error) {
	if solver.isGoal(startPos) {
		return 0, false, nil
	}
	startH := solver.heuristic(startPos)
	if startH < 0 {
		return 0, false, fmt.Errorf("y2026 day10: broadcast region has no valid shelter configuration")
	}

	const closedBit = uint32(1) << 31
	bestG := make(map[K]uint32, 1024)
	buckets := make([][]K, startH+64)

	startKey := encode(startPos)
	bestG[startKey] = 1
	buckets[startH] = append(buckets[startH], startKey)

	numSlots := len(startPos)
	curPos := make([]int, numSlots)
	nextPos := make([]int, numSlots)
	curF := startH
	pops := 0

	for curF < len(buckets) {
		for curF < len(buckets) && len(buckets[curF]) == 0 {
			buckets[curF] = nil
			curF++
		}
		if curF >= len(buckets) {
			break
		}

		q := buckets[curF]
		key := q[len(q)-1]
		buckets[curF] = q[:len(q)-1]

		entry := bestG[key]
		if entry&closedBit != 0 {
			continue
		}
		g := int(entry - 1)
		bestG[key] = entry | closedBit

		pops++
		if pops&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, false, err
			}
		}
		if maxPops > 0 && pops > maxPops {
			return 0, true, nil
		}

		decode(key, curPos)
		if solver.isGoal(curPos) {
			return int64(g), false, nil
		}

		for dir := 0; dir < 4; dir++ {
			if !solver.step(curPos, dir, nextPos) {
				continue
			}
			nh := solver.heuristic(nextPos)
			if nh < 0 {
				continue
			}
			ng := g + 1
			if nh == 0 && ng == curF && solver.isGoal(nextPos) {
				return int64(ng), false, nil
			}
			nkey := encode(nextPos)
			old := bestG[nkey]
			if old != 0 && (old&closedBit != 0 || int(old-1) <= ng) {
				continue
			}
			bestG[nkey] = uint32(ng + 1)
			nf := ng + nh
			if nf >= len(buckets) {
				grow := make([][]K, nf+64)
				copy(grow, buckets)
				buckets = grow
			}
			buckets[nf] = append(buckets[nf], nkey)
		}
	}

	return 0, false, fmt.Errorf("y2026 day10: broadcast region is unsolvable")
}

func runDay10Part2AStarAutoKey(
	ctx context.Context,
	solver *day10Part2Solver,
	startPos []int,
	maxPops int,
) (int64, bool, error) {
	numSlots := len(startPos)
	slotBits := make([]int, numSlots)
	maxCells := 0
	totalBits := 0
	for i, comp := range solver.slotComp {
		n := len(comp.cells)
		if n > maxCells {
			maxCells = n
		}
		b := bits.Len(uint(n - 1))
		if b == 0 {
			b = 1
		}
		slotBits[i] = b
		totalBits += b
	}

	if totalBits <= 64 {
		shifts := make([]uint, numSlots)
		masks := make([]uint64, numSlots)
		var shift uint
		for i, b := range slotBits {
			shifts[i] = shift
			masks[i] = (uint64(1) << b) - 1
			shift += uint(b)
		}
		encode := func(pos []int) uint64 {
			var k uint64
			for i, v := range pos {
				k |= uint64(v) << shifts[i]
			}
			return k
		}
		decode := func(k uint64, out []int) {
			for i := range out {
				out[i] = int((k >> shifts[i]) & masks[i])
			}
		}
		return runDay10Part2AStar(ctx, solver, startPos, maxPops, encode, decode)
	}

	// Check if slots pack without splitting into two uint64 words.
	wordIdx := make([]int, numSlots)
	shifts := make([]uint, numSlots)
	masks := make([]uint64, numSlots)
	wBits := [2]int{0, 0}
	fitsTwoWords := true
	for i, b := range slotBits {
		if wBits[0]+b <= 64 {
			wordIdx[i] = 0
			shifts[i] = uint(wBits[0])
			wBits[0] += b
		} else if wBits[1]+b <= 64 {
			wordIdx[i] = 1
			shifts[i] = uint(wBits[1])
			wBits[1] += b
		} else {
			fitsTwoWords = false
			break
		}
		masks[i] = (uint64(1) << b) - 1
	}

	if fitsTwoWords {
		encode := func(pos []int) [2]uint64 {
			var k [2]uint64
			for i, v := range pos {
				k[wordIdx[i]] |= uint64(v) << shifts[i]
			}
			return k
		}
		decode := func(k [2]uint64, out []int) {
			for i := range out {
				out[i] = int((k[wordIdx[i]] >> shifts[i]) & masks[i])
			}
		}
		return runDay10Part2AStar(ctx, solver, startPos, maxPops, encode, decode)
	}

	if maxCells <= 65535 {
		buf := make([]byte, numSlots*2)
		encode := func(pos []int) string {
			for i, v := range pos {
				buf[2*i] = byte(v)
				buf[2*i+1] = byte(v >> 8)
			}
			return string(buf)
		}
		decode := func(k string, out []int) {
			for i := range out {
				out[i] = int(k[2*i]) | (int(k[2*i+1]) << 8)
			}
		}
		return runDay10Part2AStar(ctx, solver, startPos, maxPops, encode, decode)
	}

	buf := make([]byte, numSlots*4)
	encode := func(pos []int) string {
		for i, v := range pos {
			off := 4 * i
			buf[off] = byte(v)
			buf[off+1] = byte(v >> 8)
			buf[off+2] = byte(v >> 16)
			buf[off+3] = byte(v >> 24)
		}
		return string(buf)
	}
	decode := func(k string, out []int) {
		for i := range out {
			off := 4 * i
			out[i] = int(k[off]) | (int(k[off+1]) << 8) | (int(k[off+2]) << 16) | (int(k[off+3]) << 24)
		}
	}
	return runDay10Part2AStar(ctx, solver, startPos, maxPops, encode, decode)
}

func solveDay10RegionPart2WithTrigger(ctx context.Context, reg day10Region, tripleTriggerPops int) (int64, error) {
	isolated, shared, err := decomposeDay10BroadcastComponents(ctx, reg)
	if err != nil {
		return 0, err
	}
	isolated = deduplicateIsolatedComps(isolated)

	if len(isolated) == 0 && len(shared) == 0 {
		return 0, fmt.Errorf("y2026 day10: region has no active robots")
	}

	if len(shared) == 0 {
		if len(isolated) == 1 {
			c0 := isolated[0]
			return int64(c0.dist1[c0.startRobots[0]]), nil
		}
		if len(isolated) == 2 {
			c0, c1 := isolated[0], isolated[1]
			if len(c0.cells)*len(c1.cells) <= day10ExactTwoRobotMaxEntries {
				dist, err := buildDay10PairPDB(ctx, c0, c1)
				if err != nil {
					return 0, err
				}
				ans := dist[c0.startRobots[0]*len(c1.cells)+c1.startRobots[0]]
				if ans < 0 {
					return 0, fmt.Errorf("y2026 day10: broadcast region is unsolvable")
				}
				return int64(ans), nil
			}
		}
	}

	numIsolated := len(isolated)
	totalSlots := numIsolated
	maxSharedCells := 0
	maxSharedRobots := 0
	for _, c := range shared {
		totalSlots += len(c.startRobots)
		if len(c.cells) > maxSharedCells {
			maxSharedCells = len(c.cells)
		}
		if len(c.startRobots) > maxSharedRobots {
			maxSharedRobots = len(c.startRobots)
		}
	}

	slotComp := make([]*day10BroadcastComp, 0, totalSlots)
	startPos := make([]int, 0, totalSlots)
	for _, c := range isolated {
		slotComp = append(slotComp, c)
		startPos = append(startPos, c.startRobots[0])
	}
	sharedGroups := make([]day10SharedGroup, 0, len(shared))
	for _, c := range shared {
		grp := day10SharedGroup{
			comp:  c,
			start: len(startPos),
			count: len(c.startRobots),
		}
		sharedGroups = append(sharedGroups, grp)
		for _, rID := range c.startRobots {
			slotComp = append(slotComp, c)
			startPos = append(startPos, rID)
		}
	}

	// Build pairwise PDBs ONLY over isolated components (shared components can have bumper interactions).
	var pairPDBs []day10PairPDB
	pairStartDist := make(map[[2]int]int)
	totalPairEntries := 0
	for i := 0; i < numIsolated; i++ {
		ni := len(isolated[i].cells)
		for j := i + 1; j < numIsolated; j++ {
			nj := len(isolated[j].cells)
			entries := ni * nj
			if entries > day10MaxSinglePairPDBEntries {
				continue
			}
			if totalPairEntries+entries > day10MaxTotalPairPDBEntries {
				continue
			}
			dist, err := buildDay10PairPDB(ctx, isolated[i], isolated[j])
			if err != nil {
				return 0, err
			}
			sd := int(dist[isolated[i].startRobots[0]*nj+isolated[j].startRobots[0]])
			if sd < 0 {
				return 0, fmt.Errorf("y2026 day10: broadcast region is unsolvable for robot pair (%d,%d)", i, j)
			}
			pairPDBs = append(pairPDBs, day10PairPDB{
				i:    i,
				j:    j,
				nj:   nj,
				dist: dist,
			})
			pairStartDist[[2]int{i, j}] = sd
			totalPairEntries += entries
		}
	}

	solver := &day10Part2Solver{
		isolated:      isolated,
		shared:        sharedGroups,
		slotComp:      slotComp,
		pairPDBs:      pairPDBs,
		sharedScratch: make([]int, maxSharedRobots),
		sharedSettled: make([]bool, maxSharedCells),
		sharedNew:     make([]int, maxSharedRobots),
	}

	type tripleCandidate struct {
		a       int
		b       int
		c       int
		entries int
		score   int
	}
	var tripleCandidates []tripleCandidate
	if numIsolated >= 4 {
		getPairScore := func(a, b int) int {
			if d, ok := pairStartDist[[2]int{a, b}]; ok {
				return d
			}
			da := isolated[a].dist1[isolated[a].startRobots[0]]
			db := isolated[b].dist1[isolated[b].startRobots[0]]
			if da > db {
				return da
			}
			return db
		}
		for a := 0; a < numIsolated; a++ {
			na := len(isolated[a].cells)
			for b := a + 1; b < numIsolated; b++ {
				nab := na * len(isolated[b].cells)
				if nab > day10MaxSingleTripleEntries {
					continue
				}
				for c := b + 1; c < numIsolated; c++ {
					entries := nab * len(isolated[c].cells)
					if entries > day10MaxSingleTripleEntries {
						continue
					}
					score := getPairScore(a, b) + getPairScore(a, c) + getPairScore(b, c)
					tripleCandidates = append(tripleCandidates, tripleCandidate{
						a:       a,
						b:       b,
						c:       c,
						entries: entries,
						score:   score,
					})
				}
			}
		}
	}

	if len(tripleCandidates) > 0 && tripleTriggerPops > 0 {
		ans, limitHit, err := runDay10Part2AStarAutoKey(ctx, solver, startPos, tripleTriggerPops)
		if err != nil {
			return 0, err
		}
		if !limitHit {
			return ans, nil
		}

		sort.Slice(tripleCandidates, func(i, j int) bool {
			if tripleCandidates[i].score != tripleCandidates[j].score {
				return tripleCandidates[i].score > tripleCandidates[j].score
			}
			if tripleCandidates[i].entries != tripleCandidates[j].entries {
				return tripleCandidates[i].entries < tripleCandidates[j].entries
			}
			if tripleCandidates[i].a != tripleCandidates[j].a {
				return tripleCandidates[i].a < tripleCandidates[j].a
			}
			if tripleCandidates[i].b != tripleCandidates[j].b {
				return tripleCandidates[i].b < tripleCandidates[j].b
			}
			return tripleCandidates[i].c < tripleCandidates[j].c
		})

		totalTripleEntries := 0
		for _, tc := range tripleCandidates {
			if totalTripleEntries+tc.entries > day10MaxTotalTripleEntries {
				continue
			}
			ca, cb, cc := isolated[tc.a], isolated[tc.b], isolated[tc.c]
			dist, err := buildDay10TriplePDB(ctx, ca, cb, cc)
			if err != nil {
				return 0, err
			}
			nb := len(cb.cells)
			nc := len(cc.cells)
			startIdx := (ca.startRobots[0]*nb+cb.startRobots[0])*nc + cc.startRobots[0]
			if dist[startIdx] < 0 {
				return 0, fmt.Errorf("y2026 day10: broadcast region is unsolvable for robot triple (%d,%d,%d)", tc.a, tc.b, tc.c)
			}
			solver.triples = append(solver.triples, day10TriplePDB{
				i:    tc.a,
				j:    tc.b,
				k:    tc.c,
				nj:   nb,
				nk:   nc,
				dist: dist,
			})
			totalTripleEntries += tc.entries
		}
	}

	ans, _, err := runDay10Part2AStarAutoKey(ctx, solver, startPos, 0)
	if err != nil {
		return 0, err
	}
	return ans, nil
}
