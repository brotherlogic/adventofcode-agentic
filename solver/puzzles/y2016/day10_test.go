package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay10Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 10, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 10, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10SimulateSample(t *testing.T) {
	sample := "value 5 goes to bot 2\n" +
		"bot 2 gives low to bot 1 and high to bot 0\n" +
		"value 3 goes to bot 1\n" +
		"bot 1 gives low to output 1 and high to bot 0\n" +
		"bot 0 gives low to output 2 and high to output 0\n" +
		"value 2 goes to bot 2\n"

	for _, targets := range [][2]int{{2, 5}, {5, 2}} {
		compareBot, found, outputs, err := simulateDay10(context.Background(), sample, targets[0], targets[1])
		if err != nil {
			t.Fatalf("targets %v: unexpected error: %v", targets, err)
		}
		if !found {
			t.Fatalf("targets %v: expected comparison to be found", targets)
		}
		if compareBot != 2 {
			t.Fatalf("targets %v: got compareBot %d, want 2", targets, compareBot)
		}
		if !slices.Equal(outputs[0], []int{5}) || !slices.Equal(outputs[1], []int{2}) || !slices.Equal(outputs[2], []int{3}) {
			t.Fatalf("targets %v: unexpected outputs: %v", targets, outputs)
		}
	}
}

