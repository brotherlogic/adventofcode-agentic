package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day17Part1Insertions = 2017
	day17Part2Insertions = 50_000_000
)

func init() {
	registry.Register(2017, 17, 1, solveDay17Part1)
	registry.Register(2017, 17, 2, solveDay17Part2)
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

func validateDay17Params(ctx context.Context, steps, insertions int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if steps < 0 {
		return fmt.Errorf("y2017 day17: negative steps %d", steps)
	}
	if insertions < 0 {
		return fmt.Errorf("y2017 day17: negative insertions %d", insertions)
	}
	return nil
}

func spinlockDay17Buffer(ctx context.Context, steps, insertions int) ([]int, int, error) {
	if err := validateDay17Params(ctx, steps, insertions); err != nil {
		return nil, 0, err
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

// spinlockDay17AfterZero tracks only the value immediately after 0, which stays at index 0
// because every insertion lands at pos+1 >= 1.
func spinlockDay17AfterZero(ctx context.Context, steps, insertions int) (int, error) {
	if err := validateDay17Params(ctx, steps, insertions); err != nil {
		return 0, err
	}
	if insertions == 0 {
		return 0, nil
	}
	if steps == 0 {
		return 1, nil
	}

	pos := 0
	afterZero := 0
	for val, iter := 1, 0; val <= insertions; iter++ {
		if iter&0xFF == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		// Batch consecutive non-wrapping insertions since none can land at pos == 0.
		if gap := val - 1 - pos; gap >= steps {
			skip := gap / steps
			if skip > insertions-val {
				break
			}
			val += skip
			pos += skip*steps + skip
		}

		pos = (pos + steps%val) % val
		if pos == 0 {
			afterZero = val
		}
		pos++
		val++
	}

	return afterZero, nil
}

func solveDay17Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	steps, err := parseDay17Steps(input)
	if err != nil {
		return "", err
	}

	ans, err := spinlockDay17AfterZero(ctx, steps, day17Part2Insertions)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(ans), nil
}
