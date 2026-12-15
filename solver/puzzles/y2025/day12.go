package y2025

import (
	"context"
	"fmt"
	"math/bits"
	"sort"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 12, 1, solveDay12Part1)
}

type day12Cell struct {
	r int
	c int
}

type day12Orientation struct {
	h         int
	w         int
	anchorCol int
	cells     []day12Cell
}

type day12Shape struct {
	id           int
	area         int
	canonicalKey string
	orientations []day12Orientation
}

type day12Region struct {
	w      int
	h      int
	counts []int
}

func normalizeDay12Cells(cells []day12Cell) day12Orientation {
	minR, minC := cells[0].r, cells[0].c
	maxR, maxC := cells[0].r, cells[0].c
	for _, p := range cells[1:] {
		if p.r < minR {
			minR = p.r
		}
		if p.c < minC {
			minC = p.c
		}
		if p.r > maxR {
			maxR = p.r
		}
		if p.c > maxC {
			maxC = p.c
		}
	}

	norm := make([]day12Cell, len(cells))
	for i, p := range cells {
		norm[i] = day12Cell{r: p.r - minR, c: p.c - minC}
	}
	sort.Slice(norm, func(i, j int) bool {
		if norm[i].r != norm[j].r {
			return norm[i].r < norm[j].r
		}
		return norm[i].c < norm[j].c
	})

	return day12Orientation{
		h:         maxR - minR + 1,
		w:         maxC - minC + 1,
		anchorCol: norm[0].c,
		cells:     norm,
	}
}

func day12OrientationKey(o day12Orientation) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%dx%d:", o.h, o.w)
	for i, p := range o.cells {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%d.%d", p.r, p.c)
	}
	return b.String()
}

func buildDay12Shape(id int, grid []string) (day12Shape, error) {
	if len(grid) == 0 {
		return day12Shape{}, fmt.Errorf("y2025 day12: shape %d has no rows", id)
	}

	width := len(grid[0])
	if width == 0 {
		return day12Shape{}, fmt.Errorf("y2025 day12: shape %d has empty row", id)
	}

	var base []day12Cell
	for r, row := range grid {
		if len(row) != width {
			return day12Shape{}, fmt.Errorf("y2025 day12: shape %d row %d width %d != %d", id, r, len(row), width)
		}
		for c := 0; c < len(row); c++ {
			switch row[c] {
			case '#':
				base = append(base, day12Cell{r: r, c: c})
			case '.':
			default:
				return day12Shape{}, fmt.Errorf("y2025 day12: shape %d invalid character %q", id, row[c])
			}
		}
	}

	if len(base) == 0 {
		return day12Shape{}, fmt.Errorf("y2025 day12: shape %d has no filled cells", id)
	}

	seen := make(map[string]struct{}, 8)
	var orientations []day12Orientation
	canonicalKey := ""

	for flip := 0; flip < 2; flip++ {
		cur := make([]day12Cell, len(base))
		for i, p := range base {
			if flip == 1 {
				cur[i] = day12Cell{r: p.r, c: -p.c}
			} else {
				cur[i] = p
			}
		}
		for rot := 0; rot < 4; rot++ {
			o := normalizeDay12Cells(cur)
			k := day12OrientationKey(o)
			if _, exists := seen[k]; !exists {
				seen[k] = struct{}{}
				orientations = append(orientations, o)
				if canonicalKey == "" || k < canonicalKey {
					canonicalKey = k
				}
			}
			for i, p := range cur {
				cur[i] = day12Cell{r: p.c, c: -p.r}
			}
		}
	}

	return day12Shape{
		id:           id,
		area:         len(base),
		canonicalKey: canonicalKey,
		orientations: orientations,
	}, nil
}

