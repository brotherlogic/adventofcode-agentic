package y2018

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day24Sample = `Immune System:
17 units each with 5390 hit points (weak to radiation, bludgeoning) with an attack that does 4507 fire damage at initiative 2
989 units each with 1274 hit points (immune to fire; weak to bludgeoning, slashing) with an attack that does 25 slashing damage at initiative 3

Infection:
801 units each with 4706 hit points (weak to radiation) with an attack that does 116 bludgeoning damage at initiative 1
4485 units each with 2961 hit points (immune to radiation; weak to fire, cold) with an attack that does 12 slashing damage at initiative 4
`

func TestDay24Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 24, 1) to be registered")
	}

	got, err := fn(context.Background(), day24Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5216" {
		t.Fatalf("got %q, want %q", got, "5216")
	}
}

func TestSolveDay24Part1Sample(t *testing.T) {
	got, err := solveDay24Part1(context.Background(), day24Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5216" {
		t.Fatalf("got %q, want %q", got, "5216")
	}
}

func TestDay24SampleRoundByRound(t *testing.T) {
	groups, err := parseDay24Input(context.Background(), day24Sample)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(groups) != 4 {
		t.Fatalf("expected 4 groups, got %d", len(groups))
	}

	killed := runDay24Round(groups)
	// Round 1 kills: 84 + 4 + 51 + 17 = 156 units.
	if killed != 156 {
		t.Fatalf("round 1 killed = %d, want 156", killed)
	}

	wantAfterR1 := map[[2]int]int64{
		{int(day24ImmuneSystem), 1}: 0,
		{int(day24ImmuneSystem), 2}: 905,
		{int(day24Infection), 1}:    797,
		{int(day24Infection), 2}:    4434,
	}
	for _, g := range groups {
		key := [2]int{int(g.army), g.id}
		if g.units != wantAfterR1[key] {
			t.Fatalf("after round 1 army=%d id=%d units=%d, want %d", g.army, g.id, g.units, wantAfterR1[key])
		}
	}

	winner, remaining, stalemate, err := simulateDay24(context.Background(), groups)
	if err != nil {
		t.Fatalf("simulate failed: %v", err)
	}
	if stalemate {
		t.Fatalf("unexpected stalemate")
	}
	if winner != day24Infection {
		t.Fatalf("winner = %v, want infection", winner)
	}
	if remaining != 5216 {
		t.Fatalf("remaining = %d, want 5216", remaining)
	}
}

func TestDay24ParserVariations(t *testing.T) {
	t.Run("no modifiers and reversed army order with CRLF", func(t *testing.T) {
		input := strings.Join([]string{
			"",
			"Infection:",
			"10 units each with 100 hit points with an attack that does 50 fire damage at initiative 1",
			"",
			"Immune System:",
			"20 units each with 100 hit points (immune to cold, radiation; weak to slashing) with an attack that does 60 cold damage at initiative 2",
			"",
		}, "\r\n")

		got, err := solveDay24Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Immune System (EP 1200, init 2) attacks first and kills all 10 Infection units (1200/100 = 12 >= 10).
		if got != "20" {
			t.Fatalf("got %q, want %q", got, "20")
		}
	})

	t.Run("single unit singular phrasing and immune-only or weak-only modifiers", func(t *testing.T) {
		input := "" +
			"Immune System:\n" +
			"1 unit each with 50 hit points (immune to fire) with an attack that does 60 cold damage at initiative 3\n" +
			"Infection:\n" +
			"2 units each with 30 hit points (weak to cold) with an attack that does 100 fire damage at initiative 1\n"

		got, err := solveDay24Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1" {
			t.Fatalf("got %q, want %q", got, "1")
		}
	})
}

