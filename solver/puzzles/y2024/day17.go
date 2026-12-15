package y2024

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 17, 1, solveDay17Part1)
	registry.Register(2024, 17, 2, solveDay17Part2)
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

func (c *day17Computer) step(ip int) (nextIP int, out int, hasOut bool, err error) {
	if ip+1 >= len(c.program) {
		return 0, 0, false, fmt.Errorf("y2024 day17: truncated instruction at ip=%d", ip)
	}

	opcode := c.program[ip]
	operand := c.program[ip+1]

	switch opcode {
	case 0: // adv
		v, err := c.combo(operand)
		if err != nil {
			return 0, 0, false, err
		}
		res, err := day17DivPow2(c.a, v)
		if err != nil {
			return 0, 0, false, err
		}
		c.a = res
		return ip + 2, 0, false, nil

	case 1: // bxl
		c.b ^= int64(operand)
		return ip + 2, 0, false, nil

	case 2: // bst
		v, err := c.combo(operand)
		if err != nil {
			return 0, 0, false, err
		}
		c.b = v & 7
		return ip + 2, 0, false, nil

	case 3: // jnz
		if c.a != 0 {
			return operand, 0, false, nil
		}
		return ip + 2, 0, false, nil

	case 4: // bxc
		c.b ^= c.c
		return ip + 2, 0, false, nil

	case 5: // out
		v, err := c.combo(operand)
		if err != nil {
			return 0, 0, false, err
		}
		return ip + 2, int(v & 7), true, nil

	case 6: // bdv
		v, err := c.combo(operand)
		if err != nil {
			return 0, 0, false, err
		}
		res, err := day17DivPow2(c.a, v)
		if err != nil {
			return 0, 0, false, err
		}
		c.b = res
		return ip + 2, 0, false, nil

	case 7: // cdv
		v, err := c.combo(operand)
		if err != nil {
			return 0, 0, false, err
		}
		res, err := day17DivPow2(c.a, v)
		if err != nil {
			return 0, 0, false, err
		}
		c.c = res
		return ip + 2, 0, false, nil

	default:
		return 0, 0, false, fmt.Errorf("y2024 day17: invalid opcode %d at ip=%d", opcode, ip)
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

		nextIP, out, hasOut, err := c.step(ip)
		if err != nil {
			return nil, err
		}
		if hasOut {
			outputs = append(outputs, out)
		}
		ip = nextIP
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

// analyzeDay17ReverseLoop checks whether program is a stateless single-loop
// machine ending in `jnz 0` that emits exactly one value and right-shifts A by
// a constant number of bits per iteration.
func analyzeDay17ReverseLoop(program []int) (int, bool) {
	if len(program) < 4 || len(program)%2 != 0 {
		return 0, false
	}
	if program[len(program)-2] != 3 || program[len(program)-1] != 0 {
		return 0, false
	}

	var bDefined, cDefined bool
	outCount := 0
	totalShift := 0

	validCombo := func(op int) bool {
		if op < 0 || op > 6 {
			return false
		}
		if op == 5 && !bDefined {
			return false
		}
		if op == 6 && !cDefined {
			return false
		}
		return true
	}

	for ip := 0; ip < len(program)-2; ip += 2 {
		opcode := program[ip]
		operand := program[ip+1]

		switch opcode {
		case 0: // adv
			if operand < 0 || operand > 3 {
				return 0, false
			}
			totalShift += operand
		case 1: // bxl
			if !bDefined {
				return 0, false
			}
			bDefined = true
		case 2: // bst
			if !validCombo(operand) {
				return 0, false
			}
			bDefined = true
		case 3: // jnz
			return 0, false
		case 4: // bxc
			if !bDefined || !cDefined {
				return 0, false
			}
			bDefined = true
		case 5: // out
			if !validCombo(operand) {
				return 0, false
			}
			outCount++
		case 6: // bdv
			if !validCombo(operand) {
				return 0, false
			}
			bDefined = true
		case 7: // cdv
			if !validCombo(operand) {
				return 0, false
			}
			cDefined = true
		default:
			return 0, false
		}
	}

	if outCount != 1 || totalShift < 1 || totalShift > 12 {
		return 0, false
	}
	return totalShift, true
}

func runDay17LoopIteration(program []int, startA int64) (int, int64, error) {
	comp := day17Computer{a: startA, b: 0, c: 0, program: program}
	outVal := 0
	for ip := 0; ip < len(program)-2; {
		nextIP, out, hasOut, err := comp.step(ip)
		if err != nil {
			return 0, 0, err
		}
		if hasOut {
			outVal = out
		}
		ip = nextIP
	}
	return outVal, comp.a, nil
}

func searchDay17Reverse(ctx context.Context, program []int, shift int) (int64, bool, error) {
	n := len(program)
	if (n-1)*shift >= 63 {
		return 0, false, fmt.Errorf("y2024 day17 part 2: required register A width exceeds int64")
	}

	chunkLimit := int64(1) << uint(shift)
	maxHigh := int64(math.MaxInt64) >> uint(shift)
	visited := 0

	var dfs func(idx int, aHigh int64) (int64, bool, error)
	dfs = func(idx int, aHigh int64) (int64, bool, error) {
		if visited&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, false, err
			}
		}
		visited++

		if aHigh > maxHigh {
			return 0, false, fmt.Errorf("y2024 day17 part 2: candidate register A overflows int64")
		}

		startLow := int64(0)
		if idx == n-1 {
			startLow = 1
		}

		for low := startLow; low < chunkLimit; low++ {
			candA := (aHigh << uint(shift)) | low
			out, nextA, err := runDay17LoopIteration(program, candA)
			if err != nil {
				return 0, false, err
			}
			if out != program[idx] || nextA != aHigh {
				continue
			}
			if idx == 0 {
				return candA, true, nil
			}
			if ans, ok, err := dfs(idx-1, candA); err != nil || ok {
				return ans, ok, err
			}
		}

		return 0, false, nil
	}

	return dfs(n-1, 0)
}