func parseDay12Input(ctx context.Context, input string) ([]day12Shape, []day12Region, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	shapeMap := make(map[int]day12Shape)
	var regions []day12Region

	inShapes := true
	curShapeID := -1
	var curGrid []string

	flushShape := func() error {
		if curShapeID < 0 {
			return nil
		}
		s, err := buildDay12Shape(curShapeID, curGrid)
		if err != nil {
			return err
		}
		shapeMap[curShapeID] = s
		curShapeID = -1
		curGrid = nil
		return nil
	}

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			if curShapeID >= 0 {
				if err := flushShape(); err != nil {
					return nil, nil, err
				}
			}
			continue
		}

		if inShapes {
			if left, right, ok := strings.Cut(line, ":"); ok {
				left = strings.TrimSpace(left)
				right = strings.TrimSpace(right)
				if strings.Contains(left, "x") {
					if err := flushShape(); err != nil {
						return nil, nil, err
					}
					inShapes = false
				} else {
					if right != "" {
						return nil, nil, fmt.Errorf("y2025 day12: line %d: unexpected trailing text on shape header %q", i+1, line)
					}
					id, err := strconv.Atoi(left)
					if err != nil || id < 0 {
						return nil, nil, fmt.Errorf("y2025 day12: line %d: invalid shape index %q", i+1, left)
					}
					if curShapeID >= 0 {
						if err := flushShape(); err != nil {
							return nil, nil, err
						}
					}
					if _, exists := shapeMap[id]; exists {
						return nil, nil, fmt.Errorf("y2025 day12: line %d: duplicate shape index %d", i+1, id)
					}
					curShapeID = id
					curGrid = nil
					continue
				}
			} else if curShapeID >= 0 {
				curGrid = append(curGrid, line)
				continue
			} else {
				return nil, nil, fmt.Errorf("y2025 day12: line %d: unexpected line %q", i+1, line)
			}
		}

		// Region line: "<W>x<H>: <q0> <q1> ..."
		left, right, ok := strings.Cut(line, ":")
		if !ok {
			return nil, nil, fmt.Errorf("y2025 day12: line %d: expected region line, got %q", i+1, line)
		}
		wStr, hStr, ok := strings.Cut(strings.TrimSpace(left), "x")
		if !ok {
			return nil, nil, fmt.Errorf("y2025 day12: line %d: invalid dimensions %q", i+1, left)
		}
		w, err := strconv.Atoi(strings.TrimSpace(wStr))
		if err != nil || w <= 0 {
			return nil, nil, fmt.Errorf("y2025 day12: line %d: invalid region width %q", i+1, wStr)
		}
		h, err := strconv.Atoi(strings.TrimSpace(hStr))
		if err != nil || h <= 0 {
			return nil, nil, fmt.Errorf("y2025 day12: line %d: invalid region height %q", i+1, hStr)
		}

		fields := strings.Fields(right)
		counts := make([]int, len(fields))
		for idx, f := range fields {
			cnt, err := strconv.Atoi(f)
			if err != nil || cnt < 0 {
				return nil, nil, fmt.Errorf("y2025 day12: line %d: invalid count %q", i+1, f)
			}
			counts[idx] = cnt
		}
		regions = append(regions, day12Region{w: w, h: h, counts: counts})
	}

	if err := flushShape(); err != nil {
		return nil, nil, err
	}

	if len(shapeMap) == 0 {
		return nil, nil, fmt.Errorf("y2025 day12: no shapes found")
	}
	if len(regions) == 0 {
		return nil, nil, fmt.Errorf("y2025 day12: no regions found")
	}

	shapes := make([]day12Shape, len(shapeMap))
	for i := 0; i < len(shapeMap); i++ {
		s, ok := shapeMap[i]
		if !ok {
			return nil, nil, fmt.Errorf("y2025 day12: missing shape index %d", i)
		}
		shapes[i] = s
	}

	for rIdx, reg := range regions {
		if len(reg.counts) > len(shapes) {
			return nil, nil, fmt.Errorf("y2025 day12: region %d has %d counts, only %d shapes defined", rIdx+1, len(reg.counts), len(shapes))
		}
	}

	return shapes, regions, nil
}

