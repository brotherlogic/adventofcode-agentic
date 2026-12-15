package y2025

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day11SampleInput = `aaa: you hhh
you: bbb ccc
bbb: ddd eee
ccc: ddd eee fff
ddd: ggg
eee: out
fff: out
ggg: out
hhh: ccc fff iii
iii: out
`

func buildDay11DiamondInput(stages int) string {
	var b strings.Builder
	prev := "you"
	for i := 0; i < stages; i++ {
		left := fmt.Sprintf("l%d", i)
		right := fmt.Sprintf("r%d", i)
		next := fmt.Sprintf("m%d", i)
		if i == stages-1 {
			next = "out"
		}
		fmt.Fprintf(&b, "%s: %s %s\n", prev, left, right)
		fmt.Fprintf(&b, "%s: %s\n", left, next)
		fmt.Fprintf(&b, "%s: %s\n", right, next)
		prev = next
	}
	return b.String()
}

func TestSolveDay11Part1Sample(t *testing.T) {
	got, err := solveDay11Part1(context.Background(), day11SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestSolveDay11Part1GraphCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "direct edge from you to out",
			input: "you: out\n",
			want:  "1",
		},
		{
			name:  "unreachable out",
			input: "you: a\na: b\nc: out\n",
			want:  "0",
		},
		{
			name:  "missing you in graph",
			input: "a: out\n",
			want:  "0",
		},
		{
			name:  "70-stage diamond exceeds 64-bit integer",
			input: buildDay11DiamondInput(70),
			want:  "1180591620717411303424",
		},
		{
			name:  "unreachable cycle ignored",
			input: "x: y out\ny: x\nyou: out\n",
			want:  "1",
		},
		{
			name:  "dead-end cycle reachable from you ignored",
			input: "you: a out\na: b\nb: a\n",
			want:  "1",
		},
		{
			name:  "outgoing edge from out treated as terminal sink",
			input: "you: out\nout: a\na: out\n",
			want:  "1",
		},
		{
			name:  "device with empty output list",
			input: "you: a b\na:\nb: out\n",
			want:  "1",
		},
		{
			name: "mixed whitespace and CRLF/CR line endings",
			input: "\r\n  aaa:   you   hhh  \r\n\r" +
				"\tyou:\tbbb  ccc\r\n" +
				"bbb: ddd eee\r" +
				"  ccc : ddd   eee   fff\n\n" +
				"ddd: ggg\r\n" +
				"eee: out\r\n" +
				"fff: out\n" +
				"ggg: out\r\n" +
				"hhh: ccc fff iii\n" +
				"  iii: out  \n\n",
			want: "5",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay11Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay11Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "  \n\t\r\n",
		},
		{
			name:  "missing colon",
			input: "you bbb ccc\n",
		},
		{
			name:  "missing device name",
			input: ": bbb ccc\n",
		},
		{
			name:  "device name containing whitespace",
			input: "a b: out\n",
		},
		{
			name:  "duplicate device definition",
			input: "you: a\nyou: b\na: out\nb: out\n",
		},
		{
			name:  "cycle on path from you to out",
			input: "you: a\na: b\nb: a out\n",
		},
		{
			name:  "self-loop on you with edge to out",
			input: "you: you out\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay11Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay11Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay11Part1(ctx, day11SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay11Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 11, 1) to be registered")
	}

	got, err := fn(context.Background(), day11SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}
