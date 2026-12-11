package y2020

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 20, 1, solveDay20Part1)
	registry.Register(2020, 20, 2, solveDay20Part2)
}

type day20Orientation struct {
	rows        []string
	top         int
	right       int
	bottom      int
	left        int
	topCanon    int
	rightCanon  int
	bottomCanon int
	leftCanon   int
}

type day20Tile struct {
	id      int64
	orients []day20Orientation
}

type day20Placement struct {
	tileIdx   int
	orientIdx int
}

type day20EdgeInterner struct {
	edgeIDs  map[string]int
	canonIDs map[string]int
}

func newDay20EdgeInterner() *day20EdgeInterner {
	return &day20EdgeInterner{
		edgeIDs:  make(map[string]int),
		canonIDs: make(map[string]int),
	}
}

func (ei *day20EdgeInterner) intern(edge string) (dirID int, canonID int) {
	var ok bool
	if dirID, ok = ei.edgeIDs[edge]; !ok {
		dirID = len(ei.edgeIDs)
		ei.edgeIDs[edge] = dirID
	}

	canon := edge
	if rev := reverseDay20String(edge); rev < canon {
		canon = rev
	}
	if canonID, ok = ei.canonIDs[canon]; !ok {
		canonID = len(ei.canonIDs)
		ei.canonIDs[canon] = canonID
	}
	return dirID, canonID
}

func reverseDay20String(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

func rotateDay20CW(rows []string) []string {
	n := len(rows)
	out := make([]string, n)
	buf := make([]byte, n)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			buf[c] = rows[n-1-c][r]
		}
		out[r] = string(buf)
	}
	return out
}

func flipDay20Horizontal(rows []string) []string {
	n := len(rows)
	out := make([]string, n)
	buf := make([]byte, n)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			buf[c] = rows[r][n-1-c]
		}
		out[r] = string(buf)
	}
	return out
}

func extractDay20Edges(rows []string, interner *day20EdgeInterner) day20Orientation {
	n := len(rows)
	topStr := rows[0]
	bottomStr := rows[n-1]

	leftBuf := make([]byte, n)
	rightBuf := make([]byte, n)
	for r := 0; r < n; r++ {
		leftBuf[r] = rows[r][0]
		rightBuf[r] = rows[r][n-1]
	}

	top, topCanon := interner.intern(topStr)
	right, rightCanon := interner.intern(string(rightBuf))
	bottom, bottomCanon := interner.intern(bottomStr)
	left, leftCanon := interner.intern(string(leftBuf))

	return day20Orientation{
		rows:        rows,
		top:         top,
		right:       right,
		bottom:      bottom,
		left:        left,
		topCanon:    topCanon,
		rightCanon:  rightCanon,
		bottomCanon: bottomCanon,
		leftCanon:   leftCanon,
	}
}

func buildDay20Orientations(base []string, interner *day20EdgeInterner) []day20Orientation {
	seen := make(map[string]struct{}, 8)
	orients := make([]day20Orientation, 0, 8)

	addRotations := func(start []string) {
		cur := start
		for rot := 0; rot < 4; rot++ {
			key := strings.Join(cur, "\n")
			if _, ok := seen[key]; !ok {
				seen[key] = struct{}{}
				orients = append(orients, extractDay20Edges(cur, interner))
			}
			if rot < 3 {
				cur = rotateDay20CW(cur)
			}
		}
	}

	addRotations(base)
	addRotations(flipDay20Horizontal(base))
	return orients
}

type day20ParsedBlock struct {
	id   int64
	rows []string
}