type day12ActiveOrientation struct {
	h         int
	w         int
	anchorCol int
	cells     []day12Cell
	deltas    []int
	relMask   uint64
}

type day12ActivePiece struct {
	shape        day12Shape
	count        int
	minH         int
	orientations []day12ActiveOrientation
}

func buildActivePieces(shapes []day12Shape, region day12Region, w, h int) ([]day12ActivePiece, int, int, bool) {
	byCanonical := make(map[string]*day12ActivePiece)
	var ordered []*day12ActivePiece
	totalPieces := 0
	totalArea := 0

	for idx, cnt := range region.counts {
		if cnt == 0 {
			continue
		}
		s := shapes[idx]
		totalPieces += cnt
		totalArea += cnt * s.area
		if existing, ok := byCanonical[s.canonicalKey]; ok {
			existing.count += cnt
			continue
		}
		ap := &day12ActivePiece{shape: s, count: cnt}
		byCanonical[s.canonicalKey] = ap
		ordered = append(ordered, ap)
	}

	if totalPieces == 0 {
		return nil, 0, 0, true
	}
	if totalArea > w*h {
		return nil, totalPieces, totalArea, false
	}

	active := make([]day12ActivePiece, 0, len(ordered))
	for _, ap := range ordered {
		minH := h + 1
		var valid []day12ActiveOrientation
		for _, o := range ap.shape.orientations {
			if o.w > w || o.h > h {
				continue
			}
			deltas := make([]int, len(o.cells))
			var mask uint64
			for i, cell := range o.cells {
				d := cell.r*w + (cell.c - o.anchorCol)
				deltas[i] = d
				if d >= 0 && d < 64 {
					mask |= uint64(1) << d
				}
			}
			if o.h < minH {
				minH = o.h
			}
			valid = append(valid, day12ActiveOrientation{
				h:         o.h,
				w:         o.w,
				anchorCol: o.anchorCol,
				cells:     o.cells,
				deltas:    deltas,
				relMask:   mask,
			})
		}
		if len(valid) == 0 {
			return nil, totalPieces, totalArea, false
		}
		ap.minH = minH
		ap.orientations = valid
		active = append(active, *ap)
	}

	sort.Slice(active, func(i, j int) bool {
		if active[i].shape.area != active[j].shape.area {
			return active[i].shape.area > active[j].shape.area
		}
		if active[i].count != active[j].count {
			return active[i].count > active[j].count
		}
		return active[i].shape.id < active[j].shape.id
	})

	return active, totalPieces, totalArea, true
}

func bboxPackable(active []day12ActivePiece, w, h, totalPieces int) bool {
	bMin, bMax := 0, 0
	for _, ap := range active {
		bestMin, bestMax := 0, 0
		for i, o := range ap.orientations {
			lo, hi := o.h, o.w
			if lo > hi {
				lo, hi = hi, lo
			}
			if i == 0 || hi < bestMax || (hi == bestMax && lo < bestMin) {
				bestMin, bestMax = lo, hi
			}
		}
		if bestMin > bMin {
			bMin = bestMin
		}
		if bestMax > bMax {
			bMax = bestMax
		}
	}
	if bMin == 0 || bMax == 0 {
		return false
	}
	return (w/bMin)*(h/bMax) >= totalPieces || (w/bMax)*(h/bMin) >= totalPieces
}

