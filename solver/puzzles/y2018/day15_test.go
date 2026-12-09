package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay15Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 15, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 15, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part1Movement(t *testing.T) {
	initial := "" +
		"#########\n" +
		"#G..G..G#\n" +
		"#.......#\n" +
		"#.......#\n" +
		"#G..E..G#\n" +
		"#.......#\n" +
		"#.......#\n" +
		"#G..G..G#\n" +
		"#########\n"

	wantRounds := []string{
		"" +
			"#########\n" +
			"#.G...G.#\n" +
			"#...G...#\n" +
			"#...E..G#\n" +
			"#.G.....#\n" +
			"#.......#\n" +
			"#G..G..G#\n" +
			"#.......#\n" +
			"#########\n",
		"" +
			"#########\n" +
			"#..G.G..#\n" +
			"#...G...#\n" +
			"#.G.E.G.#\n" +
			"#.......#\n" +
			"#G..G..G#\n" +
			"#.......#\n" +
			"#.......#\n" +
			"#########\n",
		"" +
			"#########\n" +
			"#.......#\n" +
			"#..GGG..#\n" +
			"#..GEG..#\n" +
			"#G..G...#\n" +
			"#......G#\n" +
			"#.......#\n" +
			"#.......#\n" +
			"#########\n",
	}

	arena, err := parseDay15Input(initial)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	for i, want := range wantRounds {
		ended, progressed := stepDay15Round(arena)
		if ended {
			t.Fatalf("round %d ended unexpectedly", i+1)
		}
		if !progressed {
			t.Fatalf("round %d made no progress", i+1)
		}
		got := renderDay15(arena)
		if got != want {
			t.Fatalf("after round %d:\ngot:\n%s\nwant:\n%s", i+1, got, want)
		}
	}
}

func TestDay15Part1PathTieBreaking(t *testing.T) {
	t.Run("destination_reading_order_tiebreak", func(t *testing.T) {
		input := "" +
			"#######\n" +
			"#E..G.#\n" +
			"#...#.#\n" +
			"#.G.#G#\n" +
			"#######\n"

		arena, err := parseDay15Input(input)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}

		// Unit 0 is the Elf at (1, 1). Nearest reachable in-range squares are at distance 2:
		// (1,3), (2,2), (3,1) -> chosen is (1,3) first in reading order, so Elf steps right to (1,2).
		ended, progressed := stepDay15Round(arena)
		if ended || !progressed {
			t.Fatalf("expected round 1 to progress without ending, got ended=%v progressed=%v", ended, progressed)
		}

		elf := arena.units[0]
		wantPos := 1*arena.cols + 2
		if elf.pos != wantPos {
			t.Fatalf("elf moved to pos %d (row=%d, col=%d), want pos %d (row=1, col=2)",
				elf.pos, elf.pos/arena.cols, elf.pos%arena.cols, wantPos)
		}
	})

	t.Run("first_step_reading_order_tiebreak", func(t *testing.T) {
		input := "" +
			"#######\n" +
			"#.E...#\n" +
			"#.....#\n" +
			"#...G.#\n" +
			"#######\n"

		arena, err := parseDay15Input(input)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}

		// Elf at (1, 2) chooses (2, 4) over (3, 3), with equal shortest paths via (1, 3) and (2, 2).
		// Reading order picks first step (1, 3).
		ended, progressed := stepDay15Round(arena)
		if ended || !progressed {
			t.Fatalf("expected round 1 to progress without ending, got ended=%v progressed=%v", ended, progressed)
		}

		elf := arena.units[0]
		wantPos := 1*arena.cols + 3
		if elf.pos != wantPos {
			t.Fatalf("elf moved to pos %d (row=%d, col=%d), want pos %d (row=1, col=3)",
				elf.pos, elf.pos/arena.cols, elf.pos%arena.cols, wantPos)
		}
	})
}

func TestDay15Part1AttackTieBreaking(t *testing.T) {
	input := "" +
		"G....\n" +
		"..G..\n" +
		"..EG.\n" +
		"..G..\n" +
		"...G.\n"

	arena, err := parseDay15Input(input)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	// Units in reading order:
	// 0: G at (0,0) -> HP 9
	// 1: G at (1,2) -> HP 4
	// 2: E at (2,2) -> HP 200
	// 3: G at (2,3) -> HP 2
	// 4: G at (3,2) -> HP 2
	// 5: G at (4,3) -> HP 1
	arena.units[0].hp = 9
	arena.units[1].hp = 4
	arena.units[3].hp = 2
	arena.units[4].hp = 2
	arena.units[5].hp = 1

	ended, progressed := stepDay15Round(arena)
	if ended || !progressed {
		t.Fatalf("expected round 1 to progress without ending, got ended=%v progressed=%v", ended, progressed)
	}

	if arena.units[3].alive {
		t.Fatalf("expected right goblin at (2,3) to be killed, still alive with hp=%d", arena.units[3].hp)
	}
	if arena.unitAt[2*arena.cols+3] != -1 {
		t.Fatalf("expected (2,3) to be vacated after goblin death, got unitAt=%d", arena.unitAt[2*arena.cols+3])
	}
	if !arena.units[1].alive || arena.units[1].hp != 4 {
		t.Fatalf("expected top goblin at (1,2) untouched with hp=4, got alive=%v hp=%d", arena.units[1].alive, arena.units[1].hp)
	}
	if !arena.units[4].alive || arena.units[4].hp != 2 {
		t.Fatalf("expected bottom goblin at (3,2) untouched with hp=2, got alive=%v hp=%d", arena.units[4].alive, arena.units[4].hp)
	}
}

