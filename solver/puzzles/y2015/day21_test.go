package y2015

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay21Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 21, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 21, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func simulateDay21TurnByTurn(player, boss day21Fighter) bool {
	pHP := player.hp
	bHP := boss.hp
	for {
		pDmg := player.damage - boss.armor
		if pDmg < 1 {
			pDmg = 1
		}
		bHP -= pDmg
		if bHP <= 0 {
			return true
		}

		bDmg := boss.damage - player.armor
		if bDmg < 1 {
			bDmg = 1
		}
		pHP -= bDmg
		if pHP <= 0 {
			return false
		}
	}
}

func TestDay21CombatSimulation(t *testing.T) {
	tests := []struct {
		name   string
		player day21Fighter
		boss   day21Fighter
		want   bool
	}{
		{
			name:   "spec_example_player_barely_wins",
			player: day21Fighter{hp: 8, damage: 5, armor: 5},
			boss:   day21Fighter{hp: 12, damage: 7, armor: 2},
			want:   true,
		},
		{
			name:   "player_dies_one_turn_before_boss",
			player: day21Fighter{hp: 6, damage: 5, armor: 5},
			boss:   day21Fighter{hp: 12, damage: 7, armor: 2},
			want:   false,
		},
		{
			name:   "minimum_one_damage_against_high_armor",
			player: day21Fighter{hp: 10, damage: 4, armor: 10},
			boss:   day21Fighter{hp: 10, damage: 1, armor: 300},
			want:   true,
		},
		{
			name:   "minimum_one_damage_boss_more_hp_loses",
			player: day21Fighter{hp: 9, damage: 4, armor: 10},
			boss:   day21Fighter{hp: 10, damage: 1, armor: 300},
			want:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := day21PlayerWins(tc.player, tc.boss)
			if got != tc.want {
				t.Fatalf("day21PlayerWins(%+v, %+v) = %v, want %v", tc.player, tc.boss, got, tc.want)
			}
			if sim := simulateDay21TurnByTurn(tc.player, tc.boss); sim != tc.want {
				t.Fatalf("simulateDay21TurnByTurn(%+v, %+v) = %v, want %v", tc.player, tc.boss, sim, tc.want)
			}
		})
	}

	for pHP := 1; pHP <= 25; pHP += 4 {
		for pDmg := 0; pDmg <= 10; pDmg += 2 {
			for pArm := 0; pArm <= 10; pArm += 2 {
				for bHP := 1; bHP <= 25; bHP += 4 {
					for bDmg := 0; bDmg <= 10; bDmg += 3 {
						for bArm := 0; bArm <= 10; bArm += 3 {
							player := day21Fighter{hp: pHP, damage: pDmg, armor: pArm}
							boss := day21Fighter{hp: bHP, damage: bDmg, armor: bArm}
							got := day21PlayerWins(player, boss)
							want := simulateDay21TurnByTurn(player, boss)
							if got != want {
								t.Fatalf("mismatch for player=%+v boss=%+v: got %v, want %v", player, boss, got, want)
							}
						}
					}
				}
			}
		}
	}
}

func referenceDay21Part1MinGold(boss day21Fighter) int {
	weapons := []day21Item{
		{name: "Dagger", cost: 8, damage: 4, armor: 0},
		{name: "Shortsword", cost: 10, damage: 5, armor: 0},
		{name: "Warhammer", cost: 25, damage: 6, armor: 0},
		{name: "Longsword", cost: 40, damage: 7, armor: 0},
		{name: "Greataxe", cost: 74, damage: 8, armor: 0},
	}
	armors := []day21Item{
		{name: "None", cost: 0, damage: 0, armor: 0},
		{name: "Leather", cost: 13, damage: 0, armor: 1},
		{name: "Chainmail", cost: 31, damage: 0, armor: 2},
		{name: "Splintmail", cost: 53, damage: 0, armor: 3},
		{name: "Bandedmail", cost: 75, damage: 0, armor: 4},
		{name: "Platemail", cost: 102, damage: 0, armor: 5},
	}
	rings := []day21Item{
		{name: "Damage +1", cost: 25, damage: 1, armor: 0},
		{name: "Damage +2", cost: 50, damage: 2, armor: 0},
		{name: "Damage +3", cost: 100, damage: 3, armor: 0},
		{name: "Defense +1", cost: 20, damage: 0, armor: 1},
		{name: "Defense +2", cost: 40, damage: 0, armor: 2},
		{name: "Defense +3", cost: 80, damage: 0, armor: 3},
	}

	ringChoices := [][]day21Item{{}}
	for i := range rings {
		ringChoices = append(ringChoices, []day21Item{rings[i]})
		for j := i + 1; j < len(rings); j++ {
			ringChoices = append(ringChoices, []day21Item{rings[i], rings[j]})
		}
	}

	best := -1
	for _, w := range weapons {
		for _, a := range armors {
			for _, rc := range ringChoices {
				cost := w.cost + a.cost
				dmg := w.damage + a.damage
				arm := w.armor + a.armor
				for _, r := range rc {
					cost += r.cost
					dmg += r.damage
					arm += r.armor
				}
				if simulateDay21TurnByTurn(day21Fighter{hp: 100, damage: dmg, armor: arm}, boss) {
					if best == -1 || cost < best {
						best = cost
					}
				}
			}
		}
	}
	return best
}