func parseDay20Input(input string) ([]day20Tile, int, *day20EdgeInterner, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var blocks []day20ParsedBlock
	seenIDs := make(map[int64]struct{})
	expectedSize := 0

	i := 0
	for i < len(lines) {
		for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
			i++
		}
		if i >= len(lines) {
			break
		}

		hdr := strings.TrimSpace(lines[i])
		i++
		if !strings.HasPrefix(hdr, "Tile ") || !strings.HasSuffix(hdr, ":") {
			return nil, 0, nil, fmt.Errorf("y2020 day20: invalid tile header %q", hdr)
		}
		idStr := strings.TrimSpace(hdr[len("Tile ") : len(hdr)-1])
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || id <= 0 {
			return nil, 0, nil, fmt.Errorf("y2020 day20: invalid tile id %q", idStr)
		}
		if _, dup := seenIDs[id]; dup {
			return nil, 0, nil, fmt.Errorf("y2020 day20: duplicate tile id %d", id)
		}
		seenIDs[id] = struct{}{}

		var rows []string
		for i < len(lines) {
			trimmed := strings.TrimSpace(lines[i])
			if trimmed == "" {
				break
			}
			i++
			for j := 0; j < len(trimmed); j++ {
				if trimmed[j] != '#' && trimmed[j] != '.' {
					return nil, 0, nil, fmt.Errorf("y2020 day20: invalid character %q in tile %d", trimmed[j], id)
				}
			}
			rows = append(rows, trimmed)
		}

		n := len(rows)
		if n < 2 {
			return nil, 0, nil, fmt.Errorf("y2020 day20: tile %d must have at least 2 rows, got %d", id, n)
		}
		for r, row := range rows {
			if len(row) != n {
				return nil, 0, nil, fmt.Errorf("y2020 day20: tile %d row %d has length %d, expected %d", id, r, len(row), n)
			}
		}
		if expectedSize == 0 {
			expectedSize = n
		} else if n != expectedSize {
			return nil, 0, nil, fmt.Errorf("y2020 day20: tile %d has dimension %d, expected %d", id, n, expectedSize)
		}

		blocks = append(blocks, day20ParsedBlock{id: id, rows: rows})
	}

	if len(blocks) < 4 {
		return nil, 0, nil, fmt.Errorf("y2020 day20: expected at least 4 tiles, got %d", len(blocks))
	}

	gridSize := int(math.Round(math.Sqrt(float64(len(blocks)))))
	if gridSize*gridSize != len(blocks) {
		return nil, 0, nil, fmt.Errorf("y2020 day20: tile count %d is not a perfect square", len(blocks))
	}

	interner := newDay20EdgeInterner()
	tiles := make([]day20Tile, len(blocks))
	for idx, b := range blocks {
		tiles[idx] = day20Tile{
			id:      b.id,
			orients: buildDay20Orientations(b.rows, interner),
		}
	}

	return tiles, gridSize, interner, nil
}

