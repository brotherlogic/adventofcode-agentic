package y2015

import (
	"container/heap"
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day22PlayerHP   = 50
	day22PlayerMana = 500

	day22ShieldDuration   = 6
	day22ShieldArmor      = 7
	day22PoisonDuration   = 6
	day22PoisonDamage     = 3
	day22RechargeDuration = 5
	day22RechargeMana     = 101
)

type day22Boss struct {
	hp     int
	damage int
}

type day22Spell struct {
	name          string
	cost          int
	damage        int
	heal          int
	shieldTimer   int
	poisonTimer   int
	rechargeTimer int
}

var day22Spells = []day22Spell{
	{name: "Magic Missile", cost: 53, damage: 4},
	{name: "Drain", cost: 73, damage: 2, heal: 2},
	{name: "Shield", cost: 113, shieldTimer: day22ShieldDuration},
	{name: "Poison", cost: 173, poisonTimer: day22PoisonDuration},
	{name: "Recharge", cost: 229, rechargeTimer: day22RechargeDuration},
}

type day22State struct {
	playerHP      int
	playerMana    int
	bossHP        int
	shieldTimer   int
	poisonTimer   int
	rechargeTimer int
}

type day22PQItem struct {
	state     day22State
	manaSpent int
}

type day22MinHeap []day22PQItem

func (h day22MinHeap) Len() int           { return len(h) }
func (h day22MinHeap) Less(i, j int) bool { return h[i].manaSpent < h[j].manaSpent }
func (h day22MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *day22MinHeap) Push(x any) {
	*h = append(*h, x.(day22PQItem))
}

