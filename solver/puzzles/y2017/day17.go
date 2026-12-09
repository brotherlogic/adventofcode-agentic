package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day17Part1Insertions = 2017

func init() {
	registry.Register(2017, 17, 1, solveDay17Part1)
}

func parseDay17Steps(input string) (int, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, fmt.Errorf("y2017 day17: empty input")
	}

	steps, err := strconv.Atoi(trimmed)
	if err != nil || steps < 0 {
		return 0, fmt.Errorf("y2017 day17: invalid step count %q", trimmed)
	}
	return steps, nil
}

func spinlockDay17Buffer(ctx context.Context, steps, insertions int) ([]int, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	if steps < 0 {
		return nil, 0, fmt.Errorf("y2017 day17: negative steps %d", steps)
	}
	if insertions < 0 {
		return nil, 0, fmt.Errorf("y2017 day17: negative insertions %d", insertions)
	}

	buf := make([]int, 1, insertions+1)
	buf[0] = 0
	pos := 0

	for val := 1; val <= insertions; val++ {
		if val&0xFF == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
		}

		// Modulo steps by the current buffer length val to prevent overflow on large step counts.
		pos = (pos + steps%val) % val
		insertIdx := pos + 1
		buf = append(buf, 0)
		copy(buf[insertIdx+1:], buf[insertIdx:])
		buf[insertIdx] = val
		pos = insertIdx
	}

	return buf, pos, nil
}

func solveDay17Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	steps, err := parseDay17Steps(input)
	if err != nil {
		return "", err
	}

	buf, pos, err := spinlockDay17Buffer(ctx, steps, day17Part1Insertions)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(buf[(pos+1)%len(buf)]), nil
}