func greedyDay12Certificate(ctx context.Context, active []day12ActivePiece, w, h, totalPieces int) (bool, error) {
	gridSize := w * h
	if gridSize > 250000 {
		return false, nil
	}

	counts := make([]int, len(active))
	grid := make([]bool, gridSize)

	for mode := 0; mode < 3; mode++ {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		clear(grid)
		for i, ap := range active {
			counts[i] = ap.count
		}
		placed := 0

		for pos := 0; pos < gridSize && placed < totalPieces; pos++ {
			if grid[pos] {
				continue
			}
			r := pos / w
			c := pos % w

			bestType := -1
			bestOrient := -1
			bestScore := -1

			for t := range active {
				if counts[t] == 0 {
					continue
				}
				ap := &active[t]
				for oi := range ap.orientations {
					o := &ap.orientations[oi]
					if c < o.anchorCol || c-o.anchorCol+o.w > w || r+o.h > h {
						continue
					}
					ok := true
					for _, d := range o.deltas {
						if grid[pos+d] {
							ok = false
							break
						}
					}
					if !ok {
						continue
					}

					// Compute orthogonal contact score with borders and occupied cells.
					contacts := 0
					baseC := c - o.anchorCol
					for _, cell := range o.cells {
						cr := r + cell.r
						cc := baseC + cell.c
						if cr == 0 || grid[(cr-1)*w+cc] {
							contacts++
						}
						if cr == h-1 || grid[(cr+1)*w+cc] {
							contacts++
						}
						if cc == 0 || grid[cr*w+cc-1] {
							contacts++
						}
						if cc == w-1 || grid[cr*w+cc+1] {
							contacts++
						}
					}

					var score int
					switch mode {
					case 0:
						score = contacts*1000 + ap.shape.area*10 + counts[t]
					case 1:
						score = counts[t]*1000 + contacts*10 + ap.shape.area
					default:
						score = (h-(r+o.h))*1000 + contacts*10
					}
					if score > bestScore {
						bestScore = score
						bestType = t
						bestOrient = oi
					}
				}
			}

			if bestType >= 0 {
				o := &active[bestType].orientations[bestOrient]
				for _, d := range o.deltas {
					grid[pos+d] = true
				}
				counts[bestType]--
				placed++
			}
		}

		if placed == totalPieces {
			return true, nil
		}
	}

	return false, nil
}

// singleShapePairTileable checks whether 2 copies of a single active shape fit
// inside a compact bounding rectangle bw x bh (bw, bh <= 6) that tiles W x H
// enough times to cover count.
func singleShapePairTileable(ctx context.Context, ap day12ActivePiece, w, h, count int) (bool, error) {
	if count <= 1 {
		return false, nil
	}
	shapes := []day12Shape{ap.shape}
	reg := day12Region{counts: []int{2}}

	for bh := 1; bh <= 6; bh++ {
		for bw := bh; bw <= 6; bw++ {
			if bw*bh < 2*ap.shape.area {
				continue
			}
			// Only spend search time if this tile size actually covers count in (w, h).
			capA := (w / bw) * (h / bh) * 2
			capB := (w / bh) * (h / bw) * 2
			if capA < count && capB < count {
				continue
			}
			pairActive, pairPieces, pairArea, possible := buildActivePieces(shapes, reg, bw, bh)
			if !possible {
				continue
			}
			fit, err := solveDay12Exact(ctx, pairActive, bw, bh, pairPieces, pairArea, false)
			if err != nil {
				return false, err
			}
			if fit {
				return true, nil
			}
		}
	}
	return false, nil
}

type day12MemoKey struct {
	pos      uint16
	frontier uint64
	counts   uint64
}

func packDay12Counts(counts []int) uint64 {
	var v uint64
	for i, c := range counts {
		v |= uint64(c) << (8 * i)
	}
	return v
}

func stringDay12Key(pos int, frontier uint64, counts []int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d:%x:", pos, frontier)
	for i, c := range counts {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(c))
	}
	return b.String()
}

