package y2016

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 15, 1, solveDay15Part1)
	registry.Register(2016, 15, 2, solveDay15Part2)
}

var day15LineRe = regexp.MustCompile(`^Disc #(\d+) has (\d+) positions; at time=(\d+), it is at position (\d+)\.$`)

type day15Disc struct {
	id        int64
	positions int64
	time0     int64
	startPos  int64
}

func parseDay15Discs(input string) ([]day15Disc, error) {
	lines := strings.Split(input, "\n")
	discs := make([]day15Disc, 0, len(lines))
	seenIDs := make(map[int64]struct{}, len(lines))

	for idx, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		matches := day15LineRe.FindStringSubmatch(line)
		if matches == nil {
			return nil, fmt.Errorf("y2016 day15: malformed line %d: %q", idx+1, line)
		}

		id, err := strconv.ParseInt(matches[1], 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("y2016 day15: invalid disc id on line %d", idx+1)
		}
		if _, dup := seenIDs[id]; dup {
			return nil, fmt.Errorf("y2016 day15: duplicate disc id %d", id)
		}
		seenIDs[id] = struct{}{}

		positions, err := strconv.ParseInt(matches[2], 10, 64)
		if err != nil || positions <= 0 {
			return nil, fmt.Errorf("y2016 day15: invalid positions on line %d", idx+1)
		}

		time0, err := strconv.ParseInt(matches[3], 10, 64)
		if err != nil || time0 < 0 {
			return nil, fmt.Errorf("y2016 day15: invalid time on line %d", idx+1)
		}

		startPos, err := strconv.ParseInt(matches[4], 10, 64)
		if err != nil || startPos < 0 || startPos >= positions {
			return nil, fmt.Errorf("y2016 day15: invalid starting position on line %d", idx+1)
		}

		discs = append(discs, day15Disc{
			id:        id,
			positions: positions,
			time0:     time0,
			startPos:  startPos,
		})
	}

	if len(discs) == 0 {
		return nil, errors.New("y2016 day15: empty input")
	}

	return discs, nil
}

func day15FirstAlignmentTime(ctx context.Context, discs []day15Disc) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rem := big.NewInt(0)
	mod := big.NewInt(1)

	var (
		g, x, y big.Int
		diff    big.Int
		q, r    big.Int
		m2g     big.Int
		k       big.Int
		step    big.Int
	)

	for _, d := range discs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		m2 := big.NewInt(d.positions)
		r2 := big.NewInt(d.time0)
		r2.Sub(r2, big.NewInt(d.startPos))
		r2.Sub(r2, big.NewInt(d.id))
		r2.Mod(r2, m2)

		g.GCD(&x, &y, mod, m2)
		diff.Sub(r2, rem)
		q.QuoRem(&diff, &g, &r)
		if r.Sign() != 0 {
			return nil, errors.New("y2016 day15: no alignment solution exists")
		}

		m2g.Quo(m2, &g)
		k.Mul(&q, &x)
		k.Mod(&k, &m2g)

		step.Mul(mod, &k)
		rem.Add(rem, &step)
		mod.Mul(mod, &m2g)
		rem.Mod(rem, mod)
	}

	return rem, nil
}

func solveDay15Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	discs, err := parseDay15Discs(input)
	if err != nil {
		return "", err
	}

	t, err := day15FirstAlignmentTime(ctx, discs)
	if err != nil {
		return "", err
	}

	return t.String(), nil
}

func solveDay15Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	discs, err := parseDay15Discs(input)
	if err != nil {
		return "", err
	}

	maxID := discs[0].id
	for _, d := range discs[1:] {
		if d.id > maxID {
			maxID = d.id
		}
	}
	if maxID == math.MaxInt64 {
		return "", errors.New("y2016 day15: disc id overflow")
	}

	discs = append(discs, day15Disc{
		id:        maxID + 1,
		positions: 11,
		time0:     0,
		startPos:  0,
	})

	t, err := day15FirstAlignmentTime(ctx, discs)
	if err != nil {
		return "", err
	}

	return t.String(), nil
}
