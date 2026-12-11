package y2019

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestDay12Example1StepsAndEnergy(t *testing.T) {
	input := `<x=-1, y=0, z=2>
<x=2, y=-10, z=-7>
<x=4, y=-8, z=8>
<x=3, y=5, z=-1>`

	checkpoints := map[int][]day12Moon{
		1: {
			{pos: day12Vec3{2, -1, 1}, vel: day12Vec3{3, -1, -1}},
			{pos: day12Vec3{3, -7, -4}, vel: day12Vec3{1, 3, 3}},
			{pos: day12Vec3{1, -7, 5}, vel: day12Vec3{-3, 1, -3}},
			{pos: day12Vec3{2, 2, 0}, vel: day12Vec3{-1, -3, 1}},
		},
		2: {
			{pos: day12Vec3{5, -3, -1}, vel: day12Vec3{3, -2, -2}},
			{pos: day12Vec3{1, -2, 2}, vel: day12Vec3{-2, 5, 6}},
			{pos: day12Vec3{1, -4, -1}, vel: day12Vec3{0, 3, -6}},
			{pos: day12Vec3{1, -4, 2}, vel: day12Vec3{-1, -6, 2}},
		},
		5: {
			{pos: day12Vec3{-1, -9, 2}, vel: day12Vec3{-3, -1, 2}},
			{pos: day12Vec3{4, 1, 5}, vel: day12Vec3{2, 0, -2}},
			{pos: day12Vec3{2, 2, -4}, vel: day12Vec3{0, -1, 2}},
			{pos: day12Vec3{3, -7, -1}, vel: day12Vec3{1, 2, -2}},
		},
		10: {
			{pos: day12Vec3{2, 1, -3}, vel: day12Vec3{-3, -2, 1}},
			{pos: day12Vec3{1, -8, 0}, vel: day12Vec3{-1, 1, 3}},
			{pos: day12Vec3{3, -6, 1}, vel: day12Vec3{3, 2, -3}},
			{pos: day12Vec3{2, 0, 4}, vel: day12Vec3{1, -1, -1}},
		},
	}

	moons, err := parseDay12Moons(input)
	if err != nil {
		t.Fatalf("parseDay12Moons failed: %v", err)
	}

	for step := 1; step <= 10; step++ {
		stepDay12(moons)
		if want, ok := checkpoints[step]; ok {
			if !reflect.DeepEqual(moons, want) {
				t.Fatalf("after %d steps:\ngot  %+v\nwant %+v", step, moons, want)
			}
		}
	}

	energy, err := simulateDay12Energy(context.Background(), input, 10)
	if err != nil {
		t.Fatalf("simulateDay12Energy failed: %v", err)
	}
	if energy != 179 {
		t.Fatalf("got energy %d, want 179", energy)
	}
}

func TestDay12Example2StepsAndEnergy(t *testing.T) {
	input := `<x=-8, y=-10, z=0>
<x=5, y=5, z=10>
<x=2, y=-7, z=3>
<x=9, y=-8, z=-3>`

	checkpoints := map[int][]day12Moon{
		10: {
			{pos: day12Vec3{-9, -10, 1}, vel: day12Vec3{-2, -2, -1}},
			{pos: day12Vec3{4, 10, 9}, vel: day12Vec3{-3, 7, -2}},
			{pos: day12Vec3{8, -10, -3}, vel: day12Vec3{5, -1, -2}},
			{pos: day12Vec3{5, -10, 3}, vel: day12Vec3{0, -4, 5}},
		},
		50: {
			{pos: day12Vec3{-23, 4, 1}, vel: day12Vec3{-7, -1, 2}},
			{pos: day12Vec3{20, -31, 13}, vel: day12Vec3{5, 3, 4}},
			{pos: day12Vec3{-4, 6, 1}, vel: day12Vec3{-1, 1, -3}},
			{pos: day12Vec3{15, 1, -5}, vel: day12Vec3{3, -3, -3}},
		},
		100: {
			{pos: day12Vec3{8, -12, -9}, vel: day12Vec3{-7, 3, 0}},
			{pos: day12Vec3{13, 16, -3}, vel: day12Vec3{3, -11, -5}},
			{pos: day12Vec3{-29, -11, -1}, vel: day12Vec3{-3, 7, 4}},
			{pos: day12Vec3{16, -13, 23}, vel: day12Vec3{7, 1, 1}},
		},
	}

	moons, err := parseDay12Moons(input)
	if err != nil {
		t.Fatalf("parseDay12Moons failed: %v", err)
	}

	for step := 1; step <= 100; step++ {
		stepDay12(moons)
		if want, ok := checkpoints[step]; ok {
			if !reflect.DeepEqual(moons, want) {
				t.Fatalf("after %d steps:\ngot  %+v\nwant %+v", step, moons, want)
			}
		}
	}

	energy, err := simulateDay12Energy(context.Background(), input, 100)
	if err != nil {
		t.Fatalf("simulateDay12Energy failed: %v", err)
	}
	if energy != 1940 {
		t.Fatalf("got energy %d, want 1940", energy)
	}
}

