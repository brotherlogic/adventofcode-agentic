package y2017

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day20SampleInput = "" +
	"p=< 3,0,0>, v=< 2,0,0>, a=<-1,0,0>\n" +
	"p=< 4,0,0>, v=< 0,0,0>, a=<-2,0,0>\n"

const day20Part2SampleInput = "" +
	"p=<-6,0,0>, v=< 3,0,0>, a=< 0,0,0>\n" +
	"p=<-4,0,0>, v=< 2,0,0>, a=< 0,0,0>\n" +
	"p=<-2,0,0>, v=< 1,0,0>, a=< 0,0,0>\n" +
	"p=< 3,0,0>, v=<-1,0,0>, a=< 0,0,0>\n"

func lookupDay20Part1(t *testing.T) registry.SolveFunc {
	t.Helper()
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 20, 1) to be registered in default registry")
	}
	return fn
}

func TestDay20Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 20, Part: 1}
	lookupDay20Part1(t)

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay20Part1Sample(t *testing.T) {
	fn := lookupDay20Part1(t)

	crlfSample := strings.ReplaceAll(day20SampleInput, "\n", "\r\n")
	paddedSample := "\n  \n  " + strings.ReplaceAll(strings.TrimSuffix(day20SampleInput, "\n"), "\n", "  \n  ") + "  \n\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample", input: day20SampleInput, want: "0"},
		{name: "sample_crlf", input: crlfSample, want: "0"},
		{name: "sample_whitespace_and_blank_lines", input: paddedSample, want: "0"},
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

