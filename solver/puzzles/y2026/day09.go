package y2026

import (
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 9, 1, solveDay09Part1)
	registry.Register(2026, 9, 2, solveDay09Part2)
}

const (
	day09DirUp uint8 = 1 << iota
	day09DirDown
	day09DirLeft
	day09DirRight
	day09DirAll uint8 = day09DirUp | day09DirDown | day09DirLeft | day09DirRight
)

type day09DirSpec struct {
	dr  int
	dc  int
	bit uint8
	opp uint8
}

var day09Dirs = [4]day09DirSpec{
	{dr: -1, dc: 0, bit: day09DirUp, opp: day09DirDown},
	{dr: 1, dc: 0, bit: day09DirDown, opp: day09DirUp},
	{dr: 0, dc: -1, bit: day09DirLeft, opp: day09DirRight},
	{dr: 0, dc: 1, bit: day09DirRight, opp: day09DirLeft},
}

func day09TraceMask(ch byte) (uint8, bool) {
	switch ch {
	case '|':
		return day09DirUp | day09DirDown, true
	case '-':
		return day09DirLeft | day09DirRight, true
	case 'F':
		return day09DirDown | day09DirRight, true
	case '7':
		return day09DirDown | day09DirLeft, true
	case 'L':
		return day09DirUp | day09DirRight, true
	case 'J':
		return day09DirUp | day09DirLeft, true
	default:
		return 0, false
	}
}

func day09MaskToTrace(mask uint8) (byte, bool) {
	switch mask {
	case day09DirUp | day09DirDown:
		return '|', true
	case day09DirLeft | day09DirRight:
		return '-', true
	case day09DirDown | day09DirRight:
		return 'F', true
	case day09DirDown | day09DirLeft:
		return '7', true
	case day09DirUp | day09DirRight:
		return 'L', true
	case day09DirUp | day09DirLeft:
		return 'J', true
	default:
		return 0, false
	}
}

func day09BasePrintTime(ch byte) int64 {
	switch ch {
	case '|':
		return 2
	case '-':
		return 3
	case 'F':
		return 5
	case '7':
		return 7
	case 'L':
		return 11
	case 'J':
		return 13
	default:
		return 0
	}
}

func isValidDay09Tile(ch byte) bool {
	if ch == '#' || ch == '.' {
		return true
	}
	_, ok := day09TraceMask(ch)
	return ok
}

// parseDay09Grid parses the mainboard grid, trimming leading and trailing blank
// lines while rejecting empty grids, internal blank lines, ragged rows, and
// unknown tile characters.
func parseDay09Grid(ctx context.Context, input string) ([][]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	rawLines := strings.Split(normalized, "\n")

	start := 0
	for start < len(rawLines) && strings.TrimSpace(rawLines[start]) == "" {
		start++
	}
	end := len(rawLines)
	for end > start && strings.TrimSpace(rawLines[end-1]) == "" {
		end--
	}
	if start >= end {
		return nil, fmt.Errorf("y2026 day09: empty input grid")
	}

	lines := rawLines[start:end]
	cols := len(lines[0])
	if cols == 0 {
		return nil, fmt.Errorf("y2026 day09: empty first row")
	}

	grid := make([][]byte, len(lines))
	for r, line := range lines {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if strings.TrimSpace(line) == "" {
			return nil, fmt.Errorf("y2026 day09: internal blank line at row %d", r+1)
		}
		if len(line) != cols {
			return nil, fmt.Errorf("y2026 day09: ragged row %d width %d (expected %d)", r+1, len(line), cols)
		}
		row := []byte(line)
		for c, ch := range row {
			if !isValidDay09Tile(ch) {
				return nil, fmt.Errorf("y2026 day09: invalid tile %q at (%d,%d)", ch, r, c)
			}
		}
		grid[r] = row
	}

	return grid, nil
}

func checkDay09CellConstraints(r, c int, mc, mn uint8) error {
	if mc&mn != 0 {
		return fmt.Errorf("y2026 day09: contradictory constraints at (%d,%d)", r, c)
	}
	if bits.OnesCount8(mc) > 2 || bits.OnesCount8(mn) > 2 {
		return fmt.Errorf("y2026 day09: overconstrained degree at (%d,%d)", r, c)
	}
	return nil
}

