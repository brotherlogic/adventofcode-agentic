package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day21PlayerHP = 100

type day21Fighter struct {
	hp     int
	damage int
	armor  int
}

type day21Item struct {
	name   string
	cost   int
	damage int
	armor  int
}

var day21Weapons = []day21Item{
	{name: "Dagger", cost: 8, damage: 4, armor: 0},
	{name: "Shortsword", cost: 10, damage: 5, armor: 0},
	{name: "Warhammer", cost: 25, damage: 6, armor: 0},
	{name: "Longsword", cost: 40, damage: 7, armor: 0},
	{name: "Greataxe", cost: 74, damage: 8, armor: 0},
}

var day21Armors = []day21Item{
	{name: "None", cost: 0, damage: 0, armor: 0},
	{name: "Leather", cost: 13, damage: 0, armor: 1},
	{name: "Chainmail", cost: 31, damage: 0, armor: 2},
	{name: "Splintmail", cost: 53, damage: 0, armor: 3},
	{name: "Bandedmail", cost: 75, damage: 0, armor: 4},
	{name: "Platemail", cost: 102, damage: 0, armor: 5},
}

var day21Rings = []day21Item{
	{name: "Damage +1", cost: 25, damage: 1, armor: 0},
	{name: "Damage +2", cost: 50, damage: 2, armor: 0},
	{name: "Damage +3", cost: 100, damage: 3, armor: 0},
	{name: "Defense +1", cost: 20, damage: 0, armor: 1},
	{name: "Defense +2", cost: 40, damage: 0, armor: 2},
	{name: "Defense +3", cost: 80, damage: 0, armor: 3},
}

func init() {
	registry.Register(2015, 21, 1, solveDay21Part1)
	registry.Register(2015, 21, 2, solveDay21Part2)
}

func parseDay21Boss(ctx context.Context, input string) (day21Fighter, error) {
	if err := ctx.Err(); err != nil {
		return day21Fighter{}, err
	}

	var boss day21Fighter
	var hasHP, hasDamage, hasArmor bool

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	for _, rawLine := range strings.Split(normalized, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		key, rawVal, ok := strings.Cut(line, ":")
		if !ok {
			return day21Fighter{}, fmt.Errorf("y2015 day21: invalid line %q", line)
		}

		key = strings.TrimSpace(key)
		valStr := strings.TrimSpace(rawVal)
		val, err := strconv.Atoi(valStr)
		if err != nil {
			return day21Fighter{}, fmt.Errorf("y2015 day21: invalid integer for %q: %w", key, err)
		}

		switch key {
		case "Hit Points":
			if hasHP {
				return day21Fighter{}, fmt.Errorf("y2015 day21: duplicate Hit Points field")
			}
			boss.hp = val
			hasHP = true
		case "Damage":
			if hasDamage {
				return day21Fighter{}, fmt.Errorf("y2015 day21: duplicate Damage field")
			}
			boss.damage = val
			hasDamage = true
		case "Armor":
			if hasArmor {
				return day21Fighter{}, fmt.Errorf("y2015 day21: duplicate Armor field")
			}
			boss.armor = val
			hasArmor = true
		default:
			return day21Fighter{}, fmt.Errorf("y2015 day21: unknown field %q", key)
		}
	}

	if !hasHP || !hasDamage || !hasArmor {
		return day21Fighter{}, fmt.Errorf("y2015 day21: missing required boss stats")
	}
	if boss.hp <= 0 {
		return day21Fighter{}, fmt.Errorf("y2015 day21: boss Hit Points must be positive, got %d", boss.hp)
	}
	if boss.damage < 0 {
		return day21Fighter{}, fmt.Errorf("y2015 day21: boss Damage must be non-negative, got %d", boss.damage)
	}
	if boss.armor < 0 {
		return day21Fighter{}, fmt.Errorf("y2015 day21: boss Armor must be non-negative, got %d", boss.armor)
	}

	return boss, nil
}

func day21PlayerWins(player, boss day21Fighter) bool {
	playerDmg := max(1, player.damage-boss.armor)
	bossDmg := max(1, boss.damage-player.armor)

	turnsToKillBoss := (boss.hp-1)/playerDmg + 1
	turnsToKillPlayer := (player.hp-1)/bossDmg + 1
	return turnsToKillBoss <= turnsToKillPlayer
}

func day21RingCombos() []day21Item {
	combos := make([]day21Item, 0, 1+len(day21Rings)+len(day21Rings)*(len(day21Rings)-1)/2)
	combos = append(combos, day21Item{name: "None"})
	for i, r1 := range day21Rings {
		combos = append(combos, r1)
		for j := i + 1; j < len(day21Rings); j++ {
			r2 := day21Rings[j]
			combos = append(combos, day21Item{
				name:   r1.name + " + " + r2.name,
				cost:   r1.cost + r2.cost,
				damage: r1.damage + r2.damage,
				armor:  r1.armor + r2.armor,
			})
		}
	}
	return combos
}

func day21MinWinningCost(ctx context.Context, playerHP int, boss day21Fighter) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if playerHP <= 0 {
		return 0, fmt.Errorf("y2015 day21: player HP must be positive, got %d", playerHP)
	}

	ringCombos := day21RingCombos()
	bestCost := -1

	for _, weapon := range day21Weapons {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		for _, armor := range day21Armors {
			for _, rings := range ringCombos {
				cost := weapon.cost + armor.cost + rings.cost
				if bestCost != -1 && cost >= bestCost {
					continue
				}
				player := day21Fighter{
					hp:     playerHP,
					damage: weapon.damage + armor.damage + rings.damage,
					armor:  weapon.armor + armor.armor + rings.armor,
				}
				if day21PlayerWins(player, boss) {
					bestCost = cost
				}
			}
		}
	}

	if bestCost == -1 {
		return 0, fmt.Errorf("y2015 day21: no equipment loadout defeats boss %+v", boss)
	}
	return bestCost, nil
}

func solveDay21Part1(ctx context.Context, input string) (string, error) {
	boss, err := parseDay21Boss(ctx, input)
	if err != nil {
		return "", err
	}

	cost, err := day21MinWinningCost(ctx, day21PlayerHP, boss)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(cost), nil
}

func day21MaxLosingCost(ctx context.Context, playerHP int, boss day21Fighter) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if playerHP <= 0 {
		return 0, fmt.Errorf("y2015 day21: player HP must be positive, got %d", playerHP)
	}

	ringCombos := day21RingCombos()
	bestCost := -1

	for _, weapon := range day21Weapons {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		for _, armor := range day21Armors {
			for _, rings := range ringCombos {
				cost := weapon.cost + armor.cost + rings.cost
				if bestCost != -1 && cost <= bestCost {
					continue
				}
				player := day21Fighter{
					hp:     playerHP,
					damage: weapon.damage + armor.damage + rings.damage,
					armor:  weapon.armor + armor.armor + rings.armor,
				}
				if !day21PlayerWins(player, boss) {
					bestCost = cost
				}
			}
		}
	}

	if bestCost == -1 {
		return 0, fmt.Errorf("y2015 day21: no equipment loadout loses to boss %+v", boss)
	}
	return bestCost, nil
}

func solveDay21Part2(ctx context.Context, input string) (string, error) {
	boss, err := parseDay21Boss(ctx, input)
	if err != nil {
		return "", err
	}

	cost, err := day21MaxLosingCost(ctx, day21PlayerHP, boss)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(cost), nil
}
