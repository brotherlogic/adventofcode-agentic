package y2024

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay13Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 13, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 13, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 13, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "official_four_machines_example",
			input: "Button A: X+94, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n\n" +
				"Button A: X+26, Y+66\nButton B: X+67, Y+21\nPrize: X=12748, Y=12176\n\n" +
				"Button A: X+17, Y+86\nButton B: X+84, Y+37\nPrize: X=7870, Y=6450\n\n" +
				"Button A: X+69, Y+23\nButton B: X+27, Y+71\nPrize: X=18641, Y=10279\n",
			want: "480",
		},
		{
			name:  "machine_1_alone",
			input: "Button A: X+94, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n",
			want:  "280",
		},
		{
			name:  "machine_2_unwinnable",
			input: "Button A: X+26, Y+66\nButton B: X+67, Y+21\nPrize: X=12748, Y=12176\n",
			want:  "0",
		},
		{
			name:  "machine_3_alone",
			input: "Button A: X+17, Y+86\nButton B: X+84, Y+37\nPrize: X=7870, Y=6450\n",
			want:  "200",
		},
		{
			name:  "machine_4_unwinnable",
			input: "Button A: X+69, Y+23\nButton B: X+27, Y+71\nPrize: X=18641, Y=10279\n",
			want:  "0",
		},
		{
			name:  "exact_100_press_boundary_allowed",
			input: "Button A: X+1, Y+0\nButton B: X+0, Y+1\nPrize: X=100, Y=100\n",
			want:  "400",
		},
		{
			name:  "over_100_presses_a_rejected",
			input: "Button A: X+1, Y+0\nButton B: X+0, Y+1\nPrize: X=101, Y=50\n",
			want:  "0",
		},
		{
			name:  "over_100_presses_b_rejected",
			input: "Button A: X+1, Y+0\nButton B: X+0, Y+1\nPrize: X=50, Y=101\n",
			want:  "0",
		},
		{
			name:  "zero_presses_prize_at_origin",
			input: "Button A: X+10, Y+20\nButton B: X+30, Y+40\nPrize: X=0, Y=0\n",
			want:  "0",
		},
		{
			name:  "collinear_prefers_cheaper_b_presses",
			input: "Button A: X+4, Y+2\nButton B: X+2, Y+1\nPrize: X=8, Y=4\n",
			want:  "4",
		},
		{
			name:  "collinear_prefers_cheaper_a_presses",
			input: "Button A: X+10, Y+5\nButton B: X+2, Y+1\nPrize: X=20, Y=10\n",
			want:  "6",
		},
		{
			name:  "collinear_unwinnable",
			input: "Button A: X+4, Y+2\nButton B: X+2, Y+1\nPrize: X=8, Y=5\n",
			want:  "0",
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
			input: "\r\nButton A: X+94, Y+34\r\nButton B: X+22, Y+67\r\nPrize: X=8400, Y=5400\r\n\r\n\r\n" +
				"Button A: X+17, Y+86\r\nButton B: X+84, Y+37\r\nPrize: X=7870, Y=6450\r\n\r\n",
			want: "480",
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

func TestDay13Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "incomplete_machine_one_line",
			input: "Button A: X+94, Y+34\n",
		},
		{
			name:  "incomplete_machine_two_lines",
			input: "Button A: X+94, Y+34\nButton B: X+22, Y+67\n",
		},
		{
			name:  "wrong_line_order",
			input: "Button B: X+22, Y+67\nButton A: X+94, Y+34\nPrize: X=8400, Y=5400\n",
		},
		{
			name:  "malformed_button_prefix",
			input: "Button A: X=94, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n",
		},
		{
			name:  "malformed_prize_prefix",
			input: "Button A: X+94, Y+34\nButton B: X+22, Y+67\nPrize: X+8400, Y=5400\n",
		},
		{
			name:  "non_numeric_coordinate",
			input: "Button A: X+abc, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n",
		},
		{
			name:  "negative_coordinate",
			input: "Button A: X+-5, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n",
		},
		{
			name:  "missing_y_coordinate",
			input: "Button A: X+94\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay13Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay13Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay13Part1(ctx, "Button A: X+94, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay13Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 13, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 13, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 13, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "official_four_machines_example",
			input: "Button A: X+94, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n\n" +
				"Button A: X+26, Y+66\nButton B: X+67, Y+21\nPrize: X=12748, Y=12176\n\n" +
				"Button A: X+17, Y+86\nButton B: X+84, Y+37\nPrize: X=7870, Y=6450\n\n" +
				"Button A: X+69, Y+23\nButton B: X+27, Y+71\nPrize: X=18641, Y=10279\n",
			want: "875318608908",
		},
		{
			name:  "machine_1_unwinnable",
			input: "Button A: X+94, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n",
			want:  "0",
		},
		{
			name:  "machine_2_alone",
			input: "Button A: X+26, Y+66\nButton B: X+67, Y+21\nPrize: X=12748, Y=12176\n",
			want:  "459236326669",
		},
		{
			name:  "machine_3_unwinnable",
			input: "Button A: X+17, Y+86\nButton B: X+84, Y+37\nPrize: X=7870, Y=6450\n",
			want:  "0",
		},
		{
			name:  "machine_4_alone",
			input: "Button A: X+69, Y+23\nButton B: X+27, Y+71\nPrize: X=18641, Y=10279\n",
			want:  "416082282239",
		},
		{
			name:  "over_100_presses_allowed",
			input: "Button A: X+1, Y+0\nButton B: X+0, Y+1\nPrize: X=5, Y=7\n",
			want:  "40000000000022",
		},
		{
			name:  "collinear_prefers_cheaper_b_presses",
			input: "Button A: X+4, Y+4\nButton B: X+2, Y+2\nPrize: X=0, Y=0\n",
			want:  "5000000000000",
		},
		{
			name:  "collinear_prefers_cheaper_a_presses",
			input: "Button A: X+10, Y+10\nButton B: X+2, Y+2\nPrize: X=0, Y=0\n",
			want:  "3000000000000",
		},
		{
			name:  "collinear_mixed_a_and_b",
			input: "Button A: X+10, Y+10\nButton B: X+2, Y+2\nPrize: X=2, Y=2\n",
			want:  "3000000000001",
		},
		{
			name:  "collinear_unwinnable_off_ray",
			input: "Button A: X+4, Y+2\nButton B: X+2, Y+1\nPrize: X=0, Y=0\n",
			want:  "0",
		},
		{
			name:  "collinear_unwinnable_gcd",
			input: "Button A: X+4, Y+4\nButton B: X+2, Y+2\nPrize: X=1, Y=1\n",
			want:  "0",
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
			input: "\r\nButton A: X+26, Y+66\r\nButton B: X+67, Y+21\r\nPrize: X=12748, Y=12176\r\n\r\n\r\n" +
				"Button A: X+69, Y+23\r\nButton B: X+27, Y+71\r\nPrize: X=18641, Y=10279\r\n\r\n",
			want: "875318608908",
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

func TestDay13Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "incomplete_machine_one_line",
			input: "Button A: X+94, Y+34\n",
		},
		{
			name:  "wrong_line_order",
			input: "Button B: X+22, Y+67\nButton A: X+94, Y+34\nPrize: X=8400, Y=5400\n",
		},
		{
			name:  "malformed_button_prefix",
			input: "Button A: X=94, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n",
		},
		{
			name:  "malformed_prize_prefix",
			input: "Button A: X+94, Y+34\nButton B: X+22, Y+67\nPrize: X+8400, Y=5400\n",
		},
		{
			name:  "non_numeric_coordinate",
			input: "Button A: X+abc, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n",
		},
		{
			name:  "negative_coordinate",
			input: "Button A: X+-5, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay13Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay13Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay13Part2(ctx, "Button A: X+26, Y+66\nButton B: X+67, Y+21\nPrize: X=12748, Y=12176\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
