package y2019

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func buildDay15MazeProgram(t *testing.T, rows []string) string {
	t.Helper()
	if len(rows) == 0 || len(rows[0]) == 0 {
		t.Fatalf("empty maze")
	}

	origW := len(rows[0])
	W := origW + 2
	H := len(rows) + 2

	grid := make([]int64, W*H)
	startPos := int64(-1)

	for r, row := range rows {
		if len(row) != origW {
			t.Fatalf("row %d length %d != %d", r, len(row), origW)
		}
		for c := 0; c < origW; c++ {
			idx := (r+1)*W + (c + 1)
			switch row[c] {
			case '#':
				grid[idx] = 0
			case '.':
				grid[idx] = 1
			case 'D':
				grid[idx] = 1
				if startPos != -1 {
					t.Fatalf("multiple start positions in maze")
				}
				startPos = int64(idx)
			case 'O':
				grid[idx] = 2
			default:
				t.Fatalf("unexpected maze char %q at (%d,%d)", row[c], r, c)
			}
		}
	}
	if startPos == -1 {
		t.Fatalf("missing start position 'D' in maze")
	}

	prog := []int64{
		3, 43,
		9, 43,
		2101, 0, 48, 44,
		1002, 43, -1, 45,
		9, 45,
		1, 42, 44, 46,
		9, 46,
		2101, 0, 53, 47,
		1002, 46, -1, 45,
		9, 45,
		4, 47,
		1006, 47, 0,
		1001, 46, 0, 42,
		1105, 1, 0,
		startPos, 0, 0, 0, 0, 0, 0, int64(-W), int64(W), -1, 1,
	}
	prog = append(prog, grid...)

	parts := make([]string, len(prog))
	for i, v := range prog {
		parts[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, ",")
}

func TestDay15Part1SpecExampleAndDirections(t *testing.T) {
	t.Run("spec example layout", func(t *testing.T) {
		prog := buildDay15MazeProgram(t, []string{
			"####",
			"#D.#",
			"O.##",
			"####",
		})
		got, err := solveDay15Part1(context.Background(), prog)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2" {
			t.Fatalf("got %q, want %q", got, "2")
		}
	})

	dirCases := []struct {
		name string
		rows []string
	}{
		{
			name: "oxygen immediately north",
			rows: []string{"O", "D"},
		},
		{
			name: "oxygen immediately south",
			rows: []string{"D", "O"},
		},
		{
			name: "oxygen immediately west",
			rows: []string{"OD"},
		},
		{
			name: "oxygen immediately east",
			rows: []string{"DO"},
		},
	}

	for _, tc := range dirCases {
		t.Run(tc.name, func(t *testing.T) {
			prog := buildDay15MazeProgram(t, tc.rows)
			got, err := solveDay15Part1(context.Background(), prog)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "1" {
				t.Fatalf("got %q, want %q", got, "1")
			}
		})
	}
}

