package y2018

import (
	"container/heap"
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day22GeoXMult   int64 = 16807
	day22GeoYMult   int64 = 48271
	day22ErosionMod int64 = 20183

	// Tool encodings chosen so tool == regionType (0=rocky, 1=wet, 2=narrow) is forbidden.
	day22ToolNeither  = 0
	day22ToolTorch    = 1
	day22ToolClimbing = 2
)

func init() {
	registry.Register(2018, 22, 1, solveDay22Part1)
	registry.Register(2018, 22, 2, solveDay22Part2)
}

type day22Config struct {
	depth   int
	targetX int
	targetY int
}

func parseDay22Input(input string) (day22Config, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var cfg day22Config
	hasDepth := false
	hasTarget := false

	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		switch {
		case strings.HasPrefix(line, "depth:"):
			if hasDepth {
				return day22Config{}, fmt.Errorf("y2018 day22: duplicate depth on line %d", i+1)
			}
			valStr := strings.TrimSpace(strings.TrimPrefix(line, "depth:"))
			depth, err := strconv.Atoi(valStr)
			if err != nil || depth < 0 {
				return day22Config{}, fmt.Errorf("y2018 day22: invalid depth %q on line %d", valStr, i+1)
			}
			cfg.depth = depth
			hasDepth = true

		case strings.HasPrefix(line, "target:"):
			if hasTarget {
				return day22Config{}, fmt.Errorf("y2018 day22: duplicate target on line %d", i+1)
			}
			coordStr := strings.TrimSpace(strings.TrimPrefix(line, "target:"))
			parts := strings.Split(coordStr, ",")
			if len(parts) != 2 {
				return day22Config{}, fmt.Errorf("y2018 day22: invalid target %q on line %d", coordStr, i+1)
			}
			xStr := strings.TrimSpace(parts[0])
			yStr := strings.TrimSpace(parts[1])
			x, errX := strconv.Atoi(xStr)
			y, errY := strconv.Atoi(yStr)
			if errX != nil || errY != nil || x < 0 || y < 0 {
				return day22Config{}, fmt.Errorf("y2018 day22: invalid target coordinates %q on line %d", coordStr, i+1)
			}
			cfg.targetX = x
			cfg.targetY = y
			hasTarget = true

		default:
			return day22Config{}, fmt.Errorf("y2018 day22: unexpected line %d: %q", i+1, line)
		}
	}

	if !hasDepth || !hasTarget {
		return day22Config{}, fmt.Errorf("y2018 day22: missing required depth or target")
	}

	return cfg, nil
}

func day22ErosionAt(x, y, leftErosion, upErosion int, cfg day22Config, depthMod int64) int {
	var geo int64
	switch {
	case (x == 0 && y == 0) || (x == cfg.targetX && y == cfg.targetY):
		geo = 0
	case y == 0:
		geo = ((int64(x) % day22ErosionMod) * day22GeoXMult) % day22ErosionMod
	case x == 0:
		geo = ((int64(y) % day22ErosionMod) * day22GeoYMult) % day22ErosionMod
	default:
		geo = (int64(leftErosion) * int64(upErosion)) % day22ErosionMod
	}
	return int((geo + depthMod) % day22ErosionMod)
}

func day22ErosionGrid(ctx context.Context, cfg day22Config, width, height int) ([]int, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("y2018 day22: grid dimensions must be positive, got %dx%d", width, height)
	}

	erosion := make([]int, width*height)
	depthMod := int64(cfg.depth) % day22ErosionMod

	for y := 0; y < height; y++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rowStart := y * width
		for x := 0; x < width; x++ {
			left := 0
			if x > 0 {
				left = erosion[rowStart+x-1]
			}
			up := 0
			if y > 0 {
				up = erosion[(y-1)*width+x]
			}
			erosion[rowStart+x] = day22ErosionAt(x, y, left, up, cfg, depthMod)
		}
	}

	return erosion, nil
}

func day22RiskLevel(ctx context.Context, cfg day22Config) (int, error) {
	width := cfg.targetX + 1
	row := make([]int, width)
	depthMod := int64(cfg.depth) % day22ErosionMod
	totalRisk := 0

	for y := 0; y <= cfg.targetY; y++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		for x := 0; x < width; x++ {
			left := 0
			if x > 0 {
				left = row[x-1]
			}
			up := row[x]
			e := day22ErosionAt(x, y, left, up, cfg, depthMod)
			row[x] = e
			totalRisk += e % 3
		}
	}

	return totalRisk, nil
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	cfg, err := parseDay22Input(input)
	if err != nil {
		return "", err
	}

	risk, err := day22RiskLevel(ctx, cfg)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(risk), nil
}

type day22Cave struct {
	cfg      day22Config
	depthMod int64
	erosion  [][]uint16
}

func newDay22Cave(cfg day22Config) *day22Cave {
	return &day22Cave{
		cfg:      cfg,
		depthMod: int64(cfg.depth) % day22ErosionMod,
	}
}

