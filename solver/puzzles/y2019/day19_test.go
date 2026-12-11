package y2019

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func buildDay19GridLookupProgram(t *testing.T, grid []string) []int64 {
	t.Helper()

	if len(grid) != 10 {
		t.Fatalf("expected 10 rows, got %d", len(grid))
	}

	program := []int64{
		3, 19, // read X into mem[19]
		3, 20, // read Y into mem[20]
		1002, 20, 10, 21, // mem[21] = Y * 10
		1, 21, 19, 21, // mem[21] = Y*10 + X
		109, 22, // relBase = 22 (start of lookup table)
		9, 21, // relBase = 22 + Y*10 + X
		204, 0, // output mem[relBase]
		99,   // halt
		0, 0, // mem[19]=X, mem[20]=Y
		0, // mem[21]=index
	}

	for y, row := range grid {
		if len(row) != 10 {
			t.Fatalf("row %d length = %d, want 10", y, len(row))
		}
		for x := 0; x < len(row); x++ {
			switch row[x] {
			case '#':
				program = append(program, 1)
			case '.':
				program = append(program, 0)
			default:
				t.Fatalf("unexpected grid char %q at (%d,%d)", row[x], x, y)
			}
		}
	}

	return program
}

func TestDay19Example10x10Grid(t *testing.T) {
	grid := []string{
		"#.........",
		".#........",
		"..##......",
		"...###....",
		"....###...",
		".....####.",
		"......####",
		"......####",
		".......###",
		"........##",
	}
	program := buildDay19GridLookupProgram(t, grid)

	got, err := countDay19AffectedPoints(context.Background(), program, 10, 10)
	if err != nil {
		t.Fatalf("countDay19AffectedPoints failed: %v", err)
	}
	if got != 27 {
		t.Fatalf("got %d, want 27", got)
	}
}