func solveDay12FastUint64(ctx context.Context, active []day12ActivePiece, w, h, totalPieces, totalArea int) (bool, error) {
	gridSize := w * h
	counts := make([]int, len(active))
	for i, ap := range active {
		counts[i] = ap.count
	}

	canPackKey := len(active) <= 8 && gridSize <= 65535
	if canPackKey {
		for _, c := range counts {
			if c > 255 {
				canPackKey = false
				break
			}
		}
	}

	const maxMemoEntries = 500000
	var packedMemo map[day12MemoKey]struct{}
	var strMemo map[string]struct{}
	if canPackKey {
		packedMemo = make(map[day12MemoKey]struct{})
	} else {
		strMemo = make(map[string]struct{})
	}

	nodes := 0
	var dfs func(pos int, frontier uint64, remPieces, remSlack int) (bool, error)
	dfs = func(pos int, frontier uint64, remPieces, remSlack int) (bool, error) {
		nodes++
		if nodes&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}

		r := pos / w
		c := pos % w

		for i := range active {
			if counts[i] > 0 && r+active[i].minH > h {
				return false, nil
			}
		}

		var packedKey day12MemoKey
		var strKey string
		if canPackKey {
			packedKey = day12MemoKey{
				pos:      uint16(pos),
				frontier: frontier,
				counts:   packDay12Counts(counts),
			}
			if _, dead := packedMemo[packedKey]; dead {
				return false, nil
			}
		} else {
			strKey = stringDay12Key(pos, frontier, counts)
			if _, dead := strMemo[strKey]; dead {
				return false, nil
			}
		}

		for t := range active {
			if counts[t] == 0 {
				continue
			}
			ap := &active[t]
			for oi := range ap.orientations {
				o := &ap.orientations[oi]
				if c < o.anchorCol || c-o.anchorCol+o.w > w || r+o.h > h {
					continue
				}
				if (frontier & o.relMask) != 0 {
					continue
				}
				if remPieces == 1 {
					return true, nil
				}

				counts[t]--
				nf := frontier | o.relMask
				shift := bits.TrailingZeros64(^nf)
				nextPos := pos + shift
				if nextPos < gridSize {
					var nextFrontier uint64
					if shift < 64 {
						nextFrontier = nf >> shift
					}
					ok, err := dfs(nextPos, nextFrontier, remPieces-1, remSlack)
					if err != nil {
						return false, err
					}
					if ok {
						return true, nil
					}
				}
				counts[t]++
			}
		}

		if remSlack > 0 {
			nf := frontier | 1
			shift := bits.TrailingZeros64(^nf)
			nextPos := pos + shift
			if nextPos < gridSize {
				var nextFrontier uint64
				if shift < 64 {
					nextFrontier = nf >> shift
				}
				ok, err := dfs(nextPos, nextFrontier, remPieces, remSlack-1)
				if err != nil {
					return false, err
				}
				if ok {
					return true, nil
				}
			}
		}

		if canPackKey {
			if len(packedMemo) < maxMemoEntries {
				packedMemo[packedKey] = struct{}{}
			}
		} else if len(strMemo) < maxMemoEntries {
			strMemo[strKey] = struct{}{}
		}
		return false, nil
	}

	return dfs(0, 0, totalPieces, gridSize-totalArea)
}

type day12MemoKey128 struct {
	pos    uint16
	f0     uint64
	f1     uint64
	counts uint64
}