func (h *day22MinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func init() {
	registry.Register(2015, 22, 1, solveDay22Part1)
	registry.Register(2015, 22, 2, solveDay22Part2)
}

func parseDay22Boss(ctx context.Context, input string) (day22Boss, error) {
	if err := ctx.Err(); err != nil {
		return day22Boss{}, err
	}

	var boss day22Boss
	var hasHP, hasDamage bool

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	for _, rawLine := range strings.Split(normalized, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		key, rawVal, ok := strings.Cut(line, ":")
		if !ok {
			return day22Boss{}, fmt.Errorf("y2015 day22: invalid line %q", line)
		}

		key = strings.TrimSpace(key)
		valStr := strings.TrimSpace(rawVal)
		val, err := strconv.Atoi(valStr)
		if err != nil {
			return day22Boss{}, fmt.Errorf("y2015 day22: invalid integer for %q: %w", key, err)
		}

		switch key {
		case "Hit Points":
			if hasHP {
				return day22Boss{}, fmt.Errorf("y2015 day22: duplicate Hit Points field")
			}
			boss.hp = val
			hasHP = true
		case "Damage":
			if hasDamage {
				return day22Boss{}, fmt.Errorf("y2015 day22: duplicate Damage field")
			}
			boss.damage = val
			hasDamage = true
		default:
			return day22Boss{}, fmt.Errorf("y2015 day22: unknown field %q", key)
		}
	}

	if !hasHP || !hasDamage {
		return day22Boss{}, fmt.Errorf("y2015 day22: missing required boss stats")
	}
	if boss.hp <= 0 {
		return day22Boss{}, fmt.Errorf("y2015 day22: boss Hit Points must be positive, got %d", boss.hp)
	}
	if boss.damage < 0 {
		return day22Boss{}, fmt.Errorf("y2015 day22: boss Damage must be non-negative, got %d", boss.damage)
	}

	return boss, nil
}

// applyDay22Effects applies active timed effects at the start of a turn and returns
// the player's armor for that turn.
func applyDay22Effects(s *day22State) int {
	armor := 0
	if s.shieldTimer > 0 {
		armor = day22ShieldArmor
		s.shieldTimer--
	}
	if s.poisonTimer > 0 {
		s.bossHP -= day22PoisonDamage
		s.poisonTimer--
	}
	if s.rechargeTimer > 0 {
		s.playerMana += day22RechargeMana
		s.rechargeTimer--
	}
	return armor
}

func day22MinWinningMana(ctx context.Context, playerHP, playerMana int, boss day22Boss) (int, error) {
	return day22MinWinningManaWithDifficulty(ctx, playerHP, playerMana, boss, false)
}

func day22MinWinningManaWithDifficulty(ctx context.Context, playerHP, playerMana int, boss day22Boss, hardMode bool) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if playerHP <= 0 {
		return 0, fmt.Errorf("y2015 day22: player HP must be positive, got %d", playerHP)
	}
	if playerMana < 0 {
		return 0, fmt.Errorf("y2015 day22: player mana must be non-negative, got %d", playerMana)
	}
	if boss.hp <= 0 {
		return 0, fmt.Errorf("y2015 day22: boss HP must be positive, got %d", boss.hp)
	}
	if boss.damage < 0 {
		return 0, fmt.Errorf("y2015 day22: boss damage must be non-negative, got %d", boss.damage)
	}

	initial := day22State{
		playerHP:   playerHP,
		playerMana: playerMana,
		bossHP:     boss.hp,
	}

	dist := map[day22State]int{initial: 0}
	pq := day22MinHeap{{state: initial, manaSpent: 0}}
	heap.Init(&pq)

	bestWin := math.MaxInt
	iterations := 0

	for pq.Len() > 0 {
		if iterations&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		iterations++

		cur := heap.Pop(&pq).(day22PQItem)
		if cur.manaSpent >= bestWin {
			return bestWin, nil
		}
		if cur.manaSpent > dist[cur.state] {
			continue
		}

		// Start of player turn: apply hard-mode HP loss before effects and spell selection.
		s := cur.state
		if hardMode {
			s.playerHP--
			if s.playerHP <= 0 {
				continue
			}
		}
		applyDay22Effects(&s)
		if s.bossHP <= 0 {
			return cur.manaSpent, nil
		}

		for _, sp := range day22Spells {
			nextMana := cur.manaSpent + sp.cost
			if nextMana >= bestWin || s.playerMana < sp.cost {
				continue
			}
			if sp.shieldTimer > 0 && s.shieldTimer > 0 {
				continue
			}
			if sp.poisonTimer > 0 && s.poisonTimer > 0 {
				continue
			}
			if sp.rechargeTimer > 0 && s.rechargeTimer > 0 {
				continue
			}

			next := s
			next.playerMana -= sp.cost
			next.bossHP -= sp.damage
			next.playerHP += sp.heal
			next.shieldTimer += sp.shieldTimer
			next.poisonTimer += sp.poisonTimer
			next.rechargeTimer += sp.rechargeTimer

			if next.bossHP <= 0 {
				bestWin = nextMana
				continue
			}

			// Start of boss turn: apply effects before boss attack.
			armor := applyDay22Effects(&next)
			if next.bossHP <= 0 {
				bestWin = nextMana
				continue
			}

			dmg := max(1, boss.damage-armor)
			next.playerHP -= dmg
			if next.playerHP <= 0 {
				continue
			}

			if prev, ok := dist[next]; !ok || nextMana < prev {
				dist[next] = nextMana
				heap.Push(&pq, day22PQItem{state: next, manaSpent: nextMana})
			}
		}
	}

	if bestWin < math.MaxInt {
		return bestWin, nil
	}
	return 0, fmt.Errorf("y2015 day22: no winning spell sequence for boss %+v", boss)
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	boss, err := parseDay22Boss(ctx, input)
	if err != nil {
		return "", err
	}

	cost, err := day22MinWinningManaWithDifficulty(ctx, day22PlayerHP, day22PlayerMana, boss, false)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(cost), nil
}

func solveDay22Part2(ctx context.Context, input string) (string, error) {
	boss, err := parseDay22Boss(ctx, input)
	if err != nil {
		return "", err
	}

	cost, err := day22MinWinningManaWithDifficulty(ctx, day22PlayerHP, day22PlayerMana, boss, true)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(cost), nil
}
