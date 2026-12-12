package y2021

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay17Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 17, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 17, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestParseDay17Target(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		cases := []struct {
			name  string
			input string
			want  day17Target
		}{
			{
				name:  "sample",
				input: "target area: x=20..30, y=-10..-5",
				want:  day17Target{xMin: 20, xMax: 30, yMin: -10, yMax: -5},
			},
			{
				name:  "whitespace",
				input: "  target area: x=20..30, y=-10..-5 \n",
				want:  day17Target{xMin: 20, xMax: 30, yMin: -10, yMax: -5},
			},
			{
				name:  "negative_x",
				input: "target area: x=-30..-20, y=-10..-5",
				want:  day17Target{xMin: -30, xMax: -20, yMin: -10, yMax: -5},
			},
			{
				name:  "positive_y",
				input: "target area: x=20..30, y=5..10",
				want:  day17Target{xMin: 20, xMax: 30, yMin: 5, yMax: 10},
			},
			{
				name:  "single_point",
				input: "target area: x=21..21, y=-10..-10",
				want:  day17Target{xMin: 21, xMax: 21, yMin: -10, yMax: -10},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := parseDay17Target(tc.input)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != tc.want {
					t.Fatalf("got %+v, want %+v", got, tc.want)
				}
			})
		}
	})

	t.Run("invalid", func(t *testing.T) {
		cases := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace_only", input: "   \n\t  "},
			{name: "missing_prefix", input: "x=20..30, y=-10..-5"},
			{name: "missing_x", input: "target area: z=20..30, y=-10..-5"},
			{name: "missing_y", input: "target area: x=20..30, z=-10..-5"},
			{name: "reversed_x", input: "target area: x=30..20, y=-10..-5"},
			{name: "reversed_y", input: "target area: x=20..30, y=-5..-10"},
			{name: "non_int_x", input: "target area: x=20..abc, y=-10..-5"},
			{name: "non_int_y", input: "target area: x=20..30, y=-10..xyz"},
			{name: "extra_field", input: "target area: x=20..30, y=-10..-5, z=1..2"},
			{name: "multiline", input: "target area: x=20..30, y=-10..-5\nextra"},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := parseDay17Target(tc.input); err == nil {
					t.Fatalf("expected error for input %q", tc.input)
				}
			})
		}
	})
}

func TestDay17Part1Sample(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 17, 1) to be registered")
	}

	got, err := fn(context.Background(), "target area: x=20..30, y=-10..-5\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "45" {
		t.Fatalf("got %q, want %q", got, "45")
	}
}

func bruteForceDay17MaxY(target day17Target) (int64, bool) {
	var vxMin, vxMax int64
	if target.xMin >= 0 {
		vxMin, vxMax = 0, target.xMax
	} else if target.xMax <= 0 {
		vxMin, vxMax = target.xMin, 0
	} else {
		vxMin, vxMax = target.xMin, target.xMax
	}

	vyMin := target.yMin
	if vyMin > 0 {
		vyMin = 0
	}
	vyMax := -target.yMin
	if target.yMax > vyMax {
		vyMax = target.yMax
	}

	best := int64(0)
	found := false
	for vx0 := vxMin; vx0 <= vxMax; vx0++ {
		for vy0 := vyMin; vy0 <= vyMax; vy0++ {
			x, y := int64(0), int64(0)
			vx, vy := vx0, vy0
			peak := int64(0)
			for step := 0; step < 5000; step++ {
				x += vx
				y += vy
				if vx > 0 {
					vx--
				} else if vx < 0 {
					vx++
				}
				vy--
				if y > peak {
					peak = y
				}
				if x >= target.xMin && x <= target.xMax && y >= target.yMin && y <= target.yMax {
					if !found || peak > best {
						best = peak
						found = true
					}
					break
				}
				if vx == 0 && (x < target.xMin || x > target.xMax) {
					break
				}
				if vx >= 0 && x > target.xMax {
					break
				}
				if vx <= 0 && x < target.xMin {
					break
				}
				if vy < 0 && y < target.yMin {
					break
				}
			}
		}
	}
	return best, found
}