// deduceDay09Grid performs iterative local constraint propagation (queue-based
// fixed-point over single-cell degree-2 constraints) without global search.
func deduceDay09Grid(ctx context.Context, grid [][]byte) ([][]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rows := len(grid)
	if rows == 0 {
		return nil, fmt.Errorf("y2026 day09: empty grid")
	}
	cols := len(grid[0])

	out := make([][]byte, rows)
	for r := 0; r < rows; r++ {
		out[r] = make([]byte, cols)
		copy(out[r], grid[r])
	}

	// Validate initially-known trace tiles against boundaries, obstructions,
	// and adjacent initially-known trace tiles.
	for r := 0; r < rows; r++ {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for c := 0; c < cols; c++ {
			mask, isTrace := day09TraceMask(out[r][c])
			if !isTrace {
				continue
			}
			for _, d := range day09Dirs {
				nr, nc := r+d.dr, c+d.dc
				wantsConn := (mask & d.bit) != 0
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols || out[nr][nc] == '#' {
					if wantsConn {
						return nil, fmt.Errorf("y2026 day09: trace at (%d,%d) connects into wall or boundary", r, c)
					}
					continue
				}
				if nMask, ok := day09TraceMask(out[nr][nc]); ok {
					neighborConn := (nMask & d.opp) != 0
					if wantsConn != neighborConn {
						return nil, fmt.Errorf("y2026 day09: inconsistent adjacent traces at (%d,%d) and (%d,%d)", r, c, nr, nc)
					}
				}
			}
		}
	}

	total := rows * cols
	mustConn := make([]uint8, total)
	mustNoConn := make([]uint8, total)
	inQueue := make([]bool, total)
	queue := make([]int, 0, total/4)

	// Seed constraints for every damaged tile '.' from its initial neighbors.
	for r := 0; r < rows; r++ {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for c := 0; c < cols; c++ {
			if out[r][c] != '.' {
				continue
			}
			var mc, mn uint8
			for _, d := range day09Dirs {
				nr, nc := r+d.dr, c+d.dc
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols || out[nr][nc] == '#' {
					mn |= d.bit
					continue
				}
				if nMask, ok := day09TraceMask(out[nr][nc]); ok {
					if (nMask & d.opp) != 0 {
						mc |= d.bit
					} else {
						mn |= d.bit
					}
				}
			}
			if err := checkDay09CellConstraints(r, c, mc, mn); err != nil {
				return nil, err
			}
			idx := r*cols + c
			mustConn[idx] = mc
			mustNoConn[idx] = mn
			if bits.OnesCount8(mc) == 2 || bits.OnesCount8(mn) == 2 {
				inQueue[idx] = true
				queue = append(queue, idx)
			}
		}
	}

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		idx := queue[head]
		inQueue[idx] = false
		r := idx / cols
		c := idx % cols
		if out[r][c] != '.' {
			continue
		}

		mc := mustConn[idx]
		mn := mustNoConn[idx]
		if err := checkDay09CellConstraints(r, c, mc, mn); err != nil {
			return nil, err
		}

		var connMask uint8
		if bits.OnesCount8(mc) == 2 {
			connMask = mc
		} else if bits.OnesCount8(mn) == 2 {
			connMask = day09DirAll ^ mn
		} else {
			continue
		}

		if (connMask&mc) != mc || (connMask&mn) != 0 || bits.OnesCount8(connMask) != 2 {
			return nil, fmt.Errorf("y2026 day09: failed to resolve tile at (%d,%d)", r, c)
		}
		ch, ok := day09MaskToTrace(connMask)
		if !ok {
			return nil, fmt.Errorf("y2026 day09: invalid resolved mask %04b at (%d,%d)", connMask, r, c)
		}
		out[r][c] = ch

		for _, d := range day09Dirs {
			nr, nc := r+d.dr, c+d.dc
			wantsConn := (connMask & d.bit) != 0
			if nr < 0 || nr >= rows || nc < 0 || nc >= cols || out[nr][nc] == '#' {
				if wantsConn {
					return nil, fmt.Errorf("y2026 day09: deduced trace at (%d,%d) connects into wall or boundary", r, c)
				}
				continue
			}

			if out[nr][nc] == '.' {
				nIdx := nr*cols + nc
				if wantsConn {
					mustConn[nIdx] |= d.opp
				} else {
					mustNoConn[nIdx] |= d.opp
				}
				nmc := mustConn[nIdx]
				nmn := mustNoConn[nIdx]
				if err := checkDay09CellConstraints(nr, nc, nmc, nmn); err != nil {
					return nil, err
				}
				if !inQueue[nIdx] && (bits.OnesCount8(nmc) == 2 || bits.OnesCount8(nmn) == 2) {
					inQueue[nIdx] = true
					queue = append(queue, nIdx)
				}
				continue
			}

			if nMask, ok := day09TraceMask(out[nr][nc]); ok {
				if wantsConn != ((nMask & d.opp) != 0) {
					return nil, fmt.Errorf("y2026 day09: deduced trace at (%d,%d) conflicts with (%d,%d)", r, c, nr, nc)
				}
			}
		}
	}

	return out, nil
}

// scoreDay09Grid computes the total print time in microseconds over all known
// trace tiles in the grid.
func scoreDay09Grid(grid [][]byte) int64 {
	var total int64
	for r, row := range grid {
		for c, ch := range row {
			base := day09BasePrintTime(ch)
			if base == 0 {
				continue
			}
			factor := 1 + int64(r) + 1000*int64(c)
			total += base * factor
		}
	}
	return total
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	grid, err := parseDay09Grid(ctx, input)
	if err != nil {
		return "", err
	}
	deduced, err := deduceDay09Grid(ctx, grid)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(scoreDay09Grid(deduced), 10), nil
}

func solveDay09Part2(ctx context.Context, input string) (string, error) {
	grid, err := parseDay09Grid(ctx, input)
	if err != nil {
		return "", err
	}
	deduced, err := deduceDay09Grid(ctx, grid)
	if err != nil {
		return "", err
	}
	repaired, err := repairDay09SingleLoop(ctx, deduced)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(scoreDay09Grid(repaired), 10), nil
}

const (
	day09EdgeUnknown uint8 = iota
	day09EdgeOn
	day09EdgeOff
)

const (
	day09FaceUncolored uint8 = iota
	day09FaceOut
	day09FaceIn
)