func TestDay15Part1MazesAndShortestPath(t *testing.T) {
	t.Run("cycles choose shortest path", func(t *testing.T) {
		// Short path: D -> right -> down -> down -> O (4 steps)
		// Long path: D -> down -> down -> left -> ... or around loop (8+ steps)
		prog := buildDay15MazeProgram(t, []string{
			"#####",
			"#D..#",
			"#.#.#",
			"#..O#",
			"#####",
		})
		// Distances from D(1,1):
		// (1,1)=0 -> (2,1)=1 -> (3,1)=2 -> (3,2)=3 -> (3,3)=O => 4
		// (1,1)=0 -> (1,2)=1 -> (1,3)=2 -> (2,3)=3 -> (3,3)=O => 4
		got, err := solveDay15Part1(context.Background(), prog)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "4" {
			t.Fatalf("got %q, want %q", got, "4")
		}
	})

	t.Run("asymmetric cycle picks strictly shorter route", func(t *testing.T) {
		// Short route from D(0,0) via east->south->south->west->south? Let's make a clear 3-step vs 9-step loop:
		// Row 0: . . . . .
		// Row 1: . # # # .
		// Row 2: D . O # .
		// Row 3: . # # # .
		// Row 4: . . . . .
		// Wait: D(2,0) -> (2,1) -> O(2,2) is 2 steps; around top/bottom is blocked on right.
		// Better:
		// D . . . .
		// . # # # .
		// O # # # .
		// . . . . .
		// D(0,0) -> (1,0) [blocked below] -> ... wait: D(0,0) -> (0,1) -> O(0,2) is 2 steps,
		// whereas D(0,0) -> (1,0) -> (2,0) -> (3,0) -> (4,0) -> (4,1) -> (4,2) -> (4,3) -> (3,3) -> (2,3) -> (1,3) -> (0,3) -> O(0,2) is 12 steps.
		// Even better, make short route 4 steps and long route 10 steps:
		prog := buildDay15MazeProgram(t, []string{
			"D....",
			".###.",
			".#O#.",
			"...#.",
			"....#",
		})
		// Wait: O at (2,2) is surrounded by # above, left, right, and . below at (2,3):
		// Route via left: D(0,0)->(0,1)->(0,2)->(0,3)->(1,3)->(2,3)->O(2,2) = 6 steps
		// Route via right: D(0,0)->(1,0)->(2,0)->(3,0)->(4,0)->(4,1)->(4,2)->(4,3) (blocked from (2,3) by # at (3,3)).
		// Let's open (3,3):
		// D....
		// .###.
		// .#O#.
		// .....
		// Route via left: (0,0)->(0,1)->(0,2)->(0,3)->(1,3)->(2,3)->O(2,2) = 6 steps
		// Route via right: (0,0)->(1,0)->(2,0)->(3,0)->(4,0)->(4,1)->(4,2)->(4,3)->(3,3)->(2,3)->O(2,2) = 10 steps
		prog = buildDay15MazeProgram(t, []string{
			"D....",
			".###.",
			".#O#.",
			".....",
		})
		got, err := solveDay15Part1(context.Background(), prog)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "6" {
			t.Fatalf("got %q, want %q", got, "6")
		}
	})

	t.Run("winding maze with dead ends", func(t *testing.T) {
		prog := buildDay15MazeProgram(t, []string{
			"D.#....",
			".#..##.",
			"...#...",
			"###.##.",
			"..O..#.",
		})
		// Let's trace shortest path in 0-indexed (r,c):
		// D=(0,0)
		// (1,0)=1
		// (2,0)=2 -> (2,1)=3 -> (2,2)=4 -> (1,2)=5 -> (1,3)=6 -> (0,3)=7 -> (0,4)=8 -> (0,5)=9 -> (0,6)=10
		// -> (1,6)=11 -> (2,6)=12 -> (2,5)=13 -> (2,4)=14 -> (3,3)? wait (3,3) is '.':
		// Wait: (2,2)=4, (3,3) is diagonal, not reachable directly.
		// From (2,4)=14 -> (3,4) is '#'! Wait: row 3 is "###.##." -> c=0:#,1:#,2:#,3:.,4:#,5:#,6:.
		// So (3,3)='.', (3,6)='.'.
		// From (2,6)=12 -> (3,6)=13 -> (4,6)=14 (dead end, (4,5)='#').
		// Wait: (3,3) is connected to what? Above (3,3) is (2,3)='#', left is (3,2)='#', right is (3,4)='#', below is (4,3)='.'!
		// Good thing we traced it! Let's open (2,3) or (3,4) so O at (4,2) is reachable:
		// Row 0: D.#....
		// Row 1: .#..##.
		// Row 2: ...#...
		// Row 3: ###..#.
		// Row 4: ..O..#.
		// Trace:
		// D(0,0)->(1,0)[1]->(2,0)[2]->(2,1)[3]->(2,2)[4]->(1,2)[5]->(1,3)[6]->(0,3)[7]->(0,4)[8]->(0,5)[9]->(0,6)[10]->(1,6)[11]->(2,6)[12]->(2,5)[13]->(2,4)[14]->(3,4)[15]->(3,3)[16]->(4,3)[17]->O(4,2)[18].
		// Also check (4,4) is '.' -> (3,4)[15]->(4,4)[16]->(4,3)[17]->O(4,2)[18]. Both 18!
		prog = buildDay15MazeProgram(t, []string{
			"D.#....",
			".#..##.",
			"...#...",
			"###..#.",
			"..O..#.",
		})
		got, err := solveDay15Part1(context.Background(), prog)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "18" {
			t.Fatalf("got %q, want %q", got, "18")
		}
	})
}