func TestDay21Part1ExamplesAndCrossCheck(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 21, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "weak_boss_dagger_only",
			input: "Hit Points: 12\nDamage: 7\nArmor: 2\n",
			want:  "8",
		},
		{
			name:  "balanced_boss_weapon_armor_and_ring",
			input: "Hit Points: 100\nDamage: 8\nArmor: 2\n",
			want:  "91",
		},
		{
			name:  "crlf_and_reordered_fields",
			input: "\r\n  Armor: 2 \r\n\r\n  Damage: 8\r\nHit Points: 100\r\n",
			want:  "91",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	bossCases := []day21Fighter{
		{hp: 12, damage: 7, armor: 2},
		{hp: 100, damage: 8, armor: 2},
		{hp: 103, damage: 9, armor: 2},
		{hp: 104, damage: 8, armor: 1},
		{hp: 109, damage: 8, armor: 2},
		{hp: 120, damage: 10, armor: 3},
		{hp: 200, damage: 12, armor: 4},
	}
	for _, boss := range bossCases {
		wantCost := referenceDay21Part1MinGold(boss)
		if wantCost < 0 {
			t.Fatalf("expected winnable boss in cross-check: %+v", boss)
		}
		input := strings.Join([]string{
			"Hit Points: " + strconv.Itoa(boss.hp),
			"Damage: " + strconv.Itoa(boss.damage),
			"Armor: " + strconv.Itoa(boss.armor),
		}, "\n")
		got, err := fn(context.Background(), input)
		if err != nil {
			t.Fatalf("boss %+v: unexpected error: %v", boss, err)
		}
		if got != strconv.Itoa(wantCost) {
			t.Fatalf("boss %+v: got %q, want %d", boss, got, wantCost)
		}
	}
}

func TestDay21Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 21, 1) to be registered")
	}

	badInputs := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n"},
		{name: "missing_armor", input: "Hit Points: 100\nDamage: 8\n"},
		{name: "missing_damage", input: "Hit Points: 100\nArmor: 2\n"},
		{name: "missing_hp", input: "Damage: 8\nArmor: 2\n"},
		{name: "duplicate_field", input: "Hit Points: 100\nHit Points: 100\nDamage: 8\nArmor: 2\n"},
		{name: "unknown_field", input: "Hit Points: 100\nDamage: 8\nArmor: 2\nSpeed: 5\n"},
		{name: "missing_colon", input: "Hit Points 100\nDamage: 8\nArmor: 2\n"},
		{name: "non_integer", input: "Hit Points: abc\nDamage: 8\nArmor: 2\n"},
		{name: "zero_hp", input: "Hit Points: 0\nDamage: 8\nArmor: 2\n"},
		{name: "negative_hp", input: "Hit Points: -10\nDamage: 8\nArmor: 2\n"},
		{name: "negative_damage", input: "Hit Points: 100\nDamage: -1\nArmor: 2\n"},
		{name: "negative_armor", input: "Hit Points: 100\nDamage: 8\nArmor: -1\n"},
		{name: "unwinnable_boss", input: "Hit Points: 10000\nDamage: 100\nArmor: 100\n"},
	}

	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input %q", tc.name, tc.input)
			}
		})
	}

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := fn(canceledCtx, "Hit Points: 100\nDamage: 8\nArmor: 2\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay21Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 21, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 21, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func referenceDay21Part2MaxGold(boss day21Fighter) int {
	weapons := []day21Item{
		{name: "Dagger", cost: 8, damage: 4, armor: 0},
		{name: "Shortsword", cost: 10, damage: 5, armor: 0},
		{name: "Warhammer", cost: 25, damage: 6, armor: 0},
		{name: "Longsword", cost: 40, damage: 7, armor: 0},
		{name: "Greataxe", cost: 74, damage: 8, armor: 0},
	}
	armors := []day21Item{
		{name: "None", cost: 0, damage: 0, armor: 0},
		{name: "Leather", cost: 13, damage: 0, armor: 1},
		{name: "Chainmail", cost: 31, damage: 0, armor: 2},
		{name: "Splintmail", cost: 53, damage: 0, armor: 3},
		{name: "Bandedmail", cost: 75, damage: 0, armor: 4},
		{name: "Platemail", cost: 102, damage: 0, armor: 5},
	}
	rings := []day21Item{
		{name: "Damage +1", cost: 25, damage: 1, armor: 0},
		{name: "Damage +2", cost: 50, damage: 2, armor: 0},
		{name: "Damage +3", cost: 100, damage: 3, armor: 0},
		{name: "Defense +1", cost: 20, damage: 0, armor: 1},
		{name: "Defense +2", cost: 40, damage: 0, armor: 2},
		{name: "Defense +3", cost: 80, damage: 0, armor: 3},
	}

	ringChoices := [][]day21Item{{}}
	for i := range rings {
		ringChoices = append(ringChoices, []day21Item{rings[i]})
		for j := i + 1; j < len(rings); j++ {
			ringChoices = append(ringChoices, []day21Item{rings[i], rings[j]})
		}
	}

	best := -1
	for _, w := range weapons {
		for _, a := range armors {
			for _, rc := range ringChoices {
				cost := w.cost + a.cost
				dmg := w.damage + a.damage
				arm := w.armor + a.armor
				for _, r := range rc {
					cost += r.cost
					dmg += r.damage
					arm += r.armor
				}
				if !simulateDay21TurnByTurn(day21Fighter{hp: 100, damage: dmg, armor: arm}, boss) {
					if best == -1 || cost > best {
						best = cost
					}
				}
			}
		}
	}
	return best
}

