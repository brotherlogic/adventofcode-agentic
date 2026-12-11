package y2019

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestSolveDay18Part1Examples(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want string
	}{
		{
			name: "example1_simple",
			grid: []string{
				"#########",
				"#b.A.@.a#",
				"#########",
			},
			want: "8",
		},
		{
			name: "example2_choice_between_d_and_e",
			grid: []string{
				"########################",
				"#f.D.E.e.C.b.A.@.a.B.c.#",
				"######################.#",
				"#d.....................#",
				"########################",
			},
			want: "86",
		},
		{
			name: "example3_interleaved",
			grid: []string{
				"########################",
				"#...............b.C.D.f#",
				"#.######################",
				"#.....@.a.B.c.d.A.e.F.g#",
				"########################",
			},
			want: "132",
		},
		{
			name: "example4_quadrants",
			grid: []string{
				"#################",
				"#i.G..c...e..H.p#",
				"########.########",
				"#j.A..b...f..D.o#",
				"########@########",
				"#k.E..a...g..B.n#",
				"########.########",
				"#l.F..d...h..C.m#",
				"#################",
			},
			want: "136",
		},
		{
			name: "example5_corridors",
			grid: []string{
				"########################",
				"#@..............ac.GI.b#",
				"###d#e#f################",
				"###A#B#C################",
				"###g#h#i################",
				"########################",
			},
			want: "81",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Join(tc.grid, "\n")
			got, err := solveDay18Part1(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay18Part1EdgeCases(t *testing.T) {
	t.Run("cyclic_maze_pareto_doors", func(t *testing.T) {
		// Top path @ -> A -> b is shorter (6 steps) but requires A.
		// Bottom path @ -> ... -> b is door-free (10 steps) and unlocks B for key a.
		cyclic := strings.Join([]string{
			"#########",
			"#@..A..b#",
			"#.#.###.#",
			"#.......#",
			"#B#####.#",
			"#a#######",
			"#########",
		}, "\n")
		// From @(1,1):
		//   Top path to b(1,7): (1,1)->(1,2)->A(1,3)->(1,4)->(1,5)->(1,6)->b(1,7) = 6 steps, reqDoors={A}.
		//   Bottom path to b(1,7): (1,1)->(2,1)->(3,1)->...->(3,7)->(2,7)->b(1,7) = 10 steps, reqDoors=0.
		// From b(1,7) to a(5,1):
		//   (1,7)->(2,7)->(3,7)->...->(3,1)->B(4,1)->a(5,1) = 10 steps, reqDoors={B}.
		// Total = 20 steps.
		got, err := solveDay18Part1(context.Background(), cyclic)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "20" {
			t.Fatalf("got %q, want %q", got, "20")
		}
	})

	t.Run("walk_back_through_collected_keys", func(t *testing.T) {
		grid := strings.Join([]string{
			"#######",
			"#c.a.@#",
			"###.###",
			"###b###",
			"#######",
		}, "\n")
		got, err := solveDay18Part1(context.Background(), grid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "8" {
			t.Fatalf("got %q, want %q", got, "8")
		}
	})

	t.Run("zero_keys", func(t *testing.T) {
		grid := strings.Join([]string{
			"#####",
			"#..@#",
			"#####",
		}, "\n")
		got, err := solveDay18Part1(context.Background(), grid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("non_contiguous_keys", func(t *testing.T) {
		grid := strings.Join([]string{
			"#########",
			"#z.A.@.a#",
			"#########",
		}, "\n")
		got, err := solveDay18Part1(context.Background(), grid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "8" {
			t.Fatalf("got %q, want %q", got, "8")
		}
	})

	t.Run("door_without_key_detour_succeeds", func(t *testing.T) {
		grid := strings.Join([]string{
			"#######",
			"#@.Z.a#",
			"#.#.#.#",
			"#.....#",
			"#######",
		}, "\n")
		// @(1,1), Z=(1,3) [no key z], a=(1,5).
		// Direct path blocked by Z; detour via row 3:
		// (1,1)->(2,1)->(3,1)->(3,2)->(3,3)->(3,4)->(3,5)->(2,5)->a(1,5) = 8 steps.
		got, err := solveDay18Part1(context.Background(), grid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "8" {
			t.Fatalf("got %q, want %q", got, "8")
		}
	})

	t.Run("door_without_key_trapping_key_errors", func(t *testing.T) {
		grid := strings.Join([]string{
			"#######",
			"#@.Z.a#",
			"#######",
		}, "\n")
		if _, err := solveDay18Part1(context.Background(), grid); err == nil {
			t.Fatalf("expected error for unreachable key behind unopenable door")
		}
	})

	t.Run("crlf_and_blank_lines", func(t *testing.T) {
		input := "\r\n#########\r\n#b.A.@.a#\r\n#########\r\n\r\n"
		got, err := solveDay18Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "8" {
			t.Fatalf("got %q, want %q", got, "8")
		}
	})
}

func TestSolveDay18Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: "   \n  \r\n "},
		{name: "missing_start", input: "#####\n#a.b#\n#####"},
		{name: "multiple_starts", input: "#####\n#@.@#\n#####"},
		{name: "duplicate_key", input: "#####\n#a@a#\n#####"},
		{name: "invalid_char", input: "#####\n#@.1#\n#####"},
		{name: "unreachable_key", input: "#####\n#@#a#\n#####"},
		{name: "deadlock_doors", input: "#######\n#aB@Ab#\n#######"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay18Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay18Part1(ctx, "#########\n#b.A.@.a#\n#########")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
	})
}

func TestSolveDay18Part1All26KeysPerformance(t *testing.T) {
	// Synthetic 4-quadrant 26-key vault modeled after real AoC Day 18 structure
	// with acyclic cross-branch key/door dependencies across all 26 keys (a-z).
	full26Valid := strings.Join([]string{
		"#######################################################",
		"#y.X.u.T.q.P.m.L.i.H.e.D.a.@.b.A.f.E.j.I.n.M.r.Q.v.U.z#",
		"###########################.###########################",
		"#....w.R.s.N.o.J.k.F.g.B.c...d.C.h.G.l.K.p.O.t.S.x....#",
		"#######################################################",
	}, "\n")

	got, err := solveDay18Part1(context.Background(), full26Valid)
	if err != nil {
		t.Fatalf("unexpected error on 26-key maze: %v", err)
	}
	if got == "" || got == "0" {
		t.Fatalf("unexpected answer %q for 26-key maze", got)
	}
}

func TestSolveDay18Part2Examples(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want string
	}{
		{
			name: "example1_untransformed",
			grid: []string{
				"#######",
				"#a.#Cd#",
				"##...##",
				"##.@.##",
				"##...##",
				"#cB#Ab#",
				"#######",
			},
			want: "8",
		},
		{
			name: "example1_pretransformed",
			grid: []string{
				"#######",
				"#a.#Cd#",
				"##@#@##",
				"#######",
				"##@#@##",
				"#cB#Ab#",
				"#######",
			},
			want: "8",
		},
		{
			name: "example2_wait_for_multiple_keys",
			grid: []string{
				"###############",
				"#d.ABC.#.....a#",
				"######@#@######",
				"###############",
				"######@#@######",
				"#b.....#.....c#",
				"###############",
			},
			want: "24",
		},
		{
			name: "example3_interleaved_robots",
			grid: []string{
				"#############",
				"#DcBa.#.GhKl#",
				"#.###@#@#I###",
				"#e#d#####j#k#",
				"###C#@#@###J#",
				"#fEbA.#.FgHi#",
				"#############",
			},
			want: "32",
		},
		{
			name: "example4_many_choices",
			grid: []string{
				"#############",
				"#g#f.D#..h#l#",
				"#F###e#E###.#",
				"#dCba@#@BcIJ#",
				"#############",
				"#nK.L@#@G...#",
				"#M###N#H###.#",
				"#o#m..#i#jk.#",
				"#############",
			},
			want: "72",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Join(tc.grid, "\n")
			got, err := solveDay18Part2(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay18Part2EdgeCases(t *testing.T) {
	t.Run("zero_keys_untransformed", func(t *testing.T) {
		grid := strings.Join([]string{
			"#####",
			"#...#",
			"#.@.#",
			"#...#",
			"#####",
		}, "\n")
		got, err := solveDay18Part2(context.Background(), grid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("zero_keys_pretransformed", func(t *testing.T) {
		grid := strings.Join([]string{
			"#####",
			"#@#@#",
			"#####",
			"#@#@#",
			"#####",
		}, "\n")
		got, err := solveDay18Part2(context.Background(), grid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("non_contiguous_keys", func(t *testing.T) {
		grid := strings.Join([]string{
			"#######",
			"#a.#.z#",
			"##...##",
			"##.@.##",
			"##...##",
			"#..#Z.#",
			"#######",
		}, "\n")
		got, err := solveDay18Part2(context.Background(), grid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "4" {
			t.Fatalf("got %q, want %q", got, "4")
		}
	})

	t.Run("empty_quadrant", func(t *testing.T) {
		grid := strings.Join([]string{
			"#######",
			"#a.#.b#",
			"##@#@##",
			"#######",
			"##@#@##",
			"#c.#..#",
			"#######",
		}, "\n")
		got, err := solveDay18Part2(context.Background(), grid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "6" {
			t.Fatalf("got %q, want %q", got, "6")
		}
	})

	t.Run("cyclic_quadrant_pareto_doors", func(t *testing.T) {
		// Top-left quadrant has a short path via door A (4 steps from @(2,2) to b(1,1)? Let's trace):
		// Grid (9x7):
		// 0: #########
		// 1: #b.A#..a#
		// 2: #.#@#...#
		// 3: #.......#
		// ... wait, keep 4 quadrants separated with 4 '@'s:
		// 0: ###########
		// 1: #b.A.@#@.a#
		// 2: #.#.###.###
		// 3: #...#.#...#
		// 4: ###########
		// 5: #....@#@..#
		// 6: ###########
		// Top-left @(1,5):
		//   Top path (1,5)->(1,4)->A(1,3)->(1,2)->b(1,1) = 4 steps, reqDoors={A}.
		//   Bottom path (1,5)->(1,4)... wait (1,4) is between A(1,3) and @(1,5):
		//   Put corridor from (1,5) down at col 4:
		// 0: ###########
		// 1: #b.A.@#@.a#
		// 2: #.#.#.#...#
		// 3: #.....#...#
		// 4: ###########
		// 5: #....@#@..#
		// 6: ###########
		// Wait: from @(1,5), only left neighbor is (1,4) if (2,5) is '#'. Make (2,5) '.'!
		// Top-left:
		// 0: ###########
		// 1: #b.A.@#@.a#
		// 2: #.#.#.#...#
		// 3: #.....#...#
		// Wait: col 5 has (2,5)='#'? Let's make col 5 open: (2,5)='.' -> from (1,5) go down (2,5)->(3,5)->(3,4)->(3,3)->(3,2)->(3,1)->(2,1)->b(1,1) = 8 steps, reqDoors=0!
		// And top-right @(1,7) -> (1,8) -> a(1,9) = 2 steps, reqDoors=0.
		// Total = 2 + 8 = 10 steps (vs top path needing A first, which still works in 2 + 4 = 6 if a unlocked A!).
		// Wait: to force Pareto door-free path, make key a behind door B!
		// Bottom-left @(5,5) -> B(5,4) -> a(5,3) = 2 steps, reqDoors={B}.
		// Top-left @(1,5) -> b(1,1) via bottom door-free path = 8 steps; top path via A = 4 steps (if A exists).
		// With top-right having no keys, A is never unlocked unless a is collected, and a requires B!
		grid := strings.Join([]string{
			"###########",
			"#b.A.@#@..#",
			"#.#.#.#...#",
			"#.........#",
			"###########",
			"#a.B.@#@..#",
			"###########",
		}, "\n")
		// Wait: row 3 has no '#' in col 6, so top-left and top-right connect; let's put '#' at (3,6):
		grid = strings.Join([]string{
			"###########",
			"#b.A.@#@..#",
			"#.#.#.#...#",
			"#.....#...#",
			"###########",
			"#a.B.@#@..#",
			"###########",
		}, "\n")
		// Top-left @(1,5): (1,5)->(2,5)->(3,5)->(3,4)->(3,3)->(3,2)->(3,1)->(2,1)->b(1,1) = 8 steps (reqDoors=0).
		// Wait: (1,5)->(1,4)->(2,4) is '#' in row 2? Row 2 is "#.#.#.#...#", so (2,4) is '.', wait:
		// idx: 0:# 1:. 2:# 3:. 4:# 5:. 6:#
		// Let's trace indices of "#.#.#.#...#": 0:#, 1:., 2:#, 3:., 4:#, 5:., 6:#.
		// So (2,5) is '.', (2,4) is '#', (2,3) is '.', (2,2) is '#', (2,1) is '.'.
		// From @(1,5):
		//   Top path: (1,5)->(1,4)->A(1,3)->(1,2)->b(1,1) = 4 steps, reqDoors={A}.
		//   Bottom path: (1,5)->(2,5)->(3,5)->(3,4)->(3,3)->(3,2)->(3,1)->(2,1)->b(1,1) = 8 steps, reqDoors=0.
		// Then b unlocks B.
		// Bottom-left @(5,5): (5,5)->(5,4)->B(5,3)->(5,2)->a(5,1) = 4 steps, reqDoors={B}.
		// Total = 8 + 4 = 12 steps.
		got, err := solveDay18Part2(context.Background(), grid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12" {
			t.Fatalf("got %q, want %q", got, "12")
		}
	})

	t.Run("shared_component_robots", func(t *testing.T) {
		grid := strings.Join([]string{
			"###########",
			"#a.@...@.b#",
			"###########",
			"#c.@...@.d#",
			"###########",
		}, "\n")
		got, err := solveDay18Part2(context.Background(), grid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "8" {
			t.Fatalf("got %q, want %q", got, "8")
		}
	})

	t.Run("crlf_and_blank_lines", func(t *testing.T) {
		input := "\r\n#######\r\n#a.#Cd#\r\n##...##\r\n##.@.##\r\n##...##\r\n#cB#Ab#\r\n#######\r\n\r\n"
		got, err := solveDay18Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "8" {
			t.Fatalf("got %q, want %q", got, "8")
		}
	})
}

func TestSolveDay18Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: "   \n  \r\n "},
		{name: "missing_start", input: "#####\n#a.b#\n#####"},
		{name: "two_starts", input: "#####\n#@.@#\n#####"},
		{name: "three_starts", input: "#####\n#@.@#\n#@..#\n#####"},
		{name: "five_starts", input: "#####\n#@.@#\n#.@.#\n#@.@#\n#####"},
		{name: "single_start_at_edge", input: "###\n#@#\n###"},
		{name: "single_start_non_dot_neighbor", input: "#####\n#a..#\n#.@.#\n#...#\n#####"},
		{name: "duplicate_key", input: "#####\n#a@a#\n#####"},
		{name: "invalid_char", input: "#####\n#@.1#\n#####"},
		{name: "unreachable_key", input: "#######\n#a.#Cd#\n##@#@##\n#######\n##@#@##\n#cB#Ab#\n###.###\n###e###\n#######"},
		{name: "cross_quadrant_deadlock", input: "#######\n#aB#..#\n##@#@##\n#######\n##@#@##\n#bA#..#\n#######"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay18Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay18Part2(ctx, "#######\n#a.#Cd#\n##...##\n##.@.##\n##...##\n#cB#Ab#\n#######")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
	})
}

func TestSolveDay18Part2All26KeysPerformance(t *testing.T) {
	// Synthetic 4-quadrant 26-key single-@ vault with acyclic cross-quadrant key/door dependencies.
	full26Valid := strings.Join([]string{
		"#############################",
		"#.mLiHeDa.....#....AbEfIjMn.#",
		"#PqTuXy#.............#zYvUrQ#",
		"#############.@.#############",
		"#NoRsVw#.............#xWtSpO#",
		"#.kJgFcB......#......CdGhKl.#",
		"#############################",
	}, "\n")

	got, err := solveDay18Part2(context.Background(), full26Valid)
	if err != nil {
		t.Fatalf("unexpected error on 26-key maze: %v", err)
	}
	if got == "" || got == "0" {
		t.Fatalf("unexpected answer %q for 26-key maze", got)
	}
}
