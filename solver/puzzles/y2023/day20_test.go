package y2023

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day20Sample1 = "" +
	"broadcaster -> a, b, c\n" +
	"%a -> b\n" +
	"%b -> c\n" +
	"%c -> inv\n" +
	"&inv -> a\n"

const day20Sample2 = "" +
	"broadcaster -> a\n" +
	"%a -> inv, con\n" +
	"&inv -> b\n" +
	"%b -> con\n" +
	"&con -> output\n"

func TestDay20Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 20, 1) solver to be registered")
	}
}

func TestSolveDay20Part1SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample 1",
			input: day20Sample1,
			want:  "32000000",
		},
		{
			name:  "official sample 2",
			input: day20Sample2,
			want:  "11687500",
		},
		{
			name: "crlf and blank lines on sample 1",
			input: "\r\n\r\n" +
				strings.ReplaceAll(day20Sample1, "\n", "\r\n\r\n") +
				"\r\n",
			want: "32000000",
		},
		{
			name: "crlf and blank lines on sample 2",
			input: "\r\n" +
				strings.ReplaceAll(day20Sample2, "\n", "\r\n") +
				"\r\n\r\n",
			want: "11687500",
		},
		{
			name:  "broadcaster to untyped sink only",
			input: "broadcaster -> out\n",
			want:  "0",
		},
		{
			name: "single flip-flop toggle",
			input: "" +
				"broadcaster -> a\n" +
				"%a -> out\n",
			want: "1250000",
		},
		{
			name: "fifo ordering and flip-flop ignores high pulse",
			input: "" +
				"broadcaster -> a, b\n" +
				"%a -> b\n" +
				"%b -> out\n",
			want: "5312500",
		},
		{
			name: "conjunction with broadcaster as one of multiple inputs",
			input: "" +
				"broadcaster -> a, con\n" +
				"%a -> con\n" +
				"&con -> out\n",
			want: "8750000",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay20Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay20Part1 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("solveDay20Part1 = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSimulateDay20Part1StepCounts(t *testing.T) {
	want := []struct {
		presses int
		low     int64
		high    int64
	}{
		{presses: 1, low: 4, high: 4},
		{presses: 2, low: 8, high: 6},
		{presses: 3, low: 13, high: 9},
		{presses: 4, low: 17, high: 11},
	}

	for _, tc := range want {
		net, err := parseDay20Input(context.Background(), day20Sample2)
		if err != nil {
			t.Fatalf("parseDay20Input unexpected error: %v", err)
		}
		low, high, err := simulateDay20Part1(context.Background(), net, tc.presses)
		if err != nil {
			t.Fatalf("simulateDay20Part1(%d) unexpected error: %v", tc.presses, err)
		}
		if low != tc.low || high != tc.high {
			t.Fatalf("presses=%d: got (%d, %d), want (%d, %d)", tc.presses, low, high, tc.low, tc.high)
		}
	}
}

func TestSolveDay20Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "   \n\t\r\n  ",
		},
		{
			name:  "missing broadcaster",
			input: "%a -> b\n&b -> out\n",
		},
		{
			name:  "missing arrow",
			input: "broadcaster a\n",
		},
		{
			name:  "extra arrow in rhs",
			input: "broadcaster -> a -> b\n",
		},
		{
			name: "duplicate module names with different prefixes",
			input: "" +
				"broadcaster -> a\n" +
				"%a -> out\n" +
				"&a -> out\n",
		},
		{
			name: "duplicate broadcaster",
			input: "" +
				"broadcaster -> a\n" +
				"broadcaster -> b\n",
		},
		{
			name: "invalid untyped lhs module",
			input: "" +
				"broadcaster -> a\n" +
				"a -> out\n",
		},
		{
			name: "empty module name after flip-flop prefix",
			input: "" +
				"broadcaster -> a\n" +
				"% -> a\n",
		},
		{
			name: "empty module name after conjunction prefix",
			input: "" +
				"broadcaster -> a\n" +
				"& -> a\n",
		},
		{
			name:  "empty destination list",
			input: "broadcaster ->   \n",
		},
		{
			name:  "trailing comma in destinations",
			input: "broadcaster -> a,\n%a -> out\n",
		},
		{
			name:  "whitespace inside module name",
			input: "broadcaster -> a\n%a b -> out\n",
		},
		{
			name:  "whitespace inside destination name",
			input: "broadcaster -> a b\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay20Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay20Part1(ctx, day20Sample1)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