type day09LoopSolver struct {
	rows            int
	cols            int
	numCells        int
	numEdges        int
	numFaces        int
	totalTraceCells int
	firstTraceCell  int

	isObs        []bool
	cellEdges    [][4]int // Up, Down, Left, Right (-1 if out of bounds)
	boundaryOff  []uint8
	edgeU        []int
	edgeV        []int
	edgeFaceA    []int
	edgeFaceB    []int
	faceEdges    [][]int

	// Reusable scratch buffers for propagation and Tarjan checks.
	edgeQueue   []int
	edgeValQ    []uint8
	faceQueue   []int
	faceQueued  []bool
	compID      []int
	compParity  []uint8
	bfsVisited  []int
	bfsGen      int
	bfsQueue    []int
	tarjanDisc  []int
	tarjanLow   []int
	tarjanPar   []int
	tarjanDir   []uint8
	tarjanChild []int
	tarjanStack []int

	searchChecks int
}

type day09LoopState struct {
	edgeState      []uint8
	onCount        []uint8
	offCount       []uint8
	otherEnd       []int32
	pathLen        []int32
	faceColor      []uint8
	unknownCount   int
	closedFullLoop bool
}

func newDay09LoopState(s *day09LoopSolver) *day09LoopState {
	st := &day09LoopState{
		edgeState:    make([]uint8, s.numEdges),
		onCount:      make([]uint8, s.numCells),
		offCount:     make([]uint8, s.numCells),
		otherEnd:     make([]int32, s.numCells),
		pathLen:      make([]int32, s.numCells),
		faceColor:    make([]uint8, s.numFaces),
		unknownCount: s.numEdges,
	}
	for i := 0; i < s.numCells; i++ {
		st.otherEnd[i] = int32(i)
		st.pathLen[i] = 1
		st.offCount[i] = s.boundaryOff[i]
	}
	st.faceColor[0] = day09FaceOut
	return st
}

func (st *day09LoopState) copyFrom(src *day09LoopState) {
	copy(st.edgeState, src.edgeState)
	copy(st.onCount, src.onCount)
	copy(st.offCount, src.offCount)
	copy(st.otherEnd, src.otherEnd)
	copy(st.pathLen, src.pathLen)
	copy(st.faceColor, src.faceColor)
	st.unknownCount = src.unknownCount
	st.closedFullLoop = src.closedFullLoop
}

func (st *day09LoopState) clone(s *day09LoopSolver) *day09LoopState {
	dst := &day09LoopState{
		edgeState:      make([]uint8, s.numEdges),
		onCount:        make([]uint8, s.numCells),
		offCount:       make([]uint8, s.numCells),
		otherEnd:       make([]int32, s.numCells),
		pathLen:        make([]int32, s.numCells),
		faceColor:      make([]uint8, s.numFaces),
		unknownCount:   st.unknownCount,
		closedFullLoop: st.closedFullLoop,
	}
	dst.copyFrom(st)
	return dst
}

func newDay09LoopSolver(grid [][]byte) (*day09LoopSolver, error) {
	rows := len(grid)
	if rows < 2 {
		return nil, fmt.Errorf("y2026 day09 part2: grid requires at least 2 rows")
	}
	cols := len(grid[0])
	if cols < 2 {
		return nil, fmt.Errorf("y2026 day09 part2: grid requires at least 2 cols")
	}

	numCells := rows * cols
	isObs := make([]bool, numCells)
	totalTrace := 0
	evenCount := 0
	oddCount := 0
	firstTrace := -1

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			idx := r*cols + c
			if grid[r][c] == '#' {
				isObs[idx] = true
				continue
			}
			totalTrace++
			if firstTrace == -1 {
				firstTrace = idx
			}
			if (r+c)&1 == 0 {
				evenCount++
			} else {
				oddCount++
			}
		}
	}

	if totalTrace < 4 {
		return nil, fmt.Errorf("y2026 day09 part2: insufficient trace cells (%d)", totalTrace)
	}
	if evenCount != oddCount {
		return nil, fmt.Errorf("y2026 day09 part2: bipartite parity mismatch (%d even vs %d odd)", evenCount, oddCount)
	}

	horizCount := rows * (cols - 1)
	vertCount := (rows - 1) * cols
	numEdges := horizCount + vertCount
	numFaces := 1 + (rows-1)*(cols-1)

	cellEdges := make([][4]int, numCells)
	boundaryOff := make([]uint8, numCells)
	for i := 0; i < numCells; i++ {
		cellEdges[i] = [4]int{-1, -1, -1, -1}
	}

	edgeU := make([]int, numEdges)
	edgeV := make([]int, numEdges)
	edgeFaceA := make([]int, numEdges)
	edgeFaceB := make([]int, numEdges)
	faceEdges := make([][]int, numFaces)
	faceEdges[0] = make([]int, 0, 2*(rows-1)+2*(cols-1))
	for f := 1; f < numFaces; f++ {
		faceEdges[f] = make([]int, 0, 4)
	}

	// Horizontal edges: (r, c) <-> (r, c+1)
	e := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols-1; c++ {
			u := r*cols + c
			v := u + 1
			edgeU[e] = u
			edgeV[e] = v
			cellEdges[u][3] = e // Right
			cellEdges[v][2] = e // Left

			fA := 0
			if r > 0 {
				fA = 1 + (r-1)*(cols-1) + c
			}
			fB := 0
			if r < rows-1 {
				fB = 1 + r*(cols-1) + c
			}
			edgeFaceA[e] = fA
			edgeFaceB[e] = fB
			faceEdges[fA] = append(faceEdges[fA], e)
			faceEdges[fB] = append(faceEdges[fB], e)
			e++
		}
	}

	// Vertical edges: (r, c) <-> (r+1, c)
	for r := 0; r < rows-1; r++ {
		for c := 0; c < cols; c++ {
			u := r*cols + c
			v := u + cols
			edgeU[e] = u
			edgeV[e] = v
			cellEdges[u][1] = e // Down
			cellEdges[v][0] = e // Up

			fA := 0
			if c > 0 {
				fA = 1 + r*(cols-1) + (c - 1)
			}
			fB := 0
			if c < cols-1 {
				fB = 1 + r*(cols-1) + c
			}
			edgeFaceA[e] = fA
			edgeFaceB[e] = fB
			faceEdges[fA] = append(faceEdges[fA], e)
			faceEdges[fB] = append(faceEdges[fB], e)
			e++
		}
	}

	for i := 0; i < numCells; i++ {
		if isObs[i] {
			continue
		}
		var b uint8
		for d := 0; d < 4; d++ {
			if cellEdges[i][d] == -1 {
				b++
			}
		}
		if b > 2 {
			return nil, fmt.Errorf("y2026 day09 part2: trace cell %d has too many boundary edges", i)
		}
		boundaryOff[i] = b
	}

	return &day09LoopSolver{
		rows:            rows,
		cols:            cols,
		numCells:        numCells,
		numEdges:        numEdges,
		numFaces:        numFaces,
		totalTraceCells: totalTrace,
		firstTraceCell:  firstTrace,
		isObs:           isObs,
		cellEdges:       cellEdges,
		boundaryOff:     boundaryOff,
		edgeU:           edgeU,
		edgeV:           edgeV,
		edgeFaceA:       edgeFaceA,
		edgeFaceB:       edgeFaceB,
		faceEdges:       faceEdges,
		edgeQueue:       make([]int, 0, numEdges),
		edgeValQ:        make([]uint8, 0, numEdges),
		faceQueue:       make([]int, 0, numFaces),
		faceQueued:      make([]bool, numFaces),
		compID:          make([]int, numFaces),
		compParity:      make([]uint8, numFaces),
		bfsVisited:      make([]int, numFaces),
		bfsQueue:        make([]int, 0, numFaces),
		tarjanDisc:      make([]int, numCells),
		tarjanLow:       make([]int, numCells),
		tarjanPar:       make([]int, numCells),
		tarjanDir:       make([]uint8, numCells),
		tarjanChild:     make([]int, numCells),
		tarjanStack:     make([]int, 0, numCells),
	}, nil
}

