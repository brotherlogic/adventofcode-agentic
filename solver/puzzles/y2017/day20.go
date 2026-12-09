package y2017

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 20, 1, solveDay20Part1)
	registry.Register(2017, 20, 2, solveDay20Part2)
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

const (
	day20SmallCoordLimit = int64(100_000_000)
	day20SmallTickLimit  = int64(100_000)
)

type day20Time struct {
	small int64
	big   *big.Int
}

func day20TimeFromBig(v *big.Int) day20Time {
	if v.IsInt64() {
		return day20Time{small: v.Int64()}
	}
	return day20Time{big: new(big.Int).Set(v)}
}

func (t day20Time) cmp(other day20Time) int {
	if t.big == nil && other.big == nil {
		if t.small < other.small {
			return -1
		}
		if t.small > other.small {
			return 1
		}
		return 0
	}
	a := t.big
	if a == nil {
		a = big.NewInt(t.small)
	}
	b := other.big
	if b == nil {
		b = big.NewInt(other.small)
	}
	return a.Cmp(b)
}

type day20Collision struct {
	t day20Time
	i int
	j int
}

func solveDay20Part2(ctx context.Context, input string) (string, error) {
	particles, err := parseDay20Particles(ctx, input)
	if err != nil {
		return "", err
	}

	smallCoords := make([]bool, len(particles))
	for i, p := range particles {
		smallCoords[i] = p.isSmallCoord()
	}

	var collisions []day20Collision
	checks := 0
	for i := 0; i < len(particles); i++ {
		for j := i + 1; j < len(particles); j++ {
			if checks&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			checks++

			var (
				t  day20Time
				ok bool
			)
			if smallCoords[i] && smallCoords[j] {
				t, ok = day20FirstCollisionSmall(particles[i], particles[j])
			} else {
				t, ok = day20FirstCollisionBig(particles[i], particles[j])
			}
			if ok {
				collisions = append(collisions, day20Collision{t: t, i: i, j: j})
			}
		}
	}

	slices.SortFunc(collisions, func(a, b day20Collision) int {
		return a.t.cmp(b.t)
	})

	destroyed := make([]bool, len(particles))
	toDestroy := make([]int, 0)
	for idx := 0; idx < len(collisions); {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		curTime := collisions[idx].t
		toDestroy = toDestroy[:0]
		for idx < len(collisions) && collisions[idx].t.cmp(curTime) == 0 {
			c := collisions[idx]
			if !destroyed[c.i] && !destroyed[c.j] {
				toDestroy = append(toDestroy, c.i, c.j)
			}
			idx++
		}
		for _, pIdx := range toDestroy {
			destroyed[pIdx] = true
		}
	}

	survivors := 0
	for _, dead := range destroyed {
		if !dead {
			survivors++
		}
	}
	return strconv.Itoa(survivors), nil
}

func (p day20Particle) isSmallCoord() bool {
	coords := [9]int64{
		p.p.x, p.p.y, p.p.z,
		p.v.x, p.v.y, p.v.z,
		p.a.x, p.a.y, p.a.z,
	}
	for _, c := range coords {
		if c < -day20SmallCoordLimit || c > day20SmallCoordLimit {
			return false
		}
	}
	return true
}

func day20FirstCollisionSmall(p1, p2 day20Particle) (day20Time, bool) {
	if p1.p == p2.p {
		return day20Time{small: 0}, true
	}

	coeffs := [3][3]int64{
		day20AxisCoeffsSmall(p1.p.x, p1.v.x, p1.a.x, p2.p.x, p2.v.x, p2.a.x),
		day20AxisCoeffsSmall(p1.p.y, p1.v.y, p1.a.y, p2.p.y, p2.v.y, p2.a.y),
		day20AxisCoeffsSmall(p1.p.z, p1.v.z, p1.a.z, p2.p.z, p2.v.z, p2.a.z),
	}

	linearAxis := -1
	quadAxis := -1
	for axis, c := range coeffs {
		a, b, c0 := c[0], c[1], c[2]
		if a == 0 {
			if b == 0 {
				if c0 != 0 {
					return day20Time{}, false
				}
				continue
			}
			if linearAxis == -1 {
				linearAxis = axis
			}
		} else if quadAxis == -1 {
			quadAxis = axis
		}
	}

	if linearAxis != -1 {
		c := coeffs[linearAxis]
		b, c0 := c[1], c[2]
		if (-c0)%b != 0 {
			return day20Time{}, false
		}
		t := (-c0) / b
		if t < 0 || !day20MatchesAllAxesSmall(coeffs, t) {
			return day20Time{}, false
		}
		return day20Time{small: t}, true
	}

	c := coeffs[quadAxis]
	a, b, c0 := c[0], c[1], c[2]
	disc := b*b - 4*a*c0
	if disc < 0 {
		return day20Time{}, false
	}
	s, ok := day20ExactSqrt64(disc)
	if !ok {
		return day20Time{}, false
	}

	denom := 2 * a
	var roots [2]int64
	nRoots := 0
	for _, num := range [2]int64{-b - s, -b + s} {
		if num%denom != 0 {
			continue
		}
		t := num / denom
		if t < 0 {
			continue
		}
		if nRoots == 1 && roots[0] == t {
			continue
		}
		roots[nRoots] = t
		nRoots++
	}
	if nRoots == 2 && roots[1] < roots[0] {
		roots[0], roots[1] = roots[1], roots[0]
	}

	for i := 0; i < nRoots; i++ {
		if day20MatchesAllAxesSmall(coeffs, roots[i]) {
			return day20Time{small: roots[i]}, true
		}
	}
	return day20Time{}, false
}

