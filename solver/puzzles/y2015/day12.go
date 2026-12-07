package y2015

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 12, 1, solveDay12Part1)
	registry.Register(2015, 12, 2, solveDay12Part2)
}

func parseDay12Input(ctx context.Context, input string) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2015 day12: empty input")
	}

	dec := json.NewDecoder(strings.NewReader(trimmed))
	dec.UseNumber()

	var root any
	if err := dec.Decode(&root); err != nil {
		return nil, fmt.Errorf("y2015 day12: invalid json: %w", err)
	}

	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("y2015 day12: unexpected trailing data")
	}

	return root, nil
}

func objectHasRedValue(m map[string]any) bool {
	for _, elem := range m {
		if s, ok := elem.(string); ok && s == "red" {
			return true
		}
	}
	return false
}

func sumDay12JSON(ctx context.Context, root any, ignoreRedObjects bool) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	var sum int64
	stack := []any{root}

	for iter := 0; len(stack) > 0; iter++ {
		if iter&0x3FF == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		n := len(stack) - 1
		curr := stack[n]
		stack = stack[:n]

		switch v := curr.(type) {
		case json.Number:
			num, err := v.Int64()
			if err != nil {
				return 0, fmt.Errorf("y2015 day12: non-integer number %q: %w", v.String(), err)
			}
			sum += num
		case []any:
			stack = append(stack, v...)
		case map[string]any:
			if ignoreRedObjects && objectHasRedValue(v) {
				continue
			}
			for _, elem := range v {
				stack = append(stack, elem)
			}
		case string, bool, nil:
			// Strings, booleans, and null do not contribute to the sum.
		default:
			return 0, fmt.Errorf("y2015 day12: unexpected JSON value type %T", curr)
		}
	}

	return sum, nil
}

func solveDay12Part1(ctx context.Context, input string) (string, error) {
	root, err := parseDay12Input(ctx, input)
	if err != nil {
		return "", err
	}

	sum, err := sumDay12JSON(ctx, root, false)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(sum, 10), nil
}

func solveDay12Part2(ctx context.Context, input string) (string, error) {
	root, err := parseDay12Input(ctx, input)
	if err != nil {
		return "", err
	}

	sum, err := sumDay12JSON(ctx, root, true)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(sum, 10), nil
}
