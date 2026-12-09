package y2017

import (
	"context"
	"errors"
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
