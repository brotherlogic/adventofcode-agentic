package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 23, 1, solveDay23Part1)
}

type day23Bot struct {
	x int64
	y int64
	z int64
	r int64
}

func parseDay23Line(line string, lineNum int) (day23Bot, error) {
	rest, ok := strings.CutPrefix(line, "pos=<")
	if !ok {
		return day23Bot{}, fmt.Errorf("y2018 day23: expected pos=<...> on line %d", lineNum)
	}

	coordPart, radiusPart, ok := strings.Cut(rest, ">")
	if !ok {
		return day23Bot{}, fmt.Errorf("y2018 day23: missing closing '>' on line %d", lineNum)
	}

	coords := strings.Split(coordPart, ",")
	if len(coords) != 3 {
		return day23Bot{}, fmt.Errorf("y2018 day23: expected 3 coordinates on line %d", lineNum)
	}

	x, err := strconv.ParseInt(strings.TrimSpace(coords[0]), 10, 64)
	if err != nil {
		return day23Bot{}, fmt.Errorf("y2018 day23: invalid x coordinate on line %d: %w", lineNum, err)
	}
	y, err := strconv.ParseInt(strings.TrimSpace(coords[1]), 10, 64)
	if err != nil {
		return day23Bot{}, fmt.Errorf("y2018 day23: invalid y coordinate on line %d: %w", lineNum, err)
	}
	z, err := strconv.ParseInt(strings.TrimSpace(coords[2]), 10, 64)
	if err != nil {
		return day23Bot{}, fmt.Errorf("y2018 day23: invalid z coordinate on line %d: %w", lineNum, err)
	}

	radiusPart = strings.TrimSpace(radiusPart)
	radiusPart, ok = strings.CutPrefix(radiusPart, ",")
	if !ok {
		return day23Bot{}, fmt.Errorf("y2018 day23: expected comma after '>' on line %d", lineNum)
	}
	radiusPart = strings.TrimSpace(radiusPart)
	radiusVal, ok := strings.CutPrefix(radiusPart, "r=")
	if !ok {
		return day23Bot{}, fmt.Errorf("y2018 day23: expected r= on line %d", lineNum)
	}

	r, err := strconv.ParseInt(strings.TrimSpace(radiusVal), 10, 64)
	if err != nil || r < 0 {
		return day23Bot{}, fmt.Errorf("y2018 day23: invalid radius on line %d", lineNum)
	}

	return day23Bot{x: x, y: y, z: z, r: r}, nil
}

func parseDay23Input(ctx context.Context, input string) ([]day23Bot, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	bots := make([]day23Bot, 0, len(lines))
	for i, raw := range lines {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		bot, err := parseDay23Line(line, i+1)
		if err != nil {
			return nil, err
		}
		bots = append(bots, bot)
	}

	if len(bots) == 0 {
		return nil, fmt.Errorf("y2018 day23: empty input")
	}
	return bots, nil
}

func day23AbsDiff(a, b int64) uint64 {
	if a >= b {
		return uint64(a) - uint64(b)
	}
	return uint64(b) - uint64(a)
}

func day23InRange(center, target day23Bot) bool {
	if center.r < 0 {
		return false
	}
	limit := uint64(center.r)
	dx := day23AbsDiff(center.x, target.x)
	if dx > limit {
		return false
	}
	limit -= dx
	dy := day23AbsDiff(center.y, target.y)
	if dy > limit {
		return false
	}
	limit -= dy
	dz := day23AbsDiff(center.z, target.z)
	return dz <= limit
}

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	bots, err := parseDay23Input(ctx, input)
	if err != nil {
		return "", err
	}

	strongest := bots[0]
	for _, bot := range bots[1:] {
		if bot.r > strongest.r {
			strongest = bot
		}
	}

	inRange := 0
	for _, bot := range bots {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if day23InRange(strongest, bot) {
			inRange++
		}
	}

	return strconv.Itoa(inRange), nil
}
