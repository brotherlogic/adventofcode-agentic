package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 2, 1, solveDay02Part1)
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	var total int64
	lines := strings.Split(input, "\n")
	for i, rawLine := range lines {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		parts := strings.Split(line, "x")
		if len(parts) != 3 {
			return "", fmt.Errorf("y2015 day02 part1: line %d: invalid dimensions %q", i+1, line)
		}

		var dims [3]int64
		for j, part := range parts {
			val, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
			if err != nil || val < 0 {
				return "", fmt.Errorf("y2015 day02 part1: line %d: invalid dimension %q", i+1, part)
			}
			dims[j] = val
		}

		l, w, h := dims[0], dims[1], dims[2]
		lw := l * w
		wh := w * h
		hl := h * l
		slack := min(lw, wh, hl)
		total += 2*lw + 2*wh + 2*hl + slack
	}

	return strconv.FormatInt(total, 10), nil
}
