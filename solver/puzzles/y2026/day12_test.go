package y2026

import (
	"context"
	"strings"
	"testing"
)

const day12SampleInput = `Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##
`

func bruteForceDay12GridBFS(t *testing.T, input string, expansions int) (int, bool) {
	t.Helper()

	rooms, _, err := parseDay12Schematic(context.Background(), input)
	if err != nil {
		t.Fatalf("parseDay12Schematic failed: %v", err)
	}

	k := len(rooms['T'].recursive)
	m := len(rooms['T'].mundane)

	cur := make([][]rune, k)
	for r := 0; r < k; r++ {
		cur[r] = []rune(rooms['T'].recursive[r])
	}

	for exp := 0; exp < expansions; exp++ {
		n := len(cur)
		next := make([][]rune, n*k)
		for i := range next {
			next[i] = make([]rune, n*k)
		}
		for r := 0; r < n; r++ {
			for c := 0; c < n; c++ {
				sub := rooms[cur[r][c]].recursive
				for sr := 0; sr < k; sr++ {
					for sc := 0; sc < k; sc++ {
						next[r*k+sr][c*k+sc] = rune(sub[sr][sc])
					}
				}
			}
		}
		cur = next
	}

	n := len(cur)
	gridSize := n * m
	grid := make([][]byte, gridSize)
	for i := range grid {
		grid[i] = make([]byte, gridSize)
	}
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			mun := rooms[cur[r][c]].mundane
			for mr := 0; mr < m; mr++ {
				for mc := 0; mc < m; mc++ {
					grid[r*m+mr][c*m+mc] = mun[mr][mc]
				}
			}
		}
	}

	type point struct{ r, c int }
	dist := make([]int, gridSize*gridSize)
	for i := range dist {
		dist[i] = -1
	}
	queue := make([]point, 0, gridSize)
	for r := 0; r < gridSize; r++ {
		if grid[r][0] == '.' {
			dist[r*gridSize] = 0
			queue = append(queue, point{r, 0})
		}
	}

	dirs := [4]point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for head := 0; head < len(queue); head++ {
		p := queue[head]
		d := dist[p.r*gridSize+p.c]
		if p.c == gridSize-1 {
			return d, true
		}
		for _, dir := range dirs {
			nr, nc := p.r+dir.r, p.c+dir.c
			if nr < 0 || nr >= gridSize || nc < 0 || nc >= gridSize {
				continue
			}
			if grid[nr][nc] != '.' {
				continue
			}
			idx := nr*gridSize + nc
			if dist[idx] == -1 {
				dist[idx] = d + 1
				queue = append(queue, point{nr, nc})
			}
		}
	}

	return 0, false
}