func TestDay15Part1VMStateIsolationSparseHighMemoryAnd64Bit(t *testing.T) {
	// Program verifies:
	// - 64-bit arithmetic and sparse high memory (addr 50000 in VM extra map)
	// - Cloned BFS VMs do not alias each other's extra map or mem slice.
	//
	// Behavior:
	// At start, mem[50000] = 10^18.
	// First command:
	//   - If cmd == 1 (north): increments mem[50000] by 1, outputs 1 (moved).
	//     On subsequent step from north: if mem[50000] == 10^18 + 1 and cmd == 4 (east), outputs 2 (oxygen).
	//     Otherwise outputs 0 (wall).
	//   - If cmd == 2 (south): increments mem[50000] by 100, outputs 1 (moved).
	//     If BFS aliased extra map, north branch's check mem[50000] == 10^18 + 1 would fail!
	//   - Any other first cmd: outputs 0.
	prog := strings.Join([]string{
		// 0: mem[50000] = 1000000000 * 1000000000
		"1102,1000000000,1000000000,50000",
		// 4: read first cmd into mem[60]
		"3,60",
		// 6: if cmd == 1 jump to 20
		"1008,60,1,61",
		"1005,61,20",
		// 12: if cmd == 2 jump to 40
		"1008,60,2,61",
		"1005,61,40",
		// 18: output 0 and halt (unreachable if loop, wait: wall shouldn't halt, jump back to 4)
		"104,0",
		// Wait: adjust jump addresses cleanly by padding or computing exact indices!
	}, ",")
	_ = prog

	// Exact address layout:
	// 0:  1102, 1000000000, 1000000000, 50000  (len 4 -> ip 4)
	// 4:  3, 80                                (read first cmd -> mem[80], len 2 -> ip 6)
	// 6:  1008, 80, 1, 81                      (len 4 -> ip 10)
	// 10: 1005, 81, 25                         (if cmd==1 -> ip 25, len 3 -> ip 13)
	// 13: 1008, 80, 2, 81                      (len 4 -> ip 17)
	// 17: 1005, 81, 50                         (if cmd==2 -> ip 50, len 3 -> ip 20)
	// 20: 104, 0                               (output 0, len 2 -> ip 22)
	// 22: 1105, 1, 4                           (jump to 4, len 3 -> ip 25)
	//
	// 25: 1, 50000, 82, 50000                  (mem[50000] += mem[82](=1), len 4 -> ip 29)
	// 29: 104, 1                               (output 1, len 2 -> ip 31)
	// 31: 3, 80                                (read second cmd, len 2 -> ip 33)
	// 33: 1008, 80, 4, 81                      (cmd==4?, len 4 -> ip 37)
	// 37: 1006, 81, 47                         (if not 4 -> ip 47, len 3 -> ip 40)
	// 40: 8, 50000, 83, 81                     (mem[50000] == mem[83](=10^18+1)?, len 4 -> ip 44)
	// 44: 1005, 81, 60                         (if equal -> ip 60, len 3 -> ip 47)
	// 47: 104, 0                               (output 0, len 2 -> ip 49)
	// 49: 99                                   (halt - only after wall/unused) -> wait: better jump to 31!
	// Let's jump 49->31: 1105, 1, 31? Wait: ip 49,50,51 overlaps 50!
	// Put south branch at 55 and oxygen at 70!
	//
	// Let's re-index cleanly:
	// 0..3:   1102, 1000000000, 1000000000, 50000
	// 4..5:   3, 80
	// 6..9:   1008, 80, 1, 81
	// 10..12: 1005, 81, 25
	// 13..16: 1008, 80, 2, 81
	// 17..19: 1005, 81, 55
	// 20..21: 104, 0
	// 22..24: 1105, 1, 4
	//
	// North branch (at 25):
	// 25..28: 1, 50000, 82, 50000              (mem[82] = 1)
	// 29..30: 104, 1
	// 31..32: 3, 80
	// 33..36: 1008, 80, 4, 81
	// 37..39: 1006, 81, 47
	// 40..43: 8, 50000, 83, 81                 (mem[83] = 1000000000000000001)
	// 44..46: 1005, 81, 70
	// 47..48: 104, 0
	// 49..51: 1105, 1, 31
	// 52..54: 99, 0, 0
	//
	// South branch (at 55):
	// 55..58: 1, 50000, 84, 50000              (mem[84] = 100)
	// 59..60: 104, 1
	// 61..62: 3, 80
	// 63..64: 104, 0
	// 65..67: 1105, 1, 61
	// 68..69: 99, 0
	//
	// Oxygen (at 70):
	// 70..71: 104, 2
	// 72:     99
	// 73..79: 0,0,0,0,0,0,0
	// 80..84: 0, 0, 1, 1000000000000000001, 100
	sparseProg := strings.Join([]string{
		"1102,1000000000,1000000000,50000",
		"3,80",
		"1008,80,1,81",
		"1005,81,25",
		"1008,80,2,81",
		"1005,81,55",
		"104,0",
		"1105,1,4",
		// 25:
		"1,50000,82,50000",
		"104,1",
		"3,80",
		"1008,80,4,81",
		"1006,81,47",
		"8,50000,83,81",
		"1005,81,70",
		"104,0",
		"1105,1,31",
		"99,0,0",
		// 55:
		"1,50000,84,50000",
		"104,1",
		"3,80",
		"104,0",
		"1105,1,61",
		"99,0",
		// 70:
		"104,2",
		"99",
		"0,0,0,0,0,0,0",
		"0,0,1,1000000000000000001,100",
	}, ",")

	got, err := solveDay15Part1(context.Background(), sparseProg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestDay15Part1Errors(t *testing.T) {
	t.Run("unreachable oxygen in enclosed room", func(t *testing.T) {
		prog := buildDay15MazeProgram(t, []string{
			"###",
			"#D#",
			"###",
		})
		if _, err := solveDay15Part1(context.Background(), prog); err == nil {
			t.Fatalf("expected error for unreachable oxygen, got nil")
		}
	})

	t.Run("unreachable oxygen separated by wall", func(t *testing.T) {
		prog := buildDay15MazeProgram(t, []string{
			"D.#O",
		})
		if _, err := solveDay15Part1(context.Background(), prog); err == nil {
			t.Fatalf("expected error for unreachable oxygen, got nil")
		}
	})

	errorPrograms := []struct {
		name string
		prog string
	}{
		{name: "empty input", prog: "   \n"},
		{name: "malformed integer", prog: "1,abc,99"},
		{name: "immediate halt", prog: "99"},
		{name: "invalid status 3", prog: "3,10,104,3,99"},
		{name: "invalid status -1", prog: "3,10,104,-1,99"},
		{name: "multiple inputs before output", prog: "3,50,3,50,99"},
		{name: "output before input", prog: "104,1,99"},
		{name: "invalid opcode", prog: "3,10,77,99"},
		{name: "negative instruction", prog: "3,10,-5"},
		{name: "negative jump target", prog: "3,10,1105,1,-1"},
	}

	for _, tc := range errorPrograms {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay15Part1(context.Background(), tc.prog); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		prog := buildDay15MazeProgram(t, []string{"DO"})
		_, err := solveDay15Part1(ctx, prog)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestDay15Part1RegistryLookup(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 15, 1) to be registered")
	}

	prog := buildDay15MazeProgram(t, []string{
		"####",
		"#D.#",
		"O.##",
		"####",
	})
	got, err := fn(context.Background(), prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestDay15Part2SpecExample(t *testing.T) {
	cases := []struct {
		name string
		rows []string
	}{
		{
			name: "spec layout with droid top-left",
			rows: []string{
				"D.##",
				".#..",
				".O.#",
			},
		},
		{
			name: "spec layout with droid right branch",
			rows: []string{
				"..##",
				".#.D",
				".O.#",
			},
		},
		{
			name: "spec layout with droid bottom-left",
			rows: []string{
				"..##",
				".#..",
				"DO.#",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prog := buildDay15MazeProgram(t, tc.rows)
			got, err := solveDay15Part2(context.Background(), prog)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "4" {
				t.Fatalf("got %q, want %q", got, "4")
			}
		})
	}
}

func TestDay15Part2ExplorationThroughOxygenAndTopologies(t *testing.T) {
	cases := []struct {
		name string
		rows []string
		want string
	}{
		{
			name: "oxygen as chokepoint bridge",
			rows: []string{
				"D..O....",
			},
			want: "4",
		},
		{
			name: "branching past droid away from oxygen",
			rows: []string{
				"....DO",
			},
			want: "5",
		},
		{
			name: "minimal two-tile map",
			rows: []string{
				"DO",
			},
			want: "1",
		},
		{
			name: "square loop flood fill",
			rows: []string{
				"#####",
				"#D..#",
				"#.#.#",
				"#..O#",
				"#####",
			},
			want: "4",
		},
		{
			name: "orthogonal adjacency required around wall",
			rows: []string{
				"D#O",
				"...",
			},
			want: "4",
		},
		{
			name: "winding maze with dead ends",
			rows: []string{
				"D.#....",
				".#..##.",
				"...#...",
				"###..#.",
				"..O..#.",
			},
			want: "19",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prog := buildDay15MazeProgram(t, tc.rows)
			got, err := solveDay15Part2(context.Background(), prog)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay15Part2Errors(t *testing.T) {
	t.Run("unreachable oxygen in enclosed room", func(t *testing.T) {
		prog := buildDay15MazeProgram(t, []string{
			"###",
			"#D#",
			"###",
		})
		if _, err := solveDay15Part2(context.Background(), prog); err == nil {
			t.Fatalf("expected error for unreachable oxygen, got nil")
		}
	})

	t.Run("unreachable oxygen separated by wall", func(t *testing.T) {
		prog := buildDay15MazeProgram(t, []string{
			"D.#O",
		})
		if _, err := solveDay15Part2(context.Background(), prog); err == nil {
			t.Fatalf("expected error for unreachable oxygen, got nil")
		}
	})

	t.Run("diagonal-only oxygen is unreachable", func(t *testing.T) {
		prog := buildDay15MazeProgram(t, []string{
			"D#",
			"#O",
		})
		if _, err := solveDay15Part2(context.Background(), prog); err == nil {
			t.Fatalf("expected error for diagonal-only oxygen, got nil")
		}
	})

	errorPrograms := []struct {
		name string
		prog string
	}{
		{name: "empty input", prog: "   \n"},
		{name: "malformed integer", prog: "1,abc,99"},
		{name: "immediate halt", prog: "99"},
		{name: "invalid status 3", prog: "3,10,104,3,99"},
		{name: "invalid status -1", prog: "3,10,104,-1,99"},
		{name: "multiple inputs before output", prog: "3,50,3,50,99"},
		{name: "output before input", prog: "104,1,99"},
		{name: "invalid opcode", prog: "3,10,77,99"},
		{name: "negative instruction", prog: "3,10,-5"},
		{name: "negative jump target", prog: "3,10,1105,1,-1"},
	}

	for _, tc := range errorPrograms {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay15Part2(context.Background(), tc.prog); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		prog := buildDay15MazeProgram(t, []string{"DO"})
		_, err := solveDay15Part2(ctx, prog)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestDay15Part2RegistryLookup(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 15, 2) to be registered")
	}

	prog := buildDay15MazeProgram(t, []string{
		"D.##",
		".#..",
		".O.#",
	})
	got, err := fn(context.Background(), prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}