func TestDay20Part1EdgeCases(t *testing.T) {
	fn := lookupDay20Part1(t)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "accel_tie_opposing_velocity",
			input: "" +
				"p=<0,0,0>, v=<-5,0,0>, a=<-1,0,0>\n" +
				"p=<0,0,0>, v=<10,0,0>, a=<-1,0,0>\n",
			want: "1",
		},
		{
			name: "accel_and_vel_tie_position",
			input: "" +
				"p=<-10,0,0>, v=<0,0,0>, a=<1,0,0>\n" +
				"p=<10,0,0>, v=<0,0,0>, a=<1,0,0>\n",
			want: "0",
		},
		{
			name: "zero_accel_stationary_wins",
			input: "" +
				"p=<0,0,0>, v=<1,0,0>, a=<0,0,0>\n" +
				"p=<100,0,0>, v=<0,0,0>, a=<0,0,0>\n",
			want: "1",
		},
		{
			name: "zero_accel_vel_tie_position_opposing",
			input: "" +
				"p=<-100,0,0>, v=<-1,0,0>, a=<0,0,0>\n" +
				"p=<100,0,0>, v=<-1,0,0>, a=<0,0,0>\n",
			want: "1",
		},
		{
			name: "multi_axis_3d",
			input: "" +
				"p=<0,0,0>, v=<0,0,0>, a=<1,-1,1>\n" +
				"p=<1000,1000,1000>, v=<50,50,50>, a=<0,2,0>\n",
			want: "1",
		},
		{
			name:  "single_particle",
			input: "p=<5,-3,2>, v=<1,1,-1>, a=<0,0,1>\n",
			want:  "0",
		},
		{
			name: "exact_tie_prefers_lower_index",
			input: "" +
				"p=<1,2,3>, v=<-1,0,2>, a=<1,1,-1>\n" +
				"p=<1,2,3>, v=<-1,0,2>, a=<1,1,-1>\n",
			want: "0",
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

	t.Run("simulation_consistency", func(t *testing.T) {
		type simParticle struct {
			px, py, pz int64
			vx, vy, vz int64
			ax, ay, az int64
		}
		particles := []simParticle{
			{px: 100, py: -50, pz: 20, vx: -5, vy: 10, vz: -3, ax: 1, ay: -1, az: 1},
			{px: -500, py: 400, pz: 300, vx: 30, vy: -25, vz: -10, ax: -1, ay: 1, az: 0},
			{px: 200, py: -300, pz: 100, vx: 20, vy: 10, vz: 5, ax: -1, ay: 1, az: 0},
			{px: 0, py: 0, pz: 0, vx: 0, vy: 0, vz: 0, ax: 2, ay: 0, az: 0},
		}

		var sb strings.Builder
		for _, p := range particles {
			sb.WriteString("p=<")
			sb.WriteString(strconv.FormatInt(p.px, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.py, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.pz, 10))
			sb.WriteString(">, v=<")
			sb.WriteString(strconv.FormatInt(p.vx, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.vy, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.vz, 10))
			sb.WriteString(">, a=<")
			sb.WriteString(strconv.FormatInt(p.ax, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.ay, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.az, 10))
			sb.WriteString(">\n")
		}

		const ticks = 5000
		for tick := 0; tick < ticks; tick++ {
			for i := range particles {
				particles[i].vx += particles[i].ax
				particles[i].vy += particles[i].ay
				particles[i].vz += particles[i].az
				particles[i].px += particles[i].vx
				particles[i].py += particles[i].vy
				particles[i].pz += particles[i].vz
			}
		}

		bestIdx := 0
		bestDist := int64(math.MaxInt64)
		abs64 := func(x int64) int64 {
			if x < 0 {
				return -x
			}
			return x
		}
		for i, p := range particles {
			d := abs64(p.px) + abs64(p.py) + abs64(p.pz)
			if d < bestDist {
				bestDist = d
				bestIdx = i
			}
		}

		got, err := fn(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := strconv.Itoa(bestIdx)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestDay20Part1Errors(t *testing.T) {
	fn := lookupDay20Part1(t)

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "missing_accel", input: "p=<1,2,3>, v=<4,5,6>\n"},
		{name: "wrong_field_order", input: "v=<1,2,3>, p=<4,5,6>, a=<7,8,9>\n"},
		{name: "wrong_coord_count", input: "p=<1,2>, v=<3,4,5>, a=<6,7,8>\n"},
		{name: "non_integer_coord", input: "p=<1,x,3>, v=<4,5,6>, a=<7,8,9>\n"},
		{name: "trailing_garbage", input: "p=<1,2,3>, v=<4,5,6>, a=<7,8,9> extra\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("cancelled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := fn(ctx, day20SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func lookupDay20Part2(t *testing.T) registry.SolveFunc {
	t.Helper()
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 20, 2) to be registered in default registry")
	}
	return fn
}

func TestDay20Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 20, Part: 2}
	lookupDay20Part2(t)

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay20Part2Sample(t *testing.T) {
	fn := lookupDay20Part2(t)

	crlfSample := strings.ReplaceAll(day20Part2SampleInput, "\n", "\r\n")
	paddedSample := "\n  \n  " + strings.ReplaceAll(strings.TrimSuffix(day20Part2SampleInput, "\n"), "\n", "  \n  ") + "  \n\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample", input: day20Part2SampleInput, want: "1"},
		{name: "sample_crlf", input: crlfSample, want: "1"},
		{name: "sample_whitespace_and_blank_lines", input: paddedSample, want: "1"},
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

func TestDay20Part2EdgeCases(t *testing.T) {
	fn := lookupDay20Part2(t)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_particle",
			input: "p=<5,-3,2>, v=<1,1,-1>, a=<0,0,1>\n",
			want:  "1",
		},
		{
			name: "no_collisions",
			input: "" +
				"p=<1,0,0>, v=<1,0,0>, a=<1,0,0>\n" +
				"p=<-1,0,0>, v=<-1,0,0>, a=<-1,0,0>\n" +
				"p=<0,1,0>, v=<0,1,0>, a=<0,1,0>\n",
			want: "3",
		},
		{
			name: "initial_collision_t0_prevents_later_collision",
			input: "" +
				"p=<0,0,0>, v=<1,0,0>, a=<0,0,0>\n" +
				"p=<0,0,0>, v=<0,0,0>, a=<0,0,0>\n" +
				"p=<2,0,0>, v=<0,0,0>, a=<0,0,0>\n",
			want: "1",
		},
		{
			name: "prevented_chain_collision",
			input: "" +
				"p=<-2,0,0>, v=<2,0,0>, a=<0,0,0>\n" +
				"p=<2,0,0>, v=<-2,0,0>, a=<0,0,0>\n" +
				"p=<4,0,0>, v=<-1,0,0>, a=<0,0,0>\n",
			want: "1",
		},
		{
			name: "multi_particle_accel_collision",
			input: "" +
				"p=<0,0,0>, v=<0,0,0>, a=<2,1,-1>\n" +
				"p=<6,0,0>, v=<2,2,-2>, a=<0,0,0>\n" +
				"p=<18,6,0>, v=<0,0,-2>, a=<-1,0,0>\n" +
				"p=<100,100,100>, v=<1,1,1>, a=<1,1,1>\n",
			want: "1",
		},
		{
			name: "distinct_locations_same_tick",
			input: "" +
				"p=<-2,0,0>, v=<1,0,0>, a=<0,0,0>\n" +
				"p=<2,0,0>, v=<-1,0,0>, a=<0,0,0>\n" +
				"p=<-2,10,0>, v=<1,0,0>, a=<0,0,0>\n" +
				"p=<2,10,0>, v=<-1,0,0>, a=<0,0,0>\n" +
				"p=<0,0,5>, v=<0,0,0>, a=<0,0,0>\n",
			want: "1",
		},
		{
			name: "quadratic_two_positive_roots",
			input: "" +
				"p=<0,0,0>, v=<0,0,0>, a=<2,0,0>\n" +
				"p=<-2,0,0>, v=<4,0,0>, a=<0,0,0>\n" +
				"p=<6,0,0>, v=<0,0,0>, a=<0,0,0>\n",
			want: "1",
		},
		{
			name: "non_integer_crossing_no_collision",
			input: "" +
				"p=<0,0,0>, v=<1,0,0>, a=<0,0,0>\n" +
				"p=<1,0,0>, v=<-1,0,0>, a=<0,0,0>\n",
			want: "2",
		},
		{
			name: "two_axes_match_third_differs",
			input: "" +
				"p=<-2,-2,0>, v=<1,1,0>, a=<0,0,0>\n" +
				"p=<2,2,1>, v=<-1,-1,0>, a=<0,0,0>\n",
			want: "2",
		},
		{
			name: "distant_future_collision",
			input: "" +
				"p=<0,0,0>, v=<1,0,0>, a=<0,0,0>\n" +
				"p=<2000000,0,0>, v=<-1,0,0>, a=<0,0,0>\n" +
				"p=<0,1,0>, v=<0,0,0>, a=<0,0,0>\n",
			want: "1",
		},
		{
			name: "large_coordinates_bigint_fallback",
			input: "" +
				"p=<0,0,0>, v=<1000000000,0,0>, a=<0,0,0>\n" +
				"p=<2000000000000,0,0>, v=<-1000000000,0,0>, a=<0,0,0>\n" +
				"p=<0,10,0>, v=<0,0,0>, a=<2,0,0>\n" +
				"p=<1000000000,10,0>, v=<1000000000,0,0>, a=<0,0,0>\n" +
				"p=<0,1,0>, v=<0,0,0>, a=<0,0,0>\n",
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

	t.Run("simulation_consistency", func(t *testing.T) {
		type simParticle struct {
			px, py, pz int64
			vx, vy, vz int64
			ax, ay, az int64
			dead       bool
		}
		// Mix of t=0 collisions, 3-way accelerated collisions, prevented collisions, and diverging survivors.
		particles := []simParticle{
			{px: 0, py: 0, pz: 0, vx: 1, vy: 0, vz: 0, ax: 0, ay: 0, az: 0},
			{px: 0, py: 0, pz: 0, vx: -1, vy: 2, vz: 0, ax: 0, ay: 0, az: 0},
			{px: 5, py: 0, pz: 0, vx: 0, vy: 0, vz: 0, ax: 0, ay: 0, az: 0},
			{px: 0, py: 0, pz: 0, vx: 0, vy: 0, vz: 0, ax: 2, ay: 1, az: -1},
			{px: 6, py: 0, pz: 0, vx: 2, vy: 2, vz: -2, ax: 0, ay: 0, az: 0},
			{px: 18, py: 6, pz: 0, vx: 0, vy: 0, vz: -2, ax: -1, ay: 0, az: 0},
			{px: -2, py: 5, pz: 1, vx: 2, vy: 0, vz: 0, ax: 0, ay: 0, az: 0},
			{px: 2, py: 5, pz: 1, vx: -2, vy: 0, vz: 0, ax: 0, ay: 0, az: 0},
			{px: 4, py: 5, pz: 1, vx: -1, vy: 0, vz: 0, ax: 0, ay: 0, az: 0},
			{px: -100, py: 20, pz: -30, vx: 1, vy: 1, vz: 1, ax: 1, ay: 0, az: -1},
			{px: 100, py: 20, pz: -30, vx: -9, vy: 1, vz: 1, ax: 0, ay: 0, az: -1},
			{px: 10, py: -10, pz: 10, vx: 3, vy: -2, vz: 1, ax: 2, ay: -1, az: 1},
			{px: -10, py: 10, pz: -10, vx: -3, vy: 2, vz: -1, ax: -2, ay: 1, az: -1},
			{px: 0, py: 50, pz: 0, vx: 0, vy: 5, vz: 0, ax: 0, ay: 1, az: 0},
			{px: 0, py: -50, pz: 0, vx: 0, vy: -5, vz: 0, ax: 0, ay: -1, az: 0},
			{px: 30, py: 30, pz: 30, vx: 2, vy: 3, vz: 4, ax: 1, ay: 1, az: 1},
		}

		var sb strings.Builder
		for _, p := range particles {
			sb.WriteString("p=<")
			sb.WriteString(strconv.FormatInt(p.px, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.py, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.pz, 10))
			sb.WriteString(">, v=<")
			sb.WriteString(strconv.FormatInt(p.vx, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.vy, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.vz, 10))
			sb.WriteString(">, a=<")
			sb.WriteString(strconv.FormatInt(p.ax, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.ay, 10))
			sb.WriteByte(',')
			sb.WriteString(strconv.FormatInt(p.az, 10))
			sb.WriteString(">\n")
		}

		type posKey struct{ x, y, z int64 }
		removeCollisions := func() {
			counts := make(map[posKey]int, len(particles))
			for _, p := range particles {
				if p.dead {
					continue
				}
				counts[posKey{p.px, p.py, p.pz}]++
			}
			for i := range particles {
				if particles[i].dead {
					continue
				}
				if counts[posKey{particles[i].px, particles[i].py, particles[i].pz}] > 1 {
					particles[i].dead = true
				}
			}
		}

		removeCollisions()
		const ticks = 500
		for tick := 0; tick < ticks; tick++ {
			for i := range particles {
				if particles[i].dead {
					continue
				}
				particles[i].vx += particles[i].ax
				particles[i].vy += particles[i].ay
				particles[i].vz += particles[i].az
				particles[i].px += particles[i].vx
				particles[i].py += particles[i].vy
				particles[i].pz += particles[i].vz
			}
			removeCollisions()
		}

		// Verify all surviving pairs are strictly separating on at least one axis so no later collisions exist.
		separatingAxis := func(dp, dv, da int64) bool {
			return (dp > 0 && dv >= 0 && da >= 0 && (dv > 0 || da > 0)) ||
				(dp < 0 && dv <= 0 && da <= 0 && (dv < 0 || da < 0))
		}
		survivors := 0
		for i := range particles {
			if particles[i].dead {
				continue
			}
			survivors++
			for j := i + 1; j < len(particles); j++ {
				if particles[j].dead {
					continue
				}
				sep := separatingAxis(particles[i].px-particles[j].px, particles[i].vx-particles[j].vx, particles[i].ax-particles[j].ax) ||
					separatingAxis(particles[i].py-particles[j].py, particles[i].vy-particles[j].vy, particles[i].ay-particles[j].ay) ||
					separatingAxis(particles[i].pz-particles[j].pz, particles[i].vz-particles[j].vz, particles[i].az-particles[j].az)
				if !sep {
					t.Fatalf("surviving pair (%d, %d) is not yet guaranteed diverging after %d ticks", i, j, ticks)
				}
			}
		}

		got, err := fn(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := strconv.Itoa(survivors)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestDay20Part2Errors(t *testing.T) {
	fn := lookupDay20Part2(t)

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "missing_accel", input: "p=<1,2,3>, v=<4,5,6>\n"},
		{name: "wrong_field_order", input: "v=<1,2,3>, p=<4,5,6>, a=<7,8,9>\n"},
		{name: "wrong_coord_count", input: "p=<1,2>, v=<3,4,5>, a=<6,7,8>\n"},
		{name: "non_integer_coord", input: "p=<1,x,3>, v=<4,5,6>, a=<7,8,9>\n"},
		{name: "trailing_garbage", input: "p=<1,2,3>, v=<4,5,6>, a=<7,8,9> extra\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("cancelled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := fn(ctx, day20Part2SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
