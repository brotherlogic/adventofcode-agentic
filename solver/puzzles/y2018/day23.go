package y2018

import (
	"container/heap"
	"context"
	"fmt"
	"math/big"
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 23, 1, solveDay23Part1)
	registry.Register(2018, 23, 2, solveDay23Part2)
}

type day23Bot struct {
	x int64
	y int64
	z int64
	r int64
}

func parseDay23Line(line string, lineNum int) (day23Bot, error) {
	rest, ok := strings.CutPrefix(line, "pos=<")
	if !ok {
		return day23Bot{}, fmt.Errorf("y2018 day23: expected pos=<...> on line %d", lineNum)
	}

	coordPart, radiusPart, ok := strings.Cut(rest, ">")
	if !ok {
		return day23Bot{}, fmt.Errorf("y2018 day23: missing closing '>' on line %d", lineNum)
	}

	coords := strings.Split(coordPart, ",")
	if len(coords) != 3 {
		return day23Bot{}, fmt.Errorf("y2018 day23: expected 3 coordinates on line %d", lineNum)
	}

	x, err := strconv.ParseInt(strings.TrimSpace(coords[0]), 10, 64)
	if err != nil {
		return day23Bot{}, fmt.Errorf("y2018 day23: invalid x coordinate on line %d: %w", lineNum, err)
	}
	y, err := strconv.ParseInt(strings.TrimSpace(coords[1]), 10, 64)
	if err != nil {
		return day23Bot{}, fmt.Errorf("y2018 day23: invalid y coordinate on line %d: %w", lineNum, err)
	}
	z, err := strconv.ParseInt(strings.TrimSpace(coords[2]), 10, 64)
	if err != nil {
		return day23Bot{}, fmt.Errorf("y2018 day23: invalid z coordinate on line %d: %w", lineNum, err)
	}

	radiusPart = strings.TrimSpace(radiusPart)
	radiusPart, ok = strings.CutPrefix(radiusPart, ",")
	if !ok {
		return day23Bot{}, fmt.Errorf("y2018 day23: expected comma after '>' on line %d", lineNum)
	}
	radiusPart = strings.TrimSpace(radiusPart)
	radiusVal, ok := strings.CutPrefix(radiusPart, "r=")
	if !ok {
		return day23Bot{}, fmt.Errorf("y2018 day23: expected r= on line %d", lineNum)
	}

	r, err := strconv.ParseInt(strings.TrimSpace(radiusVal), 10, 64)
	if err != nil || r < 0 {
		return day23Bot{}, fmt.Errorf("y2018 day23: invalid radius on line %d", lineNum)
	}

	return day23Bot{x: x, y: y, z: z, r: r}, nil
}

func parseDay23Input(ctx context.Context, input string) ([]day23Bot, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	bots := make([]day23Bot, 0, len(lines))
	for i, raw := range lines {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		bot, err := parseDay23Line(line, i+1)
		if err != nil {
			return nil, err
		}
		bots = append(bots, bot)
	}

	if len(bots) == 0 {
		return nil, fmt.Errorf("y2018 day23: empty input")
	}
	return bots, nil
}

func day23AbsDiff(a, b int64) uint64 {
	if a >= b {
		return uint64(a) - uint64(b)
	}
	return uint64(b) - uint64(a)
}

func day23InRange(center, target day23Bot) bool {
	if center.r < 0 {
		return false
	}
	limit := uint64(center.r)
	dx := day23AbsDiff(center.x, target.x)
	if dx > limit {
		return false
	}
	limit -= dx
	dy := day23AbsDiff(center.y, target.y)
	if dy > limit {
		return false
	}
	limit -= dy
	dz := day23AbsDiff(center.z, target.z)
	return dz <= limit
}

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	bots, err := parseDay23Input(ctx, input)
	if err != nil {
		return "", err
	}

	strongest := bots[0]
	for _, bot := range bots[1:] {
		if bot.r > strongest.r {
			strongest = bot
		}
	}

	inRange := 0
	for _, bot := range bots {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if day23InRange(strongest, bot) {
			inRange++
		}
	}

	return strconv.Itoa(inRange), nil
}