func TestDay15Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 15, 1) to be registered")
	}

	sampleMain := "" +
		"#######\n" +
		"#.G...#\n" +
		"#...EG#\n" +
		"#.#.#G#\n" +
		"#..G#E#\n" +
		"#.....#\n" +
		"#######\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample_main",
			input: sampleMain,
			want:  "27730",
		},
		{
			name: "sample_2",
			input: "" +
				"#######\n" +
				"#G..#E#\n" +
				"#E#E.E#\n" +
				"#G.##.#\n" +
				"#...#E#\n" +
				"#...E.#\n" +
				"#######\n",
			want: "36334",
		},
		{
			name: "sample_3",
			input: "" +
				"#######\n" +
				"#E..EG#\n" +
				"#.#G.E#\n" +
				"#E.##E#\n" +
				"#G..#.#\n" +
				"#..E#.#\n" +
				"#######\n",
			want: "39514",
		},
		{
			name: "sample_4",
			input: "" +
				"#######\n" +
				"#E.G#.#\n" +
				"#.#G..#\n" +
				"#G.#.G#\n" +
				"#G..#.#\n" +
				"#...E.#\n" +
				"#######\n",
			want: "27755",
		},
		{
			name: "sample_5",
			input: "" +
				"#######\n" +
				"#.E...#\n" +
				"#.#..G#\n" +
				"#.###.#\n" +
				"#E#G#G#\n" +
				"#...#G#\n" +
				"#######\n",
			want: "28944",
		},
		{
			name: "sample_6",
			input: "" +
				"#########\n" +
				"#G......#\n" +
				"#.E.#...#\n" +
				"#..##..G#\n" +
				"#...##..#\n" +
				"#...#...#\n" +
				"#.G...G.#\n" +
				"#.....G.#\n" +
				"#########\n",
			want: "18740",
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n\r\n" +
				"#######\r\n" +
				"#.G...#\r\n" +
				"#...EG#\r\n" +
				"#.#.#G#\r\n" +
				"#..G#E#\r\n" +
				"#.....#\r\n" +
				"#######\r\n\r\n",
			want: "27730",
		},
		{
			name:  "single_faction_no_targets",
			input: "###\n#E#\n###\n",
			want:  "0",
		},
		{
			// E(200) vs G(200): 66 rounds -> both at 2 HP; round 67 E kills G (G is skipped, round completes).
			// Round 68 starts and E finds no targets -> 67 * 2 = 134.
			name:  "last_unit_completes_round",
			input: "####\n#EG#\n####\n",
			want:  "134",
		},
		{
			// E1(200), G(200), E2(200): G takes 6 dmg/round; after 33 rounds G=2, E1=101, E2=200.
			// Round 34: E1 kills G, then E2 takes its turn and finds no targets -> 33 * (101+200) = 9933.
			name:  "non_last_unit_ends_mid_round",
			input: "#####\n#EGE#\n#####\n",
			want:  "9933",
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
}

