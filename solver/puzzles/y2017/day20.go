package y2017

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 20, 1, solveDay20Part1)
}

type day20Vec3 struct {
	x int64
	y int64
	z int64
}

type day20Particle struct {
	p day20Vec3
	v day20Vec3
	a day20Vec3
}

type day20LongTermKey struct {
	accel int64
	vel   int64
	pos   int64
}

var day20LineRe = regexp.MustCompile(
	`^p=<\s*([+-]?\d+)\s*,\s*([+-]?\d+)\s*,\s*([+-]?\d+)\s*>\s*,\s*v=<\s*([+-]?\d+)\s*,\s*([+-]?\d+)\s*,\s*([+-]?\d+)\s*>\s*,\s*a=<\s*([+-]?\d+)\s*,\s*([+-]?\d+)\s*,\s*([+-]?\d+)\s*>$`,
)

func solveDay20Part1(ctx context.Context, input string) (string, error) {
	particles, err := parseDay20Particles(ctx, input)
	if err != nil {
		return "", err
	}

	bestIdx := 0
	var bestKey day20LongTermKey
	for i, particle := range particles {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		key, err := particle.longTermKey()
		if err != nil {
			return "", fmt.Errorf("y2017 day20: particle %d: %w", i, err)
		}
		if i == 0 || key.less(bestKey) {
			bestKey = key
			bestIdx = i
		}
	}

	return strconv.Itoa(bestIdx), nil
}

func parseDay20Particles(ctx context.Context, input string) ([]day20Particle, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	particles := make([]day20Particle, 0, len(lines))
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

		matches := day20LineRe.FindStringSubmatch(line)
		if matches == nil {
			return nil, fmt.Errorf("y2017 day20: invalid particle on line %d: %q", idx+1, line)
		}

		var vals [9]int64
		for j := 0; j < 9; j++ {
			v, err := strconv.ParseInt(matches[j+1], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2017 day20: invalid integer on line %d: %w", idx+1, err)
			}
			vals[j] = v
		}

		particles = append(particles, day20Particle{
			p: day20Vec3{x: vals[0], y: vals[1], z: vals[2]},
			v: day20Vec3{x: vals[3], y: vals[4], z: vals[5]},
			a: day20Vec3{x: vals[6], y: vals[7], z: vals[8]},
		})
	}

	if len(particles) == 0 {
		return nil, fmt.Errorf("y2017 day20: empty input")
	}

	return particles, nil
}

func (p day20Particle) longTermKey() (day20LongTermKey, error) {
	axes := [3][3]int64{
		{p.a.x, p.v.x, p.p.x},
		{p.a.y, p.v.y, p.p.y},
		{p.a.z, p.v.z, p.p.z},
	}

	var key day20LongTermKey
	for _, axis := range axes {
		a, v, pos := axis[0], axis[1], axis[2]
		absA, err := day20Abs64(a)
		if err != nil {
			return day20LongTermKey{}, err
		}
		sign := day20AsymptoticSign(a, v, pos)
		key.accel += absA
		key.vel += sign * v
		key.pos += sign * pos
	}

	return key, nil
}

func (k day20LongTermKey) less(other day20LongTermKey) bool {
	if k.accel != other.accel {
		return k.accel < other.accel
	}
	if k.vel != other.vel {
		return k.vel < other.vel
	}
	return k.pos < other.pos
}

func day20AsymptoticSign(a, v, p int64) int64 {
	if a != 0 {
		return day20Sign64(a)
	}
	if v != 0 {
		return day20Sign64(v)
	}
	return day20Sign64(p)
}

func day20Sign64(x int64) int64 {
	if x > 0 {
		return 1
	}
	if x < 0 {
		return -1
	}
	return 0
}

func day20Abs64(x int64) (int64, error) {
	if x == math.MinInt64 {
		return 0, fmt.Errorf("integer overflow computing abs(%d)", x)
	}
	if x < 0 {
		return -x, nil
	}
	return x, nil
}