func assembleDay20Grid(ctx context.Context, tiles []day20Tile, gridSize int, numEdges, numCanons int) ([][]day20Placement, error) {
	// Count how many distinct tiles can exhibit each canonical border.
	// Any border shared between two adjacent grid cells must appear on at least 2 tiles.
	canonTileCount := make([]int, numCanons)
	for _, t := range tiles {
		seenCanon := make(map[int]struct{}, 4)
		for _, o := range t.orients {
			seenCanon[o.topCanon] = struct{}{}
			seenCanon[o.rightCanon] = struct{}{}
			seenCanon[o.bottomCanon] = struct{}{}
			seenCanon[o.leftCanon] = struct{}{}
		}
		for cid := range seenCanon {
			canonTileCount[cid]++
		}
	}

	tileMatchableSides := make([]int, len(tiles))
	for ti, t := range tiles {
		o := t.orients[0]
		cnt := 0
		for _, cid := range [4]int{o.topCanon, o.rightCanon, o.bottomCanon, o.leftCanon} {
			if canonTileCount[cid] >= 2 {
				cnt++
			}
		}
		tileMatchableSides[ti] = cnt
	}

	byLeft := make([][]day20Placement, numEdges)
	byTop := make([][]day20Placement, numEdges)
	byTopLeft := make(map[[2]int][]day20Placement)
	var startCandidates []day20Placement

	for ti, t := range tiles {
		for oi, o := range t.orients {
			p := day20Placement{tileIdx: ti, orientIdx: oi}
			byLeft[o.left] = append(byLeft[o.left], p)
			byTop[o.top] = append(byTop[o.top], p)
			byTopLeft[[2]int{o.top, o.left}] = append(byTopLeft[[2]int{o.top, o.left}], p)

			if canonTileCount[o.rightCanon] >= 2 && canonTileCount[o.bottomCanon] >= 2 {
				startCandidates = append(startCandidates, p)
			}
		}
	}

	// Prioritize true corner candidates for (0,0) first without discarding edge cases
	// where outer borders coincidentally appear on another tile.
	slices.SortFunc(startCandidates, func(a, b day20Placement) int {
		oa := tiles[a.tileIdx].orients[a.orientIdx]
		ob := tiles[b.tileIdx].orients[b.orientIdx]

		aOuter := canonTileCount[oa.topCanon] == 1 && canonTileCount[oa.leftCanon] == 1
		bOuter := canonTileCount[ob.topCanon] == 1 && canonTileCount[ob.leftCanon] == 1
		if aOuter != bOuter {
			if aOuter {
				return -1
			}
			return 1
		}
		if tileMatchableSides[a.tileIdx] != tileMatchableSides[b.tileIdx] {
			return tileMatchableSides[a.tileIdx] - tileMatchableSides[b.tileIdx]
		}
		if a.tileIdx != b.tileIdx {
			return a.tileIdx - b.tileIdx
		}
		return a.orientIdx - b.orientIdx
	})

	grid := make([][]day20Placement, gridSize)
	for r := range grid {
		grid[r] = make([]day20Placement, gridSize)
	}
	used := make([]bool, len(tiles))

	var steps int
	var dfsErr error
	var dfs func(pos int) bool
	dfs = func(pos int) bool {
		if pos == gridSize*gridSize {
			return true
		}
		steps++
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				dfsErr = err
				return false
			}
		}

		r := pos / gridSize
		c := pos % gridSize

		var candidates []day20Placement
		switch {
		case r == 0 && c == 0:
			candidates = startCandidates
		case r == 0:
			leftOrient := tiles[grid[r][c-1].tileIdx].orients[grid[r][c-1].orientIdx]
			candidates = byLeft[leftOrient.right]
		case c == 0:
			topOrient := tiles[grid[r-1][c].tileIdx].orients[grid[r-1][c].orientIdx]
			candidates = byTop[topOrient.bottom]
		default:
			topOrient := tiles[grid[r-1][c].tileIdx].orients[grid[r-1][c].orientIdx]
			leftOrient := tiles[grid[r][c-1].tileIdx].orients[grid[r][c-1].orientIdx]
			candidates = byTopLeft[[2]int{topOrient.bottom, leftOrient.right}]
		}

		for _, p := range candidates {
			if used[p.tileIdx] {
				continue
			}
			o := tiles[p.tileIdx].orients[p.orientIdx]
			if c < gridSize-1 && canonTileCount[o.rightCanon] < 2 {
				continue
			}
			if r < gridSize-1 && canonTileCount[o.bottomCanon] < 2 {
				continue
			}

			grid[r][c] = p
			used[p.tileIdx] = true
			if dfs(pos + 1) {
				return true
			}
			used[p.tileIdx] = false
			if dfsErr != nil {
				return false
			}
		}
		return false
	}

	if !dfs(0) {
		if dfsErr != nil {
			return nil, dfsErr
		}
		return nil, fmt.Errorf("y2020 day20: unable to assemble tile grid")
	}
	return grid, nil
}

func solveDay20Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	tiles, gridSize, interner, err := parseDay20Input(input)
	if err != nil {
		return "", err
	}

	grid, err := assembleDay20Grid(ctx, tiles, gridSize, len(interner.edgeIDs), len(interner.canonIDs))
	if err != nil {
		return "", err
	}

	corners := [4]int64{
		tiles[grid[0][0].tileIdx].id,
		tiles[grid[0][gridSize-1].tileIdx].id,
		tiles[grid[gridSize-1][0].tileIdx].id,
		tiles[grid[gridSize-1][gridSize-1].tileIdx].id,
	}

	prod := big.NewInt(1)
	for _, id := range corners {
		prod.Mul(prod, big.NewInt(id))
	}
	return prod.String(), nil
}

