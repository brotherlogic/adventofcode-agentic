package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day20Part1MaxCheat  = 2
	day20Part1MinSaving = 100
	day20Part2MaxCheat  = 20
	day20Part2MinSaving = 100
)

func init() {
	registry.Register(2024, 20, 1, solveDay20Part1)
	registry.Register(2024, 20, 2, solveDay20Part2)
}

type day20Grid struct {
	rows     int
	cols     int
	cells    []byte
	startIdx int
	endIdx   int
}

var (
	day20DR = [4]int{-1, 1, 0, 0}
	day20DC = [4]int{0, 0, -1, 1}
)

// parseDay20Grid parses the racetrack grid, validating rectangular dimensions,
// valid tiles ('#', '.', 'S', 'E'), and unique start/end positions.
func parseDay20Grid(ctx context.Context, input string) (day20Grid, error) {
	if err := ctx.Err(); err != nil {
		return day20Grid{}, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	rawLines := strings.Split(normalized, "\n")

	firstNonEmpty := -1
	lastNonEmpty := -1
	for i, line := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day20Grid{}, err
			}
		}
		if strings.TrimSpace(line) != "" {
			if firstNonEmpty == -1 {
				firstNonEmpty = i
			}
			lastNonEmpty = i
		}
	}

	if firstNonEmpty == -1 {
		return day20Grid{}, fmt.Errorf("y2024 day20: empty input")
	}

	lines := rawLines[firstNonEmpty : lastNonEmpty+1]
	rows := len(lines)
	cols := -1
	var cells []byte
	startIdx := -1
	endIdx := -1

	for r, raw := range lines {
		if r&255 == 0 {
			if err := ctx.Err(); err != nil {
				return day20Grid{}, err
			}
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			return day20Grid{}, fmt.Errorf("y2024 day20: unexpected blank line at row %d", r+1)
		}
		if cols == -1 {
			cols = len(trimmed)
			cells = make([]byte, 0, rows*cols)
		} else if len(trimmed) != cols {
			return day20Grid{}, fmt.Errorf("y2024 day20: row %d has width %d, expected %d", r+1, len(trimmed), cols)
		}

		for c := 0; c < len(trimmed); c++ {
			ch := trimmed[c]
			idx := r*cols + c
			switch ch {
			case '#', '.':
			case 'S':
				if startIdx != -1 {
					return day20Grid{}, fmt.Errorf("y2024 day20: duplicate start tile at (%d,%d)", r, c)
				}
				startIdx = idx
			case 'E':
				if endIdx != -1 {
					return day20Grid{}, fmt.Errorf("y2024 day20: duplicate end tile at (%d,%d)", r, c)
				}
				endIdx = idx
			default:
				return day20Grid{}, fmt.Errorf("y2024 day20: invalid tile %q at (%d,%d)", ch, r, c)
			}
			cells = append(cells, ch)
		}
	}

	if startIdx == -1 {
		return day20Grid{}, fmt.Errorf("y2024 day20: missing start tile 'S'")
	}
	if endIdx == -1 {
		return day20Grid{}, fmt.Errorf("y2024 day20: missing end tile 'E'")
	}

	return day20Grid{
		rows:     rows,
		cols:     cols,
		cells:    cells,
		startIdx: startIdx,
		endIdx:   endIdx,
	}, nil
}

// day20BFS computes shortest non-cheating track distances from startIdx to all reachable track cells.
func day20BFS(ctx context.Context, g day20Grid, startIdx int) ([]int, error) {
	dist := make([]int, g.rows*g.cols)
	for i := range dist {
		dist[i] = -1
	}

	queue := make([]int, 0, g.rows*g.cols/2)
	dist[startIdx] = 0
	queue = append(queue, startIdx)

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		idx := queue[head]
		r := idx / g.cols
		c := idx % g.cols
		nextDist := dist[idx] + 1

		for d := 0; d < 4; d++ {
			nr := r + day20DR[d]
			nc := c + day20DC[d]
			if nr < 0 || nr >= g.rows || nc < 0 || nc >= g.cols {
				continue
			}
			nIdx := nr*g.cols + nc
			if g.cells[nIdx] == '#' || dist[nIdx] != -1 {
				continue
			}
			dist[nIdx] = nextDist
			queue = append(queue, nIdx)
		}
	}

	return dist, nil
}

