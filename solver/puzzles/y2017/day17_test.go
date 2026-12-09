package y2017

import (
	"context"
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay17Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 17, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 17, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17SpinlockBufferStates(t *testing.T) {
	tests := []struct {
		insertions int
		wantBuf    []int
		wantPos    int
	}{
		{insertions: 0, wantBuf: []int{0}, wantPos: 0},
		{insertions: 1, wantBuf: []int{0, 1}, wantPos: 1},
		{insertions: 2, wantBuf: []int{0, 2, 1}, wantPos: 1},
		{insertions: 3, wantBuf: []int{0, 2, 3, 1}, wantPos: 2},
		{insertions: 4, wantBuf: []int{0, 2, 4, 3, 1}, wantPos: 2},
		{insertions: 5, wantBuf: []int{0, 5, 2, 4, 3, 1}, wantPos: 1},
		{insertions: 6, wantBuf: []int{0, 5, 2, 4, 3, 6, 1}, wantPos: 5},
		{insertions: 7, wantBuf: []int{0, 5, 7, 2, 4, 3, 6, 1}, wantPos: 2},
		{insertions: 8, wantBuf: []int{0, 5, 7, 2, 4, 3, 8, 6, 1}, wantPos: 6},
		{insertions: 9, wantBuf: []int{0, 9, 5, 7, 2, 4, 3, 8, 6, 1}, wantPos: 1},
	}

	for _, tc := range tests {
		gotBuf, gotPos, err := spinlockDay17Buffer(context.Background(), 3, tc.insertions)
		if err != nil {
			t.Fatalf("insertions=%d unexpected error: %v", tc.insertions, err)
		}
		if !slices.Equal(gotBuf, tc.wantBuf) {
			t.Fatalf("insertions=%d buf = %v, want %v", tc.insertions, gotBuf, tc.wantBuf)
		}
		if gotPos != tc.wantPos {
			t.Fatalf("insertions=%d pos = %d, want %d", tc.insertions, gotPos, tc.wantPos)
		}
	}

	buf, pos, err := spinlockDay17Buffer(context.Background(), 3, day17Part1Insertions)
	if err != nil {
		t.Fatalf("insertions=%d unexpected error: %v", day17Part1Insertions, err)
	}
	if buf[pos] != day17Part1Insertions {
		t.Fatalf("buf[pos] = %d, want %d", buf[pos], day17Part1Insertions)
	}
	if got := buf[(pos+1)%len(buf)]; got != 638 {
		t.Fatalf("value after 2017 = %d, want 638", got)
	}
}

func TestDay17SpinlockWrapAround(t *testing.T) {
	buf, pos, err := spinlockDay17Buffer(context.Background(), 0, day17Part1Insertions)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pos != len(buf)-1 {
		t.Fatalf("pos = %d, want last index %d", pos, len(buf)-1)
	}
	if buf[pos] != day17Part1Insertions {
		t.Fatalf("buf[pos] = %d, want %d", buf[pos], day17Part1Insertions)
	}
	if got := buf[(pos+1)%len(buf)]; got != 0 {
		t.Fatalf("wrapped value after 2017 = %d, want 0", got)
	}
}

func TestDay17Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 17, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample_three", input: "3\n", want: "638"},
		{name: "crlf_and_whitespace", input: "  3 \r\n", want: "638"},
		{name: "zero_steps_wraps_to_zero", input: "0\n", want: "0"},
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

func TestDay17Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 17, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "negative", input: "-1"},
		{name: "non_integer", input: "abc"},
		{name: "float", input: "3.5"},
		{name: "multiple_numbers", input: "3 4"},
		{name: "multiple_lines", input: "3\n4\n"},
		{name: "overflow_integer", input: "99999999999999999999999"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay17Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 17, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "3\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay17Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 17, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 17, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17SpinlockAfterZeroMatchesBuffer(t *testing.T) {
	stepCounts := []int{0, 1, 2, 3, 4, 5, 7, 13, 100, 344, 1000, 5000}
	insertionCounts := []int{0, 1, 2, 3, 5, 9, 10, 50, 200, 2017}

	for _, steps := range stepCounts {
		for _, insertions := range insertionCounts {
			buf, _, err := spinlockDay17Buffer(context.Background(), steps, insertions)
			if err != nil {
				t.Fatalf("steps=%d insertions=%d buffer err: %v", steps, insertions, err)
			}
			want := buf[0]
			if insertions >= 1 {
				want = buf[1]
			}

			got, err := spinlockDay17AfterZero(context.Background(), steps, insertions)
			if err != nil {
				t.Fatalf("steps=%d insertions=%d afterZero err: %v", steps, insertions, err)
			}
			if got != want {
				t.Fatalf("steps=%d insertions=%d got %d, want %d", steps, insertions, got, want)
			}
		}
	}
}

func naiveDay17AfterZero(steps, insertions int) int {
	if insertions == 0 {
		return 0
	}
	pos := 0
	afterZero := 0
	for val := 1; val <= insertions; val++ {
		pos = (pos + steps%val) % val
		if pos == 0 {
			afterZero = val
		}
		pos++
	}
	return afterZero
}

func TestDay17SpinlockAfterZeroMatchesNaiveLoop(t *testing.T) {
	stepCounts := []int{0, 1, 2, 3, 7, 19, 344, 100003}
	const insertions = 100_000

	for _, steps := range stepCounts {
		want := naiveDay17AfterZero(steps, insertions)
		got, err := spinlockDay17AfterZero(context.Background(), steps, insertions)
		if err != nil {
			t.Fatalf("steps=%d unexpected error: %v", steps, err)
		}
		if got != want {
			t.Fatalf("steps=%d got %d, want %d", steps, got, want)
		}
	}
}

func TestDay17SpinlockAfterZeroEdgeCases(t *testing.T) {
	if _, err := spinlockDay17AfterZero(context.Background(), -1, 10); err == nil {
		t.Fatal("expected error for negative steps")
	}
	if _, err := spinlockDay17AfterZero(context.Background(), 3, -1); err == nil {
		t.Fatal("expected error for negative insertions")
	}

	const maxIntInsertions = 100
	wantMaxInt := naiveDay17AfterZero(math.MaxInt, maxIntInsertions)
	gotMaxInt, err := spinlockDay17AfterZero(context.Background(), math.MaxInt, maxIntInsertions)
	if err != nil {
		t.Fatalf("math.MaxInt steps unexpected error: %v", err)
	}
	if gotMaxInt != wantMaxInt {
		t.Fatalf("math.MaxInt steps got %d, want %d", gotMaxInt, wantMaxInt)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := spinlockDay17AfterZero(ctx, 3, 10); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay17Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 17, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample_three", input: "3\n", want: "1222153"},
		{name: "crlf_and_whitespace", input: "  3 \r\n", want: "1222153"},
		{name: "zero_steps", input: "0\n", want: "1"},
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

func TestDay17Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 17, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "negative", input: "-1"},
		{name: "non_integer", input: "abc"},
		{name: "float", input: "3.5"},
		{name: "multiple_numbers", input: "3 4"},
		{name: "multiple_lines", input: "3\n4\n"},
		{name: "overflow_integer", input: "99999999999999999999999"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay17Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 17, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "3\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
