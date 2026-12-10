package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day20DoorN uint8 = 1 << iota
	day20DoorE
	day20DoorS
	day20DoorW
)

const day20Part2MinDoors = 1000

func init() {
	registry.Register(2018, 20, 1, solveDay20Part1)
	registry.Register(2018, 20, 2, solveDay20Part2)
}

type day20Point struct {
	x int
	y int
}

type day20Frame struct {
	starts map[day20Point]struct{}
	ends   map[day20Point]struct{}
}

type day20Direction struct {
	dx  int
	dy  int
	bit uint8
	opp uint8
}

var day20Directions = []day20Direction{
	{dx: 0, dy: -1, bit: day20DoorN, opp: day20DoorS},
	{dx: 1, dy: 0, bit: day20DoorE, opp: day20DoorW},
	{dx: 0, dy: 1, bit: day20DoorS, opp: day20DoorN},
	{dx: -1, dy: 0, bit: day20DoorW, opp: day20DoorE},
}

func day20DirectionFor(ch byte) (day20Direction, bool) {
	switch ch {
	case 'N':
		return day20Directions[0], true
	case 'E':
		return day20Directions[1], true
	case 'S':
		return day20Directions[2], true
	case 'W':
		return day20Directions[3], true
	default:
		return day20Direction{}, false
	}
}

func mergeDay20Points(dst, src map[day20Point]struct{}) {
	for p := range src {
		dst[p] = struct{}{}
	}
}

func buildDay20Doors(ctx context.Context, input string) (map[day20Point]uint8, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	expr := strings.TrimSpace(input)
	if len(expr) < 2 || expr[0] != '^' || expr[len(expr)-1] != '$' {
		return nil, fmt.Errorf("y2018 day20: regex must start with '^' and end with '$'")
	}

	doors := map[day20Point]uint8{
		{x: 0, y: 0}: 0,
	}
	cur := map[day20Point]struct{}{
		{x: 0, y: 0}: {},
	}
	var stack []day20Frame

	body := expr[1 : len(expr)-1]
	for i := 0; i < len(body); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		ch := body[i]
		if dir, ok := day20DirectionFor(ch); ok {
			next := make(map[day20Point]struct{}, len(cur))
			for p := range cur {
				q := day20Point{x: p.x + dir.dx, y: p.y + dir.dy}
				doors[p] |= dir.bit
				doors[q] |= dir.opp
				next[q] = struct{}{}
			}
			cur = next
			continue
		}

		switch ch {
		case '(':
			stack = append(stack, day20Frame{
				starts: cur,
				ends:   make(map[day20Point]struct{}),
			})
		case '|':
			if len(stack) == 0 {
				return nil, fmt.Errorf("y2018 day20: unexpected '|' outside group at index %d", i+1)
			}
			top := &stack[len(stack)-1]
			mergeDay20Points(top.ends, cur)
			cur = top.starts
		case ')':
			if len(stack) == 0 {
				return nil, fmt.Errorf("y2018 day20: unmatched ')' at index %d", i+1)
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			mergeDay20Points(top.ends, cur)
			cur = top.ends
		default:
			return nil, fmt.Errorf("y2018 day20: invalid character %q at index %d", ch, i+1)
		}
	}

	if len(stack) != 0 {
		return nil, fmt.Errorf("y2018 day20: unclosed '(' (%d remaining)", len(stack))
	}

	return doors, nil
}

func day20RoomDistances(ctx context.Context, doors map[day20Point]uint8) (map[day20Point]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	origin := day20Point{x: 0, y: 0}
	dist := make(map[day20Point]int, len(doors))
	dist[origin] = 0

	queue := make([]day20Point, 0, len(doors))
	queue = append(queue, origin)

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		p := queue[head]
		d := dist[p]
		mask := doors[p]
		for _, dir := range day20Directions {
			if mask&dir.bit == 0 {
				continue
			}
			q := day20Point{x: p.x + dir.dx, y: p.y + dir.dy}
			if _, seen := dist[q]; seen {
				continue
			}
			dist[q] = d + 1
			queue = append(queue, q)
		}
	}

	return dist, nil
}

func solveDay20Part1(ctx context.Context, input string) (string, error) {
	doors, err := buildDay20Doors(ctx, input)
	if err != nil {
		return "", err
	}

	dist, err := day20RoomDistances(ctx, doors)
	if err != nil {
		return "", err
	}

	maxDist := 0
	for _, d := range dist {
		if d > maxDist {
			maxDist = d
		}
	}
	return strconv.Itoa(maxDist), nil
}

func countDay20RoomsAtLeast(ctx context.Context, input string, minDoors int) (int, error) {
	doors, err := buildDay20Doors(ctx, input)
	if err != nil {
		return 0, err
	}

	dist, err := day20RoomDistances(ctx, doors)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, d := range dist {
		if d >= minDoors {
			count++
		}
	}
	return count, nil
}

func solveDay20Part2(ctx context.Context, input string) (string, error) {
	count, err := countDay20RoomsAtLeast(ctx, input, day20Part2MinDoors)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(count), nil
}
