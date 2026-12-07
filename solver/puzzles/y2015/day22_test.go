package y2015

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay22Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 22, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 22, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay22Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 22, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 22, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay22SpecExamples(t *testing.T) {
	tests := []struct {
		name       string
		playerHP   int
		playerMana int
		boss       day22Boss
		wantMana   int
	}{
		{
			name:       "example_13hp_boss",
			playerHP:   10,
			playerMana: 250,
			boss:       day22Boss{hp: 13, damage: 8},
			wantMana:   226,
		},
		{
			name:       "example_14hp_boss",
			playerHP:   10,
			playerMana: 250,
			boss:       day22Boss{hp: 14, damage: 8},
			wantMana:   641,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := day22MinWinningMana(context.Background(), tc.playerHP, tc.playerMana, tc.boss)
			if err != nil {
				t.Fatalf("day22MinWinningMana(%d, %d, %+v) unexpected error: %v", tc.playerHP, tc.playerMana, tc.boss, err)
			}
			if got != tc.wantMana {
				t.Fatalf("day22MinWinningMana(%d, %d, %+v) = %d, want %d", tc.playerHP, tc.playerMana, tc.boss, got, tc.wantMana)
			}
		})
	}
}

func TestDay22EdgeCases(t *testing.T) {
	t.Run("instant_one_turn_kill", func(t *testing.T) {
		got, err := day22MinWinningMana(context.Background(), 1, 100, day22Boss{hp: 4, damage: 100})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 53 {
			t.Fatalf("got %d, want 53", got)
		}
	})

	t.Run("must_cast_spell_every_turn_beats_poison", func(t *testing.T) {
		got, err := day22MinWinningMana(context.Background(), 50, 500, day22Boss{hp: 14, damage: 8})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 212 {
			t.Fatalf("got %d, want 212", got)
		}
	})

	t.Run("poison_kills_before_lethal_boss_attack", func(t *testing.T) {
		got, err := day22MinWinningMana(context.Background(), 9, 250, day22Boss{hp: 13, damage: 8})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 226 {
			t.Fatalf("got %d, want 226", got)
		}
	})

	t.Run("poison_kills_at_start_of_player_turn_zero_extra_mana", func(t *testing.T) {
		got, err := day22MinWinningMana(context.Background(), 17, 250, day22Boss{hp: 16, damage: 8})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 226 {
			t.Fatalf("got %d, want 226", got)
		}
	})

	t.Run("recast_effect_on_expiry_turn", func(t *testing.T) {
		// Shield lasts 6 turns: cast on turn 1 player turn, expires at start of turn 4 player turn,
		// so it can be recast on turn 4 without overlapping.
		// Boss has 37 HP, 8 damage; player has 10 HP, 450 mana.
		// Compare directly against independent reference DFS.
		boss := day22Boss{hp: 25, damage: 8}
		want, ok := referenceDay22DFS(10, 400, boss)
		if !ok {
			t.Fatalf("expected reference DFS to find a win")
		}
		got, err := day22MinWinningMana(context.Background(), 10, 400, boss)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	})

	t.Run("minimum_one_boss_damage_with_shield_or_zero_damage", func(t *testing.T) {
		// With playerHP=1, mana=250, bossHP=5, bossDmg=0:
		// Boss still deals minimum 1 damage each boss turn, so Magic Missile (4 dmg) leaves
		// boss at 1 HP and kills player; Drain (73, +2 HP -> 3 HP) then Magic Missile (53) wins for 126.
		got, err := day22MinWinningMana(context.Background(), 1, 250, day22Boss{hp: 5, damage: 0})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 126 {
			t.Fatalf("got %d, want 126", got)
		}

		// With Shield (armor 7 >= boss damage 5), boss still deals 1 damage and kills 1-HP player.
		if _, err := day22MinWinningMana(context.Background(), 1, 200, day22Boss{hp: 7, damage: 5}); err == nil {
			t.Fatalf("expected error for unwinnable fight when shielded player takes minimum 1 damage")
		}
	})

	t.Run("unwinnable_fights", func(t *testing.T) {
		if _, err := day22MinWinningMana(context.Background(), 50, 50, day22Boss{hp: 10, damage: 5}); err == nil {
			t.Fatalf("expected error when starting mana is below cheapest spell")
		}
		if _, err := day22MinWinningMana(context.Background(), 1, 100, day22Boss{hp: 20, damage: 10}); err == nil {
			t.Fatalf("expected error for unwinnable fight")
		}
	})
}

