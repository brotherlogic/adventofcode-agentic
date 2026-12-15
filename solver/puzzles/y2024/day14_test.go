package y2024

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day14OfficialExample = "p=0,4 v=3,-3\n" +
	"p=6,3 v=-1,-3\n" +
	"p=10,3 v=-1,2\n" +
	"p=2,0 v=2,-1\n" +
	"p=0,0 v=1,3\n" +
	"p=3,0 v=-2,-2\n" +
	"p=7,6 v=-1,-3\n" +
	"p=3,0 v=-1,-2\n" +
	"p=9,3 v=2,3\n" +
	"p=7,3 v=-1,2\n" +
	"p=2,4 v=2,-3\n" +
	"p=9,5 v=-3,-3\n"

const day14RealGridSample = "p=0,4 v=3,-3\n" +
	"p=10,10 v=-1,-1\n" +
	"p=10,90 v=-1,1\n" +
	"p=90,90 v=1,1\n" +
	"p=90,90 v=1,1\n" +
	"p=50,10 v=0,1\n" +
	"p=10,51 v=1,0\n"

func TestDay14Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 14, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 14, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14Part1OfficialExample11x7(t *testing.T) {
	got, err := solveDay14Part1WithDimensions(context.Background(), day14OfficialExample, 11, 7, 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12" {
		t.Fatalf("got %q, want %q", got, "12")
	}
}

func TestDay14RobotPositionTrace(t *testing.T) {
	robot := day14Robot{px: 2, py: 4, vx: 2, vy: -3}
	want := []struct {
		t int64
		x int64
		y int64
	}{
		{t: 0, x: 2, y: 4},
		{t: 1, x: 4, y: 1},
		{t: 2, x: 6, y: 5},
		{t: 3, x: 8, y: 2},
		{t: 4, x: 10, y: 6},
		{t: 5, x: 1, y: 3},
	}

	for _, tc := range want {
		x, y := day14PositionAfter(robot, 11, 7, tc.t)
		if x != tc.x || y != tc.y {
			t.Fatalf("t=%d: got (%d, %d), want (%d, %d)", tc.t, x, y, tc.x, tc.y)
		}
	}
}

