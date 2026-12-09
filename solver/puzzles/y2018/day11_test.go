package y2018

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay11Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 11, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 11, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11PowerLevel(t *testing.T) {
	tests := []struct {
		name   string
		x, y   int
		serial int64
		want   int
	}{
		{name: "example_3_5_8", x: 3, y: 5, serial: 8, want: 4},
		{name: "example_122_79_57", x: 122, y: 79, serial: 57, want: -5},
		{name: "example_217_196_39", x: 217, y: 196, serial: 39, want: 0},
		{name: "example_101_153_71", x: 101, y: 153, serial: 71, want: 4},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := day11PowerLevel(tc.x, tc.y, tc.serial)
			if got != tc.want {
				t.Fatalf("day11PowerLevel(%d, %d, %d) = %d, want %d", tc.x, tc.y, tc.serial, got, tc.want)
			}
		})
	}
}

func bruteForceBest3x3(serial int64) (bestX, bestY, bestPower int) {
	found := false
	for y := 1; y <= 300-2; y++ {
		for x := 1; x <= 300-2; x++ {
			sum := 0
			for dy := 0; dy < 3; dy++ {
				for dx := 0; dx < 3; dx++ {
					sum += day11PowerLevel(x+dx, y+dy, serial)
				}
			}
			if !found || sum > bestPower {
				bestX = x
				bestY = y
				bestPower = sum
				found = true
			}
		}
	}
	return bestX, bestY, bestPower
}

func sum3x3Power(x, y int, serial int64) int {
	sum := 0
	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 3; dx++ {
			sum += day11PowerLevel(x+dx, y+dy, serial)
		}
	}
	return sum
}

func TestDay11Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 11, 1) to be registered")
	}

	tests := []struct {
		name      string
		input     string
		want      string
		wantX     int
		wantY     int
		serial    int64
		wantPower int
	}{
		{
			name:      "serial_18",
			input:     "18",
			want:      "33,45",
			wantX:     33,
			wantY:     45,
			serial:    18,
			wantPower: 29,
		},
		{
			name:      "serial_42",
			input:     "42",
			want:      "21,61",
			wantX:     21,
			wantY:     61,
			serial:    42,
			wantPower: 30,
		},
		{
			name:      "serial_18_crlf_whitespace",
			input:     "\r\n  18 \n",
			want:      "33,45",
			wantX:     33,
			wantY:     45,
			serial:    18,
			wantPower: 29,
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
			if power := sum3x3Power(tc.wantX, tc.wantY, tc.serial); power != tc.wantPower {
				t.Fatalf("sum3x3Power(%d, %d, %d) = %d, want %d", tc.wantX, tc.wantY, tc.serial, power, tc.wantPower)
			}
		})
	}

	t.Run("serial_0_matches_brute_force", func(t *testing.T) {
		got, err := fn(context.Background(), "0")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		bx, by, _ := bruteForceBest3x3(0)
		want := fmt.Sprintf("%d,%d", bx, by)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestDay11Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 11, 1) to be registered")
	}

	errorCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n"},
		{name: "non_numeric", input: "abc"},
		{name: "multi_line", input: "18\n42"},
		{name: "negative_serial", input: "-1"},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := fn(ctx, "18")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestDay11Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 11, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 11, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func sumSquarePower(x, y, size int, serial int64) int {
	sum := 0
	for dy := 0; dy < size; dy++ {
		for dx := 0; dx < size; dx++ {
			sum += day11PowerLevel(x+dx, y+dy, serial)
		}
	}
	return sum
}

func TestDay11Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 11, 2) to be registered")
	}

	tests := []struct {
		name      string
		input     string
		want      string
		wantX     int
		wantY     int
		wantSize  int
		serial    int64
		wantPower int
	}{
		{
			name:      "serial_18",
			input:     "18",
			want:      "90,269,16",
			wantX:     90,
			wantY:     269,
			wantSize:  16,
			serial:    18,
			wantPower: 113,
		},
		{
			name:      "serial_42",
			input:     "42",
			want:      "232,251,12",
			wantX:     232,
			wantY:     251,
			wantSize:  12,
			serial:    42,
			wantPower: 119,
		},
		{
			name:      "serial_18_crlf_whitespace",
			input:     "\r\n  18 \n",
			want:      "90,269,16",
			wantX:     90,
			wantY:     269,
			wantSize:  16,
			serial:    18,
			wantPower: 113,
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
			if power := sumSquarePower(tc.wantX, tc.wantY, tc.wantSize, tc.serial); power != tc.wantPower {
				t.Fatalf("sumSquarePower(%d, %d, %d, %d) = %d, want %d", tc.wantX, tc.wantY, tc.wantSize, tc.serial, power, tc.wantPower)
			}
		})
	}

	t.Run("edge_sizes_match_direct_sum", func(t *testing.T) {
		sat, err := buildDay11PrefixSums(context.Background(), 18)
		if err != nil {
			t.Fatalf("unexpected error building prefix sums: %v", err)
		}

		for _, size := range []int{1, day11GridSize} {
			gotX, gotY, gotPower := bestDay11Square(&sat, size)
			wantPower := sumSquarePower(gotX, gotY, size, 18)
			if gotPower != wantPower {
				t.Fatalf("size %d: bestDay11Square power = %d, direct sumSquarePower = %d", size, gotPower, wantPower)
			}
			limit := day11GridSize - size + 1
			for y := 1; y <= limit; y++ {
				for x := 1; x <= limit; x++ {
					if p := sumSquarePower(x, y, size, 18); p > gotPower {
						t.Fatalf("size %d: (%d,%d) has power %d > best %d", size, x, y, p, gotPower)
					}
				}
			}
		}
	})
}

func TestDay11Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 11, 2) to be registered")
	}

	errorCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n"},
		{name: "non_numeric", input: "abc"},
		{name: "multi_line", input: "18\n42"},
		{name: "negative_serial", input: "-1"},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := fn(ctx, "18")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