func TestSolveDay12Part1Analytical(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "period-6-moons",
			input: "<x=0, y=0, z=0>\n<x=0, y=0, z=0>\n<x=0, y=0, z=0>\n<x=4, y=4, z=4>\n",
			want:  "54",
		},
		{
			name:  "crlf-and-extra-spaces",
			input: "  < x = 0 , y = 0 , z = 0 >\r\n<x=0, y=0, z=0>\r\n<x=0, y=0, z=0>\r\n<x=4, y=4, z=4>\r\n  ",
			want:  "54",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay12Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay12Part1ErrorsAndCancellation(t *testing.T) {
	badInputs := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace", input: "   \n\t\n  "},
		{name: "missing-brackets", input: "x=1, y=2, z=3"},
		{name: "wrong-coord-count", input: "<x=1, y=2>"},
		{name: "wrong-axis-order", input: "<y=1, x=2, z=3>"},
		{name: "missing-equals", input: "<x1, y=2, z=3>"},
		{name: "non-integer", input: "<x=1, y=abc, z=3>"},
	}

	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay12Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := solveDay12Part1(ctx, "<x=0, y=0, z=0>\n<x=4, y=4, z=4>\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestSolveDay12Part2Examples(t *testing.T) {
	ex1 := `<x=-1, y=0, z=2>
<x=2, y=-10, z=-7>
<x=4, y=-8, z=8>
<x=3, y=5, z=-1>`

	axisTests := []struct {
		name string
		pos  []int64
		want int64
	}{
		{name: "example1-x", pos: []int64{-1, 2, 4, 3}, want: 18},
		{name: "example1-y", pos: []int64{0, -10, -8, 5}, want: 28},
		{name: "example1-z", pos: []int64{2, -7, 8, -1}, want: 44},
	}
	for _, tc := range axisTests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := findDay12AxisPeriod(context.Background(), tc.pos)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}

	got1, err := solveDay12Part2(context.Background(), ex1)
	if err != nil {
		t.Fatalf("example 1 failed: %v", err)
	}
	if got1 != "2772" {
		t.Fatalf("example 1 got %q, want %q", got1, "2772")
	}

	ex2 := `<x=-8, y=-10, z=0>
<x=5, y=5, z=10>
<x=2, y=-7, z=3>
<x=9, y=-8, z=-3>`
	got2, err := solveDay12Part2(context.Background(), ex2)
	if err != nil {
		t.Fatalf("example 2 failed: %v", err)
	}
	if got2 != "4686774924" {
		t.Fatalf("example 2 got %q, want %q", got2, "4686774924")
	}
}

func TestSolveDay12Part2EdgeCasesAndBruteForceCrossCheck(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "period-6-moons",
			input: "<x=0, y=0, z=0>\n<x=0, y=0, z=0>\n<x=0, y=0, z=0>\n<x=4, y=4, z=4>\n",
			want:  "6",
		},
		{
			name:  "crlf-and-extra-spaces",
			input: "  < x = 0 , y = 0 , z = 0 >\r\n<x=0, y=0, z=0>\r\n<x=0, y=0, z=0>\r\n<x=4, y=4, z=4>\r\n  ",
			want:  "6",
		},
		{
			name:  "identical-moons",
			input: "<x=1, y=2, z=3>\n<x=1, y=2, z=3>\n",
			want:  "1",
		},
		{
			name:  "single-moon",
			input: "<x=5, y=-3, z=2>\n",
			want:  "1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay12Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	// Cross-check Example 1 with direct 3D stepDay12 brute-force simulation.
	ex1 := `<x=-1, y=0, z=2>
<x=2, y=-10, z=-7>
<x=4, y=-8, z=8>
<x=3, y=5, z=-1>`
	initMoons, err := parseDay12Moons(ex1)
	if err != nil {
		t.Fatalf("parseDay12Moons failed: %v", err)
	}
	moons := append([]day12Moon(nil), initMoons...)
	var bruteSteps int
	for step := 1; step <= 2772; step++ {
		stepDay12(moons)
		if reflect.DeepEqual(moons, initMoons) {
			bruteSteps = step
			break
		}
	}
	if bruteSteps != 2772 {
		t.Fatalf("brute-force first repeat = %d, want 2772", bruteSteps)
	}
	got, err := solveDay12Part2(context.Background(), ex1)
	if err != nil {
		t.Fatalf("solveDay12Part2 failed: %v", err)
	}
	if got != "2772" {
		t.Fatalf("solveDay12Part2 got %q, want %q", got, "2772")
	}
}

func TestSolveDay12Part2ErrorsAndCancellation(t *testing.T) {
	badInputs := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace", input: "   \n\t\n  "},
		{name: "missing-brackets", input: "x=1, y=2, z=3"},
		{name: "wrong-coord-count", input: "<x=1, y=2>"},
		{name: "wrong-axis-order", input: "<y=1, x=2, z=3>"},
		{name: "missing-equals", input: "<x1, y=2, z=3>"},
		{name: "non-integer", input: "<x=1, y=abc, z=3>"},
	}

	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay12Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := solveDay12Part2(ctx, "<x=0, y=0, z=0>\n<x=4, y=4, z=4>\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}
