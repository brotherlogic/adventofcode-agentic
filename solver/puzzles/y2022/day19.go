package y2022

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 19, 1, solveDay19Part1)
}

type day19Blueprint struct {
	id          int
	oreCost     int
	clayCost    int
	obsOreCost  int
	obsClayCost int
	geoOreCost  int
	geoObsCost  int
	maxOreCost  int
}

var day19BlueprintRe = regexp.MustCompile(
	`Blueprint\s+(\d+):\s+` +
		`Each ore robot costs\s+(\d+)\s+ore\.\s+` +
		`Each clay robot costs\s+(\d+)\s+ore\.\s+` +
		`Each obsidian robot costs\s+(\d+)\s+ore and\s+(\d+)\s+clay\.\s+` +
		`Each geode robot costs\s+(\d+)\s+ore and\s+(\d+)\s+obsidian\.`,
)

func parseDay19Int(raw string, field string, idx int) (int, error) {
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("y2022 day19: blueprint %d: invalid %s %q: %w", idx, field, raw, err)
	}
	if v < 1 {
		return 0, fmt.Errorf("y2022 day19: blueprint %d: %s must be positive, got %d", idx, field, v)
	}
	return v, nil
}

func parseDay19Blueprints(ctx context.Context, input string) ([]day19Blueprint, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	matches := day19BlueprintRe.FindAllStringSubmatchIndex(input, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("y2022 day19: no valid blueprints found")
	}

	blueprints := make([]day19Blueprint, 0, len(matches))
	pos := 0
	for i, m := range matches {
		if i&63 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		if strings.TrimSpace(input[pos:m[0]]) != "" {
			return nil, fmt.Errorf("y2022 day19: unexpected text before blueprint %d", i+1)
		}
		pos = m[1]

		id, err := parseDay19Int(input[m[2]:m[3]], "id", i+1)
		if err != nil {
			return nil, err
		}
		oreCost, err := parseDay19Int(input[m[4]:m[5]], "ore robot cost", i+1)
		if err != nil {
			return nil, err
		}
		clayCost, err := parseDay19Int(input[m[6]:m[7]], "clay robot cost", i+1)
		if err != nil {
			return nil, err
		}
		obsOreCost, err := parseDay19Int(input[m[8]:m[9]], "obsidian robot ore cost", i+1)
		if err != nil {
			return nil, err
		}
		obsClayCost, err := parseDay19Int(input[m[10]:m[11]], "obsidian robot clay cost", i+1)
		if err != nil {
			return nil, err
		}
		geoOreCost, err := parseDay19Int(input[m[12]:m[13]], "geode robot ore cost", i+1)
		if err != nil {
			return nil, err
		}
		geoObsCost, err := parseDay19Int(input[m[14]:m[15]], "geode robot obsidian cost", i+1)
		if err != nil {
			return nil, err
		}

		blueprints = append(blueprints, day19Blueprint{
			id:          id,
			oreCost:     oreCost,
			clayCost:    clayCost,
			obsOreCost:  obsOreCost,
			obsClayCost: obsClayCost,
			geoOreCost:  geoOreCost,
			geoObsCost:  geoObsCost,
			maxOreCost:  max(oreCost, clayCost, obsOreCost, geoOreCost),
		})
	}

	if strings.TrimSpace(input[pos:]) != "" {
		return nil, fmt.Errorf("y2022 day19: unexpected trailing text")
	}

	return blueprints, nil
}

func day19WaitTime(have, cost, rate int) int {
	if have >= cost {
		return 0
	}
	return (cost - have + rate - 1) / rate
}

func day19MaxGeodes(ctx context.Context, bp day19Blueprint, minutes int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	best := 0
	nodes := 0
	var cancelErr error

	var dfs func(t, ore, clay, obs, oreR, clayR, obsR, geodes int)
	dfs = func(t, ore, clay, obs, oreR, clayR, obsR, geodes int) {
		if cancelErr != nil {
			return
		}
		nodes++
		if nodes&4095 == 0 {
			if err := ctx.Err(); err != nil {
				cancelErr = err
				return
			}
		}

		if geodes > best {
			best = geodes
		}
		if t <= 1 {
			return
		}

		// Upper bound assuming at most one new geode robot per minute.
		var upper int
		if ore >= bp.geoOreCost && obs >= bp.geoObsCost {
			upper = t * (t - 1) / 2
		} else {
			upper = (t - 1) * (t - 2) / 2
		}
		if geodes+upper <= best {
			return
		}

		// Build a geode robot.
		if obsR > 0 {
			wait := max(day19WaitTime(ore, bp.geoOreCost, oreR), day19WaitTime(obs, bp.geoObsCost, obsR))
			dt := wait + 1
			if tNext := t - dt; tNext >= 1 {
				dfs(
					tNext,
					ore+oreR*dt-bp.geoOreCost,
					clay+clayR*dt,
					obs+obsR*dt-bp.geoObsCost,
					oreR,
					clayR,
					obsR,
					geodes+tNext,
				)
				if cancelErr != nil {
					return
				}
			}
		}

		// Build an obsidian robot.
		if clayR > 0 && obsR < bp.geoObsCost && obs+obsR*(t-2) < bp.geoObsCost*(t-1) {
			wait := max(day19WaitTime(ore, bp.obsOreCost, oreR), day19WaitTime(clay, bp.obsClayCost, clayR))
			dt := wait + 1
			if tNext := t - dt; tNext >= 3 {
				dfs(
					tNext,
					ore+oreR*dt-bp.obsOreCost,
					clay+clayR*dt-bp.obsClayCost,
					obs+obsR*dt,
					oreR,
					clayR,
					obsR+1,
					geodes,
				)
				if cancelErr != nil {
					return
				}
			}
		}

		// Build a clay robot.
		if clayR < bp.obsClayCost {
			wait := day19WaitTime(ore, bp.clayCost, oreR)
			dt := wait + 1
			if tNext := t - dt; tNext >= 5 {
				dfs(
					tNext,
					ore+oreR*dt-bp.clayCost,
					clay+clayR*dt,
					obs+obsR*dt,
					oreR,
					clayR+1,
					obsR,
					geodes,
				)
				if cancelErr != nil {
					return
				}
			}
		}

		// Build an ore robot.
		if oreR < bp.maxOreCost {
			wait := day19WaitTime(ore, bp.oreCost, oreR)
			dt := wait + 1
			if tNext := t - dt; tNext >= 3 {
				dfs(
					tNext,
					ore+oreR*dt-bp.oreCost,
					clay+clayR*dt,
					obs+obsR*dt,
					oreR+1,
					clayR,
					obsR,
					geodes,
				)
			}
		}
	}

	dfs(minutes, 0, 0, 0, 1, 0, 0, 0)
	if cancelErr != nil {
		return 0, cancelErr
	}
	return best, nil
}

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	blueprints, err := parseDay19Blueprints(ctx, input)
	if err != nil {
		return "", err
	}

	totalQuality := 0
	for _, bp := range blueprints {
		maxGeodes, err := day19MaxGeodes(ctx, bp, 24)
		if err != nil {
			return "", err
		}
		totalQuality += bp.id * maxGeodes
	}

	return strconv.Itoa(totalQuality), nil
}