// day20Distances returns shortest distances from S and to E along valid track tiles,
// along with the baseline shortest time from S to E.
func day20Distances(ctx context.Context, g day20Grid) ([]int, []int, int, error) {
	distFromStart, err := day20BFS(ctx, g, g.startIdx)
	if err != nil {
		return nil, nil, 0, err
	}
	baseDist := distFromStart[g.endIdx]
	if baseDist < 0 {
		return nil, nil, 0, fmt.Errorf("y2024 day20: end is unreachable from start")
	}

	distToEnd, err := day20BFS(ctx, g, g.endIdx)
	if err != nil {
		return nil, nil, 0, err
	}
	return distFromStart, distToEnd, baseDist, nil
}

func day20Abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// day20ForEachSavingCheat invokes fn for every distinct cheat (start, end) of Manhattan
// duration 2..maxCheat that yields a strictly positive time saving.
func day20ForEachSavingCheat(ctx context.Context, g day20Grid, maxCheat int, fn func(saving int)) (int, error) {
	distFromStart, distToEnd, baseDist, err := day20Distances(ctx, g)
	if err != nil {
		return 0, err
	}

	for r := 0; r < g.rows; r++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		rowOffset := r * g.cols
		for c := 0; c < g.cols; c++ {
			dStart := distFromStart[rowOffset+c]
			if dStart < 0 {
				continue
			}

			for dr := -maxCheat; dr <= maxCheat; dr++ {
				nr := r + dr
				if nr < 0 || nr >= g.rows {
					continue
				}
				rem := maxCheat - day20Abs(dr)
				nRowOffset := nr * g.cols
				for dc := -rem; dc <= rem; dc++ {
					md := day20Abs(dr) + day20Abs(dc)
					// Duration 0 is no cheat; duration 1 between adjacent track cells cannot save time.
					if md < 2 {
						continue
					}
					nc := c + dc
					if nc < 0 || nc >= g.cols {
						continue
					}
					dEnd := distToEnd[nRowOffset+nc]
					if dEnd < 0 {
						continue
					}
					saving := baseDist - (dStart + md + dEnd)
					if saving > 0 {
						fn(saving)
					}
				}
			}
		}
	}

	return baseDist, nil
}

func day20CountCheats(ctx context.Context, g day20Grid, maxCheat, minSaving int) (int, error) {
	count := 0
	_, err := day20ForEachSavingCheat(ctx, g, maxCheat, func(saving int) {
		if saving >= minSaving {
			count++
		}
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

func day20CheatSavingsHistogram(ctx context.Context, g day20Grid, maxCheat int) (map[int]int, int, error) {
	hist := make(map[int]int)
	baseDist, err := day20ForEachSavingCheat(ctx, g, maxCheat, func(saving int) {
		hist[saving]++
	})
	if err != nil {
		return nil, 0, err
	}
	return hist, baseDist, nil
}

func solveDay20(ctx context.Context, input string, maxCheat, minSaving int) (string, error) {
	grid, err := parseDay20Grid(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := day20CountCheats(ctx, grid, maxCheat, minSaving)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

func solveDay20Part1(ctx context.Context, input string) (string, error) {
	return solveDay20(ctx, input, day20Part1MaxCheat, day20Part1MinSaving)
}

func solveDay20Part2(ctx context.Context, input string) (string, error) {
	return solveDay20(ctx, input, day20Part2MaxCheat, day20Part2MinSaving)
}