const (
	day20MonsterHeight = 3
	day20MonsterWidth  = 20
)

var day20SeaMonsterOffsets = [][2]int{
	{0, 18},
	{1, 0}, {1, 5}, {1, 6}, {1, 11}, {1, 12}, {1, 17}, {1, 18}, {1, 19},
	{2, 1}, {2, 4}, {2, 7}, {2, 10}, {2, 13}, {2, 16},
}

func stitchDay20Image(tiles []day20Tile, grid [][]day20Placement) ([]string, error) {
	gridSize := len(grid)
	if gridSize == 0 || len(grid[0]) == 0 {
		return nil, fmt.Errorf("y2020 day20: empty tile grid")
	}

	first := grid[0][0]
	tileSize := len(tiles[first.tileIdx].orients[first.orientIdx].rows)
	if tileSize < 3 {
		return nil, fmt.Errorf("y2020 day20: tile size %d too small after removing borders", tileSize)
	}

	innerSize := tileSize - 2
	imgSize := gridSize * innerSize
	img := make([]string, imgSize)
	buf := make([]byte, imgSize)

	for tr := 0; tr < gridSize; tr++ {
		for ir := 0; ir < innerSize; ir++ {
			for tc := 0; tc < gridSize; tc++ {
				p := grid[tr][tc]
				row := tiles[p.tileIdx].orients[p.orientIdx].rows[ir+1]
				copy(buf[tc*innerSize:(tc+1)*innerSize], row[1:tileSize-1])
			}
			img[tr*innerSize+ir] = string(buf)
		}
	}
	return img, nil
}

func countDay20WaterRoughness(img []string) int {
	totalHash := 0
	for _, row := range img {
		for c := 0; c < len(row); c++ {
			if row[c] == '#' {
				totalHash++
			}
		}
	}
	if len(img) < day20MonsterHeight || len(img[0]) < day20MonsterWidth {
		return totalHash
	}

	scanOrientation := func(cur []string) int {
		h := len(cur)
		w := len(cur[0])
		if h < day20MonsterHeight || w < day20MonsterWidth {
			return 0
		}
		marked := make([]bool, h*w)
		count := 0
		for r := 0; r <= h-day20MonsterHeight; r++ {
			for c := 0; c <= w-day20MonsterWidth; c++ {
				matched := true
				for _, off := range day20SeaMonsterOffsets {
					if cur[r+off[0]][c+off[1]] != '#' {
						matched = false
						break
					}
				}
				if !matched {
					continue
				}
				for _, off := range day20SeaMonsterOffsets {
					idx := (r+off[0])*w + (c + off[1])
					if !marked[idx] {
						marked[idx] = true
						count++
					}
				}
			}
		}
		return count
	}

	maxMarked := 0
	checkAllRotations := func(start []string) {
		cur := start
		for rot := 0; rot < 4; rot++ {
			if n := scanOrientation(cur); n > maxMarked {
				maxMarked = n
			}
			if rot < 3 {
				cur = rotateDay20CW(cur)
			}
		}
	}

	checkAllRotations(img)
	checkAllRotations(flipDay20Horizontal(img))
	return totalHash - maxMarked
}

func solveDay20Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	tiles, gridSize, interner, err := parseDay20Input(input)
	if err != nil {
		return "", err
	}

	grid, err := assembleDay20Grid(ctx, tiles, gridSize, len(interner.edgeIDs), len(interner.canonIDs))
	if err != nil {
		return "", err
	}

	img, err := stitchDay20Image(tiles, grid)
	if err != nil {
		return "", err
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	return strconv.Itoa(countDay20WaterRoughness(img)), nil
}