func TestSolveDay12Part1Sample(t *testing.T) {
	tests := []struct {
		name       string
		expansions int
		want       string
	}{
		{name: "0 expansions (25x25)", expansions: 0, want: "40"},
		{name: "1 expansion (125x125)", expansions: 1, want: "222"},
		{name: "2 expansions (625x625)", expansions: 2, want: "1168"},
		{name: "8 expansions (9765625x9765625)", expansions: 8, want: "19472200"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay12Part1WithExpansions(context.Background(), day12SampleInput, tc.expansions)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	gotDefault, err := solveDay12Part1(context.Background(), day12SampleInput)
	if err != nil {
		t.Fatalf("solveDay12Part1 unexpected error: %v", err)
	}
	if gotDefault != "19472200" {
		t.Fatalf("solveDay12Part1 got %q, want %q", gotDefault, "19472200")
	}
}

func TestDay12CrossValidateBruteForce(t *testing.T) {
	// Same-side U-turn schematic (K=2, M=5):
	// Level 0:
	//   A connects W(2) -> S(1) only; E(2) is separated by a wall.
	//   B connects S(3) -> E(2) only; W(2) is separated by a wall.
	//   U connects N(1) <-> N(3) inside a single mundane room (same-side U-turn at level 0)
	//   and also supports a level-1 U-turn across T=[AB;UU] where N(1) <-> N(8) via S/W/E.
	//   Let's check T=[AB;UU]:
	//   In T (expansions=0): W enters A at row 2 -> S(1) into U(0,1) -> N(1) to N(3) -> S(3) into B -> E(2).
	//   In T (expansions=1): T's recursive grid is AA/UU style or T=[TB;UU] where inner T requires
	//   entering W, going down into U, U-turning back up, and exiting E, AND at level 1 a subroom
	//   experiences a same-side N<->N U-turn!
	uturnSchematic := `Room "T":

TB
UU

#####
###.#
#.#..
#.#.#
#.#.#


Room "B":

TB
UU

#####
###.#
###.#
###.#
###.#


Room "U":

UU
UU

#.#.#
#...#
#####
#####
#####
`
	// Let's also build a clean same-side U-turn where T=[AB;CC] and C=[DD;EE] forces N<->N at level 1:
	uturnLevel1Schematic := `Room "T":

AB
CC

##.##
#...#
..#..
#.#.#
##.##


Room "A":

AB
CC

#####
#.#.#
..#.#
#.#.#
#.#.#


Room "B":

AB
CC

#####
#.#.#
#.#..
#.#.#
###.#


Room "C":

DD
EE

#.#.#
#...#
#####
#####
#####


Room "D":

DD
DD

#.#.#
#.#.#
#...#
#.#.#
###.#


Room "E":

EE
EE

#####
#...#
..#..
#####
#####
`

	// Multi-port-per-side schematic (K=3, M=5):
	// Multiple paths through distinct outer ports on the same side.
	multiPortSchematic := `Room "T":

TTT
TTT
TTT

##.##
#...#
.....
#...#
##.##
`

	// Misaligned doorways schematic (K=2, M=5):
	// Room T has W at row 1, E at row 1, S at col 1, N at col 1.
	// Room X has W at row 3, E at row 3, S at col 3, N at col 3.
	// Adjacent T|X have misaligned doorways (row 1 vs row 3), so they must NOT connect.
	// Path must route via T -> T -> T -> ... avoiding misaligned T-X seams.
	misalignedSchematic := `Room "T":

TX
TT

#.#.#
.....
#.#.#
#.#.#
#.#.#


Room "X":

XX
TX

###.#
###.#
###.#
.....
###.#
`

	// Non-5x5 dimensions (K=3, M=5 and K=2, M=3).
	non5x5SmallSchematic := `Room "T":

AB
BA

#.#
...
#.#


Room "A":

AA
BB

#.#
..#
#.#


Room "B":

BA
AB

#.#
#..
#.#
`

	cases := []struct {
		name       string
		input      string
		expansions []int
	}{
		{name: "sample", input: day12SampleInput, expansions: []int{0, 1, 2}},
		{name: "uturn_level0", input: uturnSchematic, expansions: []int{0}},
		{name: "uturn_level1", input: uturnLevel1Schematic, expansions: []int{0, 1, 2}},
		{name: "multi_port", input: multiPortSchematic, expansions: []int{0, 1, 2}},
		{name: "misaligned_doorways", input: misalignedSchematic, expansions: []int{0, 1, 2}},
		{name: "non_5x5_k2_m3", input: non5x5SmallSchematic, expansions: []int{0, 1, 2, 3}},
	}

	for _, tc := range cases {
		for _, exp := range tc.expansions {
			wantDist, wantOK := bruteForceDay12GridBFS(t, tc.input, exp)
			got, err := solveDay12Part1WithExpansions(context.Background(), tc.input, exp)
			if !wantOK {
				if err == nil {
					t.Fatalf("%s exp=%d: expected error for unreachable goal, got %q", tc.name, exp, got)
				}
				continue
			}
			if err != nil {
				t.Fatalf("%s exp=%d: unexpected error: %v", tc.name, exp, err)
			}
			if got != strings.TrimSpace(got) || got != intToString(wantDist) {
				t.Fatalf("%s exp=%d: got %q, want %d", tc.name, exp, got, wantDist)
			}
		}
	}
}

func intToString(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [32]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

func TestSolveDay12Part1CRLFAndBlankLines(t *testing.T) {
	crlf := strings.ReplaceAll(day12SampleInput, "\n", "\r\n")
	crlf = "\r\n\r\n" + crlf + "\r\n\r\n"
	got, err := solveDay12Part1(context.Background(), crlf)
	if err != nil {
		t.Fatalf("unexpected error with CRLF input: %v", err)
	}
	if got != "19472200" {
		t.Fatalf("got %q, want %q", got, "19472200")
	}
}

func TestSolveDay12Part1Errors(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		if _, err := solveDay12Part1(context.Background(), "   \n\t\n"); err == nil {
			t.Fatal("expected error for empty input")
		}
	})

	t.Run("missing room T", func(t *testing.T) {
		input := `Room "A":

AA
AA

##
..
`
		if _, err := solveDay12Part1WithExpansions(context.Background(), input, 0); err == nil {
			t.Fatal("expected error when Room T is missing")
		}
	})

	t.Run("duplicate room definition", func(t *testing.T) {
		input := `Room "T":

TT
TT

..
..


Room "T":

TT
TT

..
..
`
		if _, err := solveDay12Part1WithExpansions(context.Background(), input, 0); err == nil {
			t.Fatal("expected error for duplicate room definition")
		}
	})

	t.Run("undefined room reference", func(t *testing.T) {
		input := `Room "T":

TX
TT

..
..
`
		if _, err := solveDay12Part1WithExpansions(context.Background(), input, 0); err == nil {
			t.Fatal("expected error for undefined room reference")
		}
	})

	t.Run("non-square recursive grid", func(t *testing.T) {
		input := `Room "T":

TTT
TT

..
..
`
		if _, err := solveDay12Part1WithExpansions(context.Background(), input, 0); err == nil {
			t.Fatal("expected error for non-square recursive grid")
		}
	})

	t.Run("non-square mundane grid", func(t *testing.T) {
		input := `Room "T":

TT
TT

...
..
`
		if _, err := solveDay12Part1WithExpansions(context.Background(), input, 0); err == nil {
			t.Fatal("expected error for non-square mundane grid")
		}
	})

	t.Run("invalid character in mundane grid", func(t *testing.T) {
		input := `Room "T":

TT
TT

.?
..
`
		if _, err := solveDay12Part1WithExpansions(context.Background(), input, 0); err == nil {
			t.Fatal("expected error for invalid character in mundane grid")
		}
	})

	t.Run("no path from left to right", func(t *testing.T) {
		input := `Room "T":

TT
TT

###
.#.
###
`
		if _, err := solveDay12Part1WithExpansions(context.Background(), input, 0); err == nil {
			t.Fatal("expected error when no left-to-right path exists")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := solveDay12Part1(ctx, day12SampleInput); err == nil {
			t.Fatal("expected error for cancelled context")
		}
	})
}