func (s *day09LoopSolver) adjacentEdge(u, v int) int {
	ur, uc := u/s.cols, u%s.cols
	vr, vc := v/s.cols, v%s.cols
	dr := vr - ur
	dc := vc - uc
	switch {
	case dr == -1 && dc == 0:
		return s.cellEdges[u][0]
	case dr == 1 && dc == 0:
		return s.cellEdges[u][1]
	case dr == 0 && dc == -1:
		return s.cellEdges[u][2]
	case dr == 0 && dc == 1:
		return s.cellEdges[u][3]
	default:
		return -1
	}
}

func (s *day09LoopSolver) resetQueues() {
	s.edgeQueue = s.edgeQueue[:0]
	s.edgeValQ = s.edgeValQ[:0]
	for _, f := range s.faceQueue {
		s.faceQueued[f] = false
	}
	s.faceQueue = s.faceQueue[:0]
}

func (s *day09LoopSolver) enqueueEdge(e int, val uint8) {
	s.edgeQueue = append(s.edgeQueue, e)
	s.edgeValQ = append(s.edgeValQ, val)
}

func (s *day09LoopSolver) enqueueFace(f int) {
	if !s.faceQueued[f] {
		s.faceQueued[f] = true
		s.faceQueue = append(s.faceQueue, f)
	}
}

