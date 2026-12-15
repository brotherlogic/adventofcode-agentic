package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day13MaxPart1Presses int64 = 100

func init() {
	registry.Register(2024, 13, 1, solveDay13Part1)
}

type day13Machine struct {
	ax, ay int64
	bx, by int64
	px, py int64
}

func parseDay13Axis(part, axisPrefix string) (int64, error) {
	valStr, ok := strings.CutPrefix(strings.TrimSpace(part), axisPrefix)
	if !ok {
		return 0, fmt.Errorf("missing prefix %q in %q", axisPrefix, part)
	}
	if valStr == "" || valStr[0] == '+' || valStr[0] == '-' {
		return 0, fmt.Errorf("invalid unsigned integer %q", valStr)
	}
	v, err := strconv.ParseInt(valStr, 10, 64)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("invalid coordinate %q: %w", valStr, err)
	}
	return v, nil
}

func parseDay13CoordLine(line, prefix, sep string) (int64, int64, error) {
	rest, ok := strings.CutPrefix(line, prefix)
	if !ok {
		return 0, 0, fmt.Errorf("expected prefix %q in line %q", prefix, line)
	}
	parts := strings.Split(strings.TrimSpace(rest), ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("expected two coordinates in line %q", line)
	}
	x, err := parseDay13Axis(parts[0], "X"+sep)
	if err != nil {
		return 0, 0, err
	}
	y, err := parseDay13Axis(parts[1], "Y"+sep)
	if err != nil {
		return 0, 0, err
	}
	return x, y, nil
}

// parseDay13Machines parses 3-line claw machine blocks (Button A, Button B, Prize).
func parseDay13Machines(ctx context.Context, input string) ([]day13Machine, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	lines := make([]string, 0, len(rawLines))
	for i, raw := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}

	if len(lines) == 0 {
		return nil, nil
	}
	if len(lines)%3 != 0 {
		return nil, fmt.Errorf("y2024 day13: expected multiple of 3 non-empty lines, got %d", len(lines))
	}

	machines := make([]day13Machine, 0, len(lines)/3)
	for i := 0; i < len(lines); i += 3 {
		if (i/3)&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		ax, ay, err := parseDay13CoordLine(lines[i], "Button A:", "+")
		if err != nil {
			return nil, fmt.Errorf("y2024 day13: machine %d button A: %w", i/3+1, err)
		}
		bx, by, err := parseDay13CoordLine(lines[i+1], "Button B:", "+")
		if err != nil {
			return nil, fmt.Errorf("y2024 day13: machine %d button B: %w", i/3+1, err)
		}
		px, py, err := parseDay13CoordLine(lines[i+2], "Prize:", "=")
		if err != nil {
			return nil, fmt.Errorf("y2024 day13: machine %d prize: %w", i/3+1, err)
		}

		machines = append(machines, day13Machine{
			ax: ax, ay: ay,
			bx: bx, by: by,
			px: px, py: py,
		})
	}

	return machines, nil
}

// solveDay13MachineBounded finds the minimum token cost (3*a + b) to win a machine
// with 0 <= a, b <= maxPresses, or returns (0, false) if unwinnable.
func solveDay13MachineBounded(m day13Machine, maxPresses int64) (int64, bool) {
	det := m.ax*m.by - m.ay*m.bx
	if det != 0 {
		numA := m.px*m.by - m.py*m.bx
		numB := m.ax*m.py - m.ay*m.px
		if numA%det != 0 || numB%det != 0 {
			return 0, false
		}
		a := numA / det
		b := numB / det
		if a < 0 || b < 0 || a > maxPresses || b > maxPresses {
			return 0, false
		}
		if a*m.ax+b*m.bx != m.px || a*m.ay+b*m.by != m.py {
			return 0, false
		}
		return 3*a + b, true
	}

	var bestCost int64
	found := false
	for a := int64(0); a <= maxPresses; a++ {
		for b := int64(0); b <= maxPresses; b++ {
			if a*m.ax+b*m.bx == m.px && a*m.ay+b*m.by == m.py {
				cost := 3*a + b
				if !found || cost < bestCost {
					bestCost = cost
					found = true
				}
			}
		}
	}
	return bestCost, found
}

// solveDay13Part1 returns the minimum total tokens to win all winnable machines
// within 100 presses per button.
func solveDay13Part1(ctx context.Context, input string) (string, error) {
	machines, err := parseDay13Machines(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for i, m := range machines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if cost, ok := solveDay13MachineBounded(m, day13MaxPart1Presses); ok {
			total += cost
		}
	}

	return strconv.FormatInt(total, 10), nil
}
