package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day17MaxRoutineLen = 20

func init() {
	registry.Register(2019, 17, 1, solveDay17Part1)
	registry.Register(2019, 17, 2, solveDay17Part2)
}

type day17Routine struct {
	main string
	a    string
	b    string
	c    string
}

type day17RobotState struct {
	x   int
	y   int
	dir int
}

// Clockwise directions starting Up, matching day11Dirs (y increases downward).
var day17Dirs = day11Dirs

func day17RobotDir(ch byte) (int, bool) {
	switch ch {
	case '^':
		return 0, true
	case '>':
		return 1, true
	case 'v':
		return 2, true
	case '<':
		return 3, true
	default:
		return 0, false
	}
}

func day17HasScaffold(grid []string, x, y int) bool {
	if y < 0 || y >= len(grid) {
		return false
	}
	row := grid[y]
	if x < 0 || x >= len(row) {
		return false
	}
	return isDay17Scaffold(row[x])
}

func isDay17Scaffold(ch byte) bool {
	switch ch {
	case '#', '^', 'v', '<', '>':
		return true
	default:
		return false
	}
}

func isDay17ValidTile(ch byte) bool {
	return ch == '.' || ch == 'X' || isDay17Scaffold(ch)
}

func runDay17Camera(ctx context.Context, program []int64) (string, error) {
	var out strings.Builder

	readInput := func() (int64, error) {
		return 0, fmt.Errorf("y2019 day17: unexpected input request")
	}

	writeOutput := func(val int64) error {
		if val < 0 || val > 127 {
			return fmt.Errorf("y2019 day17: non-ASCII output %d", val)
		}
		out.WriteByte(byte(val))
		return nil
	}

	if err := runDay11Intcode(ctx, program, readInput, writeOutput); err != nil {
		return "", err
	}

	return out.String(), nil
}

func parseDay17CameraGrid(raw string) ([]string, error) {
	trimmed := strings.TrimRight(raw, "\n")
	if trimmed == "" {
		return nil, fmt.Errorf("y2019 day17: empty camera output")
	}

	lines := strings.Split(trimmed, "\n")
	for y, line := range lines {
		if line == "" {
			return nil, fmt.Errorf("y2019 day17: empty line at row %d in camera output", y)
		}
		for x := 0; x < len(line); x++ {
			if !isDay17ValidTile(line[x]) {
				return nil, fmt.Errorf("y2019 day17: unexpected camera character %q at (%d,%d)", line[x], x, y)
			}
		}
	}

	return lines, nil
}

func sumDay17AlignmentParameters(grid []string) int64 {
	var total int64
	for y := 1; y < len(grid)-1; y++ {
		row := grid[y]
		above := grid[y-1]
		below := grid[y+1]
		for x := 1; x < len(row)-1; x++ {
			if x >= len(above) || x >= len(below) {
				continue
			}
			if isDay17Scaffold(row[x]) &&
				isDay17Scaffold(row[x-1]) &&
				isDay17Scaffold(row[x+1]) &&
				isDay17Scaffold(above[x]) &&
				isDay17Scaffold(below[x]) {
				total += int64(x) * int64(y)
			}
		}
	}
	return total
}

func solveDay17Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day17: %w", err)
	}

	raw, err := runDay17Camera(ctx, program)
	if err != nil {
		return "", err
	}

	grid, err := parseDay17CameraGrid(raw)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(sumDay17AlignmentParameters(grid), 10), nil
}

