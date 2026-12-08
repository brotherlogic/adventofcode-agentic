package y2017

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay03Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 3, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 3, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 3, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "square_1", input: "1", want: "0"},
		{name: "square_12", input: "12", want: "3"},
		{name: "square_23", input: "23", want: "2"},
		{name: "square_1024", input: "1024", want: "31"},
		{name: "whitespace_crlf", input: "  12\r\n", want: "3"},
		{name: "whitespace_tabs_newlines", input: "\n\t23 \n", want: "2"},
		{name: "ring1_2", input: "2", want: "1"},
		{name: "ring1_3", input: "3", want: "2"},
		{name: "ring1_4", input: "4", want: "1"},
		{name: "ring1_5", input: "5", want: "2"},
		{name: "ring1_6", input: "6", want: "1"},
		{name: "ring1_7", input: "7", want: "2"},
		{name: "ring1_8", input: "8", want: "1"},
		{name: "ring1_9", input: "9", want: "2"},
		{name: "ring2_10", input: "10", want: "3"},
		{name: "ring2_11", input: "11", want: "2"},
		{name: "ring2_13", input: "13", want: "4"},
		{name: "ring2_15", input: "15", want: "2"},
		{name: "ring2_17", input: "17", want: "4"},
		{name: "ring2_19", input: "19", want: "2"},
		{name: "ring2_21", input: "21", want: "4"},
		{name: "ring2_25", input: "25", want: "4"},
		{name: "ring3_26", input: "26", want: "5"},
		{name: "ring3_49", input: "49", want: "6"},
		{name: "max_int64", input: strconv.FormatInt(math.MaxInt64, 10), want: "2891526306"},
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

func TestDay03Part1MatchesSimulation(t *testing.T) {
	dirs := [4][2]int{
		{1, 0},  // right
		{0, 1},  // up
		{-1, 0}, // left
		{0, -1}, // down
	}

	x, y := 0, 0
	dirIdx := 0
	stepLen := 1
	stepsInLeg := 0
	legsCompleted := 0

	for n := 1; n <= 500; n++ {
		dist := x
		if dist < 0 {
			dist = -dist
		}
		if y < 0 {
			dist -= y
		} else {
			dist += y
		}

		got, err := solveDay03Part1(context.Background(), strconv.Itoa(n))
		if err != nil {
			t.Fatalf("n=%d: unexpected error: %v", n, err)
		}
		want := strconv.Itoa(dist)
		if got != want {
			t.Fatalf("n=%d: got %q, want %q", n, got, want)
		}

		x += dirs[dirIdx][0]
		y += dirs[dirIdx][1]
		stepsInLeg++
		if stepsInLeg == stepLen {
			stepsInLeg = 0
			dirIdx = (dirIdx + 1) % 4
			legsCompleted++
			if legsCompleted%2 == 0 {
				stepLen++
			}
		}
	}
}

func TestDay03Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 3, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n "},
		{name: "zero", input: "0"},
		{name: "negative", input: "-5"},
		{name: "non_integer", input: "abc"},
		{name: "decimal", input: "12.5"},
		{name: "multiple_tokens", input: "12 23"},
		{name: "overflow", input: "99999999999999999999999999"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 3, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1024\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