func TestDay24CombatEdgeCases(t *testing.T) {
	t.Run("target selection order tie-break by initiative", func(t *testing.T) {
		// Both Immune groups have EP=100; init 5 chooses before init 2.
		// D1 (weak to cold and fire) gives 200 dmg to both; D2 (immune to cold) gives 100 to G1 and 0 to G2.
		// G2 (init 5) must choose D1, leaving D2 for G1 (init 2). Both D1 and D2 die in round 1.
		input := "" +
			"Immune System:\n" +
			"10 units each with 100 hit points with an attack that does 10 fire damage at initiative 2\n" +
			"10 units each with 100 hit points with an attack that does 10 cold damage at initiative 5\n" +
			"Infection:\n" +
			"10 units each with 20 hit points (weak to fire, cold) with an attack that does 1 slashing damage at initiative 1\n" +
			"10 units each with 10 hit points (immune to cold) with an attack that does 500 slashing damage at initiative 4\n"

		got, err := solveDay24Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// G2 (init 5) kills D1 (init 1) before D1 attacks.
		// D2 (init 4) attacks G2 (EP 100 == G1 EP 100, init 5 > 2), killing all 10 of G2? Wait: 5000/100=50 -> G2 dies.
		// Then G1 (init 2) attacks D2 (100/10=10 units killed), leaving only G1 with 10 units.
		if got != "10" {
			t.Fatalf("got %q, want %q", got, "10")
		}
	})

	t.Run("target choice prefers raw damage ignoring overkill", func(t *testing.T) {
		// Immune group (EP=100, init 5) chooses between:
		// D1: 1 unit with 1 HP (weak to fire -> 200 raw damage, even though 199 is overkill)
		// D2: 100 units with 100 HP (no weakness -> 100 raw damage, EP=500)
		// Attacker must pick D1. Then D2 (init 4, 500 dmg) hits Immune (1000 HP? make Immune 10 units * 200 HP)
		input := "" +
			"Immune System:\n" +
			"10 units each with 200 hit points with an attack that does 10 fire damage at initiative 5\n" +
			"Infection:\n" +
			"1 unit each with 1 hit points (weak to fire) with an attack that does 1 slashing damage at initiative 1\n" +
			"10 units each with 100 hit points with an attack that does 50 slashing damage at initiative 4\n"

		// Round 1: Immune picks D1 (200 > 100) and kills D1. D2 (EP 500) hits Immune for 500 (kills 2 units, 8 left).
		// Round 2: Immune (EP 80) kills 0 of D2 (80 < 100). D2 kills 2 Immune (6 left).
		// ... Immune never kills any of D2, so D2 wins with 10 units.
		// Contrast: if Immune had picked D2 in R1, D1 would survive R1 and Immune would kill 1 of D2 in R1, then D1 dies in R2 -> D2 would end with 9 units!
		got, err := solveDay24Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10" {
			t.Fatalf("got %q, want %q", got, "10")
		}
	})

	t.Run("target choice tie-breaks by defender effective power then initiative", func(t *testing.T) {
		// Attacker deals equal 100 damage to D1 (EP=50, init 10) and D2 (EP=80, init 1) and D3 (EP=80, init 3).
		// Must pick D3 (EP=80, init 3).
		input := "" +
			"Immune System:\n" +
			"10 units each with 1000 hit points with an attack that does 10 fire damage at initiative 10\n" +
			"Infection:\n" +
			"5 units each with 100 hit points with an attack that does 10 slashing damage at initiative 9\n" +
			"8 units each with 100 hit points with an attack that does 10 slashing damage at initiative 1\n" +
			"8 units each with 100 hit points with an attack that does 10 slashing damage at initiative 3\n"

		groups, err := parseDay24Input(context.Background(), input)
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}
		killed := runDay24Round(groups)
		if killed != 1 {
			t.Fatalf("killed = %d, want 1", killed)
		}
		// D3 (id=3) should be reduced from 8 to 7 units; D1 and D2 untouched.
		for _, g := range groups {
			if g.army == day24Infection && g.id == 3 && g.units != 7 {
				t.Fatalf("expected infection group 3 to have 7 units, got %d", g.units)
			}
			if g.army == day24Infection && g.id == 1 && g.units != 5 {
				t.Fatalf("expected infection group 1 untouched (5 units), got %d", g.units)
			}
			if g.army == day24Infection && g.id == 2 && g.units != 8 {
				t.Fatalf("expected infection group 2 untouched (8 units), got %d", g.units)
			}
		}
	})

	t.Run("zero damage selects no target leaving defender available", func(t *testing.T) {
		// High-EP Immune G1 uses fire; only enemy D1 is immune to fire.
		// G1 must select NO target, so lower-EP Immune G2 (cold) can still select and kill D1.
		input := "" +
			"Immune System:\n" +
			"100 units each with 100 hit points with an attack that does 100 fire damage at initiative 5\n" +
			"10 units each with 100 hit points with an attack that does 10 cold damage at initiative 4\n" +
			"Infection:\n" +
			"1 unit each with 50 hit points (immune to fire) with an attack that does 1 slashing damage at initiative 1\n"

		got, err := solveDay24Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "110" {
			t.Fatalf("got %q, want %q", got, "110")
		}
	})

	t.Run("group killed mid-attack-phase cannot attack", func(t *testing.T) {
		input := "" +
			"Immune System:\n" +
			"10 units each with 10 hit points with an attack that does 10 fire damage at initiative 10\n" +
			"Infection:\n" +
			"10 units each with 10 hit points with an attack that does 1000 slashing damage at initiative 1\n"

		got, err := solveDay24Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "10" {
			t.Fatalf("got %q, want %q", got, "10")
		}
	})

	t.Run("partial damage does not carry over between rounds", func(t *testing.T) {
		// Defender has 10 units * 10 HP. Round 1 deals 75 damage -> 7 killed, 3 units remain at full 10 HP each.
		// Round 2 (with Immune reduced to 1 unit?): instead verify round-by-round directly.
		// Attacker has 5 units * 15 dmg = 75 dmg, init 2. Defender has 10 units * 10 HP, 1 dmg, init 1 (kills 0).
		// Wait: if attacker keeps 75 dmg in R2, it kills all 3 remaining. To test no carry-over,
		// use attacker with 15 units * 5 dmg = 75, and have defender kill 12 units of attacker in R1!
		// Wait: defender attacks after attacker in R1: 10 units -> 3 units * 100 dmg = 300 dmg kills 12 of attacker's 15 units (leaving 3 units * 5 dmg = 15 dmg in R2).
		// With 15 dmg against 3 units * 10 HP: without carry-over -> kills 1 (2 left); WITH 5 carry-over damage -> 15+5=20 would kill 2!
		input := "" +
			"Immune System:\n" +
			"15 units each with 25 hit points with an attack that does 5 fire damage at initiative 2\n" +
			"Infection:\n" +
			"10 units each with 10 hit points with an attack that does 100 slashing damage at initiative 1\n"

		groups, err := parseDay24Input(context.Background(), input)
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}
		// Round 1: Immune (75 dmg) kills 7 Infection -> 3 remain. Infection (300 dmg) kills 12 Immune -> 3 remain.
		runDay24Round(groups)
		if groups[0].units != 3 || groups[1].units != 3 {
			t.Fatalf("after R1 got units (%d, %d), want (3, 3)", groups[0].units, groups[1].units)
		}
		// Round 2: Immune (15 dmg) kills 1 Infection (leaving 2, NOT 1). Infection (200 dmg) kills remaining 3 Immune.
		runDay24Round(groups)
		if groups[1].units != 2 {
			t.Fatalf("after R2 infection units = %d, want 2 (no partial damage carryover)", groups[1].units)
		}
	})

	t.Run("stalemate returns error cleanly", func(t *testing.T) {
		input := "" +
			"Immune System:\n" +
			"10 units each with 100 hit points (immune to slashing) with an attack that does 5 fire damage at initiative 2\n" +
			"Infection:\n" +
			"10 units each with 100 hit points (immune to fire) with an attack that does 5 slashing damage at initiative 1\n"

		_, err := solveDay24Part1(context.Background(), input)
		if err == nil {
			t.Fatalf("expected stalemate error, got nil")
		}
	})

	t.Run("insufficient damage stalemate returns error cleanly", func(t *testing.T) {
		input := "" +
			"Immune System:\n" +
			"1 unit each with 100 hit points with an attack that does 10 fire damage at initiative 2\n" +
			"Infection:\n" +
			"1 unit each with 100 hit points with an attack that does 10 slashing damage at initiative 1\n"

		_, err := solveDay24Part1(context.Background(), input)
		if err == nil {
			t.Fatalf("expected stalemate error, got nil")
		}
	})
}

