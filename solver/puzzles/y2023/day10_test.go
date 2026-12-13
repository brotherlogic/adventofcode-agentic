package y2023

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day10SquareCleanSample = "" +
	".....\n" +
	".S-7.\n" +
	".|.|.\n" +
	".L-J.\n" +
	".....\n"

const day10SquareNoisySample = "" +
	"-L|F7\n" +
	"7S-7|\n" +
	"L|7||\n" +
	"-L-J|\n" +
	"L|-JF\n"

const day10ComplexCleanSample = "" +
	"..F7.\n" +
	".FJ|.\n" +
	"SJ.L7\n" +
	"|F--J\n" +
	"LJ...\n"

const day10ComplexNoisySample = "" +
	"7-F7-\n" +
	".FJ|7\n" +
	"SJLL7\n" +
	"|F--J\n" +
	"LJ.LJ\n"

const day10Part2GapSample = "" +
	"...........\n" +
	".S-------7.\n" +
	".|F-----7|.\n" +
	".||.....||.\n" +
	".||.....||.\n" +
	".|L-7.F-J|.\n" +
	".|..|.|..|.\n" +
	".L--J.L--J.\n" +
	"...........\n"

const day10Part2SqueezeSample = "" +
	"..........\n" +
	".S------7.\n" +
	".|F----7|.\n" +
	".||....||.\n" +
	".||....||.\n" +
	".|L-7F-J|.\n" +
	".|..||..|.\n" +
	".L--JL--J.\n" +
	"..........\n"

const day10Part2LargerSample = "" +
	".F----7F7F7F7F-7....\n" +
	".|F--7||||||||FJ....\n" +
	".||.FJ||||||||L7....\n" +
	"FJL7L7LJLJ||LJ.L-7..\n" +
	"L--J.L7...LJS7F-7L7.\n" +
	"....F-J..F7FJ|L7L7L7\n" +
	"....L7.F7||L7|.L7L7|\n" +
	".....|FJLJ|FJ|F7|.LJ\n" +
	"....FJL-7.||.||||...\n" +
	"....L---J.LJ.LJLJ...\n"

const day10Part2JunkPipesSample = "" +
	"FF7FSF7F7F7F7F7F---7\n" +
	"L|LJ||||||||||||F--J\n" +
	"FL-7LJLJ||||||LJL-77\n" +
	"F--JF--7||LJLJ7F7FJ-\n" +
	"L---JF-JLJ.||-FJLJJ7\n" +
	"|F|F-JF---7F7-L7L|7|\n" +
	"|FFJF7L7F-JF7|JL---7\n" +
	"7-L-JL7||F7|L7F-7F7|\n" +
	"L.L7LFJ|||||FJL7||LJ\n" +
	"L7JLJL-JLJLJL--JLJ.L\n"

func TestDay10Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 10, 1) solver to be registered")
	}
}

func TestSolveDay10Part1Samples(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "square loop clean",
			input: day10SquareCleanSample,
			want:  "4",
		},
		{
			name:  "square loop with unconnected pipes",
			input: day10SquareNoisySample,
			want:  "4",
		},
		{
			name:  "complex loop clean",
			input: day10ComplexCleanSample,
			want:  "8",
		},
		{
			name:  "complex loop with unconnected pipes",
			input: day10ComplexNoisySample,
			want:  "8",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n   \r\n" +
				".....\r\n" +
				".S-7.\r\n" +
				".|.|.\r\n" +
				".L-J.\r\n" +
				".....\r\n\r\n",
			want: "4",
		},
		{
			name:  "inferred S as vertical pipe",
			input: "F7\nS|\nLJ\n",
			want:  "3",
		},
		{
			name:  "inferred S as horizontal pipe",
			input: "FS7\nL-J\n",
			want:  "3",
		},
		{
			name:  "inferred S as L bend",
			input: "F7\nSJ\n",
			want:  "2",
		},
		{
			name:  "inferred S as J bend",
			input: "F7\nLS\n",
			want:  "2",
		},
		{
			name:  "inferred S as 7 bend",
			input: "FS\nLJ\n",
			want:  "2",
		},
		{
			name:  "inferred S as F bend",
			input: "S7\nLJ\n",
			want:  "2",
		},
		{
			name:  "stray pipe pointing at S",
			input: "-S7\n.LJ\n",
			want:  "2",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay10Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay10Part1Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n"},
		{name: "ragged rows", input: "S7\nLJ.\n"},
		{name: "invalid character", input: "S7\nLX\n"},
		{name: "missing start", input: "F7\nLJ\n"},
		{name: "multiple starts", input: "S7\nLS\n"},
		{name: "isolated start", input: "...\n.S.\n...\n"},
		{name: "fewer than two connecting pipes", input: "S-\n..\n"},
		{name: "unclosed loop", input: "S-7\n|..\nL-J\n"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay10Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay10Part1(ctx, day10SquareCleanSample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}

func TestDay10Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 10, 2) solver to be registered")
	}
}