func TestDay14Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 14, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "all_quadrants_with_wrap_midline_and_overlap",
			input: day14RealGridSample,
			want:  "2",
		},
		{
			name: "missing_quadrant_gives_zero",
			input: "p=0,4 v=3,-3\n" +
				"p=10,10 v=-1,-1\n" +
				"p=10,90 v=-1,1\n",
			want: "0",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "  \r\n\t ",
			want:  "0",
		},
		{
			name: "crlf_and_extra_blank_lines",
			input: "\r\np=0,4 v=3,-3\r\n\r\n" +
				"p=10,10 v=-1,-1\r\n" +
				"p=10,90 v=-1,1\r\n" +
				"p=90,90 v=1,1\r\n\r\n",
			want: "1",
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

func TestDay14Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "missing_velocity_field",
			input: "p=0,4\n",
		},
		{
			name:  "extra_fields",
			input: "p=0,4 v=3,-3 z=1,2\n",
		},
		{
			name:  "wrong_position_prefix",
			input: "q=0,4 v=3,-3\n",
		},
		{
			name:  "wrong_velocity_prefix",
			input: "p=0,4 w=3,-3\n",
		},
		{
			name:  "missing_comma",
			input: "p=04 v=3,-3\n",
		},
		{
			name:  "extra_comma",
			input: "p=0,4,1 v=3,-3\n",
		},
		{
			name:  "non_numeric_value",
			input: "p=0,abc v=3,-3\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay14Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	dimTests := []struct {
		name    string
		width   int64
		height  int64
		seconds int64
	}{
		{name: "zero_width", width: 0, height: 7, seconds: 100},
		{name: "negative_width", width: -11, height: 7, seconds: 100},
		{name: "zero_height", width: 11, height: 0, seconds: 100},
		{name: "negative_height", width: 11, height: -7, seconds: 100},
		{name: "negative_seconds", width: 11, height: 7, seconds: -1},
	}

	for _, tc := range dimTests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay14Part1WithDimensions(context.Background(), day14OfficialExample, tc.width, tc.height, tc.seconds); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay14Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay14Part1(ctx, day14OfficialExample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func buildDay14TreeScenario(width, height, targetT int64, includeOverlap bool) string {
	type pt struct{ x, y int64 }
	occupied := make(map[pt]bool)
	var targets []pt

	addPoint := func(x, y int64) {
		p := pt{x: x, y: y}
		if !occupied[p] {
			occupied[p] = true
			targets = append(targets, p)
		}
	}

	boxSize := int64(21)
	if width-4 < boxSize {
		boxSize = width - 4
	}
	if height-4 < boxSize {
		boxSize = height - 4
	}
	if boxSize%2 == 0 {
		boxSize--
	}

	cx := width / 2
	cy := height / 2
	left := cx - boxSize/2
	right := cx + boxSize/2
	top := cy - boxSize/2
	bottom := cy + boxSize/2

	// Rectangular frame around the tree, spanning the grid midlines.
	for x := left; x <= right; x++ {
		addPoint(x, top)
		addPoint(x, bottom)
	}
	for y := top; y <= bottom; y++ {
		addPoint(left, y)
		addPoint(right, y)
	}

	// Filled triangular tree inside the frame.
	treeTop := top + 2
	treeHeight := boxSize - 5
	for row := int64(0); row < treeHeight; row++ {
		halfSpan := (row * (boxSize/2 - 2)) / max(1, treeHeight-1)
		for dx := -halfSpan; dx <= halfSpan; dx++ {
			addPoint(cx+dx, treeTop+row)
		}
	}
	// Trunk at the base.
	addPoint(cx, bottom-2)

	// Deterministic scattered noise robots.
	totalRobots := 500
	if width*height < 1000 {
		totalRobots = len(targets) + 20
	}
	seed := uint64(0x9e3779b97f4a7c15)
	for len(targets) < totalRobots {
		seed ^= seed << 13
		seed ^= seed >> 7
		seed ^= seed << 17
		nx := int64(seed % uint64(width))
		ny := int64((seed >> 16) % uint64(height))
		addPoint(nx, ny)
	}

	if includeOverlap && len(targets) > 0 {
		overlapPt := targets[len(targets)-1]
		targets = append(targets, overlapPt, overlapPt)
	}

	var b strings.Builder
	for i, p := range targets {
		vx := int64((i%17)+1) * 3
		if i%2 == 1 {
			vx = -vx
		}
		vy := int64((i%19)+1) * 5
		if i%3 == 0 {
			vy = -vy
		}
		// Keep velocities non-zero mod width and height so robots disperse away from targetT.
		if day14Mod(vx, width) == 0 {
			vx++
		}
		if day14Mod(vy, height) == 0 {
			vy++
		}
		px := day14Mod(p.x-vx*targetT, width)
		py := day14Mod(p.y-vy*targetT, height)
		fmt.Fprintf(&b, "p=%d,%d v=%d,%d\n", px, py, vx, vy)
	}
	return b.String()
}

func TestDay14Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 14, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 14, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14Part2SyntheticTrees(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 14, 2) to be registered")
	}

	t.Run("full_101x103_with_overlap", func(t *testing.T) {
		input := buildDay14TreeScenario(101, 103, 7342, true)
		got, err := fn(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "7342" {
			t.Fatalf("got %q, want %q", got, "7342")
		}
	})

	t.Run("small_coprime_23x29", func(t *testing.T) {
		input := buildDay14TreeScenario(23, 29, 419, false)
		got, err := solveDay14Part2WithDimensions(context.Background(), input, 23, 29)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "419" {
			t.Fatalf("got %q, want %q", got, "419")
		}
	})

	t.Run("non_coprime_18x24", func(t *testing.T) {
		input := buildDay14TreeScenario(18, 24, 37, false)
		got, err := solveDay14Part2WithDimensions(context.Background(), input, 18, 24)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "37" {
			t.Fatalf("got %q, want %q", got, "37")
		}
	})

	t.Run("already_formed_at_zero", func(t *testing.T) {
		input := buildDay14TreeScenario(23, 29, 0, false)
		got, err := solveDay14Part2WithDimensions(context.Background(), input, 23, 29)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("empty_input", func(t *testing.T) {
		got, err := fn(context.Background(), "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("whitespace_only", func(t *testing.T) {
		got, err := fn(context.Background(), "  \r\n\t ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("crlf_and_extra_blank_lines", func(t *testing.T) {
		base := buildDay14TreeScenario(23, 29, 155, false)
		crlf := "\r\n" + strings.ReplaceAll(base, "\n", "\r\n\r\n")
		got, err := solveDay14Part2WithDimensions(context.Background(), crlf, 23, 29)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "155" {
			t.Fatalf("got %q, want %q", got, "155")
		}
	})
}

func TestDay14Part2Errors(t *testing.T) {
	badInputs := []struct {
		name  string
		input string
	}{
		{name: "missing_velocity_field", input: "p=0,4\n"},
		{name: "wrong_position_prefix", input: "q=0,4 v=3,-3\n"},
		{name: "non_numeric_value", input: "p=0,abc v=3,-3\n"},
	}
	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay14Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	dimTests := []struct {
		name   string
		width  int64
		height int64
	}{
		{name: "zero_width", width: 0, height: 7},
		{name: "negative_width", width: -11, height: 7},
		{name: "zero_height", width: 11, height: 0},
		{name: "negative_height", width: 11, height: -7},
	}
	for _, tc := range dimTests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay14Part2WithDimensions(context.Background(), day14OfficialExample, tc.width, tc.height); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay14Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay14Part2(ctx, day14OfficialExample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
