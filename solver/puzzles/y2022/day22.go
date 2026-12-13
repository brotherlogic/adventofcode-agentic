package y2022

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 22, 1, solveDay22Part1)
	registry.Register(2022, 22, 2, solveDay22Part2)
}

type day22Instruction struct {
	isTurn bool
	turn   byte
	steps  int
}

type day22Board struct {
	grid     [][]byte
	height   int
	width    int
	rowFirst []int
	rowLast  []int
	colFirst []int
	colLast  []int
	path     []day22Instruction
}

func parseDay22Input(ctx context.Context, input string) (*day22Board, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i == len(lines) {
		return nil, fmt.Errorf("y2022 day22: empty input")
	}

	var mapLines []string
	for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
		line := strings.TrimSuffix(lines[i], "\r")
		mapLines = append(mapLines, line)
		i++
	}

	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i == len(lines) {
		return nil, fmt.Errorf("y2022 day22: missing path instruction line")
	}

	pathLine := strings.TrimSpace(lines[i])
	i++
	for i < len(lines) {
		if strings.TrimSpace(lines[i]) != "" {
			return nil, fmt.Errorf("y2022 day22: unexpected trailing line %d after path", i+1)
		}
		i++
	}

	height := len(mapLines)
	width := 0
	for _, line := range mapLines {
		if len(line) > width {
			width = len(line)
		}
	}
	if width == 0 {
		return nil, fmt.Errorf("y2022 day22: empty board")
	}

	grid := make([][]byte, height)
	rowFirst := make([]int, height)
	rowLast := make([]int, height)
	colFirst := make([]int, width)
	colLast := make([]int, width)
	for c := 0; c < width; c++ {
		colFirst[c] = -1
		colLast[c] = -1
	}

	for r, line := range mapLines {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		row := make([]byte, width)
		first := -1
		last := -1
		for c := 0; c < width; c++ {
			ch := byte(' ')
			if c < len(line) {
				ch = line[c]
			}
			switch ch {
			case ' ', '.', '#':
			default:
				return nil, fmt.Errorf("y2022 day22: row %d col %d: invalid map character %q", r+1, c+1, ch)
			}
			row[c] = ch
			if ch != ' ' {
				if first == -1 {
					first = c
				}
				last = c
				if colFirst[c] == -1 {
					colFirst[c] = r
				}
				colLast[c] = r
			}
		}
		if first == -1 {
			return nil, fmt.Errorf("y2022 day22: row %d has no board tiles", r+1)
		}
		grid[r] = row
		rowFirst[r] = first
		rowLast[r] = last
	}

	path, err := parseDay22Path(ctx, pathLine)
	if err != nil {
		return nil, err
	}

	return &day22Board{
		grid:     grid,
		height:   height,
		width:    width,
		rowFirst: rowFirst,
		rowLast:  rowLast,
		colFirst: colFirst,
		colLast:  colLast,
		path:     path,
	}, nil
}

func parseDay22Path(ctx context.Context, pathLine string) ([]day22Instruction, error) {
	if pathLine == "" {
		return nil, fmt.Errorf("y2022 day22: empty path")
	}

	var instructions []day22Instruction
	for i := 0; i < len(pathLine); {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		ch := pathLine[i]
		if ch == 'L' || ch == 'R' {
			instructions = append(instructions, day22Instruction{
				isTurn: true,
				turn:   ch,
			})
			i++
			continue
		}

		if ch < '0' || ch > '9' {
			return nil, fmt.Errorf("y2022 day22: invalid path character %q at index %d", ch, i)
		}

		steps := 0
		for i < len(pathLine) && pathLine[i] >= '0' && pathLine[i] <= '9' {
			d := int(pathLine[i] - '0')
			if steps > (math.MaxInt-d)/10 {
				return nil, fmt.Errorf("y2022 day22: step count overflow at index %d", i)
			}
			steps = steps*10 + d
			i++
		}
		instructions = append(instructions, day22Instruction{
			steps: steps,
		})
	}

	return instructions, nil
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	board, err := parseDay22Input(ctx, input)
	if err != nil {
		return "", err
	}

	r := 0
	c := -1
	for col := 0; col < board.width; col++ {
		if board.grid[0][col] == '.' {
			c = col
			break
		}
	}
	if c == -1 {
		return "", fmt.Errorf("y2022 day22: no open tile on top row")
	}

	// Facing: 0=right, 1=down, 2=left, 3=up.
	dr := [4]int{0, 1, 0, -1}
	dc := [4]int{1, 0, -1, 0}
	facing := 0

	for idx, inst := range board.path {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		if inst.isTurn {
			if inst.turn == 'R' {
				facing = (facing + 1) % 4
			} else {
				facing = (facing + 3) % 4
			}
			continue
		}

		startR, startC := r, c
		for step := 0; step < inst.steps; step++ {
			if step&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}

			nr := r + dr[facing]
			nc := c + dc[facing]
			if nr < 0 || nr >= board.height || nc < 0 || nc >= board.width || board.grid[nr][nc] == ' ' {
				switch facing {
				case 0:
					nc = board.rowFirst[r]
					nr = r
				case 1:
					nr = board.colFirst[c]
					nc = c
				case 2:
					nc = board.rowLast[r]
					nr = r
				case 3:
					nr = board.colLast[c]
					nc = c
				}
			}

			if board.grid[nr][nc] == '#' {
				break
			}

			r = nr
			c = nc

			if r == startR && c == startC {
				cycleLen := step + 1
				remaining := inst.steps - 1 - step
				step += (remaining / cycleLen) * cycleLen
			}
		}
	}

	password := 1000*(r+1) + 4*(c+1) + facing
	return strconv.Itoa(password), nil
}