func solveDay12GeneralBitset(ctx context.Context, active []day12ActivePiece, w, h, totalPieces, totalArea, maxDelta int) (bool, error) {
	gridSize := w * h
	words := make([]uint64, (gridSize+63)/64)
	counts := make([]int, len(active))
	for i, ap := range active {
		counts[i] = ap.count
	}

	testBit := func(idx int) bool {
		return (words[idx>>6] & (uint64(1) << (idx & 63))) != 0
	}
	setBit := func(idx int) {
		words[idx>>6] |= uint64(1) << (idx & 63)
	}
	clearBit := func(idx int) {
		words[idx>>6] &^= uint64(1) << (idx & 63)
	}
	nextZero := func(start int) int {
		if start >= gridSize {
			return gridSize
		}
		wordIdx := start >> 6
		bitOff := start & 63
		inv := (^words[wordIdx]) >> bitOff
		if inv != 0 {
			pos := start + bits.TrailingZeros64(inv)
			if pos < gridSize {
				return pos
			}
			return gridSize
		}
		for wordIdx++; wordIdx < len(words); wordIdx++ {
			if ^words[wordIdx] != 0 {
				pos := (wordIdx << 6) + bits.TrailingZeros64(^words[wordIdx])
				if pos < gridSize {
					return pos
				}
				return gridSize
			}
		}
		return gridSize
	}

	const maxMemoEntries = 500000
	canPack128 := maxDelta < 128 && len(active) <= 8 && gridSize <= 65535
	if canPack128 {
		for _, c := range counts {
			if c > 255 {
				canPack128 = false
				break
			}
		}
	}

	var packedMemo map[day12MemoKey128]struct{}
	var strMemo map[string]struct{}
	if canPack128 {
		packedMemo = make(map[day12MemoKey128]struct{})
	} else {
		strMemo = make(map[string]struct{})
	}

	readFrontierWord := func(pos, wordOffset, bitLimit int) uint64 {
		start := pos + wordOffset*64
		if start >= gridSize || bitLimit <= 0 {
			return 0
		}
		wi := start >> 6
		bo := start & 63
		var v uint64
		if wi < len(words) {
			v = words[wi] >> bo
			if bo > 0 && wi+1 < len(words) {
				v |= words[wi+1] << (64 - bo)
			}
		}
		if bitLimit < 64 {
			v &= (uint64(1) << bitLimit) - 1
		}
		return v
	}

	makeGeneralKey := func(pos int) string {
		var b strings.Builder
		b.WriteString(strconv.Itoa(pos))
		b.WriteByte(':')
		limit := gridSize - pos
		if limit > maxDelta+1 {
			limit = maxDelta + 1
		}
		for wi := 0; limit > 0; wi++ {
			chunk := 64
			if limit < chunk {
				chunk = limit
			}
			v := readFrontierWord(pos, wi, chunk)
			b.WriteString(strconv.FormatUint(v, 16))
			b.WriteByte('.')
			limit -= chunk
		}
		b.WriteByte(':')
		for i, cnt := range counts {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strconv.Itoa(cnt))
		}
		return b.String()
	}

	nodes := 0
	var dfs func(pos, remPieces, remSlack int) (bool, error)
	dfs = func(pos, remPieces, remSlack int) (bool, error) {
		nodes++
		if nodes&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}

		r := pos / w
		c := pos % w

		for i := range active {
			if counts[i] > 0 && r+active[i].minH > h {
				return false, nil
			}
		}

		var pk day12MemoKey128
		var sk string
		if canPack128 {
			limit := gridSize - pos
			if limit > maxDelta+1 {
				limit = maxDelta + 1
			}
			c0 := limit
			if c0 > 64 {
				c0 = 64
			}
			c1 := limit - c0
			pk = day12MemoKey128{
				pos:    uint16(pos),
				f0:     readFrontierWord(pos, 0, c0),
				f1:     readFrontierWord(pos, 1, c1),
				counts: packDay12Counts(counts),
			}
			if _, dead := packedMemo[pk]; dead {
				return false, nil
			}
		} else {
			sk = makeGeneralKey(pos)
			if _, dead := strMemo[sk]; dead {
				return false, nil
			}
		}

		for t := range active {
			if counts[t] == 0 {
				continue
			}
			ap := &active[t]
			for oi := range ap.orientations {
				o := &ap.orientations[oi]
				if c < o.anchorCol || c-o.anchorCol+o.w > w || r+o.h > h {
					continue
				}
				overlap := false
				for _, d := range o.deltas {
					if testBit(pos + d) {
						overlap = true
						break
					}
				}
				if overlap {
					continue
				}
				if remPieces == 1 {
					return true, nil
				}

				for _, d := range o.deltas {
					setBit(pos + d)
				}
				counts[t]--
				nextPos := nextZero(pos + 1)
				if nextPos < gridSize {
					ok, err := dfs(nextPos, remPieces-1, remSlack)
					if err != nil {
						return false, err
					}
					if ok {
						return true, nil
					}
				}
				counts[t]++
				for _, d := range o.deltas {
					clearBit(pos + d)
				}
			}
		}

		if remSlack > 0 {
			nextPos := nextZero(pos + 1)
			if nextPos < gridSize {
				ok, err := dfs(nextPos, remPieces, remSlack-1)
				if err != nil {
					return false, err
				}
				if ok {
					return true, nil
				}
			}
		}

		if canPack128 {
			if len(packedMemo) < maxMemoEntries {
				packedMemo[pk] = struct{}{}
			}
		} else if len(strMemo) < maxMemoEntries {
			strMemo[sk] = struct{}{}
		}
		return false, nil
	}

	return dfs(0, totalPieces, gridSize-totalArea)
}

