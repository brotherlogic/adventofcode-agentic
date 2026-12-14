package y2023

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day24Part1MinCoord int64 = 200000000000000
	day24Part1MaxCoord int64 = 400000000000000
)

func init() {
	registry.Register(2023, 24, 1, solveDay24Part1)
	registry.Register(2023, 24, 2, solveDay24Part2)
}

type day24Hailstone struct {
	px, py, pz int64
	vx, vy, vz int64
}

type day24Rock struct {
	px, py, pz *big.Int
	vx, vy, vz *big.Int
}

// solveDay24Part1 parses hailstone trajectories and counts unordered pairs
// whose forward-in-time XY paths intersect inside the Part 1 test area.
func solveDay24Part1(ctx context.Context, input string) (string, error) {
	stones, err := parseDay24Input(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := countDay24Intersections(ctx, stones, day24Part1MinCoord, day24Part1MaxCoord)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

// solveDay24Part2 parses hailstone trajectories, finds the unique integer rock
// position and velocity that collides with every hailstone at time t >= 0,
// and returns the sum of the initial rock coordinates (px + py + pz).
func solveDay24Part2(ctx context.Context, input string) (string, error) {
	stones, err := parseDay24Input(ctx, input)
	if err != nil {
		return "", err
	}

	rock, err := findDay24Rock(ctx, stones)
	if err != nil {
		return "", err
	}

	sum := new(big.Int).Add(rock.px, rock.py)
	sum.Add(sum, rock.pz)
	return sum.String(), nil
}

func parseDay24Input(ctx context.Context, input string) ([]day24Hailstone, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	stones := make([]day24Hailstone, 0, len(rawLines))
	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		parts := strings.Split(line, "@")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2023 day24: line %d: expected 'pos @ vel'", i+1)
		}

		pos, err := parseDay24Vec3(parts[0], i+1, "position")
		if err != nil {
			return nil, err
		}
		vel, err := parseDay24Vec3(parts[1], i+1, "velocity")
		if err != nil {
			return nil, err
		}

		stones = append(stones, day24Hailstone{
			px: pos[0],
			py: pos[1],
			pz: pos[2],
			vx: vel[0],
			vy: vel[1],
			vz: vel[2],
		})
	}

	if len(stones) == 0 {
		return nil, fmt.Errorf("y2023 day24: empty input")
	}

	return stones, nil
}

func parseDay24Vec3(raw string, lineNum int, label string) ([3]int64, error) {
	fields := strings.Split(raw, ",")
	if len(fields) != 3 {
		return [3]int64{}, fmt.Errorf("y2023 day24: line %d: expected 3 %s components, got %d", lineNum, label, len(fields))
	}

	var vec [3]int64
	for idx, f := range fields {
		v, err := strconv.ParseInt(strings.TrimSpace(f), 10, 64)
		if err != nil {
			return [3]int64{}, fmt.Errorf("y2023 day24: line %d: invalid %s component %q: %w", lineNum, label, strings.TrimSpace(f), err)
		}
		vec[idx] = v
	}
	return vec, nil
}

func countDay24Intersections(ctx context.Context, stones []day24Hailstone, minCoord, maxCoord int64) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if minCoord > maxCoord {
		return 0, fmt.Errorf("y2023 day24: invalid bounds [%d, %d]", minCoord, maxCoord)
	}

	// Reuse big.Int scratch values across pairs to avoid allocations and preserve exact rational bounds.
	var (
		vx1, vy1, vx2, vy2 big.Int
		dx, dy             big.Int
		det, n1, n2        big.Int
		prod1, prod2       big.Int
		coord, diff        big.Int
		low, high          big.Int
	)

	count := 0
	for i := 0; i < len(stones); i++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		a := stones[i]
		vx1.SetInt64(a.vx)
		vy1.SetInt64(a.vy)

		for j := i + 1; j < len(stones); j++ {
			b := stones[j]
			vx2.SetInt64(b.vx)
			vy2.SetInt64(b.vy)

			// det = vx1*vy2 - vy1*vx2
			prod1.Mul(&vx1, &vy2)
			prod2.Mul(&vy1, &vx2)
			det.Sub(&prod1, &prod2)
			detSign := det.Sign()
			if detSign == 0 {
				continue
			}

			dx.SetInt64(b.px)
			diff.SetInt64(a.px)
			dx.Sub(&dx, &diff)

			dy.SetInt64(b.py)
			diff.SetInt64(a.py)
			dy.Sub(&dy, &diff)

			// n1 = dx*vy2 - dy*vx2 (t1 = n1 / det)
			prod1.Mul(&dx, &vy2)
			prod2.Mul(&dy, &vx2)
			n1.Sub(&prod1, &prod2)
			if n1.Sign()*detSign < 0 {
				continue
			}

			// n2 = dx*vy1 - dy*vx1 (t2 = n2 / det)
			prod1.Mul(&dx, &vy1)
			prod2.Mul(&dy, &vx1)
			n2.Sub(&prod1, &prod2)
			if n2.Sign()*detSign < 0 {
				continue
			}

			if detSign < 0 {
				det.Neg(&det)
				n1.Neg(&n1)
			}

			// Check (minCoord - a.px)*det <= a.vx*n1 <= (maxCoord - a.px)*det
			if !inDay24ScaledBounds(a.px, &vx1, &n1, &det, minCoord, maxCoord, &coord, &diff, &low, &high, &prod1) {
				continue
			}

			// Check (minCoord - a.py)*det <= a.vy*n1 <= (maxCoord - a.py)*det
			if !inDay24ScaledBounds(a.py, &vy1, &n1, &det, minCoord, maxCoord, &coord, &diff, &low, &high, &prod1) {
				continue
			}

			count++
		}
	}

	return count, nil
}

