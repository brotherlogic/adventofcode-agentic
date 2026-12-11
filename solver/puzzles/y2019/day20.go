package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 20, 1, solveDay20Part1)
}

type day20Point struct {
	r int
	c int
}

type day20Maze struct {
	grid  []string
	rows  int
	cols  int
	start day20Point
	goal  day20Point
	warps map[day20Point]day20Point
}

func day20Cell(grid []string, r, c int) byte {
	if r < 0 || r >= len(grid) || c < 0 || c >= len(grid[r]) {
		return ' '
	}
	return grid[r][c]
}

func isDay20Upper(b byte) bool {
	return b >= 'A' && b <= 'Z'
}

func parseDay20Maze(input string) (day20Maze, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	startIdx := 0
	for startIdx < len(lines) && strings.TrimSpace(lines[startIdx]) == "" {
		startIdx++
	}
	endIdx := len(lines)
	for endIdx > startIdx && strings.TrimSpace(lines[endIdx-1]) == "" {
		endIdx--
	}

	grid := lines[startIdx:endIdx]
	if len(grid) == 0 {
		return day20Maze{}, fmt.Errorf("y2019 day20: empty input")
	}

	cols := 0
	for _, row := range grid {
		if len(row) > cols {
			cols = len(row)
		}
	}

	portals := make(map[string][]day20Point)
	addPortal := func(label string, p day20Point) {
		portals[label] = append(portals[label], p)
	}

	rows := len(grid)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			ch := day20Cell(grid, r, c)
			if !isDay20Upper(ch) {
				continue
			}

			if next := day20Cell(grid, r, c+1); isDay20Upper(next) {
				label := string([]byte{ch, next})
				if day20Cell(grid, r, c-1) == '.' {
					addPortal(label, day20Point{r: r, c: c - 1})
				}
				if day20Cell(grid, r, c+2) == '.' {
					addPortal(label, day20Point{r: r, c: c + 2})
				}
			}

			if below := day20Cell(grid, r+1, c); isDay20Upper(below) {
				label := string([]byte{ch, below})
				if day20Cell(grid, r-1, c) == '.' {
					addPortal(label, day20Point{r: r - 1, c: c})
				}
				if day20Cell(grid, r+2, c) == '.' {
					addPortal(label, day20Point{r: r + 2, c: c})
				}
			}
		}
	}

	aa, ok := portals["AA"]
	if !ok || len(aa) != 1 {
		return day20Maze{}, fmt.Errorf("y2019 day20: expected exactly 1 AA portal, got %d", len(aa))
	}
	zz, ok := portals["ZZ"]
	if !ok || len(zz) != 1 {
		return day20Maze{}, fmt.Errorf("y2019 day20: expected exactly 1 ZZ portal, got %d", len(zz))
	}

	warps := make(map[day20Point]day20Point, len(portals)*2)
	for label, pts := range portals {
		if label == "AA" || label == "ZZ" {
			continue
		}
		if len(pts) != 2 {
			return day20Maze{}, fmt.Errorf("y2019 day20: portal %q expected 2 endpoints, got %d", label, len(pts))
		}
		if _, exists := warps[pts[0]]; exists {
			return day20Maze{}, fmt.Errorf("y2019 day20: duplicate warp at %+v", pts[0])
		}
		if _, exists := warps[pts[1]]; exists {
			return day20Maze{}, fmt.Errorf("y2019 day20: duplicate warp at %+v", pts[1])
		}
		warps[pts[0]] = pts[1]
		warps[pts[1]] = pts[0]
	}

	return day20Maze{
		grid:  grid,
		rows:  rows,
		cols:  cols,
		start: aa[0],
		goal:  zz[0],
		warps: warps,
	}, nil
}

func solveDay20Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	maze, err := parseDay20Maze(input)
	if err != nil {
		return "", err
	}
	if maze.start == maze.goal {
		return "0", nil
	}

	type bfsNode struct {
		p    day20Point
		dist int
	}

	visited := make([]bool, maze.rows*maze.cols)
	visited[maze.start.r*maze.cols+maze.start.c] = true
	queue := []bfsNode{{p: maze.start, dist: 0}}

	dirs := [4]day20Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		cur := queue[head]
		nextDist := cur.dist + 1

		for _, d := range dirs {
			nr, nc := cur.p.r+d.r, cur.p.c+d.c
			if day20Cell(maze.grid, nr, nc) != '.' {
				continue
			}
			idx := nr*maze.cols + nc
			if visited[idx] {
				continue
			}
			np := day20Point{r: nr, c: nc}
			if np == maze.goal {
				return strconv.Itoa(nextDist), nil
			}
			visited[idx] = true
			queue = append(queue, bfsNode{p: np, dist: nextDist})
		}

		if dest, ok := maze.warps[cur.p]; ok {
			idx := dest.r*maze.cols + dest.c
			if !visited[idx] {
				if dest == maze.goal {
					return strconv.Itoa(nextDist), nil
				}
				visited[idx] = true
				queue = append(queue, bfsNode{p: dest, dist: nextDist})
			}
		}
	}

	return "", fmt.Errorf("y2019 day20: no path from AA to ZZ")
}