func traceDay17ScaffoldPath(grid []string) ([]string, error) {
	rx, ry, rdir := -1, -1, -1
	totalScaffolds := 0

	for y, row := range grid {
		for x := 0; x < len(row); x++ {
			ch := row[x]
			if isDay17Scaffold(ch) {
				totalScaffolds++
			}
			if dir, ok := day17RobotDir(ch); ok {
				if rx != -1 {
					return nil, fmt.Errorf("y2019 day17: multiple robots in camera grid")
				}
				rx, ry, rdir = x, y, dir
			}
		}
	}

	if rx == -1 {
		return nil, fmt.Errorf("y2019 day17: no robot found in camera grid")
	}

	visited := map[[2]int]struct{}{{rx, ry}: {}}
	seenStates := make(map[day17RobotState]struct{})

	walkForward := func() int {
		steps := 0
		d := day17Dirs[rdir]
		for {
			state := day17RobotState{x: rx, y: ry, dir: rdir}
			if _, seen := seenStates[state]; seen {
				break
			}
			nx, ny := rx+d.x, ry+d.y
			if !day17HasScaffold(grid, nx, ny) {
				break
			}
			seenStates[state] = struct{}{}
			rx, ry = nx, ny
			visited[[2]int{rx, ry}] = struct{}{}
			steps++
		}
		return steps
	}

	var tokens []string
	fd := day17Dirs[rdir]
	leftDir := (rdir + 3) % 4
	ld := day17Dirs[leftDir]
	rightDir := (rdir + 1) % 4
	rd := day17Dirs[rightDir]
	backDir := (rdir + 2) % 4
	bd := day17Dirs[backDir]

	switch {
	case day17HasScaffold(grid, rx+fd.x, ry+fd.y):
		if steps := walkForward(); steps > 0 {
			tokens = append(tokens, strconv.Itoa(steps))
		}
	case day17HasScaffold(grid, rx+ld.x, ry+ld.y):
		rdir = leftDir
		if steps := walkForward(); steps > 0 {
			tokens = append(tokens, "L", strconv.Itoa(steps))
		}
	case day17HasScaffold(grid, rx+rd.x, ry+rd.y):
		rdir = rightDir
		if steps := walkForward(); steps > 0 {
			tokens = append(tokens, "R", strconv.Itoa(steps))
		}
	case day17HasScaffold(grid, rx+bd.x, ry+bd.y):
		rdir = backDir
		if steps := walkForward(); steps > 0 {
			tokens = append(tokens, "R", "R", strconv.Itoa(steps))
		}
	}

	for {
		lDir := (rdir + 3) % 4
		lVec := day17Dirs[lDir]
		if day17HasScaffold(grid, rx+lVec.x, ry+lVec.y) {
			if _, seen := seenStates[day17RobotState{x: rx, y: ry, dir: lDir}]; !seen {
				rdir = lDir
				if steps := walkForward(); steps > 0 {
					tokens = append(tokens, "L", strconv.Itoa(steps))
					continue
				}
			}
		}

		rDir := (rdir + 1) % 4
		rVec := day17Dirs[rDir]
		if day17HasScaffold(grid, rx+rVec.x, ry+rVec.y) {
			if _, seen := seenStates[day17RobotState{x: rx, y: ry, dir: rDir}]; !seen {
				rdir = rDir
				if steps := walkForward(); steps > 0 {
					tokens = append(tokens, "R", strconv.Itoa(steps))
					continue
				}
			}
		}

		break
	}

	if len(visited) != totalScaffolds {
		return nil, fmt.Errorf("y2019 day17: path visited %d of %d scaffold tiles", len(visited), totalScaffolds)
	}
	if len(tokens) == 0 {
		return nil, fmt.Errorf("y2019 day17: no movement path available on scaffold")
	}

	return tokens, nil
}