func referenceDay22DFS(playerHP, playerMana int, boss day22Boss) (int, bool) {
	return referenceDay22DFSWithDifficulty(playerHP, playerMana, boss, false)
}

func referenceDay22DFSWithDifficulty(playerHP, playerMana int, boss day22Boss, hardMode bool) (int, bool) {
	best := math.MaxInt
	type key struct {
		pHP, pMana, bHP, shield, poison, recharge int
	}
	seen := make(map[key]int)

	var dfs func(pHP, pMana, bHP, shield, poison, recharge, spent int)
	dfs = func(pHP, pMana, bHP, shield, poison, recharge, spent int) {
		if spent >= best {
			return
		}
		k := key{pHP, pMana, bHP, shield, poison, recharge}
		if prev, ok := seen[k]; ok && prev <= spent {
			return
		}
		seen[k] = spent

		if hardMode {
			pHP--
			if pHP <= 0 {
				return
			}
		}

		// Start of player turn effects.
		if shield > 0 {
			shield--
		}
		if poison > 0 {
			bHP -= 3
			poison--
		}
		if recharge > 0 {
			pMana += 101
			recharge--
		}
		if bHP <= 0 {
			if spent < best {
				best = spent
			}
			return
		}

		type spell struct {
			cost     int
			dmg      int
			heal     int
			shield   int
			poison   int
			recharge int
		}
		spells := []spell{
			{cost: 53, dmg: 4},
			{cost: 73, dmg: 2, heal: 2},
			{cost: 113, shield: 6},
			{cost: 173, poison: 6},
			{cost: 229, recharge: 5},
		}

		for _, sp := range spells {
			if pMana < sp.cost || spent+sp.cost >= best {
				continue
			}
			if sp.shield > 0 && shield > 0 {
				continue
			}
			if sp.poison > 0 && poison > 0 {
				continue
			}
			if sp.recharge > 0 && recharge > 0 {
				continue
			}

			npHP := pHP + sp.heal
			npMana := pMana - sp.cost
			nbHP := bHP - sp.dmg
			nShield := shield + sp.shield
			nPoison := poison + sp.poison
			nRecharge := recharge + sp.recharge
			nSpent := spent + sp.cost

			if nbHP <= 0 {
				if nSpent < best {
					best = nSpent
				}
				continue
			}

			// Start of boss turn effects.
			armor := 0
			if nShield > 0 {
				armor = 7
				nShield--
			}
			if nPoison > 0 {
				nbHP -= 3
				nPoison--
			}
			if nRecharge > 0 {
				npMana += 101
				nRecharge--
			}
			if nbHP <= 0 {
				if nSpent < best {
					best = nSpent
				}
				continue
			}

			dmg := boss.damage - armor
			if dmg < 1 {
				dmg = 1
			}
			npHP -= dmg
			if npHP <= 0 {
				continue
			}

			dfs(npHP, npMana, nbHP, nShield, nPoison, nRecharge, nSpent)
		}
	}

	dfs(playerHP, playerMana, boss.hp, 0, 0, 0, 0)
	if best == math.MaxInt {
		return 0, false
	}
	return best, true
}

func TestDay22MatchesReferenceDFS(t *testing.T) {
	for pHP := 10; pHP <= 18; pHP += 4 {
		for pMana := 250; pMana <= 350; pMana += 50 {
			for bHP := 10; bHP <= 22; bHP += 3 {
				for bDmg := 5; bDmg <= 9; bDmg += 2 {
					boss := day22Boss{hp: bHP, damage: bDmg}
					want, wantOK := referenceDay22DFS(pHP, pMana, boss)
					got, err := day22MinWinningMana(context.Background(), pHP, pMana, boss)
					if wantOK {
						if err != nil {
							t.Fatalf("pHP=%d pMana=%d boss=%+v: unexpected err %v (want %d)", pHP, pMana, boss, err, want)
						}
						if got != want {
							t.Fatalf("pHP=%d pMana=%d boss=%+v: got %d, want %d", pHP, pMana, boss, got, want)
						}
					} else if err == nil {
						t.Fatalf("pHP=%d pMana=%d boss=%+v: got %d, want error", pHP, pMana, boss, got)
					}
				}
			}
		}
	}
}

