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
