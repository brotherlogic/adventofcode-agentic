package y2018

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day03MaxDenseCells = 16_000_000

func init() {
	registry.Register(2018, 3, 1, solveDay03Part1)
	registry.Register(2018, 3, 2, solveDay03Part2)
}

type day03Claim struct {
	id     int
	left   int
	top    int
	width  int
	height int
}

func parseDay03Claims(ctx context.Context, input string) ([]day03Claim, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	claims := make([]day03Claim, 0, len(lines))

	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		if !strings.HasPrefix(line, "#") {
			return nil, fmt.Errorf("y2018 day03: invalid claim %q: missing # prefix", line)
		}

		idPart, rest, ok := strings.Cut(line[1:], "@")
		if !ok {
			return nil, fmt.Errorf("y2018 day03: invalid claim %q: missing @ separator", line)
		}

		posPart, sizePart, ok := strings.Cut(rest, ":")
		if !ok {
			return nil, fmt.Errorf("y2018 day03: invalid claim %q: missing : separator", line)
		}

		leftPart, topPart, ok := strings.Cut(posPart, ",")
		if !ok {
			return nil, fmt.Errorf("y2018 day03: invalid claim %q: missing , separator", line)
		}

		widthPart, heightPart, ok := strings.Cut(sizePart, "x")
		if !ok {
			return nil, fmt.Errorf("y2018 day03: invalid claim %q: missing x separator", line)
		}

		id, err := strconv.Atoi(strings.TrimSpace(idPart))
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("y2018 day03: invalid claim ID in %q", line)
		}

		left, err := strconv.Atoi(strings.TrimSpace(leftPart))
		if err != nil || left < 0 {
			return nil, fmt.Errorf("y2018 day03: invalid left coordinate in %q", line)
		}

		top, err := strconv.Atoi(strings.TrimSpace(topPart))
		if err != nil || top < 0 {
			return nil, fmt.Errorf("y2018 day03: invalid top coordinate in %q", line)
		}

		width, err := strconv.Atoi(strings.TrimSpace(widthPart))
		if err != nil || width <= 0 {
			return nil, fmt.Errorf("y2018 day03: invalid width in %q", line)
		}

		height, err := strconv.Atoi(strings.TrimSpace(heightPart))
		if err != nil || height <= 0 {
			return nil, fmt.Errorf("y2018 day03: invalid height in %q", line)
		}

		if left > math.MaxInt-width || top > math.MaxInt-height {
			return nil, fmt.Errorf("y2018 day03: claim bounds overflow in %q", line)
		}

		claims = append(claims, day03Claim{
			id:     id,
			left:   left,
			top:    top,
			width:  width,
			height: height,
		})
	}

	if len(claims) == 0 {
		return nil, fmt.Errorf("y2018 day03: empty input")
	}

	return claims, nil
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	claims, err := parseDay03Claims(ctx, input)
	if err != nil {
		return "", err
	}

	minX, minY := claims[0].left, claims[0].top
	maxX, maxY := claims[0].left+claims[0].width, claims[0].top+claims[0].height
	for _, c := range claims[1:] {
		if c.left < minX {
			minX = c.left
		}
		if c.top < minY {
			minY = c.top
		}
		if c.left+c.width > maxX {
			maxX = c.left + c.width
		}
		if c.top+c.height > maxY {
			maxY = c.top + c.height
		}
	}

	gridW := maxX - minX
	gridH := maxY - minY

	var overlap int64
	if gridW > 0 && gridH > 0 && gridW <= day03MaxDenseCells/gridH {
		grid := make([]uint8, gridW*gridH)
		for _, c := range claims {
			if err := ctx.Err(); err != nil {
				return "", err
			}
			for y := c.top; y < c.top+c.height; y++ {
				rowOffset := (y - minY) * gridW
				for x := c.left; x < c.left+c.width; x++ {
					idx := rowOffset + (x - minX)
					if grid[idx] == 0 {
						grid[idx] = 1
					} else if grid[idx] == 1 {
						grid[idx] = 2
						overlap++
					}
				}
			}
		}
	} else {
		counts := make(map[[2]int]uint8)
		for _, c := range claims {
			if err := ctx.Err(); err != nil {
				return "", err
			}
			for y := c.top; y < c.top+c.height; y++ {
				if err := ctx.Err(); err != nil {
					return "", err
				}
				for x := c.left; x < c.left+c.width; x++ {
					key := [2]int{x, y}
					v := counts[key]
					if v == 0 {
						counts[key] = 1
					} else if v == 1 {
						counts[key] = 2
						overlap++
					}
				}
			}
		}
	}

	return strconv.FormatInt(overlap, 10), nil
}

func solveDay03Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	claims, err := parseDay03Claims(ctx, input)
	if err != nil {
		return "", err
	}

	slices.SortFunc(claims, func(a, b day03Claim) int {
		if c := cmp.Compare(a.left, b.left); c != 0 {
			return c
		}
		return cmp.Compare(a.top, b.top)
	})

	overlapped := make([]bool, len(claims))
	for i := 0; i < len(claims); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		a := claims[i]
		aRight := a.left + a.width
		aBottom := a.top + a.height
		for j := i + 1; j < len(claims); j++ {
			b := claims[j]
			if b.left >= aRight {
				break
			}
			if a.top < b.top+b.height && b.top < aBottom {
				overlapped[i] = true
				overlapped[j] = true
			}
		}
	}

	found := false
	intactID := 0
	for i, isOverlapped := range overlapped {
		if isOverlapped {
			continue
		}
		if found {
			return "", fmt.Errorf("y2018 day03 part2: multiple non-overlapping claims found (%d and %d)", intactID, claims[i].id)
		}
		found = true
		intactID = claims[i].id
	}

	if !found {
		return "", fmt.Errorf("y2018 day03 part2: no non-overlapping claim found")
	}

	return strconv.Itoa(intactID), nil
}
