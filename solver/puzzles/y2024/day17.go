package y2024

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 17, 1, solveDay17Part1)
}

type day17Computer struct {
	a       int64
	b       int64
	c       int64
	program []int
}

// parseDay17Input parses and validates the initial register values and 3-bit program.
func parseDay17Input(ctx context.Context, input string) (*day17Computer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	var comp day17Computer
	var hasA, hasB, hasC, hasProgram bool

	for idx, rawLine := range lines {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		switch {
		case strings.HasPrefix(line, "Register A:"):
			if hasA {
				return nil, fmt.Errorf("y2024 day17: duplicate Register A line")
			}
			val, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "Register A:")), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2024 day17: invalid Register A: %w", err)
			}
			comp.a = val
			hasA = true

		case strings.HasPrefix(line, "Register B:"):
			if hasB {
				return nil, fmt.Errorf("y2024 day17: duplicate Register B line")
			}
			val, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "Register B:")), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2024 day17: invalid Register B: %w", err)
			}
			comp.b = val
			hasB = true

		case strings.HasPrefix(line, "Register C:"):
			if hasC {
				return nil, fmt.Errorf("y2024 day17: duplicate Register C line")
			}
			val, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "Register C:")), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2024 day17: invalid Register C: %w", err)
			}
			comp.c = val
			hasC = true

		case strings.HasPrefix(line, "Program:"):
			if hasProgram {
				return nil, fmt.Errorf("y2024 day17: duplicate Program line")
			}
			rawProg := strings.TrimSpace(strings.TrimPrefix(line, "Program:"))
			if rawProg == "" {
				return nil, fmt.Errorf("y2024 day17: empty program")
			}
			parts := strings.Split(rawProg, ",")
			program := make([]int, 0, len(parts))
			for i, p := range parts {
				tok := strings.TrimSpace(p)
				if tok == "" {
					return nil, fmt.Errorf("y2024 day17: empty program token at index %d", i)
				}
				n, err := strconv.Atoi(tok)
				if err != nil {
					return nil, fmt.Errorf("y2024 day17: invalid program token %q at index %d: %w", tok, i, err)
				}
				if n < 0 || n > 7 {
					return nil, fmt.Errorf("y2024 day17: program value %d at index %d out of 3-bit range [0, 7]", n, i)
				}
				program = append(program, n)
			}
			comp.program = program
			hasProgram = true

		default:
			return nil, fmt.Errorf("y2024 day17: unexpected line %d: %q", idx+1, line)
		}
	}

	if !hasA || !hasB || !hasC {
		return nil, fmt.Errorf("y2024 day17: missing register definition (A=%t, B=%t, C=%t)", hasA, hasB, hasC)
	}
	if !hasProgram {
		return nil, fmt.Errorf("y2024 day17: missing Program line")
	}

	return &comp, nil
}

// day17DivPow2 divides numerator by 2^exponent, truncating toward zero, safely handling large exponents.
func day17DivPow2(numerator, exponent int64) (int64, error) {
	if exponent < 0 {
		return 0, fmt.Errorf("y2024 day17: negative shift exponent %d", exponent)
	}
	if exponent == 0 {
		return numerator, nil
	}
	if exponent < 63 {
		return numerator / (int64(1) << uint(exponent)), nil
	}
	if exponent == 63 {
		if numerator == math.MinInt64 {
			return -1, nil
		}
		return 0, nil
	}
	return 0, nil
}

func (c *day17Computer) combo(operand int) (int64, error) {
	switch operand {
	case 0, 1, 2, 3:
		return int64(operand), nil
	case 4:
		return c.a, nil
	case 5:
		return c.b, nil
	case 6:
		return c.c, nil
	default:
		return 0, fmt.Errorf("y2024 day17: reserved or invalid combo operand %d", operand)
	}
}

func (c *day17Computer) run(ctx context.Context) ([]int, error) {
	ip := 0
	steps := 0
	var outputs []int

	for ip < len(c.program) {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		steps++

		if ip+1 >= len(c.program) {
			return nil, fmt.Errorf("y2024 day17: truncated instruction at ip=%d", ip)
		}

		opcode := c.program[ip]
		operand := c.program[ip+1]

		switch opcode {
		case 0: // adv
			v, err := c.combo(operand)
			if err != nil {
				return nil, err
			}
			res, err := day17DivPow2(c.a, v)
			if err != nil {
				return nil, err
			}
			c.a = res
			ip += 2

		case 1: // bxl
			c.b ^= int64(operand)
			ip += 2

		case 2: // bst
			v, err := c.combo(operand)
			if err != nil {
				return nil, err
			}
			c.b = v & 7
			ip += 2

		case 3: // jnz
			if c.a != 0 {
				ip = operand
			} else {
				ip += 2
			}

		case 4: // bxc
			c.b ^= c.c
			ip += 2

		case 5: // out
			v, err := c.combo(operand)
			if err != nil {
				return nil, err
			}
			outputs = append(outputs, int(v&7))
			ip += 2

		case 6: // bdv
			v, err := c.combo(operand)
			if err != nil {
				return nil, err
			}
			res, err := day17DivPow2(c.a, v)
			if err != nil {
				return nil, err
			}
			c.b = res
			ip += 2

		case 7: // cdv
			v, err := c.combo(operand)
			if err != nil {
				return nil, err
			}
			res, err := day17DivPow2(c.a, v)
			if err != nil {
				return nil, err
			}
			c.c = res
			ip += 2

		default:
			return nil, fmt.Errorf("y2024 day17: invalid opcode %d at ip=%d", opcode, ip)
		}
	}

	return outputs, nil
}

func formatDay17Output(outputs []int) string {
	if len(outputs) == 0 {
		return ""
	}
	parts := make([]string, len(outputs))
	for i, v := range outputs {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ",")
}

func solveDay17Part1(ctx context.Context, input string) (string, error) {
	comp, err := parseDay17Input(ctx, input)
	if err != nil {
		return "", err
	}
	outputs, err := comp.run(ctx)
	if err != nil {
		return "", err
	}
	return formatDay17Output(outputs), nil
}
