package y2019

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 12, 1, solveDay12Part1)
	registry.Register(2019, 12, 2, solveDay12Part2)
}

type day12Vec3 struct {
	x, y, z int64
}

type day12Moon struct {
	pos, vel day12Vec3
}

var day12Axes = [3]string{"x", "y", "z"}

func parseDay12Coord(field, axis string) (int64, error) {
	key, val, ok := strings.Cut(field, "=")
	if !ok {
		return 0, fmt.Errorf("y2019 day12: missing '=' in coordinate %q", field)
	}
	if strings.TrimSpace(key) != axis {
		return 0, fmt.Errorf("y2019 day12: expected axis %q, got %q", axis, strings.TrimSpace(key))
	}
	n, err := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("y2019 day12: invalid integer for axis %s (%q): %w", axis, val, err)
	}
	return n, nil
}

func parseDay12Moons(input string) ([]day12Moon, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	trimmed := strings.TrimSpace(normalized)
	if trimmed == "" {
		return nil, fmt.Errorf("y2019 day12: empty input")
	}

	lines := strings.Split(trimmed, "\n")
	moons := make([]day12Moon, 0, len(lines))
	for i, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			return nil, fmt.Errorf("y2019 day12: line %d is empty", i+1)
		}
		if !strings.HasPrefix(line, "<") || !strings.HasSuffix(line, ">") {
			return nil, fmt.Errorf("y2019 day12: line %d missing angle brackets: %q", i+1, line)
		}
		inner := line[1 : len(line)-1]
		fields := strings.Split(inner, ",")
		if len(fields) != 3 {
			return nil, fmt.Errorf("y2019 day12: line %d has %d coordinates, want 3", i+1, len(fields))
		}

		var coords [3]int64
		for axisIdx, axis := range day12Axes {
			v, err := parseDay12Coord(fields[axisIdx], axis)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			coords[axisIdx] = v
		}
		moons = append(moons, day12Moon{
			pos: day12Vec3{x: coords[0], y: coords[1], z: coords[2]},
		})
	}

	if len(moons) == 0 {
		return nil, fmt.Errorf("y2019 day12: no moons parsed")
	}
	return moons, nil
}

func day12Delta(a, b int64) int64 {
	if a < b {
		return 1
	}
	if a > b {
		return -1
	}
	return 0
}

func stepDay12(moons []day12Moon) {
	for i := 0; i < len(moons); i++ {
		for j := i + 1; j < len(moons); j++ {
			dx := day12Delta(moons[i].pos.x, moons[j].pos.x)
			moons[i].vel.x += dx
			moons[j].vel.x -= dx

			dy := day12Delta(moons[i].pos.y, moons[j].pos.y)
			moons[i].vel.y += dy
			moons[j].vel.y -= dy

			dz := day12Delta(moons[i].pos.z, moons[j].pos.z)
			moons[i].vel.z += dz
			moons[j].vel.z -= dz
		}
	}

	for i := range moons {
		moons[i].pos.x += moons[i].vel.x
		moons[i].pos.y += moons[i].vel.y
		moons[i].pos.z += moons[i].vel.z
	}
}

func day12Abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func day12TotalEnergy(moons []day12Moon) int64 {
	var total int64
	for _, m := range moons {
		pot := day12Abs(m.pos.x) + day12Abs(m.pos.y) + day12Abs(m.pos.z)
		kin := day12Abs(m.vel.x) + day12Abs(m.vel.y) + day12Abs(m.vel.z)
		total += pot * kin
	}
	return total
}

func simulateDay12Energy(ctx context.Context, input string, steps int) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if steps < 0 {
		return 0, fmt.Errorf("y2019 day12: steps must be non-negative, got %d", steps)
	}
	moons, err := parseDay12Moons(input)
	if err != nil {
		return 0, err
	}
	for step := 0; step < steps; step++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		stepDay12(moons)
	}
	return day12TotalEnergy(moons), nil
}

func solveDay12Part1(ctx context.Context, input string) (string, error) {
	energy, err := simulateDay12Energy(ctx, input, 1000)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(energy, 10), nil
}

func findDay12AxisPeriod(ctx context.Context, initPos []int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	n := len(initPos)
	if n == 0 {
		return 0, fmt.Errorf("y2019 day12: empty axis positions")
	}

	pos := make([]int64, n)
	copy(pos, initPos)
	vel := make([]int64, n)

	for steps := int64(1); ; steps++ {
		if steps&0xffff == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				d := day12Delta(pos[i], pos[j])
				vel[i] += d
				vel[j] -= d
			}
		}

		matched := true
		for i := range pos {
			pos[i] += vel[i]
			if vel[i] != 0 || pos[i] != initPos[i] {
				matched = false
			}
		}
		if matched {
			return steps, nil
		}
	}
}

func day12LCM(a, b *big.Int) *big.Int {
	if a.Sign() == 0 || b.Sign() == 0 {
		return big.NewInt(0)
	}
	g := new(big.Int).GCD(nil, nil, a, b)
	return new(big.Int).Mul(new(big.Int).Quo(a, g), b)
}

func solveDay12Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	moons, err := parseDay12Moons(input)
	if err != nil {
		return "", err
	}

	xs := make([]int64, len(moons))
	ys := make([]int64, len(moons))
	zs := make([]int64, len(moons))
	for i, m := range moons {
		xs[i] = m.pos.x
		ys[i] = m.pos.y
		zs[i] = m.pos.z
	}

	px, err := findDay12AxisPeriod(ctx, xs)
	if err != nil {
		return "", err
	}
	py, err := findDay12AxisPeriod(ctx, ys)
	if err != nil {
		return "", err
	}
	pz, err := findDay12AxisPeriod(ctx, zs)
	if err != nil {
		return "", err
	}

	lcmXY := day12LCM(big.NewInt(px), big.NewInt(py))
	lcmXYZ := day12LCM(lcmXY, big.NewInt(pz))
	return lcmXYZ.String(), nil
}