func TestDay10Part1ExamplesAndEdges(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample_adapted_17_61_bot2",
			input: "value 61 goes to bot 2\n" +
				"bot 2 gives low to bot 1 and high to bot 0\n" +
				"value 3 goes to bot 1\n" +
				"bot 1 gives low to output 1 and high to bot 0\n" +
				"bot 0 gives low to output 2 and high to output 0\n" +
				"value 17 goes to bot 2\n",
			want: "2",
		},
		{
			name: "downstream_comparison_bot0",
			input: "value 61 goes to bot 2\n" +
				"value 3 goes to bot 2\n" +
				"bot 2 gives low to bot 1 and high to bot 0\n" +
				"value 17 goes to bot 1\n" +
				"bot 1 gives low to output 1 and high to bot 0\n" +
				"bot 0 gives low to output 2 and high to output 0\n",
			want: "0",
		},
		{
			name: "varied_order_crlf_and_blank_lines",
			input: "\r\n  bot 0 gives low to output 2 and high to output 0  \r\n" +
				"\r\n" +
				"  bot 1 gives low to output 1 and high to bot 0\r\n" +
				"  bot 2 gives low to bot 1 and high to bot 0\r\n\r\n" +
				"  value 17 goes to bot 1\r\n" +
				"  value 61 goes to bot 2\r\n" +
				"  value 3 goes to bot 2\r\n",
			want: "0",
		},
		{
			name: "high_then_low_arrival_order",
			input: "value 61 goes to bot 4\n" +
				"value 100 goes to bot 4\n" +
				"value 17 goes to bot 5\n" +
				"value 1 goes to bot 5\n" +
				"bot 4 gives low to bot 6 and high to output 0\n" +
				"bot 5 gives low to output 1 and high to bot 6\n" +
				"bot 6 gives low to output 2 and high to output 3\n",
			want: "6",
		},
		{
			name: "dag_bot_fires_twice",
			input: "value 5 goes to bot 1\n" +
				"value 10 goes to bot 1\n" +
				"value 17 goes to bot 2\n" +
				"value 61 goes to bot 2\n" +
				"bot 1 gives low to bot 3 and high to output 0\n" +
				"bot 2 gives low to bot 3 and high to bot 4\n" +
				"bot 3 gives low to output 1 and high to bot 4\n" +
				"bot 4 gives low to output 2 and high to output 3\n",
			want: "2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay10Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay10Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: " \n\t\r\n ",
		},
		{
			name:  "malformed_value_token_count",
			input: "value 5 goes to bot\n",
		},
		{
			name:  "malformed_value_non_int",
			input: "value abc goes to bot 1\n",
		},
		{
			name:  "malformed_value_negative_bot",
			input: "value 5 goes to bot -1\n",
		},
		{
			name:  "malformed_value_wrong_keywords",
			input: "value 5 sent to bot 1\n",
		},
		{
			name:  "malformed_bot_token_count",
			input: "bot 0 gives low to output 1\n",
		},
		{
			name:  "malformed_bot_unknown_dest_type",
			input: "bot 0 gives low to bin 1 and high to output 0\n",
		},
		{
			name:  "malformed_bot_negative_target",
			input: "bot 0 gives low to output -2 and high to output 0\n",
		},
		{
			name:  "malformed_bot_wrong_keywords",
			input: "bot 0 sends low to output 1 and high to output 0\n",
		},
		{
			name: "duplicate_rule_for_bot",
			input: "bot 0 gives low to output 0 and high to output 1\n" +
				"bot 0 gives low to output 1 and high to output 0\n",
		},
		{
			name: "missing_rule_for_ready_bot",
			input: "value 17 goes to bot 0\n" +
				"value 61 goes to bot 0\n",
		},
		{
			name: "more_than_two_chips_at_once",
			input: "value 17 goes to bot 0\n" +
				"value 61 goes to bot 0\n" +
				"value 99 goes to bot 0\n" +
				"bot 0 gives low to output 0 and high to output 1\n",
		},
		{
			name: "self_cycle",
			input: "value 1 goes to bot 0\n" +
				"value 2 goes to bot 0\n" +
				"bot 0 gives low to bot 0 and high to bot 0\n",
		},
		{
			name: "two_bot_cycle",
			input: "value 1 goes to bot 0\n" +
				"value 2 goes to bot 0\n" +
				"value 3 goes to bot 1\n" +
				"bot 0 gives low to bot 1 and high to output 0\n" +
				"bot 1 gives low to bot 0 and high to bot 0\n",
		},
		{
			name: "target_comparison_never_occurs",
			input: "value 5 goes to bot 2\n" +
				"bot 2 gives low to bot 1 and high to bot 0\n" +
				"value 3 goes to bot 1\n" +
				"bot 1 gives low to output 1 and high to bot 0\n" +
				"bot 0 gives low to output 2 and high to output 0\n" +
				"value 2 goes to bot 2\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay10Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay10Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	sample := "value 61 goes to bot 2\n" +
		"bot 2 gives low to output 1 and high to output 0\n" +
		"value 17 goes to bot 2\n"
	_, err := solveDay10Part1(ctx, sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay10Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 10, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 10, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10Part2ExamplesAndEdges(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample",
			input: "value 5 goes to bot 2\n" +
				"bot 2 gives low to bot 1 and high to bot 0\n" +
				"value 3 goes to bot 1\n" +
				"bot 1 gives low to output 1 and high to bot 0\n" +
				"bot 0 gives low to output 2 and high to output 0\n" +
				"value 2 goes to bot 2\n",
			want: "30",
		},
		{
			name: "reordered_crlf_and_blank_lines",
			input: "\r\n  bot 0 gives low to output 2 and high to output 0  \r\n\r\n" +
				"  bot 1 gives low to output 1 and high to bot 0\r\n" +
				"  bot 2 gives low to bot 1 and high to bot 0\r\n\r\n" +
				"  value 11 goes to bot 2\r\n" +
				"  value 7 goes to bot 2\r\n" +
				"  value 3 goes to bot 1\r\n",
			want: "231",
		},
		{
			name: "zero_value_chip_in_output",
			input: "value 0 goes to bot 1\n" +
				"value 7 goes to bot 1\n" +
				"value 9 goes to bot 0\n" +
				"bot 1 gives low to output 1 and high to bot 0\n" +
				"bot 0 gives low to output 2 and high to output 0\n",
			want: "0",
		},
		{
			name: "extra_outputs_ignored",
			input: "value 4 goes to bot 0\n" +
				"value 5 goes to bot 0\n" +
				"value 6 goes to bot 1\n" +
				"value 10 goes to bot 1\n" +
				"value 13 goes to bot 2\n" +
				"value 99 goes to bot 2\n" +
				"bot 0 gives low to output 0 and high to output 3\n" +
				"bot 1 gives low to output 1 and high to output 10\n" +
				"bot 2 gives low to output 2 and high to output 4\n",
			want: "312",
		},
		{
			name: "multiple_chips_in_output_uses_first",
			input: "value 2 goes to bot 0\n" +
				"value 3 goes to bot 0\n" +
				"value 5 goes to bot 1\n" +
				"value 7 goes to bot 1\n" +
				"value 11 goes to bot 2\n" +
				"value 13 goes to bot 2\n" +
				"bot 0 gives low to output 0 and high to output 1\n" +
				"bot 1 gives low to output 0 and high to output 2\n" +
				"bot 2 gives low to output 1 and high to output 2\n",
			want: "42",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay10Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay10Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: " \n\t\r\n ",
		},
		{
			name:  "malformed_instruction",
			input: "bot 0 gives low to output 0\n",
		},
		{
			name: "missing_output_0",
			input: "value 2 goes to bot 0\n" +
				"value 3 goes to bot 0\n" +
				"bot 0 gives low to output 1 and high to output 2\n",
		},
		{
			name: "missing_output_1",
			input: "value 2 goes to bot 0\n" +
				"value 3 goes to bot 0\n" +
				"bot 0 gives low to output 0 and high to output 2\n",
		},
		{
			name: "missing_output_2",
			input: "value 2 goes to bot 0\n" +
				"value 3 goes to bot 0\n" +
				"bot 0 gives low to output 0 and high to output 1\n",
		},
		{
			name: "missing_bot_rule",
			input: "value 2 goes to bot 0\n" +
				"value 3 goes to bot 0\n",
		},
		{
			name: "cycle_error",
			input: "value 1 goes to bot 0\n" +
				"value 2 goes to bot 0\n" +
				"bot 0 gives low to bot 0 and high to bot 0\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay10Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay10Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	sample := "value 5 goes to bot 2\n" +
		"bot 2 gives low to bot 1 and high to bot 0\n" +
		"value 3 goes to bot 1\n" +
		"bot 1 gives low to output 1 and high to bot 0\n" +
		"bot 0 gives low to output 2 and high to output 0\n" +
		"value 2 goes to bot 2\n"
	_, err := solveDay10Part2(ctx, sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