func solveDay12Exact(ctx context.Context, active []day12ActivePiece, w, h, totalPieces, totalArea int, forceGeneral bool) (bool, error) {
	maxDelta := 0
	for i := range active {
		for j := range active[i].orientations {
			for _, d := range active[i].orientations[j].deltas {
				if d > maxDelta {
					maxDelta = d
				}
			}
		}
	}

	if !forceGeneral && maxDelta < 64 {
		return solveDay12FastUint64(ctx, active, w, h, totalPieces, totalArea)
	}
	return solveDay12GeneralBitset(ctx, active, w, h, totalPieces, totalArea, maxDelta)
}

func solveDay12GeneralExactForTest(ctx context.Context, shapes []day12Shape, region day12Region, w, h int) (bool, error) {
	active, totalPieces, totalArea, possible := buildActivePieces(shapes, region, w, h)
	if !possible {
		return false, nil
	}
	if totalPieces == 0 {
		return true, nil
	}
	return solveDay12Exact(ctx, active, w, h, totalPieces, totalArea, true)
}

func canFitDay12Region(ctx context.Context, shapes []day12Shape, region day12Region) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	w, h := region.w, region.h
	if w > h {
		w, h = h, w
	}

	active, totalPieces, totalArea, possible := buildActivePieces(shapes, region, w, h)
	if !possible {
		return false, nil
	}
	if totalPieces == 0 {
		return true, nil
	}

	if bboxPackable(active, w, h, totalPieces) {
		return true, nil
	}

	if len(active) == 1 {
		pairFit, err := singleShapePairTileable(ctx, active[0], w, h, active[0].count)
		if err != nil {
			return false, err
		}
		if pairFit {
			return true, nil
		}
	}

	greedyFit, err := greedyDay12Certificate(ctx, active, w, h, totalPieces)
	if err != nil {
		return false, err
	}
	if greedyFit {
		return true, nil
	}

	if w != h {
		activeRot, _, _, possibleRot := buildActivePieces(shapes, region, h, w)
		if possibleRot {
			greedyRot, err := greedyDay12Certificate(ctx, activeRot, h, w, totalPieces)
			if err != nil {
				return false, err
			}
			if greedyRot {
				return true, nil
			}
		}
	}

	return solveDay12Exact(ctx, active, w, h, totalPieces, totalArea, false)
}

func solveDay12Part1(ctx context.Context, input string) (string, error) {
	shapes, regions, err := parseDay12Input(ctx, input)
	if err != nil {
		return "", err
	}

	fitCount := 0
	for i, reg := range regions {
		if i&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		ok, err := canFitDay12Region(ctx, shapes, reg)
		if err != nil {
			return "", err
		}
		if ok {
			fitCount++
		}
	}

	return strconv.Itoa(fitCount), nil
}
