package y2018

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 24, 1, solveDay24Part1)
	registry.Register(2018, 24, 2, solveDay24Part2)
}

type day24Army int

const (
	day24ImmuneSystem day24Army = 1
	day24Infection    day24Army = 2
)

type day24Group struct {
	army         day24Army
	id           int
	units        int64
	hp           int64
	attackDamage int64
	attackType   string
	initiative   int64
	weaknesses   map[string]struct{}
	immunities   map[string]struct{}
}

func (g *day24Group) effectivePower() int64 {
	if g.units <= 0 {
		return 0
	}
	return g.units * g.attackDamage
}

func (g *day24Group) damageTo(def *day24Group) int64 {
	if g.units <= 0 || def.units <= 0 {
		return 0
	}
	if _, immune := def.immunities[g.attackType]; immune {
		return 0
	}
	ep := g.effectivePower()
	if _, weak := def.weaknesses[g.attackType]; weak {
		return 2 * ep
	}
	return ep
}

var day24GroupRe = regexp.MustCompile(`^(\d+) units? each with (\d+) hit points? (?:\(([^)]+)\) )?with an attack that does (\d+) ([a-zA-Z]+) damage at initiative (\d+)$`)

func parseDay24Modifiers(modStr string) (weaknesses, immunities map[string]struct{}, err error) {
	weaknesses = make(map[string]struct{})
	immunities = make(map[string]struct{})
	if modStr == "" {
		return weaknesses, immunities, nil
	}

	clauses := strings.Split(modStr, ";")
	for _, rawClause := range clauses {
		clause := strings.TrimSpace(rawClause)
		var target map[string]struct{}
		var listStr string
		if rest, ok := strings.CutPrefix(clause, "weak to "); ok {
			target = weaknesses
			listStr = rest
		} else if rest, ok := strings.CutPrefix(clause, "immune to "); ok {
			target = immunities
			listStr = rest
		} else {
			return nil, nil, fmt.Errorf("unknown modifier clause %q", clause)
		}

		items := strings.Split(listStr, ",")
		added := 0
		for _, rawItem := range items {
			item := strings.TrimSpace(rawItem)
			if item == "" {
				return nil, nil, fmt.Errorf("empty attack type in modifier %q", clause)
			}
			target[item] = struct{}{}
			added++
		}
		if added == 0 {
			return nil, nil, fmt.Errorf("missing attack types in modifier %q", clause)
		}
	}

	return weaknesses, immunities, nil
}

func parseDay24GroupLine(line string, army day24Army, id, lineNum int) (day24Group, error) {
	m := day24GroupRe.FindStringSubmatch(line)
	if m == nil {
		return day24Group{}, fmt.Errorf("y2018 day24: invalid group on line %d", lineNum)
	}

	units, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil || units <= 0 {
		return day24Group{}, fmt.Errorf("y2018 day24: invalid units on line %d", lineNum)
	}
	hp, err := strconv.ParseInt(m[2], 10, 64)
	if err != nil || hp <= 0 {
		return day24Group{}, fmt.Errorf("y2018 day24: invalid hit points on line %d", lineNum)
	}
	attackDamage, err := strconv.ParseInt(m[4], 10, 64)
	if err != nil || attackDamage < 0 {
		return day24Group{}, fmt.Errorf("y2018 day24: invalid attack damage on line %d", lineNum)
	}
	initiative, err := strconv.ParseInt(m[6], 10, 64)
	if err != nil || initiative < 0 {
		return day24Group{}, fmt.Errorf("y2018 day24: invalid initiative on line %d", lineNum)
	}

	weaknesses, immunities, err := parseDay24Modifiers(m[3])
	if err != nil {
		return day24Group{}, fmt.Errorf("y2018 day24: %w on line %d", err, lineNum)
	}

	return day24Group{
		army:         army,
		id:           id,
		units:        units,
		hp:           hp,
		attackDamage: attackDamage,
		attackType:   m[5],
		initiative:   initiative,
		weaknesses:   weaknesses,
		immunities:   immunities,
	}, nil
}