func TestDay15Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 15, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \r\n\t "},
		{name: "jagged_rows", input: "####\n#E#\n####\n"},
		{name: "invalid_char", input: "###\n#X#\n###\n"},
		{name: "no_units", input: "###\n#.#\n###\n"},
		{name: "interior_blank_line", input: "###\n\n#E#\n###\n"},
		{name: "walled_off_stalemate", input: "#####\n#E#G#\n#####\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err == nil {
				t.Fatalf("expected error for invalid input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay15Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 15, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	input := "#######\n#.G...#\n#...EG#\n#.#.#G#\n#..G#E#\n#.....#\n#######\n"
	if _, err := fn(ctx, input); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay15Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 15, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 15, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 15, 2) to be registered")
	}

	sampleMain := "" +
		"#######\n" +
		"#.G...#\n" +
		"#...EG#\n" +
		"#.#.#G#\n" +
		"#..G#E#\n" +
		"#.....#\n" +
		"#######\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample_main",
			input: sampleMain,
			want:  "4988",
		},
		{
			name: "sample_3",
			input: "" +
				"#######\n" +
				"#E..EG#\n" +
				"#.#G.E#\n" +
				"#E.##E#\n" +
				"#G..#.#\n" +
				"#..E#.#\n" +
				"#######\n",
			want: "31284",
		},
		{
			name: "sample_4",
			input: "" +
				"#######\n" +
				"#E.G#.#\n" +
				"#.#G..#\n" +
				"#G.#.G#\n" +
				"#G..#.#\n" +
				"#...E.#\n" +
				"#######\n",
			want: "3478",
		},
		{
			name: "sample_5",
			input: "" +
				"#######\n" +
				"#.E...#\n" +
				"#.#..G#\n" +
				"#.###.#\n" +
				"#E#G#G#\n" +
				"#...#G#\n" +
				"#######\n",
			want: "6474",
		},
		{
			name: "sample_6",
			input: "" +
				"#########\n" +
				"#G......#\n" +
				"#.E.#...#\n" +
				"#..##..G#\n" +
				"#...##..#\n" +
				"#...#...#\n" +
				"#.G...G.#\n" +
				"#.....G.#\n" +
				"#########\n",
			want: "1140",
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n\r\n" +
				"#######\r\n" +
				"#.G...#\r\n" +
				"#...EG#\r\n" +
				"#.#.#G#\r\n" +
				"#..G#E#\r\n" +
				"#.....#\r\n" +
				"#######\r\n\r\n",
			want: "4988",
		},
		{
			name:  "min_attack_power_is_four",
			input: "####\n#EG#\n####\n",
			want:  "2650",
		},
		{
			name:  "single_faction_elves_only",
			input: "###\n#E#\n###\n",
			want:  "0",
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
}

func TestDay15Part2MinAttackDetails(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantAtk int
		wantRnd int
		wantHP  int
	}{
		{
			name: "sample_main",
			input: "" +
				"#######\n" +
				"#.G...#\n" +
				"#...EG#\n" +
				"#.#.#G#\n" +
				"#..G#E#\n" +
				"#.....#\n" +
				"#######\n",
			wantAtk: 15,
			wantRnd: 29,
			wantHP:  172,
		},
		{
			name: "sample_3",
			input: "" +
				"#######\n" +
				"#E..EG#\n" +
				"#.#G.E#\n" +
				"#E.##E#\n" +
				"#G..#.#\n" +
				"#..E#.#\n" +
				"#######\n",
			wantAtk: 4,
			wantRnd: 33,
			wantHP:  948,
		},
		{
			name: "sample_4",
			input: "" +
				"#######\n" +
				"#E.G#.#\n" +
				"#.#G..#\n" +
				"#G.#.G#\n" +
				"#G..#.#\n" +
				"#...E.#\n" +
				"#######\n",
			wantAtk: 15,
			wantRnd: 37,
			wantHP:  94,
		},
		{
			name: "sample_5",
			input: "" +
				"#######\n" +
				"#.E...#\n" +
				"#.#..G#\n" +
				"#.###.#\n" +
				"#E#G#G#\n" +
				"#...#G#\n" +
				"#######\n",
			wantAtk: 12,
			wantRnd: 39,
			wantHP:  166,
		},
		{
			name: "sample_6",
			input: "" +
				"#########\n" +
				"#G......#\n" +
				"#.E.#...#\n" +
				"#..##..G#\n" +
				"#...##..#\n" +
				"#...#...#\n" +
				"#.G...G.#\n" +
				"#.....G.#\n" +
				"#########\n",
			wantAtk: 34,
			wantRnd: 30,
			wantHP:  38,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			arena, err := parseDay15Input(tc.input)
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}
			gotAtk, gotRnd, gotHP, err := findMinElfAttackOutcome(context.Background(), arena)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotAtk != tc.wantAtk || gotRnd != tc.wantRnd || gotHP != tc.wantHP {
				t.Fatalf("got (atk=%d, rounds=%d, hp=%d), want (atk=%d, rounds=%d, hp=%d)",
					gotAtk, gotRnd, gotHP, tc.wantAtk, tc.wantRnd, tc.wantHP)
			}
		})
	}
}

func TestDay15Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 15, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \r\n\t "},
		{name: "jagged_rows", input: "####\n#E#\n####\n"},
		{name: "invalid_char", input: "###\n#X#\n###\n"},
		{name: "no_units", input: "###\n#.#\n###\n"},
		{name: "interior_blank_line", input: "###\n\n#E#\n###\n"},
		{name: "walled_off_stalemate", input: "#####\n#E#G#\n#####\n"},
		{name: "no_elves", input: "###\n#G#\n###\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err == nil {
				t.Fatalf("expected error for invalid input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay15Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 15, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	input := "#######\n#.G...#\n#...EG#\n#.#.#G#\n#..G#E#\n#.....#\n#######\n"
	if _, err := fn(ctx, input); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
