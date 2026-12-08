package y2016

import (
	"context"
	"crypto/md5"
	"errors"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 17, 1, solveDay17Part1)
	registry.Register(2016, 17, 2, solveDay17Part2)
}

const (
	day17GridSize = 4

	day17DoorUp uint8 = 1 << iota
	day17DoorDown
	day17DoorLeft
	day17DoorRight
)

type day17Dir struct {
	mask uint8
	dx   int
	dy   int
	step string
}

var day17Dirs = [4]day17Dir{
	{mask: day17DoorUp, dx: 0, dy: -1, step: "U"},
	{mask: day17DoorDown, dx: 0, dy: 1, step: "D"},
	{mask: day17DoorLeft, dx: -1, dy: 0, step: "L"},
	{mask: day17DoorRight, dx: 1, dy: 0, step: "R"},
}

type day17State struct {
	x    int
	y    int
	path string
}

func parseDay17Passcode(input string) (string, error) {
	passcode := strings.TrimSpace(input)
	if passcode == "" {
		return "", errors.New("y2016 day17: empty passcode")
	}
	if strings.ContainsAny(passcode, " \t\r\n") {
		return "", errors.New("y2016 day17: passcode must not contain internal whitespace")
	}
	return passcode, nil
}

// day17OpenDoorsBytes returns a bitmask of open doors (U, D, L, R) for the given passcode+path bytes.
func day17OpenDoorsBytes(data []byte) uint8 {
	sum := md5.Sum(data)

	var mask uint8
	if sum[0]>>4 >= 0xb {
		mask |= day17DoorUp
	}
	if sum[0]&0x0f >= 0xb {
		mask |= day17DoorDown
	}
	if sum[1]>>4 >= 0xb {
		mask |= day17DoorLeft
	}
	if sum[1]&0x0f >= 0xb {
		mask |= day17DoorRight
	}
	return mask
}

// day17OpenDoors returns a bitmask of open doors (U, D, L, R) for passcode+path
// along with the reused scratch buffer.
func day17OpenDoors(buf []byte, passcode, path string) (uint8, []byte) {
	buf = append(buf[:0], passcode...)
	buf = append(buf, path...)
	return day17OpenDoorsBytes(buf), buf
}

func solveDay17Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	passcode, err := parseDay17Passcode(input)
	if err != nil {
		return "", err
	}

	queue := []day17State{{x: 0, y: 0, path: ""}}
	buf := make([]byte, 0, len(passcode)+64)

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		cur := queue[head]
		queue[head] = day17State{}

		var doors uint8
		doors, buf = day17OpenDoors(buf, passcode, cur.path)

		for _, d := range day17Dirs {
			if doors&d.mask == 0 {
				continue
			}
			nx, ny := cur.x+d.dx, cur.y+d.dy
			if nx < 0 || nx >= day17GridSize || ny < 0 || ny >= day17GridSize {
				continue
			}
			nextPath := cur.path + d.step
			if nx == day17GridSize-1 && ny == day17GridSize-1 {
				return nextPath, nil
			}
			queue = append(queue, day17State{x: nx, y: ny, path: nextPath})
		}
	}

	return "", errors.New("y2016 day17: no path to vault")
}

type day17Frame struct {
	x      int
	y      int
	doors  uint8
	dirIdx uint8
}

func solveDay17Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	passcode, err := parseDay17Passcode(input)
	if err != nil {
		return "", err
	}

	baseLen := len(passcode)
	buf := make([]byte, baseLen, baseLen+1024)
	copy(buf, passcode)

	stack := make([]day17Frame, 1, 1024)
	stack[0] = day17Frame{
		x:      0,
		y:      0,
		doors:  day17OpenDoorsBytes(buf),
		dirIdx: 0,
	}

	longest := -1
	visits := 0

	for len(stack) > 0 {
		visits++
		if visits&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		f := &stack[len(stack)-1]
		if int(f.dirIdx) >= len(day17Dirs) {
			stack = stack[:len(stack)-1]
			if len(buf) > baseLen {
				buf = buf[:len(buf)-1]
			}
			continue
		}

		d := day17Dirs[f.dirIdx]
		f.dirIdx++

		if f.doors&d.mask == 0 {
			continue
		}

		nx, ny := f.x+d.dx, f.y+d.dy
		if nx < 0 || nx >= day17GridSize || ny < 0 || ny >= day17GridSize {
			continue
		}

		if nx == day17GridSize-1 && ny == day17GridSize-1 {
			pathLen := len(buf) - baseLen + 1
			if pathLen > longest {
				longest = pathLen
			}
			continue
		}

		buf = append(buf, d.step[0])
		stack = append(stack, day17Frame{
			x:      nx,
			y:      ny,
			doors:  day17OpenDoorsBytes(buf),
			dirIdx: 0,
		})
	}

	if longest < 0 {
		return "", errors.New("y2016 day17: no path to vault")
	}

	return strconv.Itoa(longest), nil
}
