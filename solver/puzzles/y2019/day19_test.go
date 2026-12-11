package y2019

import (
	"context"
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
