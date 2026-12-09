package y2018

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 13, 1, solveDay13Part1)
}

type day13Dir uint8

const (
	day13Up day13Dir = iota
	day13Right
	day13Down
	day13Left
)

type day13Pos struct {
	x int
	y int
}

type day13Cart struct {
	x        int
	y        int
	dir      day13Dir
	nextTurn uint8 // 0=left, 1=straight, 2=right
}

type day13Map struct {
	grid  [][]byte
	carts []day13Cart
}

func (d day13Dir) delta() (int, int) {
	switch d {
	case day13Up:
		return 0, -1
	case day13Right:
		return 1, 0
	case day13Down:
		return 0, 1
	case day13Left:
		return -1, 0
	default:
		return 0, 0
	}
}

func parseDay13Input(input string) (day13Map, error) {
	var parsed day13Map
	trimmed := strings.TrimRight(input, "\r\n")
	if trimmed == "" {
		return parsed, fmt.Errorf("y2018 day13: empty input")
	}

	rawLines := strings.Split(trimmed, "\n")
	grid := make([][]byte, len(rawLines))
	var carts []day13Cart

	for y, rawLine := range rawLines {
		// Only strip trailing CR; leading spaces are coordinate-significant.
		line := strings.TrimRight(rawLine, "\r")
		row := []byte(line)
		for x, ch := range row {
			switch ch {
			case ' ', '|', '-', '/', '\\', '+':
			case '^':
				carts = append(carts, day13Cart{x: x, y: y, dir: day13Up})
				row[x] = '|'
			case 'v':
				carts = append(carts, day13Cart{x: x, y: y, dir: day13Down})
				row[x] = '|'
			case '<':
				carts = append(carts, day13Cart{x: x, y: y, dir: day13Left})
				row[x] = '-'
			case '>':
				carts = append(carts, day13Cart{x: x, y: y, dir: day13Right})
				row[x] = '-'
			default:
				return parsed, fmt.Errorf("y2018 day13: invalid track character %q at (%d,%d)", ch, x, y)
			}
		}
		grid[y] = row
	}

	if len(carts) < 2 {
		return parsed, fmt.Errorf("y2018 day13: need at least 2 carts for a collision, got %d", len(carts))
	}

	parsed.grid = grid
	parsed.carts = carts
	return parsed, nil
}

func nextDay13CartState(cart day13Cart, tile byte) (day13Dir, uint8, error) {
	switch tile {
	case '|':
		if cart.dir != day13Up && cart.dir != day13Down {
			return 0, 0, fmt.Errorf("y2018 day13: invalid vertical track traversal at (%d,%d)", cart.x, cart.y)
		}
		return cart.dir, cart.nextTurn, nil
	case '-':
		if cart.dir != day13Left && cart.dir != day13Right {
			return 0, 0, fmt.Errorf("y2018 day13: invalid horizontal track traversal at (%d,%d)", cart.x, cart.y)
		}
		return cart.dir, cart.nextTurn, nil
	case '/':
		switch cart.dir {
		case day13Up:
			return day13Right, cart.nextTurn, nil
		case day13Right:
			return day13Up, cart.nextTurn, nil
		case day13Down:
			return day13Left, cart.nextTurn, nil
		case day13Left:
			return day13Down, cart.nextTurn, nil
		}
	case '\\':
		switch cart.dir {
		case day13Up:
			return day13Left, cart.nextTurn, nil
		case day13Left:
			return day13Up, cart.nextTurn, nil
		case day13Down:
			return day13Right, cart.nextTurn, nil
		case day13Right:
			return day13Down, cart.nextTurn, nil
		}
	case '+':
		var dir day13Dir
		switch cart.nextTurn {
		case 0:
			dir = (cart.dir + 3) % 4
		case 1:
			dir = cart.dir
		case 2:
			dir = (cart.dir + 1) % 4
		}
		return dir, (cart.nextTurn + 1) % 3, nil
	}

	return 0, 0, fmt.Errorf("y2018 day13: cart ran off track onto %q at (%d,%d)", tile, cart.x, cart.y)
}

func solveDay13Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	parsed, err := parseDay13Input(input)
	if err != nil {
		return "", err
	}

	occupied := make(map[day13Pos]struct{}, len(parsed.carts))
	for _, c := range parsed.carts {
		occupied[day13Pos{x: c.x, y: c.y}] = struct{}{}
	}

	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		slices.SortFunc(parsed.carts, func(a, b day13Cart) int {
			if c := cmp.Compare(a.y, b.y); c != 0 {
				return c
			}
			return cmp.Compare(a.x, b.x)
		})

		for i := range parsed.carts {
			c := &parsed.carts[i]
			delete(occupied, day13Pos{x: c.x, y: c.y})

			dx, dy := c.dir.delta()
			nx, ny := c.x+dx, c.y+dy
			if ny < 0 || ny >= len(parsed.grid) || nx < 0 || nx >= len(parsed.grid[ny]) {
				return "", fmt.Errorf("y2018 day13: cart moved out of bounds to (%d,%d)", nx, ny)
			}

			c.x, c.y = nx, ny
			nextPos := day13Pos{x: nx, y: ny}
			if _, crashed := occupied[nextPos]; crashed {
				return fmt.Sprintf("%d,%d", nx, ny), nil
			}
			occupied[nextPos] = struct{}{}

			nextDir, nextTurn, err := nextDay13CartState(*c, parsed.grid[ny][nx])
			if err != nil {
				return "", err
			}
			c.dir = nextDir
			c.nextTurn = nextTurn
		}
	}
}