const day23OctaLimit int64 = 500_000_000_000_000_000

type day23Uint128 struct {
	hi uint64
	lo uint64
}

func day23AddUint64s(a, b, c uint64) day23Uint128 {
	sum, c1 := bits.Add64(a, b, 0)
	sum, c2 := bits.Add64(sum, c, 0)
	return day23Uint128{hi: c1 + c2, lo: sum}
}

func (u day23Uint128) cmp(other day23Uint128) int {
	if u.hi < other.hi {
		return -1
	}
	if u.hi > other.hi {
		return 1
	}
	if u.lo < other.lo {
		return -1
	}
	if u.lo > other.lo {
		return 1
	}
	return 0
}

func (u day23Uint128) String() string {
	if u.hi == 0 {
		return strconv.FormatUint(u.lo, 10)
	}
	var v big.Int
	v.SetUint64(u.hi)
	v.Lsh(&v, 64)
	var lo big.Int
	lo.SetUint64(u.lo)
	v.Add(&v, &lo)
	return v.String()
}

type day23Box struct {
	minX, maxX int64
	minY, maxY int64
	minZ, maxZ int64
}

func day23DistToRange(v, lo, hi int64) uint64 {
	if v < lo {
		return day23AbsDiff(lo, v)
	}
	if v > hi {
		return day23AbsDiff(v, hi)
	}
	return 0
}

func day23BotIntersectsBox(bot day23Bot, box day23Box) bool {
	if bot.r < 0 {
		return false
	}
	limit := uint64(bot.r)
	dx := day23DistToRange(bot.x, box.minX, box.maxX)
	if dx > limit {
		return false
	}
	limit -= dx
	dy := day23DistToRange(bot.y, box.minY, box.maxY)
	if dy > limit {
		return false
	}
	limit -= dy
	dz := day23DistToRange(bot.z, box.minZ, box.maxZ)
	return dz <= limit
}

func day23BoxDistOrigin(box day23Box) day23Uint128 {
	return day23AddUint64s(
		day23DistToRange(0, box.minX, box.maxX),
		day23DistToRange(0, box.minY, box.maxY),
		day23DistToRange(0, box.minZ, box.maxZ),
	)
}

func day23BoxMaxSpan(box day23Box) uint64 {
	sx := uint64(box.maxX) - uint64(box.minX)
	sy := uint64(box.maxY) - uint64(box.minY)
	sz := uint64(box.maxZ) - uint64(box.minZ)
	return max(sx, sy, sz)
}

type day23OctaBot struct {
	uLo, uHi int64
	vLo, vHi int64
	wLo, wHi int64
	tLo, tHi int64
}

func day23MakeOctaBot(bot day23Bot) day23OctaBot {
	u := bot.x + bot.y + bot.z
	v := bot.x + bot.y - bot.z
	w := bot.x - bot.y + bot.z
	t := bot.x - bot.y - bot.z
	return day23OctaBot{
		uLo: u - bot.r, uHi: u + bot.r,
		vLo: v - bot.r, vHi: v + bot.r,
		wLo: w - bot.r, wHi: w + bot.r,
		tLo: t - bot.r, tHi: t + bot.r,
	}
}

func day23AbsInt64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func day23AlignParity(lo, hi, p int64) (int64, int64, bool) {
	if (lo & 1) != p {
		lo++
	}
	if (hi & 1) != p {
		hi--
	}
	return lo, hi, lo <= hi
}