// propagateFast enforces local degree-2 rules, path-endpoint cycle prevention,
// and direct dual face 2-coloring for all queued assignments.
func (s *day09LoopSolver) propagateFast(st *day09LoopState) bool {
	eHead := 0
	fHead := 0
	for eHead < len(s.edgeQueue) || fHead < len(s.faceQueue) {
		for eHead < len(s.edgeQueue) {
			e := s.edgeQueue[eHead]
			val := s.edgeValQ[eHead]
			eHead++

			cur := st.edgeState[e]
			if cur == val {
				continue
			}
			if cur != day09EdgeUnknown {
				return false
			}

			u := s.edgeU[e]
			v := s.edgeV[e]
			if val == day09EdgeOn && (s.isObs[u] || s.isObs[v]) {
				return false
			}

			st.edgeState[e] = val
			st.unknownCount--

			// Rule A: Degree-2 constraint on non-obstruction cells.
			for k := 0; k < 2; k++ {
				x := u
				if k == 1 {
					x = v
				}
				if s.isObs[x] {
					continue
				}
				if val == day09EdgeOn {
					st.onCount[x]++
					if st.onCount[x] > 2 {
						return false
					}
					if st.onCount[x] == 2 {
						for d := 0; d < 4; d++ {
							ne := s.cellEdges[x][d]
							if ne != -1 && st.edgeState[ne] == day09EdgeUnknown {
								s.enqueueEdge(ne, day09EdgeOff)
							}
						}
					}
				} else {
					st.offCount[x]++
					if st.offCount[x] > 2 {
						return false
					}
					if st.offCount[x] == 2 {
						for d := 0; d < 4; d++ {
							ne := s.cellEdges[x][d]
							if ne != -1 && st.edgeState[ne] == day09EdgeUnknown {
								s.enqueueEdge(ne, day09EdgeOn)
							}
						}
					}
				}
			}

			// Rule B: Single-loop path endpoint tracking when edge becomes ON.
			if val == day09EdgeOn {
				a := int(st.otherEnd[u])
				b := int(st.otherEnd[v])
				if a == v {
					if int(st.pathLen[u]) < s.totalTraceCells {
						return false
					}
					st.closedFullLoop = true
				} else {
					newLen := st.pathLen[u] + st.pathLen[v]
					st.otherEnd[a] = int32(b)
					st.otherEnd[b] = int32(a)
					st.pathLen[a] = newLen
					st.pathLen[b] = newLen

					eAB := s.adjacentEdge(a, b)
					if int(newLen) == s.totalTraceCells {
						if eAB == -1 {
							return false
						}
						if st.edgeState[eAB] == day09EdgeOff {
							return false
						}
						if st.edgeState[eAB] == day09EdgeUnknown {
							s.enqueueEdge(eAB, day09EdgeOn)
						}
					} else if newLen >= 4 && eAB != -1 && st.edgeState[eAB] == day09EdgeUnknown {
						s.enqueueEdge(eAB, day09EdgeOff)
					}
				}
			}

			// Rule C1: Direct dual face coloring across edge e.
			fA := s.edgeFaceA[e]
			fB := s.edgeFaceB[e]
			cA := st.faceColor[fA]
			cB := st.faceColor[fB]
			if cA != day09FaceUncolored && cB != day09FaceUncolored {
				if (val == day09EdgeOn) != (cA != cB) {
					return false
				}
			} else if cA != day09FaceUncolored {
				if val == day09EdgeOn {
					st.faceColor[fB] = 3 - cA
				} else {
					st.faceColor[fB] = cA
				}
				s.enqueueFace(fB)
			} else if cB != day09FaceUncolored {
				if val == day09EdgeOn {
					st.faceColor[fA] = 3 - cB
				} else {
					st.faceColor[fA] = cB
				}
				s.enqueueFace(fA)
			}
		}

		for fHead < len(s.faceQueue) {
			f := s.faceQueue[fHead]
			fHead++
			s.faceQueued[f] = false

			cf := st.faceColor[f]
			if cf == day09FaceUncolored {
				continue
			}
			for _, e := range s.faceEdges[f] {
				f2 := s.edgeFaceA[e]
				if f2 == f {
					f2 = s.edgeFaceB[e]
				}
				c2 := st.faceColor[f2]
				es := st.edgeState[e]
				if es == day09EdgeUnknown {
					if c2 != day09FaceUncolored {
						if cf != c2 {
							s.enqueueEdge(e, day09EdgeOn)
						} else {
							s.enqueueEdge(e, day09EdgeOff)
						}
					}
					continue
				}
				wantC2 := cf
				if es == day09EdgeOn {
					wantC2 = 3 - cf
				}
				if c2 == day09FaceUncolored {
					st.faceColor[f2] = wantC2
					s.enqueueFace(f2)
				} else if c2 != wantC2 {
					return false
				}
			}
		}
	}
	return true
}

// propagateDualGlobal runs dual parity component propagation (Rule C2) and
// OUT/IN dual region connectivity forcing (Rule E). Returns (ok, changed).
func (s *day09LoopSolver) propagateDualGlobal(st *day09LoopState) (bool, bool) {
	// Rule C2: 2-color all connected components of determined dual edges.
	for i := 0; i < s.numFaces; i++ {
		s.compID[i] = -1
		s.compParity[i] = 0
	}
	comp := 0
	for start := 0; start < s.numFaces; start++ {
		if s.compID[start] != -1 {
			continue
		}
		s.compID[start] = comp
		s.compParity[start] = 0
		q := s.bfsQueue[:0]
		q = append(q, start)
		for head := 0; head < len(q); head++ {
			f := q[head]
			pf := s.compParity[f]
			for _, e := range s.faceEdges[f] {
				es := st.edgeState[e]
				if es == day09EdgeUnknown {
					continue
				}
				f2 := s.edgeFaceA[e]
				if f2 == f {
					f2 = s.edgeFaceB[e]
				}
				wantP := pf
				if es == day09EdgeOn {
					wantP ^= 1
				}
				if s.compID[f2] == -1 {
					s.compID[f2] = comp
					s.compParity[f2] = wantP
					q = append(q, f2)
				} else if s.compParity[f2] != wantP {
					return false, false
				}
			}
		}
		s.bfsQueue = q[:0]
		comp++
	}

	s.resetQueues()
	enqueued := false
	for e := 0; e < s.numEdges; e++ {
		if st.edgeState[e] != day09EdgeUnknown {
			continue
		}
		fA := s.edgeFaceA[e]
		fB := s.edgeFaceB[e]
		if s.compID[fA] == s.compID[fB] {
			if s.compParity[fA] != s.compParity[fB] {
				s.enqueueEdge(e, day09EdgeOn)
			} else {
				s.enqueueEdge(e, day09EdgeOff)
			}
			enqueued = true
		}
	}

	// Rule E: Dual OUT and IN connectivity.
	// 1. Reachability from face 0 (OUT) avoiding ON edges and IN faces.
	s.bfsGen++
	genOut := s.bfsGen
	q := s.bfsQueue[:0]
	s.bfsVisited[0] = genOut
	q = append(q, 0)
	for head := 0; head < len(q); head++ {
		f := q[head]
		for _, e := range s.faceEdges[f] {
			if st.edgeState[e] == day09EdgeOn {
				continue
			}
			f2 := s.edgeFaceA[e]
			if f2 == f {
				f2 = s.edgeFaceB[e]
			}
			if s.bfsVisited[f2] == genOut || st.faceColor[f2] == day09FaceIn {
				continue
			}
			s.bfsVisited[f2] = genOut
			q = append(q, f2)
		}
	}
	s.bfsQueue = q[:0]

	firstIn := -1
	for f := 0; f < s.numFaces; f++ {
		cf := st.faceColor[f]
		if cf == day09FaceIn && firstIn == -1 {
			firstIn = f
		}
		if s.bfsVisited[f] != genOut {
			if cf == day09FaceOut {
				return false, false
			}
			if cf == day09FaceUncolored {
				st.faceColor[f] = day09FaceIn
				s.enqueueFace(f)
				enqueued = true
				if firstIn == -1 {
					firstIn = f
				}
			}
		}
	}

	// 2. Reachability from first IN face avoiding ON edges and OUT faces.
	if firstIn != -1 {
		s.bfsGen++
		genIn := s.bfsGen
		q := s.bfsQueue[:0]
		s.bfsVisited[firstIn] = genIn
		q = append(q, firstIn)
		for head := 0; head < len(q); head++ {
			f := q[head]
			for _, e := range s.faceEdges[f] {
				if st.edgeState[e] == day09EdgeOn {
					continue
				}
				f2 := s.edgeFaceA[e]
				if f2 == f {
					f2 = s.edgeFaceB[e]
				}
				if s.bfsVisited[f2] == genIn || st.faceColor[f2] == day09FaceOut {
					continue
				}
				s.bfsVisited[f2] = genIn
				q = append(q, f2)
			}
		}
		s.bfsQueue = q[:0]

		for f := 0; f < s.numFaces; f++ {
			if s.bfsVisited[f] != genIn {
				cf := st.faceColor[f]
				if cf == day09FaceIn {
					return false, false
				}
				if cf == day09FaceUncolored {
					st.faceColor[f] = day09FaceOut
					s.enqueueFace(f)
					enqueued = true
				}
			}
		}
	}

	return true, enqueued
}

