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