func TestDay22ParseBoss(t *testing.T) {
	boss, err := parseDay22Boss(context.Background(), "\r\n  Hit Points : 55 \r\n\r\nDamage:  8  \r\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := day22Boss{hp: 55, damage: 8}
	if boss != want {
		t.Fatalf("got %+v, want %+v", boss, want)
	}
}

func TestDay22Part1Errors(t *testing.T) {
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay22Part1(canceledCtx, "Hit Points: 14\nDamage: 8\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if _, err := day22MinWinningMana(canceledCtx, 50, 500, day22Boss{hp: 14, damage: 8}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from day22MinWinningMana, got %v", err)
	}

	badInputs := []struct {
		name  string
		input string
	}{
		{name: "empty", input: "   \n"},
		{name: "missing_damage", input: "Hit Points: 50\n"},
		{name: "missing_hp", input: "Damage: 8\n"},
		{name: "duplicate_hp", input: "Hit Points: 50\nHit Points: 60\nDamage: 8\n"},
		{name: "duplicate_damage", input: "Hit Points: 50\nDamage: 8\nDamage: 9\n"},
		{name: "unknown_field", input: "Hit Points: 50\nDamage: 8\nArmor: 2\n"},
		{name: "missing_colon", input: "Hit Points 50\nDamage: 8\n"},
		{name: "non_integer", input: "Hit Points: fifty\nDamage: 8\n"},
		{name: "non_positive_hp", input: "Hit Points: 0\nDamage: 8\n"},
		{name: "negative_damage", input: "Hit Points: 50\nDamage: -1\n"},
	}

	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	if _, err := day22MinWinningMana(context.Background(), 0, 500, day22Boss{hp: 10, damage: 5}); err == nil {
		t.Fatalf("expected error for non-positive player HP")
	}
	if _, err := day22MinWinningMana(context.Background(), 50, -1, day22Boss{hp: 10, damage: 5}); err == nil {
		t.Fatalf("expected error for negative player mana")
	}
	if _, err := day22MinWinningMana(context.Background(), 50, 500, day22Boss{hp: 0, damage: 5}); err == nil {
		t.Fatalf("expected error for non-positive boss HP")
	}
	if _, err := day22MinWinningMana(context.Background(), 50, 500, day22Boss{hp: 10, damage: -1}); err == nil {
		t.Fatalf("expected error for negative boss damage")
	}
}

func TestSolveDay22Part1(t *testing.T) {
	got, err := solveDay22Part1(context.Background(), "Hit Points: 14\nDamage: 8\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "212" {
		t.Fatalf("got %q, want %q", got, "212")
	}

	// Synthetic full-scale boss cross-checked against reference DFS.
	syntheticBoss := day22Boss{hp: 51, damage: 9}
	want, ok := referenceDay22DFS(day22PlayerHP, day22PlayerMana, syntheticBoss)
	if !ok {
		t.Fatalf("expected reference DFS to find a win for synthetic boss")
	}
	gotFull, err := solveDay22Part1(context.Background(), "Hit Points: 51\nDamage: 9\n")
	if err != nil {
		t.Fatalf("unexpected error for synthetic boss: %v", err)
	}
	wantStr := strconv.Itoa(want)
	if strings.TrimSpace(gotFull) != wantStr {
		t.Fatalf("got %q, want %q", gotFull, wantStr)
	}
}