func TestDay19AsymmetricXYOrderingAndPart1(t *testing.T) {
	// Returns 1 iff X < 4 && Y < 10.
	input := "3,30,3,31,1007,30,4,32,1007,31,10,33,2,32,33,34,4,34,99"
	program, err := parseDay05Program(context.Background(), input)
	if err != nil {
		t.Fatalf("parseDay05Program failed: %v", err)
	}

	pulled, err := probeDay19Point(context.Background(), program, 3, 9)
	if err != nil {
		t.Fatalf("probeDay19Point(3, 9) failed: %v", err)
	}
	if !pulled {
		t.Fatalf("probeDay19Point(3, 9) = false, want true")
	}

	pulledSwapped, err := probeDay19Point(context.Background(), program, 9, 3)
	if err != nil {
		t.Fatalf("probeDay19Point(9, 3) failed: %v", err)
	}
	if pulledSwapped {
		t.Fatalf("probeDay19Point(9, 3) = true, want false")
	}

	got, err := solveDay19Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("solveDay19Part1 failed: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

func TestDay19SelfModifyingProgramIsolation(t *testing.T) {
	// Overwrites mem[0] on every run, then outputs 1 and halts.
	program := []int64{3, 20, 3, 21, 1, 20, 21, 0, 104, 1, 99}

	got, err := countDay19AffectedPoints(context.Background(), program, 3, 3)
	if err != nil {
		t.Fatalf("countDay19AffectedPoints failed: %v", err)
	}
	if got != 9 {
		t.Fatalf("got %d, want 9", got)
	}
}

func TestDay19Errors(t *testing.T) {
	ctx := context.Background()

	if _, err := solveDay19Part1(ctx, "   "); err == nil {
		t.Fatalf("expected error for empty input")
	}
	if _, err := solveDay19Part1(ctx, "3,abc,99"); err == nil {
		t.Fatalf("expected error for malformed integer input")
	}

	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := solveDay19Part1(canceledCtx, "3,20,3,21,104,0,99"); err == nil {
		t.Fatalf("expected error for canceled context")
	}

	validProg := []int64{3, 20, 3, 21, 104, 0, 99}
	if _, err := probeDay19Point(ctx, validProg, -1, 0); err == nil {
		t.Fatalf("expected error for negative X")
	}
	if _, err := probeDay19Point(ctx, validProg, 0, -1); err == nil {
		t.Fatalf("expected error for negative Y")
	}
	if _, err := countDay19AffectedPoints(ctx, validProg, -1, 5); err == nil {
		t.Fatalf("expected error for negative width")
	}
	if _, err := countDay19AffectedPoints(ctx, validProg, 5, -1); err == nil {
		t.Fatalf("expected error for negative height")
	}

	badPrograms := []struct {
		name string
		prog string
		want string
	}{
		{
			name: "zero outputs",
			prog: "3,20,3,21,99",
			want: "expected single output",
		},
		{
			name: "two outputs",
			prog: "3,20,3,21,104,1,104,0,99",
			want: "expected single output",
		},
		{
			name: "invalid status two",
			prog: "3,20,3,21,104,2,99",
			want: "unexpected output",
		},
		{
			name: "invalid status negative",
			prog: "3,20,3,21,104,-1,99",
			want: "unexpected output",
		},
		{
			name: "third input requested",
			prog: "3,20,3,21,3,22,104,1,99",
			want: "input exhausted",
		},
	}

	for _, tc := range badPrograms {
		t.Run(tc.name, func(t *testing.T) {
			_, err := solveDay19Part1(ctx, tc.prog)
			if err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}

func buildDay19RectLookupProgram(t *testing.T, grid []string) []int64 {
	t.Helper()

	if len(grid) == 0 {
		t.Fatalf("expected non-empty grid")
	}
	width := int64(len(grid[0]))
	height := int64(len(grid))
	if width == 0 {
		t.Fatalf("expected non-empty rows")
	}

	program := []int64{
		3, 37,
		3, 38,
		1007, 37, width, 39,
		1007, 38, height, 40,
		2, 39, 40, 41,
		1005, 41, 22,
		104, 0,
		99,
		1002, 38, width, 41,
		1, 41, 37, 41,
		109, 42,
		9, 41,
		204, 0,
		99,
		0, 0, 0, 0, 0,
	}

	for y, row := range grid {
		if int64(len(row)) != width {
			t.Fatalf("row %d length = %d, want %d", y, len(row), width)
		}
		for x := 0; x < len(row); x++ {
			switch row[x] {
			case '#', 'O':
				program = append(program, 1)
			case '.':
				program = append(program, 0)
			default:
				t.Fatalf("unexpected grid char %q at (%d,%d)", row[x], x, y)
			}
		}
	}

	return program
}

func buildDay19LinearConeProgram(a, b, c, d int64, strict bool) []int64 {
	if strict {
		return []int64{
			3, 50,
			3, 51,
			1002, 51, a, 52,
			1002, 50, b, 53,
			7, 52, 53, 54,
			1002, 50, c, 55,
			1002, 51, d, 56,
			7, 55, 56, 57,
			2, 54, 57, 58,
			4, 58,
			99,
		}
	}
	return []int64{
		3, 50,
		3, 51,
		1002, 51, a, 52,
		1002, 50, b, 53,
		7, 53, 52, 54,
		1008, 54, 0, 54,
		1002, 50, c, 55,
		1002, 51, d, 56,
		7, 56, 55, 57,
		1008, 57, 0, 57,
		2, 54, 57, 58,
		4, 58,
		99,
	}
}

func formatDay19Program(program []int64) string {
	parts := make([]string, len(program))
	for i, v := range program {
		parts[i] = fmt.Sprintf("%d", v)
	}
	return strings.Join(parts, ",")
}

func TestDay19Part2Example10x10(t *testing.T) {
	grid := []string{
		"#.......................................",
		".#......................................",
		"..##....................................",
		"...###..................................",
		"....###.................................",
		".....####...............................",
		"......#####.............................",
		"......######............................",
		".......#######..........................",
		"........########........................",
		".........#########......................",
		"..........#########.....................",
		"...........##########...................",
		"...........############.................",
		"............############................",
		".............#############..............",
		"..............##############............",
		"...............###############..........",
		"................###############.........",
		"................#################.......",
		".................########OOOOOOOOOO.....",
		"..................#######OOOOOOOOOO#....",
		"...................######OOOOOOOOOO###..",
		"....................#####OOOOOOOOOO#####",
		".....................####OOOOOOOOOO#####",
		".....................####OOOOOOOOOO#####",
		"......................###OOOOOOOOOO#####",
		".......................##OOOOOOOOOO#####",
		"........................#OOOOOOOOOO#####",
		".........................OOOOOOOOOO#####",
		"..........................##############",
		"..........................##############",
		"...........................#############",
		"............................############",
		".............................###########",
	}
	program := buildDay19RectLookupProgram(t, grid)

	x, y, err := findDay19Square(context.Background(), program, 10)
	if err != nil {
		t.Fatalf("findDay19Square failed: %v", err)
	}
	if x != 25 || y != 20 {
		t.Fatalf("got (%d, %d), want (25, 20)", x, y)
	}
	if got := x*10000 + y; got != 250020 {
		t.Fatalf("got %d, want 250020", got)
	}
}

func TestDay19Part2BeamGeometries(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name   string
		prog   []int64
		size   int64
		wantX  int64
		wantY  int64
		wantP2 string
	}{
		{
			name:   "standard diagonal cone",
			prog:   buildDay19LinearConeProgram(1, 1, 1, 2, false),
			size:   100,
			wantX:  297,
			wantY:  198,
			wantP2: "2970198",
		},
		{
			name:  "steep beam",
			prog:  buildDay19LinearConeProgram(1, 2, 3, 2, false),
			size:  100,
			wantX: 495,
			wantY: 891,
		},
		{
			name:  "shallow beam",
			prog:  buildDay19LinearConeProgram(2, 1, 1, 3, false),
			size:  100,
			wantX: 792,
			wantY: 297,
		},
		{
			name:  "axis-hugging beam",
			prog:  buildDay19LinearConeProgram(0, 1, 1, 2, false),
			size:  100,
			wantX: 0,
			wantY: 50,
		},
		{
			name:  "narrow beam with empty early rows",
			prog:  buildDay19LinearConeProgram(20, 41, 40, 20, true),
			size:  5,
			wantX: 261,
			wantY: 531,
		},
		{
			name:   "all-ones 100x100",
			prog:   []int64{3, 20, 3, 21, 104, 1, 99},
			size:   100,
			wantX:  0,
			wantY:  0,
			wantP2: "0",
		},
		{
			name:  "size 1 all-ones",
			prog:  []int64{3, 20, 3, 21, 104, 1, 99},
			size:  1,
			wantX: 0,
			wantY: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x, y, err := findDay19Square(ctx, tc.prog, tc.size)
			if err != nil {
				t.Fatalf("findDay19Square failed: %v", err)
			}
			if x != tc.wantX || y != tc.wantY {
				t.Fatalf("got (%d, %d), want (%d, %d)", x, y, tc.wantX, tc.wantY)
			}
			if tc.wantP2 != "" {
				got, err := solveDay19Part2(ctx, formatDay19Program(tc.prog))
				if err != nil {
					t.Fatalf("solveDay19Part2 failed: %v", err)
				}
				if got != tc.wantP2 {
					t.Fatalf("solveDay19Part2 got %q, want %q", got, tc.wantP2)
				}
			}
		})
	}
}

func TestDay19Part2Errors(t *testing.T) {
	ctx := context.Background()
	validProg := []int64{3, 20, 3, 21, 104, 1, 99}

	if _, _, err := findDay19Square(ctx, validProg, 0); err == nil {
		t.Fatalf("expected error for zero square size")
	}
	if _, _, err := findDay19Square(ctx, validProg, -5); err == nil {
		t.Fatalf("expected error for negative square size")
	}

	if _, err := solveDay19Part2(ctx, "   "); err == nil {
		t.Fatalf("expected error for empty input")
	}
	if _, err := solveDay19Part2(ctx, "3,abc,99"); err == nil {
		t.Fatalf("expected error for malformed integer input")
	}

	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := solveDay19Part2(canceledCtx, "3,20,3,21,104,1,99"); err == nil {
		t.Fatalf("expected error for canceled context")
	}

	if _, err := solveDay19Part2(ctx, "3,20,3,21,104,0,99"); err == nil {
		t.Fatalf("expected error for all-zero beam")
	}
	if _, err := solveDay19Part2(ctx, "3,20,3,21,104,2,99"); err == nil {
		t.Fatalf("expected error for invalid output 2")
	}
}