type day22Vec3 struct {
	x, y, z int
}

func (v day22Vec3) neg() day22Vec3 {
	return day22Vec3{-v.x, -v.y, -v.z}
}

func (v day22Vec3) add(o day22Vec3) day22Vec3 {
	return day22Vec3{v.x + o.x, v.y + o.y, v.z + o.z}
}

func (v day22Vec3) scale(s int) day22Vec3 {
	return day22Vec3{v.x * s, v.y * s, v.z * s}
}

func (v day22Vec3) dot(o day22Vec3) int {
	return v.x*o.x + v.y*o.y + v.z*o.z
}

type day22CubeFace struct {
	br, bc   int
	r0, c0   int
	normal   day22Vec3
	rightVec day22Vec3
	downVec  day22Vec3
}

type day22Cube struct {
	size      int
	minC      int
	gridRows  int
	gridCols  int
	blockFace [][]int
	faces     [6]day22CubeFace
	byNormal  map[day22Vec3]int
}

func buildDay22Cube(ctx context.Context, board *day22Board) (*day22Cube, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	minC := board.width
	maxC := -1
	tileCount := 0
	for r := 0; r < board.height; r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if board.rowFirst[r] < minC {
			minC = board.rowFirst[r]
		}
		if board.rowLast[r] > maxC {
			maxC = board.rowLast[r]
		}
		for c := board.rowFirst[r]; c <= board.rowLast[r]; c++ {
			if board.grid[r][c] != ' ' {
				tileCount++
			}
		}
	}

	if tileCount == 0 || tileCount%6 != 0 {
		return nil, fmt.Errorf("y2022 day22: tile count %d is not a positive multiple of 6", tileCount)
	}
	faceArea := tileCount / 6
	size := int(math.Round(math.Sqrt(float64(faceArea))))
	if size <= 0 || size*size != faceArea {
		return nil, fmt.Errorf("y2022 day22: face area %d is not a perfect square", faceArea)
	}

	effectiveWidth := maxC - minC + 1
	if board.height%size != 0 || effectiveWidth%size != 0 {
		return nil, fmt.Errorf("y2022 day22: board dimensions (%dx%d) are not multiples of face size %d",
			board.height, effectiveWidth, size)
	}

	gridRows := board.height / size
	gridCols := effectiveWidth / size
	blockFace := make([][]int, gridRows)
	for br := 0; br < gridRows; br++ {
		blockFace[br] = make([]int, gridCols)
		for bc := 0; bc < gridCols; bc++ {
			blockFace[br][bc] = -1
		}
	}

	var faces [6]day22CubeFace
	faceCount := 0
	for br := 0; br < gridRows; br++ {
		r0 := br * size
		for bc := 0; bc < gridCols; bc++ {
			c0 := minC + bc*size
			count := 0
			for lr := 0; lr < size; lr++ {
				for lc := 0; lc < size; lc++ {
					if board.grid[r0+lr][c0+lc] != ' ' {
						count++
					}
				}
			}
			if count == 0 {
				continue
			}
			if count != faceArea {
				return nil, fmt.Errorf("y2022 day22: block (%d,%d) has %d tiles, expected 0 or %d",
					br, bc, count, faceArea)
			}
			if faceCount >= 6 {
				return nil, fmt.Errorf("y2022 day22: more than 6 faces found")
			}
			blockFace[br][bc] = faceCount
			faces[faceCount] = day22CubeFace{
				br: br,
				bc: bc,
				r0: r0,
				c0: c0,
			}
			faceCount++
		}
	}
	if faceCount != 6 {
		return nil, fmt.Errorf("y2022 day22: found %d faces, expected 6", faceCount)
	}

	var visited [6]bool
	visited[0] = true
	faces[0].normal = day22Vec3{0, 0, 1}
	faces[0].rightVec = day22Vec3{1, 0, 0}
	faces[0].downVec = day22Vec3{0, -1, 0}

	byNormal := make(map[day22Vec3]int, 6)
	byNormal[faces[0].normal] = 0

	dbr := [4]int{0, 1, 0, -1}
	dbc := [4]int{1, 0, -1, 0}
	queue := []int{0}
	for len(queue) > 0 {
		idx := queue[0]
		queue = queue[1:]
		cur := faces[idx]

		for dir := 0; dir < 4; dir++ {
			nbr := cur.br + dbr[dir]
			nbc := cur.bc + dbc[dir]
			if nbr < 0 || nbr >= gridRows || nbc < 0 || nbc >= gridCols {
				continue
			}
			nbIdx := blockFace[nbr][nbc]
			if nbIdx == -1 {
				continue
			}

			var n2, u2, v2 day22Vec3
			switch dir {
			case 0: // right
				n2 = cur.rightVec
				u2 = cur.normal.neg()
				v2 = cur.downVec
			case 1: // down
				n2 = cur.downVec
				u2 = cur.rightVec
				v2 = cur.normal.neg()
			case 2: // left
				n2 = cur.rightVec.neg()
				u2 = cur.normal
				v2 = cur.downVec
			case 3: // up
				n2 = cur.downVec.neg()
				u2 = cur.rightVec
				v2 = cur.normal
			}

			if visited[nbIdx] {
				nb := faces[nbIdx]
				if nb.normal != n2 || nb.rightVec != u2 || nb.downVec != v2 {
					return nil, fmt.Errorf("y2022 day22: inconsistent cube folding at block (%d,%d)", nbr, nbc)
				}
				continue
			}

			if _, exists := byNormal[n2]; exists {
				return nil, fmt.Errorf("y2022 day22: overlapping cube face normal %v at block (%d,%d)", n2, nbr, nbc)
			}

			visited[nbIdx] = true
			faces[nbIdx].normal = n2
			faces[nbIdx].rightVec = u2
			faces[nbIdx].downVec = v2
			byNormal[n2] = nbIdx
			queue = append(queue, nbIdx)
		}
	}

	if len(byNormal) != 6 {
		return nil, fmt.Errorf("y2022 day22: cube net is disconnected (%d of 6 faces reached)", len(byNormal))
	}

	return &day22Cube{
		size:      size,
		minC:      minC,
		gridRows:  gridRows,
		gridCols:  gridCols,
		blockFace: blockFace,
		faces:     faces,
		byNormal:  byNormal,
	}, nil
}

