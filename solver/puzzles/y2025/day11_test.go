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

const day11Part2SampleInput = `svr: aaa bbb
aaa: fft
fft: ccc
bbb: tty
tty: ccc
ccc: ddd eee
ddd: hub
hub: fff
eee: dac
dac: fff
fff: ggg hhh
ggg: out
hhh: out
`

func buildDay11Part2DiamondInput(stages int) string {
	var b strings.Builder
	b.WriteString("svr: dac\n")
	prev := "dac"
	for i := 0; i < stages; i++ {
		left := fmt.Sprintf("l%d", i)
		right := fmt.Sprintf("r%d", i)
		next := fmt.Sprintf("m%d", i)
		if i == stages-1 {
			next = "fft"
		}
		fmt.Fprintf(&b, "%s: %s %s\n", prev, left, right)
		fmt.Fprintf(&b, "%s: %s\n", left, next)
		fmt.Fprintf(&b, "%s: %s\n", right, next)
		prev = next
	}
	b.WriteString("fft: out\n")
	return b.String()
}

func TestSolveDay11Part2Sample(t *testing.T) {
	got, err := solveDay11Part2(context.Background(), day11Part2SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestSolveDay11Part2GraphCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "dac before fft",
			input: "svr: dac\ndac: fft\nfft: out\n",
			want:  "1",
		},
		{
			name: "multi-branch DAG counts only paths through both dac and fft",
			input: "svr: a b bypass\n" +
				"a: dac\n" +
				"b: dac\n" +
				"bypass: fft out\n" +
				"dac: c d out\n" +
				"c: fft\n" +
				"d: fft\n" +
				"fft: e f\n" +
				"e: out\n" +
				"f: out\n",
			want: "8",
		},
		{
			name:  "only dac visited",
			input: "svr: dac\ndac: out\nfft: out\n",
			want:  "0",
		},
		{
			name:  "only fft visited",
			input: "svr: fft\nfft: out\ndac: out\n",
			want:  "0",
		},
		{
			name:  "dac and fft on parallel disjoint branches",
			input: "svr: dac fft\ndac: out\nfft: out\n",
			want:  "0",
		},
		{
			name:  "missing svr in graph",
			input: "dac: fft\nfft: out\n",
			want:  "0",
		},
		{
			name:  "unreachable out",
			input: "svr: dac\ndac: fft\na: out\n",
			want:  "0",
		},
		{
			name:  "70-stage diamond with dac and fft exceeds 64-bit integer",
			input: buildDay11Part2DiamondInput(70),
			want:  "1180591620717411303424",
		},
		{
			name:  "unreachable cycle ignored",
			input: "x: y out\ny: x\nsvr: dac\ndac: fft\nfft: out\n",
			want:  "1",
		},
		{
			name:  "dead-end cycle ignored",
			input: "svr: dac a\na: b\nb: a\ndac: fft\nfft: out\n",
			want:  "1",
		},
		{
			name:  "cycle on path without both required nodes is ignored",
			input: "svr: a dac\na: b\nb: a out\ndac: fft\nfft: out\n",
			want:  "1",
		},
		{
			name:  "outgoing edge from out treated as terminal sink with valid path",
			input: "svr: dac\ndac: fft\nfft: out\nout: a\na: out\n",
			want:  "1",
		},
		{
			name:  "outgoing edge from out treated as terminal sink does not reach fft",
			input: "svr: dac\ndac: out\nout: fft\nfft: out\n",
			want:  "0",
		},
		{
			name: "mixed whitespace and CRLF/CR line endings",
			input: "\r\n  svr:   aaa   bbb  \r\n\r" +
				"\taaa:\tfft\r\n" +
				"fft: ccc\r" +
				"  bbb : tty\n\n" +
				"tty: ccc\r\n" +
				"ccc: ddd   eee\r\n" +
				"ddd: hub\n" +
				"hub: fff\r\n" +
				"eee: dac\n" +
				"dac: fff\r\n" +
				"fff: ggg hhh\n" +
				"ggg: out\r\n" +
				"  hhh: out  \n\n",
			want: "2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay11Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay11Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "missing colon",
			input: "svr aaa bbb\n",
		},
		{
			name:  "duplicate device definition",
			input: "svr: dac\nsvr: fft\ndac: fft\nfft: out\n",
		},
		{
			name:  "cycle on path visiting both dac and fft",
			input: "svr: dac\ndac: a\na: b\nb: a fft\nfft: out\n",
		},
		{
			name:  "cycle between dac and fft",
			input: "svr: dac\ndac: fft\nfft: dac out\n",
		},
		{
			name:  "self-loop on dac on valid path",
			input: "svr: dac\ndac: dac fft\nfft: out\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay11Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay11Part2CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay11Part2(ctx, day11Part2SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay11Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 11, 2) to be registered")
	}

	got, err := fn(context.Background(), day11Part2SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}
