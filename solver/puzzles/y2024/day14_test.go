package y2024

import (
	"context"
	"errors"
	"slices"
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