func day23OctaFeasibleForParity(uLo, uHi, vLo, vHi, wLo, wHi, tLo, tHi, p int64) (u, v, w, t int64, ok bool) {
	uLo, uHi, ok = day23AlignParity(uLo, uHi, p)
	if !ok {
		return 0, 0, 0, 0, false
	}
	vLo, vHi, ok = day23AlignParity(vLo, vHi, p)
	if !ok {
		return 0, 0, 0, 0, false
	}
	wLo, wHi, ok = day23AlignParity(wLo, wHi, p)
	if !ok {
		return 0, 0, 0, 0, false
	}
	tLo, tHi, ok = day23AlignParity(tLo, tHi, p)
	if !ok {
		return 0, 0, 0, 0, false
	}

	sLo := max(uLo+tLo, vLo+wLo)
	sHi := min(uHi+tHi, vHi+wHi)
	if sLo > sHi {
		return 0, 0, 0, 0, false
	}

	u = min(uHi, sLo-tLo)
	t = sLo - u
	v = min(vHi, sLo-wLo)
	w = sLo - v
	return u, v, w, t, true
}

func day23OctaMinDist(uLo, uHi, vLo, vHi, wLo, wHi, tLo, tHi int64) (day23Uint128, bool) {
	if uLo > uHi || vLo > vHi || wLo > wHi || tLo > tHi {
		return day23Uint128{}, false
	}

	var found bool
	var witnessDist int64
	for p := int64(0); p <= 1; p++ {
		u, v, w, t, ok := day23OctaFeasibleForParity(uLo, uHi, vLo, vHi, wLo, wHi, tLo, tHi, p)
		if !ok {
			continue
		}
		d := max(day23AbsInt64(u), day23AbsInt64(v), day23AbsInt64(w), day23AbsInt64(t))
		if !found || d < witnessDist {
			witnessDist = d
			found = true
		}
	}
	if !found {
		return day23Uint128{}, false
	}

	feasibleWithin := func(d int64) bool {
		cuLo, cuHi := max(uLo, -d), min(uHi, d)
		cvLo, cvHi := max(vLo, -d), min(vHi, d)
		cwLo, cwHi := max(wLo, -d), min(wHi, d)
		ctLo, ctHi := max(tLo, -d), min(tHi, d)
		if cuLo > cuHi || cvLo > cvHi || cwLo > cwHi || ctLo > ctHi {
			return false
		}
		for p := int64(0); p <= 1; p++ {
			if _, _, _, _, ok := day23OctaFeasibleForParity(cuLo, cuHi, cvLo, cvHi, cwLo, cwHi, ctLo, ctHi, p); ok {
				return true
			}
		}
		return false
	}

	lo := int64(0)
	hi := witnessDist
	for lo < hi {
		mid := lo + (hi-lo)/2
		if feasibleWithin(mid) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return day23Uint128{lo: uint64(lo)}, true
}

type day23IntervalEvent struct {
	pos   int64
	delta int
}

func day23Max1DOverlap(events []day23IntervalEvent) int {
	if len(events) == 0 {
		return 0
	}
	slices.SortFunc(events, func(a, b day23IntervalEvent) int {
		if a.pos < b.pos {
			return -1
		}
		if a.pos > b.pos {
			return 1
		}
		// Process +1 before -1 so closed intervals sharing a single endpoint overlap.
		if a.delta > b.delta {
			return -1
		}
		if a.delta < b.delta {
			return 1
		}
		return 0
	})
	cur := 0
	best := 0
	for _, ev := range events {
		cur += ev.delta
		if cur > best {
			best = cur
		}
	}
	return best
}

type day23HeapNode struct {
	box         day23Box
	count       int
	ub          int
	distOrigin  day23Uint128
	maxSpan     uint64
	octaChecked bool
}

type day23NodeHeap []day23HeapNode

func (h day23NodeHeap) Len() int { return len(h) }

func (h day23NodeHeap) Less(i, j int) bool {
	if h[i].ub != h[j].ub {
		return h[i].ub > h[j].ub
	}
	if cmp := h[i].distOrigin.cmp(h[j].distOrigin); cmp != 0 {
		return cmp < 0
	}
	return h[i].maxSpan < h[j].maxSpan
}

func (h day23NodeHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *day23NodeHeap) Push(x any) {
	*h = append(*h, x.(day23HeapNode))
}

func (h *day23NodeHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func day23SplitAxis(lo, hi int64, split bool) [][2]int64 {
	if !split || lo == hi {
		return [][2]int64{{lo, hi}}
	}
	mid := int64(uint64(lo) + (uint64(hi)-uint64(lo))/2)
	return [][2]int64{{lo, mid}, {mid + 1, hi}}
}

func solveDay23Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	bots, err := parseDay23Input(ctx, input)
	if err != nil {
		return "", err
	}

	var initBox day23Box
	canUseOctaBounds := true
	for _, bot := range bots {
		if bot.x < initBox.minX {
			initBox.minX = bot.x
		}
		if bot.x > initBox.maxX {
			initBox.maxX = bot.x
		}
		if bot.y < initBox.minY {
			initBox.minY = bot.y
		}
		if bot.y > initBox.maxY {
			initBox.maxY = bot.y
		}
		if bot.z < initBox.minZ {
			initBox.minZ = bot.z
		}
		if bot.z > initBox.maxZ {
			initBox.maxZ = bot.z
		}
		if bot.x < -day23OctaLimit || bot.x > day23OctaLimit ||
			bot.y < -day23OctaLimit || bot.y > day23OctaLimit ||
			bot.z < -day23OctaLimit || bot.z > day23OctaLimit ||
			bot.r > day23OctaLimit {
			canUseOctaBounds = false
		}
	}

	var octaBots []day23OctaBot
	var matchingIdx []int
	var events []day23IntervalEvent
	if canUseOctaBounds {
		octaBots = make([]day23OctaBot, len(bots))
		for i, bot := range bots {
			octaBots[i] = day23MakeOctaBot(bot)
		}
		matchingIdx = make([]int, 0, len(bots))
		events = make([]day23IntervalEvent, 0, 2*len(bots))
	}

	pq := &day23NodeHeap{{
		box:        initBox,
		count:      len(bots),
		ub:         len(bots),
		distOrigin: day23BoxDistOrigin(initBox),
		maxSpan:    day23BoxMaxSpan(initBox),
	}}
	heap.Init(pq)

	hasBest := false
	bestCount := -1
	var bestDist day23Uint128

	recordBest := func(cnt int, dist day23Uint128) {
		if !hasBest || cnt > bestCount || (cnt == bestCount && dist.cmp(bestDist) < 0) {
			hasBest = true
			bestCount = cnt
			bestDist = dist
		}
	}

	isDominated := func(ub int, dist day23Uint128) bool {
		return hasBest && (ub < bestCount || (ub == bestCount && dist.cmp(bestDist) >= 0))
	}

	iters := 0
	for pq.Len() > 0 {
		if iters&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		iters++

		cur := heap.Pop(pq).(day23HeapNode)
		if isDominated(cur.ub, cur.distOrigin) {
			break
		}

		if cur.maxSpan == 0 {
			recordBest(cur.count, cur.distOrigin)
			break
		}

		if canUseOctaBounds && !cur.octaChecked {
			matchingIdx = matchingIdx[:0]
			var uLo, uHi, vLo, vHi, wLo, wHi, tLo, tHi int64
			first := true
			for i, bot := range bots {
				if !day23BotIntersectsBox(bot, cur.box) {
					continue
				}
				matchingIdx = append(matchingIdx, i)
				ob := octaBots[i]
				if first {
					uLo, uHi = ob.uLo, ob.uHi
					vLo, vHi = ob.vLo, ob.vHi
					wLo, wHi = ob.wLo, ob.wHi
					tLo, tHi = ob.tLo, ob.tHi
					first = false
				} else {
					uLo, uHi = max(uLo, ob.uLo), min(uHi, ob.uHi)
					vLo, vHi = max(vLo, ob.vLo), min(vHi, ob.vHi)
					wLo, wHi = max(wLo, ob.wLo), min(wHi, ob.wHi)
					tLo, tHi = max(tLo, ob.tLo), min(tHi, ob.tHi)
				}
			}

			k := len(matchingIdx)
			if k == 0 {
				continue
			}

			if dMin, ok := day23OctaMinDist(uLo, uHi, vLo, vHi, wLo, wHi, tLo, tHi); ok {
				recordBest(k, dMin)
				continue
			}

			newUB := min(cur.ub, k-1)
			boxUMin := cur.box.minX + cur.box.minY + cur.box.minZ
			boxUMax := cur.box.maxX + cur.box.maxY + cur.box.maxZ
			boxVMin := cur.box.minX + cur.box.minY - cur.box.maxZ
			boxVMax := cur.box.maxX + cur.box.maxY - cur.box.minZ
			boxWMin := cur.box.minX - cur.box.maxY + cur.box.minZ
			boxWMax := cur.box.maxX - cur.box.minY + cur.box.maxZ
			boxTMin := cur.box.minX - cur.box.maxY - cur.box.maxZ
			boxTMax := cur.box.maxX - cur.box.minY - cur.box.minZ

			axisSpecs := [4]struct {
				boxLo, boxHi int64
				axis         int
			}{
				{boxUMin, boxUMax, 0},
				{boxVMin, boxVMax, 1},
				{boxWMin, boxWMax, 2},
				{boxTMin, boxTMax, 3},
			}
			for _, spec := range axisSpecs {
				events = events[:0]
				for _, idx := range matchingIdx {
					ob := octaBots[idx]
					var lo, hi int64
					switch spec.axis {
					case 0:
						lo, hi = ob.uLo, ob.uHi
					case 1:
						lo, hi = ob.vLo, ob.vHi
					case 2:
						lo, hi = ob.wLo, ob.wHi
					case 3:
						lo, hi = ob.tLo, ob.tHi
					}
					lo = max(lo, spec.boxLo)
					hi = min(hi, spec.boxHi)
					if lo <= hi {
						events = append(events, day23IntervalEvent{pos: lo, delta: 1}, day23IntervalEvent{pos: hi, delta: -1})
					}
				}
				if ov := day23Max1DOverlap(events); ov < newUB {
					newUB = ov
				}
			}

			if isDominated(newUB, cur.distOrigin) {
				continue
			}
			if newUB < cur.ub {
				cur.ub = newUB
				cur.octaChecked = true
				heap.Push(pq, cur)
				continue
			}
			cur.octaChecked = true
		}

		halfSpan := cur.maxSpan / 2
		xs := day23SplitAxis(cur.box.minX, cur.box.maxX, uint64(cur.box.maxX)-uint64(cur.box.minX) > halfSpan)
		ys := day23SplitAxis(cur.box.minY, cur.box.maxY, uint64(cur.box.maxY)-uint64(cur.box.minY) > halfSpan)
		zs := day23SplitAxis(cur.box.minZ, cur.box.maxZ, uint64(cur.box.maxZ)-uint64(cur.box.minZ) > halfSpan)

		for _, xr := range xs {
			for _, yr := range ys {
				for _, zr := range zs {
					child := day23Box{
						minX: xr[0], maxX: xr[1],
						minY: yr[0], maxY: yr[1],
						minZ: zr[0], maxZ: zr[1],
					}
					childCount := 0
					for _, bot := range bots {
						if day23BotIntersectsBox(bot, child) {
							childCount++
						}
					}
					childUB := min(childCount, cur.ub)
					if childUB == 0 {
						continue
					}
					childDist := day23BoxDistOrigin(child)
					if isDominated(childUB, childDist) {
						continue
					}
					heap.Push(pq, day23HeapNode{
						box:        child,
						count:      childCount,
						ub:         childUB,
						distOrigin: childDist,
						maxSpan:    day23BoxMaxSpan(child),
					})
				}
			}
		}
	}

	return bestDist.String(), nil
}
