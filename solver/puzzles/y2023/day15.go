package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 15, 1, solveDay15Part1)
}

func solveDay15Part1(ctx context.Context, input string) (string, error) {
	steps, err := parseDay15Steps(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for i, step := range steps {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		total += int64(hashDay15(step))
	}

	return strconv.FormatInt(total, 10), nil
}

func parseDay15Steps(ctx context.Context, input string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	cleaned := strings.NewReplacer("\r", "", "\n", "").Replace(input)
	if strings.TrimSpace(cleaned) == "" {
		return nil, fmt.Errorf("y2023 day15: empty input")
	}

	steps := strings.Split(cleaned, ",")
	for i, step := range steps {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if step == "" {
			return nil, fmt.Errorf("y2023 day15: empty step at index %d", i)
		}
		for j := 0; j < len(step); j++ {
			if step[j] > 127 {
				return nil, fmt.Errorf("y2023 day15: non-ASCII byte 0x%02x in step %d", step[j], i)
			}
		}
	}

	return steps, nil
}

func hashDay15(step string) int {
	cur := 0
	for i := 0; i < len(step); i++ {
		cur = ((cur + int(step[i])) * 17) & 0xff
	}
	return cur
}