func (c *day22Cave) regionType(x, y int) int {
	if y < len(c.erosion) && x < len(c.erosion[y]) {
		return int(c.erosion[y][x] % 3)
	}

	if len(c.erosion) <= y {
		grown := make([][]uint16, y+1)
		copy(grown, c.erosion)
		c.erosion = grown
	}

	targetWidth := x + 32
	startR := y
	for startR > 0 && len(c.erosion[startR-1]) < targetWidth {
		startR--
	}

	for r := startR; r <= y; r++ {
		curLen := len(c.erosion[r])
		if curLen >= targetWidth {
			continue
		}
		if cap(c.erosion[r]) >= targetWidth {
			c.erosion[r] = c.erosion[r][:targetWidth]
		} else {
			nextRow := make([]uint16, targetWidth)
			copy(nextRow, c.erosion[r])
			c.erosion[r] = nextRow
		}
		row := c.erosion[r]
		for col := curLen; col < targetWidth; col++ {
			left := 0
			if col > 0 {
				left = int(row[col-1])
			}
			up := 0
			if r > 0 {
				up = int(c.erosion[r-1][col])
			}
			row[col] = uint16(day22ErosionAt(col, r, left, up, c.cfg, c.depthMod))
		}
	}

	return int(c.erosion[y][x] % 3)
}

type day22DistTable struct {
	rows [][][3]int // stores g + 1; 0 means unvisited
}

func (d *day22DistTable) get(x, y, tool int) int {
	if y >= len(d.rows) || x >= len(d.rows[y]) {
		return math.MaxInt
	}
	v := d.rows[y][x][tool]
	if v == 0 {
		return math.MaxInt
	}
	return v - 1
}

func (d *day22DistTable) set(x, y, tool, g int) {
	if y >= len(d.rows) {
		grown := make([][][3]int, y+1)
		copy(grown, d.rows)
		d.rows = grown
	}
	if x >= len(d.rows[y]) {
		targetWidth := x + 32
		if cap(d.rows[y]) >= targetWidth {
			d.rows[y] = d.rows[y][:targetWidth]
		} else {
			nextRow := make([][3]int, targetWidth)
			copy(nextRow, d.rows[y])
			d.rows[y] = nextRow
		}
	}
	d.rows[y][x][tool] = g + 1
}

type day22SearchNode struct {
	x, y, tool, g, f int
}

type day22MinHeap []day22SearchNode

func (h day22MinHeap) Len() int { return len(h) }
func (h day22MinHeap) Less(i, j int) bool {
	if h[i].f != h[j].f {
		return h[i].f < h[j].f
	}
	return h[i].f-h[i].g < h[j].f-h[j].g
}
func (h day22MinHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *day22MinHeap) Push(x any)   { *h = append(*h, x.(day22SearchNode)) }
func (h *day22MinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func day22Heuristic(x, y, tool, targetX, targetY int) int {
	dx := x - targetX
	if dx < 0 {
		dx = -dx
	}
	dy := y - targetY
	if dy < 0 {
		dy = -dy
	}
	h := dx + dy
	if tool != day22ToolTorch {
		h += 7
	}
	return h
}

func day22ShortestRescueTime(ctx context.Context, cfg day22Config) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	if (cfg.depth%int(day22ErosionMod))%3 == 1 {
		return 0, fmt.Errorf("y2018 day22: mouth and target are wet; torch cannot be equipped")
	}

	if cfg.targetX == 0 && cfg.targetY == 0 {
		return 0, nil
	}

	cave := newDay22Cave(cfg)
	var dist day22DistTable
	dist.set(0, 0, day22ToolTorch, 0)

	pq := &day22MinHeap{{
		x:    0,
		y:    0,
		tool: day22ToolTorch,
		g:    0,
		f:    day22Heuristic(0, 0, day22ToolTorch, cfg.targetX, cfg.targetY),
	}}
	heap.Init(pq)

	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	pops := 0

	for pq.Len() > 0 {
		if pops&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		pops++

		cur := heap.Pop(pq).(day22SearchNode)
		if cur.g > dist.get(cur.x, cur.y, cur.tool) {
			continue
		}
		if cur.x == cfg.targetX && cur.y == cfg.targetY && cur.tool == day22ToolTorch {
			return cur.g, nil
		}

		curRegion := cave.regionType(cur.x, cur.y)
		otherTool := 3 - curRegion - cur.tool
		if switchCost := cur.g + 7; switchCost < dist.get(cur.x, cur.y, otherTool) {
			dist.set(cur.x, cur.y, otherTool, switchCost)
			heap.Push(pq, day22SearchNode{
				x:    cur.x,
				y:    cur.y,
				tool: otherTool,
				g:    switchCost,
				f:    switchCost + day22Heuristic(cur.x, cur.y, otherTool, cfg.targetX, cfg.targetY),
			})
		}

		for _, d := range dirs {
			nx, ny := cur.x+d[0], cur.y+d[1]
			if nx < 0 || ny < 0 {
				continue
			}
			if cave.regionType(nx, ny) == cur.tool {
				continue
			}
			moveCost := cur.g + 1
			if moveCost < dist.get(nx, ny, cur.tool) {
				dist.set(nx, ny, cur.tool, moveCost)
				heap.Push(pq, day22SearchNode{
					x:    nx,
					y:    ny,
					tool: cur.tool,
					g:    moveCost,
					f:    moveCost + day22Heuristic(nx, ny, cur.tool, cfg.targetX, cfg.targetY),
				})
			}
		}
	}

	return 0, fmt.Errorf("y2018 day22: no path found to target (%d,%d)", cfg.targetX, cfg.targetY)
}

func solveDay22Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	cfg, err := parseDay22Input(input)
	if err != nil {
		return "", err
	}

	minutes, err := day22ShortestRescueTime(ctx, cfg)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(minutes), nil
}
