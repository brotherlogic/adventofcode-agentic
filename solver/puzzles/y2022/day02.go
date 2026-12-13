package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 2, 1, solveDay02Part1)
	registry.Register(2022, 2, 2, solveDay02Part2)
}

type day02Round struct {
	opponent byte
	second   byte
}

func parseDay02Rounds(ctx context.Context, input string) ([]day02Round, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	var rounds []day02Round

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		fields := strings.Fields(trimmed)
		if len(fields) != 2 || len(fields[0]) != 1 || len(fields[1]) != 1 {
			return nil, fmt.Errorf("y2022 day02: invalid round line %q", trimmed)
		}

		opp := fields[0][0]
		sec := fields[1][0]
		if opp < 'A' || opp > 'C' {
			return nil, fmt.Errorf("y2022 day02: invalid opponent play %q", fields[0])
		}
		if sec < 'X' || sec > 'Z' {
			return nil, fmt.Errorf("y2022 day02: invalid response play %q", fields[1])
		}

		rounds = append(rounds, day02Round{
			opponent: opp,
			second:   sec,
		})
	}

	if len(rounds) == 0 {
		return nil, fmt.Errorf("y2022 day02: empty input")
	}

	return rounds, nil
}

func solveDay02(ctx context.Context, input string, scoreRound func(opp, second int) int64) (string, error) {
	rounds, err := parseDay02Rounds(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for _, r := range rounds {
		opp := int(r.opponent - 'A')
		sec := int(r.second - 'X')
		next, ok := addInt64Checked(total, scoreRound(opp, sec))
		if !ok {
			return "", fmt.Errorf("y2022 day02: score overflow")
		}
		total = next
	}

	return strconv.FormatInt(total, 10), nil
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	return solveDay02(ctx, input, func(opp, me int) int64 {
		shapeScore := int64(me + 1)

		var outcomeScore int64
		switch (me - opp + 3) % 3 {
		case 0:
			outcomeScore = 3
		case 1:
			outcomeScore = 6
		case 2:
			outcomeScore = 0
		}

		return shapeScore + outcomeScore
	})
}

func solveDay02Part2(ctx context.Context, input string) (string, error) {
	return solveDay02(ctx, input, func(opp, desired int) int64 {
		me := (opp + desired + 2) % 3
		shapeScore := int64(me + 1)
		outcomeScore := int64(desired * 3)
		return shapeScore + outcomeScore
	})
}