// checkPrimalBiconnected verifies (Rule D) that all non-obstruction cells form
// a single biconnected component over edges not yet marked OFF.
func (s *day09LoopSolver) checkPrimalBiconnected(st *day09LoopState) bool {
	for i := 0; i < s.numCells; i++ {
		s.tarjanDisc[i] = 0
		s.tarjanLow[i] = 0
		s.tarjanPar[i] = -1
		s.tarjanDir[i] = 0
		s.tarjanChild[i] = 0
	}

	root := s.firstTraceCell
	timer := 1
	s.tarjanDisc[root] = 1
	s.tarjanLow[root] = 1
	stack := s.tarjanStack[:0]
	stack = append(stack, root)

	for len(stack) > 0 {
		u := stack[len(stack)-1]
		d := int(s.tarjanDir[u])
		if d < 4 {
			s.tarjanDir[u] = uint8(d + 1)
			e := s.cellEdges[u][d]
			if e == -1 || st.edgeState[e] == day09EdgeOff {
				continue
			}
			v := s.edgeU[e]
			if v == u {
				v = s.edgeV[e]
			}
			if s.isObs[v] {
				continue
			}
			if s.tarjanDisc[v] == 0 {
				s.tarjanChild[u]++
				if u == root && s.tarjanChild[u] > 1 {
					s.tarjanStack = stack[:0]
					return false
				}
				timer++
				s.tarjanDisc[v] = timer
				s.tarjanLow[v] = timer
				s.tarjanPar[v] = u
				stack = append(stack, v)
			} else if v != s.tarjanPar[u] {
				if s.tarjanDisc[v] < s.tarjanLow[u] {
					s.tarjanLow[u] = s.tarjanDisc[v]
				}
			}
		} else {
			stack = stack[:len(stack)-1]
			p := s.tarjanPar[u]
			if p != -1 {
				if s.tarjanLow[u] < s.tarjanLow[p] {
					s.tarjanLow[p] = s.tarjanLow[u]
				}
				if p != root && s.tarjanLow[u] >= s.tarjanDisc[p] {
					s.tarjanStack = stack[:0]
					return false
				}
			}
		}
	}
	s.tarjanStack = stack[:0]

	return timer == s.totalTraceCells
}

func (s *day09LoopSolver) propagateFull(st *day09LoopState) bool {
	if !s.propagateFast(st) {
		return false
	}
	for st.unknownCount > 0 {
		ok, changed := s.propagateDualGlobal(st)
		if !ok {
			return false
		}
		if !changed {
			break
		}
		if !s.propagateFast(st) {
			return false
		}
	}
	if !s.checkPrimalBiconnected(st) {
		return false
	}
	return true
}

