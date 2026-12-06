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
	registry.Register(2015, 2, 2, solveDay02Part2)
}

func parseDay02Dimensions(part, lineNum int, line string) (int64, int64, int64, error) {
	parts := strings.Split(line, "x")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("y2015 day02 part%d: line %d: invalid dimensions %q", part, lineNum, line)
	}

	var dims [3]int64
	for j, rawPart := range parts {
		val, err := strconv.ParseInt(strings.TrimSpace(rawPart), 10, 64)
		if err != nil || val < 0 {
			return 0, 0, 0, fmt.Errorf("y2015 day02 part%d: line %d: invalid dimension %q", part, lineNum, rawPart)
		}
		dims[j] = val
	}

	return dims[0], dims[1], dims[2], nil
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

		l, w, h, err := parseDay02Dimensions(1, i+1, line)
		if err != nil {
			return "", err
		}

		lw := l * w
		wh := w * h
		hl := h * l
		slack := min(lw, wh, hl)
		total += 2*lw + 2*wh + 2*hl + slack
	}

	return strconv.FormatInt(total, 10), nil
}

func solveDay02Part2(ctx context.Context, input string) (string, error) {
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

		l, w, h, err := parseDay02Dimensions(2, i+1, line)
		if err != nil {
			return "", err
		}

		wrap := 2 * (l + w + h - max(l, w, h))
		bow := l * w * h
		total += wrap + bow
	}

	return strconv.FormatInt(total, 10), nil
}