func inDay24ScaledBounds(
	origin int64,
	vel, num, det *big.Int,
	minCoord, maxCoord int64,
	coord, diff, low, high, scaled *big.Int,
) bool {
	scaled.Mul(vel, num)

	coord.SetInt64(minCoord)
	diff.SetInt64(origin)
	coord.Sub(coord, diff)
	low.Mul(coord, det)
	if scaled.Cmp(low) < 0 {
		return false
	}

	coord.SetInt64(maxCoord)
	coord.Sub(coord, diff)
	high.Mul(coord, det)
	return scaled.Cmp(high) <= 0
}

// findDay24Rock solves the linearized 3D collision equations over exact rationals
// and verifies that the resulting integer rock collides with every hailstone at t >= 0.
func findDay24Rock(ctx context.Context, stones []day24Hailstone) (day24Rock, error) {
	if err := ctx.Err(); err != nil {
		return day24Rock{}, err
	}
	if len(stones) < 3 {
		return day24Rock{}, fmt.Errorf("y2023 day24 part 2: need at least 3 hailstones, got %d", len(stones))
	}

	s0 := stones[0]
	c0 := day24CrossBig(s0)

	var basis [6][7]*big.Rat
	var hasPivot [6]bool
	rank := 0

	for i := 1; i < len(stones) && rank < 6; i++ {
		if err := ctx.Err(); err != nil {
			return day24Rock{}, err
		}

		si := stones[i]
		rows := buildDay24PairRows(s0, c0, si)
		for r := 0; r < len(rows) && rank < 6; r++ {
			row := rows[r]
			pivoted := false
			for c := 0; c < 6; c++ {
				if row[c].Sign() == 0 {
					continue
				}
				if hasPivot[c] {
					factor := new(big.Rat).Set(row[c])
					for j := c; j < 7; j++ {
						term := new(big.Rat).Mul(factor, basis[c][j])
						row[j].Sub(row[j], term)
					}
					continue
				}

				inv := new(big.Rat).Inv(row[c])
				for j := c; j < 7; j++ {
					row[j].Mul(row[j], inv)
				}
				basis[c] = row
				hasPivot[c] = true
				rank++
				pivoted = true
				break
			}
			if !pivoted && row[6].Sign() != 0 {
				return day24Rock{}, fmt.Errorf("y2023 day24 part 2: inconsistent hailstone system at index %d", i)
			}
		}
	}

	if rank < 6 {
		return day24Rock{}, fmt.Errorf("y2023 day24 part 2: underdetermined hailstone system (rank %d < 6)", rank)
	}

	var sol [6]*big.Rat
	for c := 5; c >= 0; c-- {
		val := new(big.Rat).Set(basis[c][6])
		for j := c + 1; j < 6; j++ {
			if basis[c][j].Sign() == 0 {
				continue
			}
			term := new(big.Rat).Mul(basis[c][j], sol[j])
			val.Sub(val, term)
		}
		sol[c] = val
	}

	for k, v := range sol {
		if !v.IsInt() {
			return day24Rock{}, fmt.Errorf("y2023 day24 part 2: non-integer rock trajectory component %d (%s)", k, v.RatString())
		}
	}

	rock := day24Rock{
		px: new(big.Int).Set(sol[0].Num()),
		py: new(big.Int).Set(sol[1].Num()),
		pz: new(big.Int).Set(sol[2].Num()),
		vx: new(big.Int).Set(sol[3].Num()),
		vy: new(big.Int).Set(sol[4].Num()),
		vz: new(big.Int).Set(sol[5].Num()),
	}

	if err := verifyDay24RockCollisions(ctx, rock, stones); err != nil {
		return day24Rock{}, err
	}

	return rock, nil
}