func TestSolveDay24Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay24Part1(ctx, day24Sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestSolveDay24Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: "   \n\t\n"},
		{name: "missing army header", input: "10 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\n"},
		{name: "missing infection army", input: "Immune System:\n10 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\n"},
		{name: "missing immune army", input: "Infection:\n10 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\n"},
		{name: "empty army section", input: "Immune System:\nInfection:\n10 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\n"},
		{name: "malformed line", input: "Immune System:\nnot a valid group line\nInfection:\n10 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\n"},
		{name: "zero units", input: "Immune System:\n0 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\nInfection:\n10 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\n"},
		{name: "zero hit points", input: "Immune System:\n10 units each with 0 hit points with an attack that does 5 fire damage at initiative 1\nInfection:\n10 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\n"},
		{name: "unknown modifier clause", input: "Immune System:\n10 units each with 10 hit points (strong to fire) with an attack that does 5 fire damage at initiative 1\nInfection:\n10 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\n"},
		{name: "duplicate army section", input: "Immune System:\n10 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\nImmune System:\nInfection:\n10 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay24Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay24Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 24, 2) to be registered")
	}

	got, err := fn(context.Background(), day24Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "51" {
		t.Fatalf("got %q, want %q", got, "51")
	}
}

func TestSolveDay24Part2Sample(t *testing.T) {
	got, err := solveDay24Part2(context.Background(), day24Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "51" {
		t.Fatalf("got %q, want %q", got, "51")
	}

	groups, err := parseDay24Input(context.Background(), day24Sample)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	winner, _, stalemate, err := simulateDay24Boosted(context.Background(), groups, 1569)
	if err != nil {
		t.Fatalf("simulate boost 1569 failed: %v", err)
	}
	if !stalemate && winner == day24ImmuneSystem {
		t.Fatalf("expected boost 1569 not to yield an immune system win")
	}

	round1Groups := slices.Clone(groups)
	for i := range round1Groups {
		if round1Groups[i].army == day24ImmuneSystem {
			round1Groups[i].attackDamage += 1570
		}
	}
	runDay24Round(round1Groups)
	wantAfterR1 := map[[2]int]int64{
		{int(day24ImmuneSystem), 1}: 8,
		{int(day24ImmuneSystem), 2}: 905,
		{int(day24Infection), 1}:    466,
		{int(day24Infection), 2}:    4453,
	}
	for _, g := range round1Groups {
		key := [2]int{int(g.army), g.id}
		if g.units != wantAfterR1[key] {
			t.Fatalf("boost 1570 after round 1 army=%d id=%d units=%d, want %d", g.army, g.id, g.units, wantAfterR1[key])
		}
	}

	winner, remaining, stalemate, err := simulateDay24Boosted(context.Background(), groups, 1570)
	if err != nil {
		t.Fatalf("simulate boost 1570 failed: %v", err)
	}
	if stalemate {
		t.Fatalf("unexpected stalemate at boost 1570")
	}
	if winner != day24ImmuneSystem {
		t.Fatalf("winner = %v, want immune system", winner)
	}
	if remaining != 51 {
		t.Fatalf("remaining = %d, want 51", remaining)
	}
}

func TestSolveDay24Part2SkipsStalemateAndNonMonotonic(t *testing.T) {
	input := "" +
		"Immune System:\n" +
		"10 units each with 10 hit points with an attack that does 5 fire damage at initiative 2\n" +
		"9 units each with 1000 hit points with an attack that does 6 slashing damage at initiative 1\n" +
		"Infection:\n" +
		"1 unit each with 60 hit points (immune to slashing) with an attack that does 100 bludgeoning damage at initiative 3\n"

	groups, err := parseDay24Input(context.Background(), input)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	_, _, stalemate, err := simulateDay24Boosted(context.Background(), groups, 0)
	if err != nil {
		t.Fatalf("simulate boost 0 failed: %v", err)
	}
	if !stalemate {
		t.Fatalf("expected boost 0 to stalemate")
	}

	winner, remaining, stalemate, err := simulateDay24Boosted(context.Background(), groups, 1)
	if err != nil {
		t.Fatalf("simulate boost 1 failed: %v", err)
	}
	if stalemate || winner != day24ImmuneSystem || remaining != 19 {
		t.Fatalf("boost 1 got (winner=%v, remaining=%d, stalemate=%v), want (immune, 19, false)", winner, remaining, stalemate)
	}

	_, _, stalemate, err = simulateDay24Boosted(context.Background(), groups, 5)
	if err != nil {
		t.Fatalf("simulate boost 5 failed: %v", err)
	}
	if !stalemate {
		t.Fatalf("expected boost 5 to stalemate (non-monotonic outcome)")
	}

	got, err := solveDay24Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19" {
		t.Fatalf("got %q, want %q", got, "19")
	}
}