func day20AxisCoeffsSmall(p1, v1, a1, p2, v2, a2 int64) [3]int64 {
	da := a1 - a2
	dv := v1 - v2
	dp := p1 - p2
	return [3]int64{da, 2*dv + da, 2 * dp}
}

func day20MatchesAllAxesSmall(coeffs [3][3]int64, t int64) bool {
	if t <= day20SmallTickLimit {
		for _, c := range coeffs {
			if c[0]*t*t+c[1]*t+c[2] != 0 {
				return false
			}
		}
		return true
	}

	tBig := big.NewInt(t)
	var acc, term big.Int
	for _, c := range coeffs {
		acc.SetInt64(c[0])
		acc.Mul(&acc, tBig)
		term.SetInt64(c[1])
		acc.Add(&acc, &term)
		acc.Mul(&acc, tBig)
		term.SetInt64(c[2])
		acc.Add(&acc, &term)
		if acc.Sign() != 0 {
			return false
		}
	}
	return true
}

func day20ExactSqrt64(n int64) (int64, bool) {
	if n < 0 {
		return 0, false
	}
	un := uint64(n)
	r := uint64(math.Sqrt(float64(un)))
	for r > 0 && r*r > un {
		r--
	}
	for (r+1)*(r+1) <= un {
		r++
	}
	return int64(r), r*r == un
}

func day20FirstCollisionBig(p1, p2 day20Particle) (day20Time, bool) {
	if p1.p == p2.p {
		return day20Time{small: 0}, true
	}

	coeffs := [3][3]*big.Int{
		day20AxisCoeffsBig(p1.p.x, p1.v.x, p1.a.x, p2.p.x, p2.v.x, p2.a.x),
		day20AxisCoeffsBig(p1.p.y, p1.v.y, p1.a.y, p2.p.y, p2.v.y, p2.a.y),
		day20AxisCoeffsBig(p1.p.z, p1.v.z, p1.a.z, p2.p.z, p2.v.z, p2.a.z),
	}

	linearAxis := -1
	quadAxis := -1
	for axis, c := range coeffs {
		a, b, c0 := c[0], c[1], c[2]
		if a.Sign() == 0 {
			if b.Sign() == 0 {
				if c0.Sign() != 0 {
					return day20Time{}, false
				}
				continue
			}
			if linearAxis == -1 {
				linearAxis = axis
			}
		} else if quadAxis == -1 {
			quadAxis = axis
		}
	}

	if linearAxis != -1 {
		c := coeffs[linearAxis]
		negC := new(big.Int).Neg(c[2])
		q, rem := new(big.Int).QuoRem(negC, c[1], new(big.Int))
		if rem.Sign() != 0 || q.Sign() < 0 || !day20MatchesAllAxesBig(coeffs, q) {
			return day20Time{}, false
		}
		return day20TimeFromBig(q), true
	}

	c := coeffs[quadAxis]
	a, b, c0 := c[0], c[1], c[2]
	disc := new(big.Int).Mul(b, b)
	fourAC := new(big.Int).Mul(a, c0)
	fourAC.Lsh(fourAC, 2)
	disc.Sub(disc, fourAC)
	if disc.Sign() < 0 {
		return day20Time{}, false
	}

	s := new(big.Int).Sqrt(disc)
	if new(big.Int).Mul(s, s).Cmp(disc) != 0 {
		return day20Time{}, false
	}

	negB := new(big.Int).Neg(b)
	denom := new(big.Int).Lsh(a, 1)
	nums := [2]*big.Int{
		new(big.Int).Sub(negB, s),
		new(big.Int).Add(negB, s),
	}

	var roots []*big.Int
	for _, num := range nums {
		q, rem := new(big.Int).QuoRem(num, denom, new(big.Int))
		if rem.Sign() != 0 || q.Sign() < 0 {
			continue
		}
		if len(roots) == 1 && roots[0].Cmp(q) == 0 {
			continue
		}
		roots = append(roots, q)
	}
	if len(roots) == 2 && roots[1].Cmp(roots[0]) < 0 {
		roots[0], roots[1] = roots[1], roots[0]
	}

	for _, r := range roots {
		if day20MatchesAllAxesBig(coeffs, r) {
			return day20TimeFromBig(r), true
		}
	}
	return day20Time{}, false
}

func day20AxisCoeffsBig(p1, v1, a1, p2, v2, a2 int64) [3]*big.Int {
	da := new(big.Int).Sub(big.NewInt(a1), big.NewInt(a2))
	dv := new(big.Int).Sub(big.NewInt(v1), big.NewInt(v2))
	dp := new(big.Int).Sub(big.NewInt(p1), big.NewInt(p2))

	b := new(big.Int).Lsh(dv, 1)
	b.Add(b, da)
	c := new(big.Int).Lsh(dp, 1)
	return [3]*big.Int{da, b, c}
}

func day20MatchesAllAxesBig(coeffs [3][3]*big.Int, t *big.Int) bool {
	var acc big.Int
	for _, c := range coeffs {
		acc.Mul(c[0], t)
		acc.Add(&acc, c[1])
		acc.Mul(&acc, t)
		acc.Add(&acc, c[2])
		if acc.Sign() != 0 {
			return false
		}
	}
	return true
}
