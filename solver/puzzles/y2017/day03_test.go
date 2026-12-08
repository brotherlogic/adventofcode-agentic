package y2017

import (
	"context"
	"errors"
	"math"
	"math/big"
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

func TestDay03Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 3, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 3, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 3, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "gt_1", input: "1", want: "2"},
		{name: "gt_2", input: "2", want: "4"},
		{name: "gt_3", input: "3", want: "4"},
		{name: "gt_4", input: "4", want: "5"},
		{name: "gt_5", input: "5", want: "10"},
		{name: "gt_10", input: "10", want: "11"},
		{name: "gt_11", input: "11", want: "23"},
		{name: "gt_23", input: "23", want: "25"},
		{name: "gt_25", input: "25", want: "26"},
		{name: "gt_26", input: "26", want: "54"},
		{name: "gt_54", input: "54", want: "57"},
		{name: "gt_57", input: "57", want: "59"},
		{name: "gt_59", input: "59", want: "122"},
		{name: "gt_122", input: "122", want: "133"},
		{name: "gt_133", input: "133", want: "142"},
		{name: "gt_142", input: "142", want: "147"},
		{name: "gt_147", input: "147", want: "304"},
		{name: "gt_304", input: "304", want: "330"},
		{name: "gt_330", input: "330", want: "351"},
		{name: "gt_351", input: "351", want: "362"},
		{name: "gt_362", input: "362", want: "747"},
		{name: "gt_747", input: "747", want: "806"},
		{name: "gt_805", input: "805", want: "806"},
		{name: "gt_806", input: "806", want: "880"},
		{name: "whitespace_crlf", input: "  747\r\n", want: "806"},
		{name: "whitespace_tabs_newlines", input: "\n\t362 \n", want: "747"},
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

func TestDay03Part2LargeInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 3, 2) to be registered")
	}

	got, err := fn(context.Background(), strconv.FormatInt(math.MaxInt64, 10))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	val, ok := new(big.Int).SetString(got, 10)
	if !ok {
		t.Fatalf("expected numeric output, got %q", got)
	}
	if val.Cmp(big.NewInt(math.MaxInt64)) <= 0 {
		t.Fatalf("expected output > %d, got %s", int64(math.MaxInt64), val.String())
	}
}

func TestDay03Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 3, 2) to be registered")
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

func TestDay03Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 3, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "747\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