func parseDay24Input(ctx context.Context, input string) ([]day24Group, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var currentArmy day24Army
	var sawImmune, sawInfection bool
	var immuneCount, infectionCount int
	groups := make([]day24Group, 0, len(lines))

	for i, raw := range lines {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		switch line {
		case "Immune System:":
			if sawImmune {
				return nil, fmt.Errorf("y2018 day24: duplicate Immune System header on line %d", i+1)
			}
			sawImmune = true
			currentArmy = day24ImmuneSystem
		case "Infection:":
			if sawInfection {
				return nil, fmt.Errorf("y2018 day24: duplicate Infection header on line %d", i+1)
			}
			sawInfection = true
			currentArmy = day24Infection
		default:
			if currentArmy == 0 {
				return nil, fmt.Errorf("y2018 day24: group defined before army header on line %d", i+1)
			}
			var id int
			if currentArmy == day24ImmuneSystem {
				immuneCount++
				id = immuneCount
			} else {
				infectionCount++
				id = infectionCount
			}
			grp, err := parseDay24GroupLine(line, currentArmy, id, i+1)
			if err != nil {
				return nil, err
			}
			groups = append(groups, grp)
		}
	}

	if !sawImmune || !sawInfection || immuneCount == 0 || infectionCount == 0 {
		return nil, fmt.Errorf("y2018 day24: both Immune System and Infection armies must have at least one group")
	}

	return groups, nil
}

func runDay24Round(groups []day24Group) int64 {
	alive := make([]int, 0, len(groups))
	for i := range groups {
		if groups[i].units > 0 {
			alive = append(alive, i)
		}
	}

	// Target selection order: decreasing effective power, tie-break decreasing initiative.
	slices.SortFunc(alive, func(a, b int) int {
		if c := cmp.Compare(groups[b].effectivePower(), groups[a].effectivePower()); c != 0 {
			return c
		}
		return cmp.Compare(groups[b].initiative, groups[a].initiative)
	})

	targets := make([]int, len(groups))
	for i := range targets {
		targets[i] = -1
	}
	targeted := make([]bool, len(groups))

	for _, attIdx := range alive {
		att := &groups[attIdx]
		bestDef := -1
		var bestDmg, bestEP, bestInit int64

		for _, defIdx := range alive {
			if targeted[defIdx] {
				continue
			}
			def := &groups[defIdx]
			if def.army == att.army {
				continue
			}
			dmg := att.damageTo(def)
			if dmg <= 0 {
				continue
			}
			defEP := def.effectivePower()
			if bestDef == -1 ||
				dmg > bestDmg ||
				(dmg == bestDmg && (defEP > bestEP || (defEP == bestEP && def.initiative > bestInit))) {
				bestDef = defIdx
				bestDmg = dmg
				bestEP = defEP
				bestInit = def.initiative
			}
		}

		if bestDef >= 0 {
			targets[attIdx] = bestDef
			targeted[bestDef] = true
		}
	}

	// Attacking order: decreasing initiative.
	slices.SortFunc(alive, func(a, b int) int {
		return cmp.Compare(groups[b].initiative, groups[a].initiative)
	})

	var totalKilled int64
	for _, attIdx := range alive {
		att := &groups[attIdx]
		if att.units <= 0 {
			continue
		}
		defIdx := targets[attIdx]
		if defIdx < 0 {
			continue
		}
		def := &groups[defIdx]
		if def.units <= 0 {
			continue
		}
		dmg := att.damageTo(def)
		killed := min(dmg/def.hp, def.units)
		def.units -= killed
		totalKilled += killed
	}

	return totalKilled
}

func simulateDay24(ctx context.Context, initial []day24Group) (winner day24Army, remaining int64, stalemate bool, err error) {
	return simulateDay24Boosted(ctx, initial, 0)
}