func (s *day09LoopSolver) selectCandidateEdges(st *day09LoopState, lastEdge, limit int) []int {
	type cand struct {
		edge  int
		score int
	}
	lr, lc := -1, -1
	if lastEdge >= 0 {
		lu := s.edgeU[lastEdge]
		lr, lc = lu/s.cols, lu%s.cols
	}
	var cands []cand
	for e := 0; e < s.numEdges; e++ {
		if st.edgeState[e] != day09EdgeUnknown {
			continue
		}
		u := s.edgeU[e]
		v := s.edgeV[e]
		degU := st.onCount[u] + st.offCount[u]
		degV := st.onCount[v] + st.offCount[v]
		score := 0
		if degU == 2 {
			score += 100
		} else if degU == 1 {
			score += 20
		}
		if degV == 2 {
			score += 100
		} else if degV == 1 {
			score += 20
		}
		if st.faceColor[s.edgeFaceA[e]] != day09FaceUncolored || st.faceColor[s.edgeFaceB[e]] != day09FaceUncolored {
			score += 30
		}
		if st.pathLen[u] > 1 || st.pathLen[v] > 1 {
			bonus := int(st.pathLen[u] + st.pathLen[v])
			if bonus > 15 {
				bonus = 15
			}
			score += 5 + bonus
		}
		if lr >= 0 {
			ur, uc := u/s.cols, u%s.cols
			dist := ur - lr
			if dist < 0 {
				dist = -dist
			}
			dc := uc - lc
			if dc < 0 {
				dc = -dc
			}
			dist += dc
			if dist <= 2 {
				score += 500
			} else if dist <= 5 {
				score += 250
			} else if dist <= 10 {
				score += 100
			}
		}
		cands = append(cands, cand{edge: e, score: score})
	}
	if len(cands) <= 1 {
		out := make([]int, len(cands))
		for i, c := range cands {
			out[i] = c.edge
		}
		return out
	}
	// Partial selection sort for top `limit` candidates.
	if limit > len(cands) {
		limit = len(cands)
	}
	out := make([]int, limit)
	for i := 0; i < limit; i++ {
		best := i
		for j := i + 1; j < len(cands); j++ {
			if cands[j].score > cands[best].score {
				best = j
			}
		}
		cands[i], cands[best] = cands[best], cands[i]
		out[i] = cands[i].edge
	}
	return out
}

func (s *day09LoopSolver) search(ctx context.Context, st *day09LoopState, depth, lastEdge int, scratchPool *[]*day09LoopState) (bool, error) {
	for depth >= len(*scratchPool) {
		*scratchPool = append(*scratchPool, newDay09LoopState(s))
	}
	scratch := (*scratchPool)[depth]

	for {
		s.searchChecks++
		if s.searchChecks&255 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}

		if !s.propagateFull(st) {
			return false, nil
		}
		if st.unknownCount == 0 {
			return st.closedFullLoop, nil
		}

		probeLimit := 10
		if depth == 0 {
			probeLimit = 48
		} else if depth <= 3 {
			probeLimit = 20
		}
		cands := s.selectCandidateEdges(st, lastEdge, probeLimit)
		if len(cands) == 0 {
			return false, nil
		}

		forcedAny := false
		bestEdge := cands[0]
		bestProduct := -1
		bestFirstVal := day09EdgeOn

		for idx, e := range cands {
			if st.edgeState[e] != day09EdgeUnknown {
				continue
			}
			useFull := depth == 0 && idx < 16
			prevUnknown := st.unknownCount

			// Probe ON
			scratch.copyFrom(st)
			s.resetQueues()
			s.enqueueEdge(e, day09EdgeOn)
			onOK := s.propagateFast(scratch)
			if onOK && useFull {
				onOK = s.propagateFull(scratch)
			}
			forcedOn := prevUnknown - scratch.unknownCount

			// Probe OFF
			scratch.copyFrom(st)
			s.resetQueues()
			s.enqueueEdge(e, day09EdgeOff)
			offOK := s.propagateFast(scratch)
			if offOK && useFull {
				offOK = s.propagateFull(scratch)
			}
			forcedOff := prevUnknown - scratch.unknownCount

			if !onOK && !offOK {
				return false, nil
			}
			if !onOK {
				s.resetQueues()
				s.enqueueEdge(e, day09EdgeOff)
				if !s.propagateFast(st) {
					return false, nil
				}
				forcedAny = true
				continue
			}
			if !offOK {
				s.resetQueues()
				s.enqueueEdge(e, day09EdgeOn)
				if !s.propagateFast(st) {
					return false, nil
				}
				forcedAny = true
				continue
			}

			prod := (forcedOn + 1) * (forcedOff + 1)
			if prod > bestProduct {
				bestProduct = prod
				bestEdge = e
				if forcedOn >= forcedOff {
					bestFirstVal = day09EdgeOn
				} else {
					bestFirstVal = day09EdgeOff
				}
			}
		}

		if forcedAny {
			s.resetQueues()
			continue
		}

		secondVal := day09EdgeOff
		if bestFirstVal == day09EdgeOff {
			secondVal = day09EdgeOn
		}

		child := st.clone(s)
		s.resetQueues()
		s.enqueueEdge(bestEdge, bestFirstVal)
		ok, err := s.search(ctx, child, depth+1, bestEdge, scratchPool)
		if err != nil {
			return false, err
		}
		if ok {
			st.copyFrom(child)
			return true, nil
		}

		// Try opposite branch in-place.
		lastEdge = bestEdge
		s.resetQueues()
		s.enqueueEdge(bestEdge, secondVal)
	}
}