func TestSolveDay24Part2BoostZeroAlreadyWins(t *testing.T) {
	input := "" +
		"Immune System:\n" +
		"20 units each with 100 hit points with an attack that does 60 cold damage at initiative 2\n" +
		"Infection:\n" +
		"10 units each with 100 hit points with an attack that does 50 fire damage at initiative 1\n"

	got, err := solveDay24Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "20" {
		t.Fatalf("got %q, want %q", got, "20")
	}
}

func TestSolveDay24Part2Unwinnable(t *testing.T) {
	t.Run("infection immune to all immune attack types", func(t *testing.T) {
		input := "" +
			"Immune System:\n" +
			"10 units each with 100 hit points with an attack that does 50 fire damage at initiative 2\n" +
			"Infection:\n" +
			"10 units each with 100 hit points (immune to fire) with an attack that does 50 slashing damage at initiative 1\n"

		if _, err := solveDay24Part2(context.Background(), input); err == nil {
			t.Fatalf("expected error for unwinnable immunity scenario, got nil")
		}
	})

	t.Run("infection kills sole immune group at higher initiative in round 1", func(t *testing.T) {
		input := "" +
			"Immune System:\n" +
			"1 unit each with 10 hit points with an attack that does 5 fire damage at initiative 1\n" +
			"Infection:\n" +
			"1 unit each with 10 hit points with an attack that does 100 slashing damage at initiative 2\n"

		if _, err := solveDay24Part2(context.Background(), input); err == nil {
			t.Fatalf("expected error for unwinnable higher-initiative kill scenario, got nil")
		}
	})
}

func TestSolveDay24Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay24Part2(ctx, day24Sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestSolveDay24Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: "   \n\t\n"},
		{name: "malformed line", input: "Immune System:\nnot valid\nInfection:\n10 units each with 10 hit points with an attack that does 5 fire damage at initiative 1\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay24Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