func day24CrossBig(s day24Hailstone) [3]*big.Int {
	px, py, pz := big.NewInt(s.px), big.NewInt(s.py), big.NewInt(s.pz)
	vx, vy, vz := big.NewInt(s.vx), big.NewInt(s.vy), big.NewInt(s.vz)

	return [3]*big.Int{
		subMulBig(py, vz, pz, vy),
		subMulBig(pz, vx, px, vz),
		subMulBig(px, vy, py, vx),
	}
}

func subMulBig(a, b, c, d *big.Int) *big.Int {
	p1 := new(big.Int).Mul(a, b)
	p2 := new(big.Int).Mul(c, d)
	return p1.Sub(p1, p2)
}

func buildDay24PairRows(s0 day24Hailstone, c0 [3]*big.Int, si day24Hailstone) [3][7]*big.Rat {
	dpx := new(big.Int).Sub(big.NewInt(s0.px), big.NewInt(si.px))
	dpy := new(big.Int).Sub(big.NewInt(s0.py), big.NewInt(si.py))
	dpz := new(big.Int).Sub(big.NewInt(s0.pz), big.NewInt(si.pz))

	dvx := new(big.Int).Sub(big.NewInt(s0.vx), big.NewInt(si.vx))
	dvy := new(big.Int).Sub(big.NewInt(s0.vy), big.NewInt(si.vy))
	dvz := new(big.Int).Sub(big.NewInt(s0.vz), big.NewInt(si.vz))

	ci := day24CrossBig(si)
	rx := new(big.Int).Sub(ci[0], c0[0])
	ry := new(big.Int).Sub(ci[1], c0[1])
	rz := new(big.Int).Sub(ci[2], c0[2])

	neg := func(v *big.Int) *big.Int {
		return new(big.Int).Neg(v)
	}
	rat := func(v *big.Int) *big.Rat {
		return new(big.Rat).SetInt(v)
	}
	zero := func() *big.Rat {
		return new(big.Rat)
	}

	return [3][7]*big.Rat{
		{zero(), rat(neg(dvz)), rat(dvy), zero(), rat(dpz), rat(neg(dpy)), rat(rx)},
		{rat(dvz), zero(), rat(neg(dvx)), rat(neg(dpz)), zero(), rat(dpx), rat(ry)},
		{rat(neg(dvy)), rat(dvx), zero(), rat(dpy), rat(neg(dpx)), zero(), rat(rz)},
	}
}

func verifyDay24RockCollisions(ctx context.Context, rock day24Rock, stones []day24Hailstone) error {
	for i, s := range stones {
		if err := ctx.Err(); err != nil {
			return err
		}

		d := [3]*big.Int{
			new(big.Int).Sub(rock.px, big.NewInt(s.px)),
			new(big.Int).Sub(rock.py, big.NewInt(s.py)),
			new(big.Int).Sub(rock.pz, big.NewInt(s.pz)),
		}
		dv := [3]*big.Int{
			new(big.Int).Sub(big.NewInt(s.vx), rock.vx),
			new(big.Int).Sub(big.NewInt(s.vy), rock.vy),
			new(big.Int).Sub(big.NewInt(s.vz), rock.vz),
		}

		anchor := -1
		for axis := 0; axis < 3; axis++ {
			if dv[axis].Sign() != 0 {
				anchor = axis
				break
			}
		}

		if anchor == -1 {
			if d[0].Sign() != 0 || d[1].Sign() != 0 || d[2].Sign() != 0 {
				return fmt.Errorf("y2023 day24 part 2: rock misses hailstone %d with matching velocity", i)
			}
			continue
		}

		t := new(big.Rat).SetFrac(d[anchor], dv[anchor])
		if t.Sign() < 0 {
			return fmt.Errorf("y2023 day24 part 2: hailstone %d collides in the past (t=%s)", i, t.RatString())
		}

		var lhs, rhs big.Int
		for axis := 0; axis < 3; axis++ {
			if dv[axis].Sign() == 0 {
				if d[axis].Sign() != 0 {
					return fmt.Errorf("y2023 day24 part 2: rock misses hailstone %d on axis %d", i, axis)
				}
				continue
			}
			lhs.Mul(d[axis], dv[anchor])
			rhs.Mul(d[anchor], dv[axis])
			if lhs.Cmp(&rhs) != 0 {
				return fmt.Errorf("y2023 day24 part 2: rock misses hailstone %d (inconsistent collision time)", i)
			}
		}
	}

	return nil
}