func TestDay17Part1EdgeCases(t *testing.T) {
	t.Run("non_triangular_x", func(t *testing.T) {
		got, err := solveDay17Part1(context.Background(), "target area: x=11..12, y=-10..-5")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("negative_x", func(t *testing.T) {
		got, err := solveDay17Part1(context.Background(), "target area: x=-30..-20, y=-10..-5")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "45" {
			t.Fatalf("got %q, want %q", got, "45")
		}
	})

	t.Run("straddling_x_zero", func(t *testing.T) {
		got, err := solveDay17Part1(context.Background(), "target area: x=-5..5, y=-10..-5")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "45" {
			t.Fatalf("got %q, want %q", got, "45")
		}
	})

	t.Run("positive_y", func(t *testing.T) {
		got, err := solveDay17Part1(context.Background(), "target area: x=20..30, y=5..10")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "55" {
			t.Fatalf("got %q, want %q", got, "55")
		}
	})

	t.Run("narrow_1x1_triangular", func(t *testing.T) {
		got, err := solveDay17Part1(context.Background(), "target area: x=21..21, y=-10..-10")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "45" {
			t.Fatalf("got %q, want %q", got, "45")
		}
	})

	t.Run("narrow_1x1_non_triangular", func(t *testing.T) {
		got, err := solveDay17Part1(context.Background(), "target area: x=11..11, y=-10..-10")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("unbounded_height_y_contains_zero", func(t *testing.T) {
		if _, err := solveDay17Part1(context.Background(), "target area: x=20..30, y=-5..5"); err == nil {
			t.Fatalf("expected error for unbounded maximum height target")
		}
	})

	t.Run("cross_check_bruteforce", func(t *testing.T) {
		inputs := []string{
			"target area: x=20..30, y=-10..-5",
			"target area: x=11..12, y=-10..-5",
			"target area: x=-30..-20, y=-10..-5",
			"target area: x=5..10, y=-8..-4",
			"target area: x=14..14, y=-6..-3",
		}
		for _, in := range inputs {
			target, err := parseDay17Target(in)
			if err != nil {
				t.Fatalf("parseDay17Target(%q) error: %v", in, err)
			}
			want, ok := bruteForceDay17MaxY(target)
			if !ok {
				t.Fatalf("brute force found no solution for %q", in)
			}
			got, err := solveDay17Part1(context.Background(), in)
			if err != nil {
				t.Fatalf("solveDay17Part1(%q) error: %v", in, err)
			}
			if got != strconv.FormatInt(want, 10) {
				t.Fatalf("for %q: got %q, want %d", in, got, want)
			}
		}
	})
}

func TestDay17Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay17Part1(ctx, "target area: x=20..30, y=-10..-5")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay17Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 17, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 17, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17Part2Sample(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 17, 2) to be registered")
	}

	got, err := fn(context.Background(), "target area: x=20..30, y=-10..-5\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "112" {
		t.Fatalf("got %q, want %q", got, "112")
	}
}

func bruteForceDay17Count(target day17Target) int64 {
	var vxMin, vxMax int64
	if target.xMin >= 0 {
		vxMin, vxMax = 0, target.xMax
	} else if target.xMax <= 0 {
		vxMin, vxMax = target.xMin, 0
	} else {
		vxMin, vxMax = target.xMin, target.xMax
	}

	vyMin := target.yMin
	if vyMin > 0 {
		vyMin = 0
	}
	var vyMax int64
	if target.yMax < 0 {
		vyMax = -target.yMin
	} else if target.yMin > 0 {
		vyMax = target.yMax
	} else {
		tMax := -target.xMin
		if target.xMax > tMax {
			tMax = target.xMax
		}
		vyMax = tMax*(tMax-1)/2 + target.yMax
		if target.yMax > vyMax {
			vyMax = target.yMax
		}
	}

	var count int64
	for vx0 := vxMin; vx0 <= vxMax; vx0++ {
		for vy0 := vyMin; vy0 <= vyMax; vy0++ {
			x, y := int64(0), int64(0)
			vx, vy := vx0, vy0
			for step := 0; step < 5000; step++ {
				x += vx
				y += vy
				if vx > 0 {
					vx--
				} else if vx < 0 {
					vx++
				}
				vy--
				if x >= target.xMin && x <= target.xMax && y >= target.yMin && y <= target.yMax {
					count++
					break
				}
				if vx == 0 && (x < target.xMin || x > target.xMax) {
					break
				}
				if vx >= 0 && x > target.xMax {
					break
				}
				if vx <= 0 && x < target.xMin {
					break
				}
				if vy < 0 && y < target.yMin {
					break
				}
			}
		}
	}
	return count
}

func TestDay17Part2EdgeCases(t *testing.T) {
	assertMatchesBruteForce := func(t *testing.T, input string) {
		t.Helper()
		target, err := parseDay17Target(input)
		if err != nil {
			t.Fatalf("parseDay17Target(%q) error: %v", input, err)
		}
		want := bruteForceDay17Count(target)
		got, err := solveDay17Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("solveDay17Part2(%q) error: %v", input, err)
		}
		if got != strconv.FormatInt(want, 10) {
			t.Fatalf("for %q: got %q, want %d", input, got, want)
		}
	}

	t.Run("non_triangular_x", func(t *testing.T) {
		assertMatchesBruteForce(t, "target area: x=11..12, y=-10..-5")
	})

	t.Run("negative_x", func(t *testing.T) {
		got, err := solveDay17Part2(context.Background(), "target area: x=-30..-20, y=-10..-5")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "112" {
			t.Fatalf("got %q, want %q", got, "112")
		}
	})

	t.Run("straddling_x_zero", func(t *testing.T) {
		assertMatchesBruteForce(t, "target area: x=-5..5, y=-10..-5")
	})

	t.Run("positive_y", func(t *testing.T) {
		assertMatchesBruteForce(t, "target area: x=20..30, y=5..10")
	})

	t.Run("narrow_1x1_triangular", func(t *testing.T) {
		assertMatchesBruteForce(t, "target area: x=21..21, y=-10..-10")
	})

	t.Run("narrow_1x1_non_triangular", func(t *testing.T) {
		assertMatchesBruteForce(t, "target area: x=11..11, y=-10..-10")
	})

	t.Run("y_contains_zero_no_stopping_x", func(t *testing.T) {
		got, err := solveDay17Part2(context.Background(), "target area: x=11..12, y=-2..2")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "13" {
			t.Fatalf("got %q, want %q", got, "13")
		}
		assertMatchesBruteForce(t, "target area: x=22..27, y=-3..3")
	})

	t.Run("unbounded_y_contains_zero_stopping_x", func(t *testing.T) {
		if _, err := solveDay17Part2(context.Background(), "target area: x=20..30, y=-5..5"); err == nil {
			t.Fatalf("expected error for unbounded velocity count")
		}
	})

	t.Run("unbounded_contains_origin", func(t *testing.T) {
		if _, err := solveDay17Part2(context.Background(), "target area: x=-2..2, y=-2..2"); err == nil {
			t.Fatalf("expected error for unbounded velocity count containing origin")
		}
	})

	t.Run("cross_check_bruteforce", func(t *testing.T) {
		inputs := []string{
			"target area: x=20..30, y=-10..-5",
			"target area: x=11..12, y=-10..-5",
			"target area: x=-30..-20, y=-10..-5",
			"target area: x=5..10, y=-8..-4",
			"target area: x=14..14, y=-6..-3",
			"target area: x=-12..-11, y=-2..2",
			"target area: x=-8..12, y=-9..-4",
			"target area: x=11..12, y=4..7",
		}
		for _, in := range inputs {
			assertMatchesBruteForce(t, in)
		}
	})
}

func TestDay17Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay17Part2(ctx, "target area: x=20..30, y=-10..-5")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