func (cube *day22Cube) step(board *day22Board, r, c, facing int) (int, int, int) {
	dr := [4]int{0, 1, 0, -1}
	dc := [4]int{1, 0, -1, 0}

	nr := r + dr[facing]
	nc := c + dc[facing]
	if nr >= 0 && nr < board.height && nc >= 0 && nc < board.width && board.grid[nr][nc] != ' ' {
		return nr, nc, facing
	}

	faceIdx := cube.blockFace[r/cube.size][(c-cube.minC)/cube.size]
	f := &cube.faces[faceIdx]
	lr := r - f.r0
	lc := c - f.c0

	var d day22Vec3
	switch facing {
	case 0:
		d = f.rightVec
	case 1:
		d = f.downVec
	case 2:
		d = f.rightVec.neg()
	case 3:
		d = f.downVec.neg()
	}

	nf := &cube.faces[cube.byNormal[d]]
	s1 := cube.size - 1
	u := 2*lc - s1
	v := 2*lr - s1
	pMinusN := f.normal.scale(s1).add(f.rightVec.scale(u)).add(f.downVec.scale(v))

	nlc := (pMinusN.dot(nf.rightVec) + s1) / 2
	nlr := (pMinusN.dot(nf.downVec) + s1) / 2

	nd := f.normal.neg()
	var nfacing int
	switch nd {
	case nf.rightVec:
		nfacing = 0
	case nf.downVec:
		nfacing = 1
	case nf.rightVec.neg():
		nfacing = 2
	case nf.downVec.neg():
		nfacing = 3
	}

	return nf.r0 + nlr, nf.c0 + nlc, nfacing
}

func solveDay22Part2(ctx context.Context, input string) (string, error) {
	board, err := parseDay22Input(ctx, input)
	if err != nil {
		return "", err
	}
	cube, err := buildDay22Cube(ctx, board)
	if err != nil {
		return "", err
	}

	r := 0
	c := -1
	for col := 0; col < board.width; col++ {
		if board.grid[0][col] == '.' {
			c = col
			break
		}
	}
	if c == -1 {
		return "", fmt.Errorf("y2022 day22: no open tile on top row")
	}

	facing := 0
	for idx, inst := range board.path {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		if inst.isTurn {
			if inst.turn == 'R' {
				facing = (facing + 1) % 4
			} else {
				facing = (facing + 3) % 4
			}
			continue
		}

		startR, startC, startFacing := r, c, facing
		for step := 0; step < inst.steps; step++ {
			if step&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}

			nr, nc, nfacing := cube.step(board, r, c, facing)
			if board.grid[nr][nc] == '#' {
				break
			}

			r = nr
			c = nc
			facing = nfacing

			if r == startR && c == startC && facing == startFacing {
				cycleLen := step + 1
				remaining := inst.steps - 1 - step
				step += (remaining / cycleLen) * cycleLen
			}
		}
	}

	password := 1000*(r+1) + 4*(c+1) + facing
	return strconv.Itoa(password), nil
}
