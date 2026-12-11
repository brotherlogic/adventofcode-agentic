package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 2, 1, solveDay02Part1)
	registry.Register(2021, 2, 2, solveDay02Part2)
}

type day02Command struct {
	dir    string
	amount int64
}

func parseDay02Commands(ctx context.Context, input string) ([]day02Command, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	cmds := make([]day02Command, 0, len(lines))
	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("y2021 day02: line %d: expected 2 fields, got %d", i+1, len(fields))
		}

		dir := fields[0]
		switch dir {
		case "forward", "down", "up":
		default:
			return nil, fmt.Errorf("y2021 day02: line %d: unknown command %q", i+1, dir)
		}

		amount, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2021 day02: line %d: invalid amount %q: %w", i+1, fields[1], err)
		}
		if amount < 0 {
			return nil, fmt.Errorf("y2021 day02: line %d: negative amount %d", i+1, amount)
		}

		cmds = append(cmds, day02Command{dir: dir, amount: amount})
	}

	if len(cmds) == 0 {
		return nil, fmt.Errorf("y2021 day02: empty input")
	}

	return cmds, nil
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	cmds, err := parseDay02Commands(ctx, input)
	if err != nil {
		return "", err
	}

	var horizontal, depth int64
	for i, cmd := range cmds {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		switch cmd.dir {
		case "forward":
			horizontal += cmd.amount
		case "down":
			depth += cmd.amount
		case "up":
			depth -= cmd.amount
		}
	}

	return strconv.FormatInt(horizontal*depth, 10), nil
}

func solveDay02Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	cmds, err := parseDay02Commands(ctx, input)
	if err != nil {
		return "", err
	}

	var horizontal, depth, aim int64
	for i, cmd := range cmds {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		switch cmd.dir {
		case "forward":
			horizontal += cmd.amount
			depth += aim * cmd.amount
		case "down":
			aim += cmd.amount
		case "up":
			aim -= cmd.amount
		}
	}

	return strconv.FormatInt(horizontal*depth, 10), nil
}
