package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay16Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 16, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 16, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16DragonStep(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single_one", input: "1", want: "100"},
		{name: "single_zero", input: "0", want: "001"},
		{name: "five_ones", input: "11111", want: "11111000000"},
		{name: "twelve_bits", input: "111100001010", want: "1111000010100101011110000"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := string(day16DragonStep([]byte(tc.input)))
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay16Checksum(t *testing.T) {
	got, err := day16Checksum(context.Background(), []byte("110010110100"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "100" {
		t.Fatalf("got %q, want %q", got, "100")
	}

	if _, err := day16Checksum(context.Background(), nil); err == nil {
		t.Fatalf("expected error for empty data")
	}
	if _, err := day16Checksum(context.Background(), []byte{}); err == nil {
		t.Fatalf("expected error for empty slice")
	}
}

func TestDay16SolveWithDiskLength(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		diskLen int
		want    string
	}{
		{name: "spec_sample_len20", input: "10000", diskLen: 20, want: "01100"},
		{name: "spec_sample_len272", input: "10000", diskLen: 272, want: "11010011110011010"},
		{name: "seed_longer_than_disk", input: "1100101101001111", diskLen: 12, want: "100"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay16(context.Background(), tc.input, tc.diskLen)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay16Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 16, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample_newline", input: "10000\n", want: "11010011110011010"},
		{name: "sample_whitespace_crlf", input: "  10000\r\n", want: "11010011110011010"},
		{name: "single_one", input: "1", want: "01110011011000110"},
		{name: "single_zero", input: "0", want: "01110011011000110"},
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

func TestDay16Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 16, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "non_binary_digit", input: "10201"},
		{name: "alpha_char", input: "10a01"},
		{name: "multiline", input: "100\n001"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay16Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 16, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "10000\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay16Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 16, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 16, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16FastMatchesBruteForce(t *testing.T) {
	seeds := []string{
		"1",
		"0",
		"10000",
		"1100101101001111",
		"10011111011011001",
	}
	diskLens := []int{1, 2, 5, 12, 15, 20, 27, 272, 1024, 4096, 69632}

	ctx := context.Background()
	for _, seed := range seeds {
		for _, diskLen := range diskLens {
			data, err := day16FillDisk(ctx, seed, diskLen)
			if err != nil {
				t.Fatalf("day16FillDisk(%q, %d) unexpected error: %v", seed, diskLen, err)
			}
			want, err := day16Checksum(ctx, data)
			if err != nil {
				t.Fatalf("day16Checksum(%q, %d) unexpected error: %v", seed, diskLen, err)
			}

			got, err := solveDay16(ctx, seed, diskLen)
			if err != nil {
				t.Fatalf("solveDay16(%q, %d) unexpected error: %v", seed, diskLen, err)
			}
			if got != want {
				t.Fatalf("solveDay16(%q, %d) = %q, want %q", seed, diskLen, got, want)
			}
		}
	}
}

func TestDay16Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 16, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample_newline", input: "10000\n", want: "10111110011110111"},
		{name: "sample_whitespace_crlf", input: "  10000\r\n", want: "10111110011110111"},
		{name: "single_one", input: "1", want: "01110011011000110"},
		{name: "single_zero", input: "0", want: "01110011011000110"},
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

func TestDay16Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 16, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "non_binary_digit", input: "10201"},
		{name: "alpha_char", input: "10a01"},
		{name: "multiline", input: "100\n001"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay16Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 16, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "10000\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
