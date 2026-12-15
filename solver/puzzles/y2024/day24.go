package y2024

import (
	"context"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 24, 1, solveDay24Part1)
}

type day24Gate struct {
	in1 string
	op  string
	in2 string
	out string
}

type day24Circuit struct {
	initial map[string]uint8
	gates   []day24Gate
}

func parseDay24Circuit(ctx context.Context, input string) (*day24Circuit, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	initial := make(map[string]uint8)
	gateOutputs := make(map[string]struct{})
	var gates []day24Gate
	nonEmptyLines := 0

	checkDuplicateWire := func(name string, lineNum int) error {
		if _, exists := initial[name]; exists {
			return fmt.Errorf("y2024 day24: duplicate wire definition %q on line %d", name, lineNum)
		}
		if _, exists := gateOutputs[name]; exists {
			return fmt.Errorf("y2024 day24: duplicate wire definition %q on line %d", name, lineNum)
		}
		return nil
	}

	for i, raw := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		nonEmptyLines++
		lineNum := i + 1

		hasArrow := strings.Contains(trimmed, "->")
		hasColon := strings.Contains(trimmed, ":")
		if hasArrow && hasColon {
			return nil, fmt.Errorf("y2024 day24: invalid line %d containing both ':' and '->'", lineNum)
		}

		if hasArrow {
			parts := strings.Split(trimmed, "->")
			if len(parts) != 2 {
				return nil, fmt.Errorf("y2024 day24: invalid gate %q on line %d", trimmed, lineNum)
			}

			lhs := strings.Fields(parts[0])
			rhs := strings.Fields(parts[1])
			if len(lhs) != 3 || len(rhs) != 1 {
				return nil, fmt.Errorf("y2024 day24: invalid gate %q on line %d", trimmed, lineNum)
			}

			in1, op, in2 := lhs[0], lhs[1], lhs[2]
			out := rhs[0]
			switch op {
			case "AND", "OR", "XOR":
			default:
				return nil, fmt.Errorf("y2024 day24: unknown gate operator %q on line %d", op, lineNum)
			}

			if err := checkDuplicateWire(out, lineNum); err != nil {
				return nil, err
			}

			gateOutputs[out] = struct{}{}
			gates = append(gates, day24Gate{
				in1: in1,
				op:  op,
				in2: in2,
				out: out,
			})
			continue
		}

		if hasColon {
			parts := strings.Split(trimmed, ":")
			if len(parts) != 2 {
				return nil, fmt.Errorf("y2024 day24: invalid initial wire %q on line %d", trimmed, lineNum)
			}

			nameFields := strings.Fields(parts[0])
			if len(nameFields) != 1 {
				return nil, fmt.Errorf("y2024 day24: invalid initial wire name %q on line %d", trimmed, lineNum)
			}
			name := nameFields[0]

			valStr := strings.TrimSpace(parts[1])
			var val uint8
			switch valStr {
			case "0":
				val = 0
			case "1":
				val = 1
			default:
				return nil, fmt.Errorf("y2024 day24: invalid initial value %q on line %d", valStr, lineNum)
			}

			if err := checkDuplicateWire(name, lineNum); err != nil {
				return nil, err
			}

			initial[name] = val
			continue
		}

		return nil, fmt.Errorf("y2024 day24: unrecognized line %d: %q", lineNum, trimmed)
	}

	if nonEmptyLines == 0 {
		return nil, fmt.Errorf("y2024 day24: empty input")
	}

	return &day24Circuit{
		initial: initial,
		gates:   gates,
	}, nil
}

func evalDay24Gate(op string, v1, v2 uint8) uint8 {
	switch op {
	case "AND":
		return v1 & v2
	case "OR":
		return v1 | v2
	case "XOR":
		return v1 ^ v2
	default:
		return 0
	}
}

func simulateDay24(ctx context.Context, input string) (map[string]uint8, error) {
	c, err := parseDay24Circuit(ctx, input)
	if err != nil {
		return nil, err
	}

	values := make(map[string]uint8, len(c.initial)+len(c.gates))
	ready := make([]string, 0, len(c.initial)+len(c.gates))
	for wire, val := range c.initial {
		values[wire] = val
		ready = append(ready, wire)
	}
	slices.Sort(ready)

	consumers := make(map[string][]int, len(c.gates)*2)
	for idx, g := range c.gates {
		consumers[g.in1] = append(consumers[g.in1], idx)
		if g.in2 != g.in1 {
			consumers[g.in2] = append(consumers[g.in2], idx)
		}
	}

	evaluated := make([]bool, len(c.gates))
	evaluatedCount := 0

	for head := 0; head < len(ready); head++ {
		if head&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		wire := ready[head]
		for _, idx := range consumers[wire] {
			if evaluated[idx] {
				continue
			}

			g := c.gates[idx]
			v1, ok1 := values[g.in1]
			if !ok1 {
				continue
			}
			v2, ok2 := values[g.in2]
			if !ok2 {
				continue
			}

			outVal := evalDay24Gate(g.op, v1, v2)
			evaluated[idx] = true
			evaluatedCount++
			values[g.out] = outVal
			ready = append(ready, g.out)
		}
	}

	if evaluatedCount != len(c.gates) {
		return nil, fmt.Errorf("y2024 day24: %d unresolved gates (cycle or missing input wire)", len(c.gates)-evaluatedCount)
	}

	return values, nil
}

func parseDay24ZBitIndex(name string) (int, error) {
	suffix := name[1:]
	if suffix == "" {
		return 0, fmt.Errorf("y2024 day24: invalid z output wire %q", name)
	}
	for i := 0; i < len(suffix); i++ {
		if suffix[i] < '0' || suffix[i] > '9' {
			return 0, fmt.Errorf("y2024 day24: invalid z output wire %q", name)
		}
	}
	bitIdx, err := strconv.Atoi(suffix)
	if err != nil {
		return 0, fmt.Errorf("y2024 day24: invalid z output wire %q: %w", name, err)
	}
	return bitIdx, nil
}

func solveDay24Part1(ctx context.Context, input string) (string, error) {
	values, err := simulateDay24(ctx, input)
	if err != nil {
		return "", err
	}

	result := new(big.Int)
	seenBits := make(map[int]string)
	zCount := 0

	i := 0
	for wire, val := range values {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		i++

		if !strings.HasPrefix(wire, "z") {
			continue
		}
		bitIdx, err := parseDay24ZBitIndex(wire)
		if err != nil {
			return "", err
		}
		if prev, exists := seenBits[bitIdx]; exists {
			return "", fmt.Errorf("y2024 day24: duplicate z bit index %d (%q and %q)", bitIdx, prev, wire)
		}
		seenBits[bitIdx] = wire
		zCount++

		if val == 1 {
			result.SetBit(result, bitIdx, 1)
		}
	}

	if zCount == 0 {
		return "", fmt.Errorf("y2024 day24: no z output wires found")
	}

	return result.String(), nil
}