func TestSolveDay10Part2Samples(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "gap between pipes",
			input: day10Part2GapSample,
			want:  "4",
		},
		{
			name:  "squeezing between parallel pipes",
			input: day10Part2SqueezeSample,
			want:  "4",
		},
		{
			name:  "larger loop",
			input: day10Part2LargerSample,
			want:  "8",
		},
		{
			name:  "loop with junk pipes",
			input: day10Part2JunkPipesSample,
			want:  "10",
		},
		{
			name:  "square loop clean",
			input: day10SquareCleanSample,
			want:  "1",
		},
		{
			name:  "square loop with unconnected pipes",
			input: day10SquareNoisySample,
			want:  "1",
		},
		{
			name:  "complex loop clean",
			input: day10ComplexCleanSample,
			want:  "1",
		},
		{
			name:  "complex loop with unconnected pipes",
			input: day10ComplexNoisySample,
			want:  "1",
		},
		{
			name:  "minimal 2x2 loop encloses zero",
			input: "S7\nLJ\n",
			want:  "0",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n   \r\n" +
				"..........\r\n" +
				".S------7.\r\n" +
				".|F----7|.\r\n" +
				".||....||.\r\n" +
				".||....||.\r\n" +
				".|L-7F-J|.\r\n" +
				".|..||..|.\r\n" +
				".L--JL--J.\r\n" +
				"..........\r\n\r\n",
			want: "4",
		},
		{
			name:  "inferred S as vertical pipe",
			input: "F-7\nS.|\nL-J\n",
			want:  "1",
		},
		{
			name:  "inferred S as horizontal pipe",
			input: "FS7\n|.|\nL-J\n",
			want:  "1",
		},
		{
			name:  "inferred S as F bend",
			input: "S-7\n|.|\nL-J\n",
			want:  "1",
		},
		{
			name:  "inferred S as 7 bend",
			input: "F-S\n|.|\nL-J\n",
			want:  "1",
		},
		{
			name:  "inferred S as L bend",
			input: "F-7\n|.|\nS-J\n",
			want:  "1",
		},
		{
			name:  "inferred S as J bend",
			input: "F-7\n|.|\nL-S\n",
			want:  "1",
		},
		{
			name:  "stray pipe pointing at S",
			input: "-S-7\n.|.|\n.L-J\n",
			want:  "1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay10Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			refGot, err := countDay10EnclosedScanlineReference(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("reference helper error: %v", err)
			}
			if got != refGot {
				t.Fatalf("solver %q disagreed with scanline reference %q", got, refGot)
			}
		})
	}
}

func countDay10EnclosedScanlineReference(ctx context.Context, input string) (string, error) {
	grid, start, err := parseDay10Grid(ctx, input)
	if err != nil {
		return "", err
	}
	loop, startMask, err := findDay10Loop(ctx, grid, start)
	if err != nil {
		return "", err
	}

	rows := len(grid)
	cols := len(grid[0])
	onLoop := make([]bool, rows*cols)
	for _, pt := range loop {
		onLoop[pt.row*cols+pt.col] = true
	}

	enclosed := 0
	for r := 0; r < rows; r++ {
		inside := false
		for c := 0; c < cols; c++ {
			if onLoop[r*cols+c] {
				var mask uint8
				if r == start.row && c == start.col {
					mask = startMask
				} else {
					mask, _ = day10TileMask(grid[r][c])
				}
				if mask&day10North != 0 {
					inside = !inside
				}
			} else if inside {
				enclosed++
			}
		}
	}

	return strconv.Itoa(enclosed), nil
}

func TestSolveDay10Part2Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n"},
		{name: "ragged rows", input: "S7\nLJ.\n"},
		{name: "invalid character", input: "S7\nLX\n"},
		{name: "missing start", input: "F7\nLJ\n"},
		{name: "multiple starts", input: "S7\nLS\n"},
		{name: "isolated start", input: "...\n.S.\n...\n"},
		{name: "fewer than two connecting pipes", input: "S-\n..\n"},
		{name: "unclosed loop", input: "S-7\n|..\nL-J\n"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay10Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay10Part2(ctx, day10Part2SqueezeSample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}