func day17MatchesProgram(ctx context.Context, a, b, c int64, program []int, maxSteps int) (bool, error) {
	comp := day17Computer{a: a, b: b, c: c, program: program}
	ip := 0
	steps := 0
	outIdx := 0

	for ip < len(program) {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}
		if steps >= maxSteps {
			return false, nil
		}
		steps++

		nextIP, out, hasOut, err := comp.step(ip)
		if err != nil {
			return false, err
		}
		if hasOut {
			if outIdx >= len(program) || out != program[outIdx] {
				return false, nil
			}
			outIdx++
		}
		ip = nextIP
	}

	return outIdx == len(program), nil
}

func searchDay17BruteForce(ctx context.Context, orig *day17Computer) (int64, bool, error) {
	const maxBruteForceA = int64(1_000_000)
	maxSteps := len(orig.program)*128 + 1024

	for a := int64(1); a <= maxBruteForceA; a++ {
		if (a-1)&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, false, err
			}
		}
		ok, err := day17MatchesProgram(ctx, a, orig.b, orig.c, orig.program, maxSteps)
		if err != nil {
			return 0, false, err
		}
		if ok {
			return a, true, nil
		}
	}

	return 0, false, nil
}

func solveDay17Part2(ctx context.Context, input string) (string, error) {
	comp, err := parseDay17Input(ctx, input)
	if err != nil {
		return "", err
	}

	if shift, ok := analyzeDay17ReverseLoop(comp.program); ok {
		ans, found, err := searchDay17Reverse(ctx, comp.program, shift)
		if err != nil {
			return "", err
		}
		if !found {
			return "", fmt.Errorf("y2024 day17 part 2: no positive initial register A reproduces program")
		}
		outputs, err := (&day17Computer{a: ans, b: comp.b, c: comp.c, program: comp.program}).run(ctx)
		if err != nil {
			return "", err
		}
		if !slices.Equal(outputs, comp.program) {
			return "", fmt.Errorf("y2024 day17 part 2: candidate %d failed full verification", ans)
		}
		return strconv.FormatInt(ans, 10), nil
	}

	ans, found, err := searchDay17BruteForce(ctx, comp)
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("y2024 day17 part 2: no positive initial register A reproduces program")
	}
	return strconv.FormatInt(ans, 10), nil
}