func day17TokensEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func compressDay17Path(tokens []string) (day17Routine, error) {
	if len(tokens) == 0 {
		return day17Routine{}, fmt.Errorf("y2019 day17: cannot compress empty path")
	}

	suffixLen := make([]int, len(tokens)+1)
	for i := len(tokens) - 1; i >= 0; i-- {
		if i == len(tokens)-1 {
			suffixLen[i] = len(tokens[i])
		} else {
			suffixLen[i] = len(tokens[i]) + 1 + suffixLen[i+1]
		}
	}

	var search func(idx int, funcs [3][]string, numFuncs int, mainCalls []byte) (day17Routine, bool)
	search = func(idx int, funcs [3][]string, numFuncs int, mainCalls []byte) (day17Routine, bool) {
		if idx == len(tokens) {
			mainParts := make([]string, len(mainCalls))
			for i, c := range mainCalls {
				mainParts[i] = string(c)
			}
			var fnStrings [3]string
			for i := 0; i < 3; i++ {
				if len(funcs[i]) == 0 {
					fnStrings[i] = "L"
				} else {
					fnStrings[i] = strings.Join(funcs[i], ",")
				}
			}
			return day17Routine{
				main: strings.Join(mainParts, ","),
				a:    fnStrings[0],
				b:    fnStrings[1],
				c:    fnStrings[2],
			}, true
		}

		remCalls := 10 - len(mainCalls)
		if remCalls <= 0 {
			return day17Routine{}, false
		}
		if suffixLen[idx] > remCalls*day17MaxRoutineLen+(remCalls-1) {
			return day17Routine{}, false
		}

		for f := 0; f < numFuncs; f++ {
			fn := funcs[f]
			if idx+len(fn) <= len(tokens) && day17TokensEqual(tokens[idx:idx+len(fn)], fn) {
				nextCalls := append(append([]byte(nil), mainCalls...), 'A'+byte(f))
				if res, ok := search(idx+len(fn), funcs, numFuncs, nextCalls); ok {
					return res, true
				}
			}
		}

		if numFuncs < 3 {
			maxEnd := idx
			curLen := 0
			for end := idx + 1; end <= len(tokens); end++ {
				add := len(tokens[end-1])
				if end > idx+1 {
					add++
				}
				if curLen+add > day17MaxRoutineLen {
					break
				}
				curLen += add
				maxEnd = end
			}

			for end := maxEnd; end >= idx+1; end-- {
				cand := tokens[idx:end]
				dup := false
				for j := 0; j < numFuncs; j++ {
					if day17TokensEqual(cand, funcs[j]) {
						dup = true
						break
					}
				}
				if dup {
					continue
				}

				nextFuncs := funcs
				nextFuncs[numFuncs] = cand
				nextCalls := append(append([]byte(nil), mainCalls...), 'A'+byte(numFuncs))
				if res, ok := search(end, nextFuncs, numFuncs+1, nextCalls); ok {
					return res, true
				}
			}
		}

		return day17Routine{}, false
	}

	res, ok := search(0, [3][]string{}, 0, nil)
	if !ok {
		return day17Routine{}, fmt.Errorf("y2019 day17: failed to compress path into 3 movement functions")
	}
	return res, nil
}

func runDay17Vacuum(ctx context.Context, program []int64, routine day17Routine) (int64, error) {
	if len(program) == 0 {
		return 0, fmt.Errorf("y2019 day17: empty program")
	}
	for name, val := range map[string]string{
		"main": routine.main,
		"A":    routine.a,
		"B":    routine.b,
		"C":    routine.c,
	} {
		if len(val) == 0 || len(val) > day17MaxRoutineLen {
			return 0, fmt.Errorf("y2019 day17: invalid %s routine length %d", name, len(val))
		}
	}

	wakeProg := append([]int64(nil), program...)
	wakeProg[0] = 2

	script := fmt.Sprintf("%s\n%s\n%s\n%s\nn\n", routine.main, routine.a, routine.b, routine.c)
	inputIdx := 0

	readInput := func() (int64, error) {
		if inputIdx >= len(script) {
			return 0, fmt.Errorf("y2019 day17: unexpected input request after movement script")
		}
		ch := int64(script[inputIdx])
		inputIdx++
		return ch, nil
	}

	var dust int64
	hasDust := false
	writeOutput := func(val int64) error {
		if val < 0 {
			return fmt.Errorf("y2019 day17: unexpected negative output %d", val)
		}
		if val > 127 {
			dust = val
			hasDust = true
		}
		return nil
	}

	if err := runDay11Intcode(ctx, wakeProg, readInput, writeOutput); err != nil {
		return 0, err
	}
	if !hasDust {
		return 0, fmt.Errorf("y2019 day17: program halted without reporting space dust")
	}

	return dust, nil
}

func solveDay17Part2(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day17: %w", err)
	}

	raw, err := runDay17Camera(ctx, program)
	if err != nil {
		return "", err
	}

	grid, err := parseDay17CameraGrid(raw)
	if err != nil {
		return "", err
	}

	tokens, err := traceDay17ScaffoldPath(grid)
	if err != nil {
		return "", err
	}

	routine, err := compressDay17Path(tokens)
	if err != nil {
		return "", err
	}

	dust, err := runDay17Vacuum(ctx, program, routine)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(dust, 10), nil
}