func TestDay21Part2ExamplesAndCrossCheck(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 21, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "balanced_boss_max_losing_cost",
			input: "Hit Points: 100\nDamage: 8\nArmor: 2\n",
			want:  "158",
		},
		{
			name:  "crlf_and_reordered_fields",
			input: "\r\n  Armor: 2 \r\n\r\n  Damage: 8\r\nHit Points: 100\r\n",
			want:  "158",
		},
		{
			name:  "unwinnable_boss_most_expensive_loadout",
			input: "Hit Points: 10000\nDamage: 100\nArmor: 100\n",
			want:  "356",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	bossCases := []day21Fighter{
		{hp: 100, damage: 8, armor: 2},
		{hp: 103, damage: 9, armor: 2},
		{hp: 104, damage: 8, armor: 1},
		{hp: 109, damage: 8, armor: 2},
		{hp: 120, damage: 10, armor: 3},
		{hp: 200, damage: 12, armor: 4},
		{hp: 10000, damage: 100, armor: 100},
	}
	for _, boss := range bossCases {
		wantCost := referenceDay21Part2MaxGold(boss)
		if wantCost < 0 {
			t.Fatalf("expected losable boss in cross-check: %+v", boss)
		}
		input := strings.Join([]string{
			"Hit Points: " + strconv.Itoa(boss.hp),
			"Damage: " + strconv.Itoa(boss.damage),
			"Armor: " + strconv.Itoa(boss.armor),
		}, "\n")
		got, err := fn(context.Background(), input)
		if err != nil {
			t.Fatalf("boss %+v: unexpected error: %v", boss, err)
		}
		if got != strconv.Itoa(wantCost) {
			t.Fatalf("boss %+v: got %q, want %d", boss, got, wantCost)
		}
	}
}

func TestDay21Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 21, 2) to be registered")
	}

	badInputs := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n"},
		{name: "missing_armor", input: "Hit Points: 100\nDamage: 8\n"},
		{name: "missing_damage", input: "Hit Points: 100\nArmor: 2\n"},
		{name: "missing_hp", input: "Damage: 8\nArmor: 2\n"},
		{name: "duplicate_field", input: "Hit Points: 100\nHit Points: 100\nDamage: 8\nArmor: 2\n"},
		{name: "unknown_field", input: "Hit Points: 100\nDamage: 8\nArmor: 2\nSpeed: 5\n"},
		{name: "missing_colon", input: "Hit Points 100\nDamage: 8\nArmor: 2\n"},
		{name: "non_integer", input: "Hit Points: abc\nDamage: 8\nArmor: 2\n"},
		{name: "zero_hp", input: "Hit Points: 0\nDamage: 8\nArmor: 2\n"},
		{name: "negative_hp", input: "Hit Points: -10\nDamage: 8\nArmor: 2\n"},
		{name: "negative_damage", input: "Hit Points: 100\nDamage: -1\nArmor: 2\n"},
		{name: "negative_armor", input: "Hit Points: 100\nDamage: 8\nArmor: -1\n"},
		{name: "unlosable_boss", input: "Hit Points: 1\nDamage: 1\nArmor: 0\n"},
	}

	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input %q", tc.name, tc.input)
			}
		})
	}

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := fn(canceledCtx, "Hit Points: 100\nDamage: 8\nArmor: 2\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if _, err := day21MaxLosingCost(context.Background(), 0, day21Fighter{hp: 100, damage: 8, armor: 2}); err == nil {
		t.Fatalf("expected error for non-positive player HP")
	}
}
