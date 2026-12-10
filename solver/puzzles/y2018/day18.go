package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day18Open       byte = '.'
	day18Trees      byte = '|'
	day18Lumberyard byte = '#'

	day18Part1Minutes = 10
	day18Part2Minutes = 1000000000
)

func init() {
	registry.Register(2018, 18, 1, solveDay18Part1)
	registry.Register(2018, 18, 2, solveDay18Part2)
}

type day18Grid struct {
	width  int
	height int
	cells  []byte
}

func (g day18Grid) String() string {
	if g.height == 0 || g.width == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(g.width*g.height + g.height - 1)
	for y := 0; y < g.height; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		rowStart := y * g.width
		b.Write(g.cells[rowStart : rowStart+g.width])
	}
	return b.String()
}

func parseDay18Input(input string) (day18Grid, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	var rows []string
	width := 0
	for i, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if width == 0 {
			width = len(line)
		} else if len(line) != width {
			return day18Grid{}, fmt.Errorf("y2018 day18: line %d has length %d, expected %d", i+1, len(line), width)
		}
		for x := 0; x < len(line); x++ {
			switch line[x] {
			case day18Open, day18Trees, day18Lumberyard:
			default:
				return day18Grid{}, fmt.Errorf("y2018 day18: line %d column %d has invalid character %q", i+1, x+1, line[x])
			}
		}
		rows = append(rows, line)
	}

	if len(rows) == 0 {
		return day18Grid{}, fmt.Errorf("y2018 day18: empty input")
	}

	height := len(rows)
	cells := make([]byte, 0, width*height)
	for _, row := range rows {
		cells = append(cells, row...)
	}
	return day18Grid{
		width:  width,
		height: height,
		cells:  cells,
	}, nil
}

func stepDay18(src []byte, dst []byte, width, height int) {
	for y := 0; y < height; y++ {
		rowOffset := y * width
		yMin := max(0, y-1)
		yMax := min(height-1, y+1)

		for x := 0; x < width; x++ {
			xMin := max(0, x-1)
			xMax := min(width-1, x+1)

			trees := 0
			lumberyards := 0
			for ny := yMin; ny <= yMax; ny++ {
				nRow := ny * width
				for nx := xMin; nx <= xMax; nx++ {
					if ny == y && nx == x {
						continue
					}
					switch src[nRow+nx] {
					case day18Trees:
						trees++
					case day18Lumberyard:
						lumberyards++
					}
				}
			}

			idx := rowOffset + x
			cur := src[idx]
			next := cur
			switch cur {
			case day18Open:
				if trees >= 3 {
					next = day18Trees
				}
			case day18Trees:
				if lumberyards >= 3 {
					next = day18Lumberyard
				}
			case day18Lumberyard:
				if lumberyards == 0 || trees == 0 {
					next = day18Open
				}
			}
			dst[idx] = next
		}
	}
}

func simulateDay18(ctx context.Context, g day18Grid, minutes int) (day18Grid, error) {
	if err := ctx.Err(); err != nil {
		return day18Grid{}, err
	}
	if minutes < 0 {
		return day18Grid{}, fmt.Errorf("y2018 day18: negative minutes %d", minutes)
	}

	cur := make([]byte, len(g.cells))
	copy(cur, g.cells)
	next := make([]byte, len(g.cells))

	seen := map[string]int{
		string(cur): 0,
	}

	for m := 1; m <= minutes; m++ {
		if err := ctx.Err(); err != nil {
			return day18Grid{}, err
		}
		stepDay18(cur, next, g.width, g.height)
		cur, next = next, cur

		if prev, ok := seen[string(cur)]; ok {
			cycleLen := m - prev
			rem := (minutes - m) % cycleLen
			for r := 0; r < rem; r++ {
				if err := ctx.Err(); err != nil {
					return day18Grid{}, err
				}
				stepDay18(cur, next, g.width, g.height)
				cur, next = next, cur
			}
			break
		}
		seen[string(cur)] = m
	}

	return day18Grid{
		width:  g.width,
		height: g.height,
		cells:  cur,
	}, nil
}

func day18ResourceValue(g day18Grid) (trees, lumberyards, value int) {
	for _, c := range g.cells {
		switch c {
		case day18Trees:
			trees++
		case day18Lumberyard:
			lumberyards++
		}
	}
	return trees, lumberyards, trees * lumberyards
}

func solveDay18(ctx context.Context, input string, minutes int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	grid, err := parseDay18Input(input)
	if err != nil {
		return "", err
	}
	after, err := simulateDay18(ctx, grid, minutes)
	if err != nil {
		return "", err
	}
	_, _, value := day18ResourceValue(after)
	return strconv.Itoa(value), nil
}

func solveDay18Part1(ctx context.Context, input string) (string, error) {
	return solveDay18(ctx, input, day18Part1Minutes)
}

func solveDay18Part2(ctx context.Context, input string) (string, error) {
	return solveDay18(ctx, input, day18Part2Minutes)
}
