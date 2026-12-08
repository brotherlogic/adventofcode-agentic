package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 9, 1, solveDay09Part1)
	registry.Register(2017, 9, 2, solveDay09Part2)
}

func parseStream(ctx context.Context, input string) (totalScore int64, garbageChars int64, err error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}

	stream := strings.TrimSpace(input)
	if stream == "" {
		return 0, 0, fmt.Errorf("y2017 day09: empty input")
	}

	var depth int64
	inGarbage := false
	canceled := false
	step := 0

	for i, r := range stream {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, 0, err
			}
		}
		step++

		if inGarbage {
			if canceled {
				canceled = false
				continue
			}
			switch r {
			case '!':
				canceled = true
			case '>':
				inGarbage = false
			default:
				garbageChars++
			}
			continue
		}

		switch r {
		case '{':
			depth++
			totalScore += depth
		case '}':
			if depth == 0 {
				return 0, 0, fmt.Errorf("y2017 day09: unexpected '}' at offset %d", i)
			}
			depth--
		case '<':
			inGarbage = true
		case ',':
			if depth == 0 {
				return 0, 0, fmt.Errorf("y2017 day09: unexpected ',' outside group at offset %d", i)
			}
		default:
			return 0, 0, fmt.Errorf("y2017 day09: unexpected character %q at offset %d", r, i)
		}
	}

	if canceled || inGarbage {
		return 0, 0, fmt.Errorf("y2017 day09: unterminated garbage")
	}
	if depth != 0 {
		return 0, 0, fmt.Errorf("y2017 day09: unclosed group (depth %d)", depth)
	}

	return totalScore, garbageChars, nil
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	totalScore, _, err := parseStream(ctx, input)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(totalScore, 10), nil
}

func solveDay09Part2(ctx context.Context, input string) (string, error) {
	_, garbageChars, err := parseStream(ctx, input)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(garbageChars, 10), nil
}
