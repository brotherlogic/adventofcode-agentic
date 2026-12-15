package y2024

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day13MaxPart1Presses  int64 = 100
	day13Part2PrizeOffset int64 = 10_000_000_000_000
)

func init() {
	registry.Register(2024, 13, 1, solveDay13Part1)
	registry.Register(2024, 13, 2, solveDay13Part2)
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

func bigCross(x1, y1, x2, y2 *big.Int) *big.Int {
	p1 := new(big.Int).Mul(x1, y2)
	p2 := new(big.Int).Mul(y1, x2)
	return p1.Sub(p1, p2)
}

func bigMatchesTarget(a, b, ax, ay, bx, by, px, py *big.Int) bool {
	if a.Sign() < 0 || b.Sign() < 0 {
		return false
	}
	lhsX := new(big.Int).Mul(a, ax)
	lhsX.Add(lhsX, new(big.Int).Mul(b, bx))
	lhsY := new(big.Int).Mul(a, ay)
	lhsY.Add(lhsY, new(big.Int).Mul(b, by))
	return lhsX.Cmp(px) == 0 && lhsY.Cmp(py) == 0
}

func day13Cost(a, b *big.Int) *big.Int {
	cost := new(big.Int).Mul(big.NewInt(3), a)
	return cost.Add(cost, b)
}

func solveDay13SingleButton(cx, cy, px, py *big.Int, costPerPress int64) (*big.Int, bool) {
	num, den := px, cx
	if cx.Sign() == 0 {
		num, den = py, cy
	}
	n, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	if rem.Sign() != 0 || n.Sign() < 0 {
		return nil, false
	}
	if new(big.Int).Mul(n, cx).Cmp(px) != 0 || new(big.Int).Mul(n, cy).Cmp(py) != 0 {
		return nil, false
	}
	return new(big.Int).Mul(n, big.NewInt(costPerPress)), true
}

func solveDay13Collinear(ax, ay, bx, by, px, py *big.Int) (*big.Int, bool) {
	aZero := ax.Sign() == 0 && ay.Sign() == 0
	bZero := bx.Sign() == 0 && by.Sign() == 0
	if aZero && bZero {
		if px.Sign() == 0 && py.Sign() == 0 {
			return big.NewInt(0), true
		}
		return nil, false
	}
	if aZero {
		return solveDay13SingleButton(bx, by, px, py, 1)
	}
	if bZero {
		return solveDay13SingleButton(ax, ay, px, py, 3)
	}

	if bigCross(px, py, ax, ay).Sign() != 0 || bigCross(px, py, bx, by).Sign() != 0 {
		return nil, false
	}

	u, v, t := ax, bx, px
	if u.Sign() == 0 {
		u, v, t = ay, by, py
	}
	if u.Sign() <= 0 || v.Sign() <= 0 {
		return nil, false
	}

	x0 := new(big.Int)
	y0 := new(big.Int)
	g := new(big.Int).GCD(x0, y0, u, v)
	tPrime, rem := new(big.Int).QuoRem(t, g, new(big.Int))
	if rem.Sign() != 0 {
		return nil, false
	}

	uPrime := new(big.Int).Quo(u, g)
	vPrime := new(big.Int).Quo(v, g)
	a0 := new(big.Int).Mul(x0, tPrime)
	b0 := new(big.Int).Mul(y0, tPrime)

	// Bound k so a = a0 + k*vPrime >= 0 and b = b0 - k*uPrime >= 0.
	one := big.NewInt(1)
	numMin := new(big.Int).Neg(a0)
	numMin.Add(numMin, vPrime)
	numMin.Sub(numMin, one)
	kMin := new(big.Int).Div(numMin, vPrime)
	kMax := new(big.Int).Div(b0, uPrime)
	if kMin.Cmp(kMax) > 0 {
		return nil, false
	}

	slope := new(big.Int).Mul(big.NewInt(3), vPrime)
	slope.Sub(slope, uPrime)
	k := kMin
	if slope.Sign() < 0 {
		k = kMax
	}

	a := new(big.Int).Add(a0, new(big.Int).Mul(k, vPrime))
	b := new(big.Int).Sub(b0, new(big.Int).Mul(k, uPrime))
	if !bigMatchesTarget(a, b, ax, ay, bx, by, px, py) {
		return nil, false
	}
	return day13Cost(a, b), true
}

// solveDay13MachineUnbounded finds the minimum token cost (3*a + b) to win a machine
// with a, b >= 0 and no upper bound on button presses.
func solveDay13MachineUnbounded(ax, ay, bx, by, px, py *big.Int) (*big.Int, bool) {
	det := bigCross(ax, ay, bx, by)
	if det.Sign() == 0 {
		return solveDay13Collinear(ax, ay, bx, by, px, py)
	}

	numA := bigCross(px, py, bx, by)
	numB := bigCross(ax, ay, px, py)
	a, remA := new(big.Int).QuoRem(numA, det, new(big.Int))
	b, remB := new(big.Int).QuoRem(numB, det, new(big.Int))
	if remA.Sign() != 0 || remB.Sign() != 0 {
		return nil, false
	}
	if !bigMatchesTarget(a, b, ax, ay, bx, by, px, py) {
		return nil, false
	}
	return day13Cost(a, b), true
}

// solveDay13Part2 returns the minimum total tokens to win all winnable machines
// after adding 10000000000000 to each prize coordinate with unbounded presses.
func solveDay13Part2(ctx context.Context, input string) (string, error) {
	machines, err := parseDay13Machines(ctx, input)
	if err != nil {
		return "", err
	}

	total := new(big.Int)
	offset := big.NewInt(day13Part2PrizeOffset)
	for i, m := range machines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		ax := big.NewInt(m.ax)
		ay := big.NewInt(m.ay)
		bx := big.NewInt(m.bx)
		by := big.NewInt(m.by)
		px := new(big.Int).Add(big.NewInt(m.px), offset)
		py := new(big.Int).Add(big.NewInt(m.py), offset)

		if cost, ok := solveDay13MachineUnbounded(ax, ay, bx, by, px, py); ok {
			total.Add(total, cost)
		}
	}

	return total.String(), nil
}