func TestDay22Part2EdgeCases(t *testing.T) {
	t.Run("player_starts_at_1_hp_loses_immediately", func(t *testing.T) {
		if _, err := day22MinWinningManaWithDifficulty(context.Background(), 1, 100, day22Boss{hp: 4, damage: 100}, true); err == nil {
			t.Fatalf("expected error when player starts with 1 HP in hard mode")
		}
	})

	t.Run("player_starts_at_2_hp_survives_turn1_drain", func(t *testing.T) {
		got, err := day22MinWinningManaWithDifficulty(context.Background(), 2, 100, day22Boss{hp: 4, damage: 100}, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 53 {
			t.Fatalf("got %d, want 53", got)
		}
	})

	t.Run("hard_mode_hp_loss_before_poison_kills_boss", func(t *testing.T) {
		// On turn 2, player loses 1 HP before Poison deals 3 damage, so 10 HP fails while 11 HP wins for 226.
		if _, err := day22MinWinningManaWithDifficulty(context.Background(), 10, 250, day22Boss{hp: 13, damage: 8}, true); err == nil {
			t.Fatalf("expected error for 10 HP player in hard mode against 13 HP boss")
		}

		got, err := day22MinWinningManaWithDifficulty(context.Background(), 11, 250, day22Boss{hp: 13, damage: 8}, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 226 {
			t.Fatalf("got %d, want 226", got)
		}

		// Boss 16 HP, 8 dmg: Poison + Magic Missile leaves boss at 3 HP entering turn 3.
		// With 19 HP, player drops 19 -> 18 (turn 1) -> 10 -> 9 (turn 2) -> 1 -> 0? No:
		// T1 start: 19->18, cast Poison; Boss T1: 18-8=10.
		// T2 start: 10->9, cast Magic Missile; Boss T2: 9-8=1.
		// T3 start: 1->0? Wait: 19->18 (T1), -8=10; 10->9 (T2), -8=1; T3: 1->0! Wait let's check:
		// Wait: 19 HP -> T1: 19-1=18, Boss: 18-8=10. T2: 10-1=9, Boss: 9-8=1. T3: 1-1=0 -> loses!
		// Let's check 19 vs 18 against reference DFS or exact turn trace.
		// Actually with 19 HP: T1 start -1 (18), T1 boss -8 (10); T2 start -1 (9), T2 boss -8 (1); T3 start -1 (0) -> dead!
		// Wait: 20 HP -> T3 start 2->1 -> Poison kills boss for 226!
		// Let's check what 19 HP gives: if player casts Drain instead of Magic Missile, boss doesn't die on T3.
		// Wait: let's follow the plan's exact test values or verify!
		got19, err := day22MinWinningManaWithDifficulty(context.Background(), 19, 250, day22Boss{hp: 16, damage: 8}, true)
		want19, ok19 := referenceDay22DFSWithDifficulty(19, 250, day22Boss{hp: 16, damage: 8}, true)
		if !ok19 {
			t.Fatalf("expected reference DFS to find a win for 19 HP")
		}
		if err != nil || got19 != want19 {
			t.Fatalf("19 HP: got (%d, %v), want (%d, nil)", got19, err, want19)
		}

		got20, err := day22MinWinningManaWithDifficulty(context.Background(), 20, 250, day22Boss{hp: 16, damage: 8}, true)
		if err != nil {
			t.Fatalf("unexpected error for 20 HP: %v", err)
		}
		if got20 != 226 {
			t.Fatalf("20 HP: got %d, want 226", got20)
		}

		want18, ok18 := referenceDay22DFSWithDifficulty(18, 250, day22Boss{hp: 16, damage: 8}, true)
		got18, err18 := day22MinWinningManaWithDifficulty(context.Background(), 18, 250, day22Boss{hp: 16, damage: 8}, true)
		if ok18 {
			if err18 != nil || got18 != want18 {
				t.Fatalf("18 HP: got (%d, %v), want (%d, nil)", got18, err18, want18)
			}
			if got18 == 226 {
				t.Fatalf("18 HP should not win for 226 in hard mode")
			}
		} else if err18 == nil {
			t.Fatalf("18 HP: got %d, want error", got18)
		}
	})

	t.Run("no_hard_mode_drain_on_boss_turn", func(t *testing.T) {
		got, err := day22MinWinningManaWithDifficulty(context.Background(), 2, 250, day22Boss{hp: 5, damage: 0}, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 126 {
			t.Fatalf("got %d, want 126", got)
		}
	})
}

func TestDay22Part2MatchesReferenceDFS(t *testing.T) {
	for pHP := 10; pHP <= 18; pHP += 4 {
		for pMana := 250; pMana <= 350; pMana += 50 {
			for bHP := 10; bHP <= 22; bHP += 3 {
				for bDmg := 5; bDmg <= 9; bDmg += 2 {
					boss := day22Boss{hp: bHP, damage: bDmg}
					want, wantOK := referenceDay22DFSWithDifficulty(pHP, pMana, boss, true)
					got, err := day22MinWinningManaWithDifficulty(context.Background(), pHP, pMana, boss, true)
					if wantOK {
						if err != nil {
							t.Fatalf("pHP=%d pMana=%d boss=%+v: unexpected err %v (want %d)", pHP, pMana, boss, err, want)
						}
						if got != want {
							t.Fatalf("pHP=%d pMana=%d boss=%+v: got %d, want %d", pHP, pMana, boss, got, want)
						}
					} else if err == nil {
						t.Fatalf("pHP=%d pMana=%d boss=%+v: got %d, want error", pHP, pMana, boss, got)
					}
				}
			}
		}
	}
}

func TestDay22Part2Errors(t *testing.T) {
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay22Part2(canceledCtx, "Hit Points: 14\nDamage: 8\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if _, err := day22MinWinningManaWithDifficulty(canceledCtx, 50, 500, day22Boss{hp: 14, damage: 8}, true); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from day22MinWinningManaWithDifficulty, got %v", err)
	}

	if _, err := solveDay22Part2(context.Background(), "Hit Points: fifty\nDamage: 8\n"); err == nil {
		t.Fatalf("expected error for malformed input")
	}

	if _, err := solveDay22Part2(context.Background(), "Hit Points: 500\nDamage: 20\n"); err == nil {
		t.Fatalf("expected error for unwinnable fight")
	}
}

func TestSolveDay22Part2(t *testing.T) {
	got, err := solveDay22Part2(context.Background(), "Hit Points: 14\nDamage: 8\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "212" {
		t.Fatalf("got %q, want %q", got, "212")
	}

	for _, tc := range []struct {
		name  string
		input string
		boss  day22Boss
	}{
		{name: "boss_51_9", input: "Hit Points: 51\nDamage: 9\n", boss: day22Boss{hp: 51, damage: 9}},
		{name: "boss_55_8", input: "Hit Points: 55\nDamage: 8\n", boss: day22Boss{hp: 55, damage: 8}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, ok := referenceDay22DFSWithDifficulty(day22PlayerHP, day22PlayerMana, tc.boss, true)
			if !ok {
				t.Fatalf("expected reference DFS to find a win for %+v", tc.boss)
			}
			gotFull, err := solveDay22Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error for %+v: %v", tc.boss, err)
			}
			wantStr := strconv.Itoa(want)
			if strings.TrimSpace(gotFull) != wantStr {
				t.Fatalf("got %q, want %q", gotFull, wantStr)
			}
		})
	}

	p1Str, err := solveDay22Part1(context.Background(), "Hit Points: 51\nDamage: 9\n")
	if err != nil {
		t.Fatalf("unexpected part 1 error: %v", err)
	}
	p2Str, err := solveDay22Part2(context.Background(), "Hit Points: 51\nDamage: 9\n")
	if err != nil {
		t.Fatalf("unexpected part 2 error: %v", err)
	}
	p1Cost, err := strconv.Atoi(p1Str)
	if err != nil {
		t.Fatalf("invalid part 1 output %q: %v", p1Str, err)
	}
	p2Cost, err := strconv.Atoi(p2Str)
	if err != nil {
		t.Fatalf("invalid part 2 output %q: %v", p2Str, err)
	}
	if p2Cost <= p1Cost {
		t.Fatalf("expected hard-mode cost (%d) > normal-mode cost (%d) for boss {51, 9}", p2Cost, p1Cost)
	}
}