func repairDay09SingleLoop(ctx context.Context, grid [][]byte) ([][]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s, err := newDay09LoopSolver(grid)
	if err != nil {
		return nil, err
	}
	st := newDay09LoopState(s)

	s.resetQueues()
	// Seed obstruction edges as OFF first.
	for r := 0; r < s.rows; r++ {
		for c := 0; c < s.cols; c++ {
			u := r*s.cols + c
			if s.isObs[u] {
				for d := 0; d < 4; d++ {
					if ne := s.cellEdges[u][d]; ne != -1 {
						s.enqueueEdge(ne, day09EdgeOff)
					}
				}
			}
		}
	}
	if !s.propagateFast(st) {
		return nil, fmt.Errorf("y2026 day09 part2: contradiction seeding obstructions")
	}

	// Seed boundary-constrained trace cells and initially known trace tiles.
	s.resetQueues()
	s.enqueueFace(0)
	for r := 0; r < s.rows; r++ {
		for c := 0; c < s.cols; c++ {
			u := r*s.cols + c
			if s.isObs[u] {
				continue
			}
			ch := grid[r][c]
			if mask, ok := day09TraceMask(ch); ok {
				for dIdx, d := range day09Dirs {
					ne := s.cellEdges[u][dIdx]
					wantsConn := (mask & d.bit) != 0
					if ne == -1 {
						if wantsConn {
							return nil, fmt.Errorf("y2026 day09 part2: trace at (%d,%d) connects out of bounds", r, c)
						}
						continue
					}
					if wantsConn {
						s.enqueueEdge(ne, day09EdgeOn)
					} else {
						s.enqueueEdge(ne, day09EdgeOff)
					}
				}
			} else if st.offCount[u] == 2 {
				for dIdx := 0; dIdx < 4; dIdx++ {
					ne := s.cellEdges[u][dIdx]
					if ne != -1 && st.edgeState[ne] == day09EdgeUnknown {
						s.enqueueEdge(ne, day09EdgeOn)
					}
				}
			}
		}
	}

	scratchPool := make([]*day09LoopState, 0, 16)
	ok, err := s.search(ctx, st, 0, -1, &scratchPool)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("y2026 day09 part2: no valid single-loop repair found")
	}

	repaired := make([][]byte, s.rows)
	for r := 0; r < s.rows; r++ {
		repaired[r] = make([]byte, s.cols)
		for c := 0; c < s.cols; c++ {
			u := r*s.cols + c
			if s.isObs[u] {
				repaired[r][c] = '#'
				continue
			}
			var mask uint8
			for dIdx, d := range day09Dirs {
				ne := s.cellEdges[u][dIdx]
				if ne != -1 && st.edgeState[ne] == day09EdgeOn {
					mask |= d.bit
				}
			}
			ch, valid := day09MaskToTrace(mask)
			if !valid {
				return nil, fmt.Errorf("y2026 day09 part2: invalid reconstructed mask %04b at (%d,%d)", mask, r, c)
			}
			repaired[r][c] = ch
		}
	}

	if err := verifyDay09SingleLoop(grid, repaired); err != nil {
		return nil, err
	}
	return repaired, nil
}

// verifyDay09SingleLoop independently checks that repaired satisfies all
// original tiles, has valid degree-2 trace connectivity, and forms one closed
// loop covering every non-obstruction cell.
func verifyDay09SingleLoop(origGrid, repaired [][]byte) error {
	rows := len(origGrid)
	if rows == 0 || len(repaired) != rows {
		return fmt.Errorf("y2026 day09 part2: row count mismatch")
	}
	cols := len(origGrid[0])
	totalTrace := 0
	sr, sc := -1, -1

	for r := 0; r < rows; r++ {
		if len(origGrid[r]) != cols || len(repaired[r]) != cols {
			return fmt.Errorf("y2026 day09 part2: col count mismatch at row %d", r)
		}
		for c := 0; c < cols; c++ {
			orig := origGrid[r][c]
			rep := repaired[r][c]
			if orig == '#' {
				if rep != '#' {
					return fmt.Errorf("y2026 day09 part2: obstruction overwritten at (%d,%d)", r, c)
				}
				continue
			}
			if orig != '.' && rep != orig {
				return fmt.Errorf("y2026 day09 part2: known tile modified at (%d,%d)", r, c)
			}
			mask, ok := day09TraceMask(rep)
			if !ok {
				return fmt.Errorf("y2026 day09 part2: non-trace tile %q at (%d,%d)", rep, r, c)
			}
			for _, d := range day09Dirs {
				nr, nc := r+d.dr, c+d.dc
				wantsConn := (mask & d.bit) != 0
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols || repaired[nr][nc] == '#' {
					if wantsConn {
						return fmt.Errorf("y2026 day09 part2: trace at (%d,%d) connects into wall or boundary", r, c)
					}
					continue
				}
				nMask, nOK := day09TraceMask(repaired[nr][nc])
				if !nOK {
					return fmt.Errorf("y2026 day09 part2: invalid neighbor tile at (%d,%d)", nr, nc)
				}
				if wantsConn != ((nMask & d.opp) != 0) {
					return fmt.Errorf("y2026 day09 part2: trace mismatch between (%d,%d) and (%d,%d)", r, c, nr, nc)
				}
			}
			totalTrace++
			if sr == -1 {
				sr, sc = r, c
			}
		}
	}

	if totalTrace < 4 {
		return fmt.Errorf("y2026 day09 part2: insufficient trace cells (%d)", totalTrace)
	}

	prevR, prevC := -1, -1
	curR, curC := sr, sc
	for step := 0; step < totalTrace; step++ {
		mask, _ := day09TraceMask(repaired[curR][curC])
		nextR, nextC := -1, -1
		for _, d := range day09Dirs {
			if (mask & d.bit) == 0 {
				continue
			}
			nr, nc := curR+d.dr, curC+d.dc
			if nr == prevR && nc == prevC {
				continue
			}
			nextR, nextC = nr, nc
			break
		}
		if nextR == -1 {
			return fmt.Errorf("y2026 day09 part2: dead end at (%d,%d)", curR, curC)
		}
		prevR, prevC = curR, curC
		curR, curC = nextR, nextC
		if step < totalTrace-1 && curR == sr && curC == sc {
			return fmt.Errorf("y2026 day09 part2: premature loop of length %d < %d", step+1, totalTrace)
		}
	}

	if curR != sr || curC != sc {
		return fmt.Errorf("y2026 day09 part2: walk did not close back to start")
	}
	return nil
}
