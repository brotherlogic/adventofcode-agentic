package y2024

import (
	"context"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 3, 1, solveDay03Part1)
	registry.Register(2024, 3, 2, solveDay03Part2)
}

func parseDay03Digits(s string, pos int) (int64, int, bool) {
	var val int64
	count := 0
	for pos < len(s) && count < 3 && s[pos] >= '0' && s[pos] <= '9' {
		val = val*10 + int64(s[pos]-'0')
		pos++
		count++
	}
	if count == 0 {
		return 0, pos, false
	}
	return val, pos, true
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	var sum int64
	iters := 0
	for i := 0; i < len(input); {
		if iters&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		iters++

		rel := strings.Index(input[i:], "mul(")
		if rel < 0 {
			break
		}

		afterPrefix := i + rel + 4
		x, pos, ok := parseDay03Digits(input, afterPrefix)
		if !ok || pos >= len(input) || input[pos] != ',' {
			i = afterPrefix
			continue
		}

		y, pos, ok := parseDay03Digits(input, pos+1)
		if !ok || pos >= len(input) || input[pos] != ')' {
			i = afterPrefix
			continue
		}

		sum += x * y
		i = pos + 1
	}

	return strconv.FormatInt(sum, 10), nil
}

func solveDay03Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	var sum int64
	enabled := true
	iters := 0
	for i := 0; i < len(input); {
		if iters&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		iters++

		switch input[i] {
		case 'd':
			if strings.HasPrefix(input[i:], "do()") {
				enabled = true
				i += 4
				continue
			}
			if strings.HasPrefix(input[i:], "don't()") {
				enabled = false
				i += 7
				continue
			}
			i++
		case 'm':
			if enabled && strings.HasPrefix(input[i:], "mul(") {
				afterPrefix := i + 4
				x, pos, ok := parseDay03Digits(input, afterPrefix)
				if !ok || pos >= len(input) || input[pos] != ',' {
					i = afterPrefix
					continue
				}

				y, pos, ok := parseDay03Digits(input, pos+1)
				if !ok || pos >= len(input) || input[pos] != ')' {
					i = afterPrefix
					continue
				}

				sum += x * y
				i = pos + 1
				continue
			}
			i++
		default:
			i++
		}
	}

	return strconv.FormatInt(sum, 10), nil
}