func simulateDay24Boosted(ctx context.Context, initial []day24Group, boost int64) (winner day24Army, remaining int64, stalemate bool, err error) {
	groups := slices.Clone(initial)
	if boost != 0 {
		for i := range groups {
			if groups[i].army == day24ImmuneSystem {
				groups[i].attackDamage += boost
			}
		}
	}

	for {
		if err := ctx.Err(); err != nil {
			return 0, 0, false, err
		}

		var immuneUnits, infectionUnits int64
		for i := range groups {
			if groups[i].units <= 0 {
				continue
			}
			switch groups[i].army {
			case day24ImmuneSystem:
				immuneUnits += groups[i].units
			case day24Infection:
				infectionUnits += groups[i].units
			}
		}

		if immuneUnits == 0 {
			return day24Infection, infectionUnits, false, nil
		}
		if infectionUnits == 0 {
			return day24ImmuneSystem, immuneUnits, false, nil
		}

		if runDay24Round(groups) == 0 {
			return 0, 0, true, nil
		}
	}
}

func canImmuneDamageAllInfection(groups []day24Group) bool {
	for i := range groups {
		if groups[i].army != day24Infection {
			continue
		}
		canDamage := false
		for j := range groups {
			if groups[j].army != day24ImmuneSystem {
				continue
			}
			if _, immune := groups[i].immunities[groups[j].attackType]; !immune {
				canDamage = true
				break
			}
		}
		if !canDamage {
			return false
		}
	}
	return true
}

func safeMulInt64(a, b int64) int64 {
	if a <= 0 || b <= 0 {
		return 0
	}
	if a > math.MaxInt64/b {
		return math.MaxInt64
	}
	return a * b
}

func day24MaxEffectiveBoost(groups []day24Group) int64 {
	var maxImmUnits, maxImmDmg int64
	var maxInfEP, maxInfTotalHP int64

	for i := range groups {
		g := &groups[i]
		switch g.army {
		case day24ImmuneSystem:
			if g.units > maxImmUnits {
				maxImmUnits = g.units
			}
			if g.attackDamage > maxImmDmg {
				maxImmDmg = g.attackDamage
			}
		case day24Infection:
			if ep := g.effectivePower(); ep > maxInfEP {
				maxInfEP = ep
			}
			if totalHP := safeMulInt64(g.units, g.hp); totalHP > maxInfTotalHP {
				maxInfTotalHP = totalHP
			}
		}
	}

	if maxImmUnits <= 0 {
		return 0
	}

	bound := max(safeMulInt64(maxImmUnits, maxImmDmg), maxInfEP, maxInfTotalHP)
	if bound < math.MaxInt64 {
		bound++
	}

	denom := safeMulInt64(2, maxImmUnits)
	maxSafeBoost := (math.MaxInt64 / denom) - maxImmDmg
	if maxSafeBoost < 0 {
		maxSafeBoost = 0
	}
	return min(bound, maxSafeBoost)
}

func solveDay24Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	groups, err := parseDay24Input(ctx, input)
	if err != nil {
		return "", err
	}

	_, remaining, stalemate, err := simulateDay24(ctx, groups)
	if err != nil {
		return "", err
	}
	if stalemate {
		return "", fmt.Errorf("y2018 day24: combat reached stalemate")
	}

	return strconv.FormatInt(remaining, 10), nil
}

func solveDay24Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	groups, err := parseDay24Input(ctx, input)
	if err != nil {
		return "", err
	}

	if !canImmuneDamageAllInfection(groups) {
		return "", fmt.Errorf("y2018 day24: immune system cannot damage all infection groups")
	}

	maxBoost := day24MaxEffectiveBoost(groups)
	for boost := int64(0); boost <= maxBoost; boost++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		winner, remaining, stalemate, err := simulateDay24Boosted(ctx, groups, boost)
		if err != nil {
			return "", err
		}
		if !stalemate && winner == day24ImmuneSystem {
			return strconv.FormatInt(remaining, 10), nil
		}
	}

	return "", fmt.Errorf("y2018 day24: immune system cannot win at any boost")
}
