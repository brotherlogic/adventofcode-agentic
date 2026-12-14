package y2024

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay09Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 9, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 9, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 9, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "main_sample",
			input: "2333133121414131402",
			want:  "1928",
		},
		{
			name:  "short_sample",
			input: "12345",
			want:  "60",
		},
		{
			name:  "no_free_space",
			input: "90909",
			want:  "513",
		},
		{
			name:  "single_file_only",
			input: "5",
			want:  "0",
		},
		{
			name:  "zero_length_file_and_space",
			input: "11011",
			want:  "2",
		},
		{
			name:  "trailing_free_space_even_length",
			input: "1234",
			want:  "6",
		},
		{
			name:  "all_zeros",
			input: "0000",
			want:  "0",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only_input",
			input: "  \r\n\t ",
			want:  "0",
		},
		{
			name:  "leading_and_trailing_whitespace_crlf",
			input: "\r\n  2333133121414131402  \r\n",
			want:  "1928",
		},
		{
			name:  "multi_digit_file_ids",
			input: "11111111111111111111111",
			want:  "381",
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

func TestDay09Part1InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "alpha_char",
			input: "12a34",
		},
		{
			name:  "dash_char",
			input: "12-34",
		},
		{
			name:  "dot_char",
			input: "12.34",
		},
		{
			name:  "internal_newline",
			input: "123\n456",
		},
		{
			name:  "internal_space",
			input: "123 456",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay09Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay09Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay09Part1(ctx, "2333133121414131402")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay09Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 9, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 9, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 9, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "main_sample",
			input: "2333133121414131402",
			want:  "2858",
		},
		{
			name:  "short_sample",
			input: "12345",
			want:  "132",
		},
		{
			name:  "no_free_space",
			input: "90909",
			want:  "513",
		},
		{
			name:  "single_file_only",
			input: "5",
			want:  "0",
		},
		{
			name:  "zero_length_file_coalesces_free_space",
			input: "11012",
			want:  "6",
		},
		{
			name:  "file_moves_once_only_leftmost_fit",
			input: "1311122",
			want:  "19",
		},
		{
			name:  "does_not_move_right",
			input: "10221",
			want:  "9",
		},
		{
			name:  "all_zeros",
			input: "0000",
			want:  "0",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only_input",
			input: "  \r\n\t ",
			want:  "0",
		},
		{
			name:  "leading_and_trailing_whitespace_crlf",
			input: "\r\n  2333133121414131402  \r\n",
			want:  "2858",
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

func TestDay09Part2InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "alpha_char",
			input: "12a34",
		},
		{
			name:  "dash_char",
			input: "12-34",
		},
		{
			name:  "dot_char",
			input: "12.34",
		},
		{
			name:  "internal_newline",
			input: "123\n456",
		},
		{
			name:  "internal_space",
			input: "123 456",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay09Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay09Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay09Part2(ctx, "2333133121414131402")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func bruteForceDay09Part2(input string) string {
	s := strings.TrimSpace(input)
	if s == "" {
		return "0"
	}

	var disk []int
	maxID := -1
	for i := 0; i < len(s); i++ {
		n := int(s[i] - '0')
		val := -1
		if i%2 == 0 {
			val = i / 2
			if n > 0 {
				maxID = val
			}
		}
		for k := 0; k < n; k++ {
			disk = append(disk, val)
		}
	}

	for id := maxID; id >= 0; id-- {
		start := -1
		end := -1
		for i, v := range disk {
			if v == id {
				if start == -1 {
					start = i
				}
				end = i + 1
			}
		}
		if start == -1 {
			continue
		}
		need := end - start

		run := 0
		target := -1
		for i := 0; i < start; i++ {
			if disk[i] == -1 {
				run++
				if run == need {
					target = i - need + 1
					break
				}
			} else {
				run = 0
			}
		}
		if target != -1 {
			for k := 0; k < need; k++ {
				disk[target+k] = id
				disk[start+k] = -1
			}
		}
	}

	var checksum int64
	for pos, id := range disk {
		if id > 0 {
			checksum += int64(pos) * int64(id)
		}
	}
	return strconv.FormatInt(checksum, 10)
}

func TestDay09Part2MatchesBruteForce(t *testing.T) {
	inputs := []string{
		"2333133121414131402",
		"12345",
		"90909",
		"11012",
		"1311122",
		"10221",
		"11111111111111111111111",
		"53204130251203412031523",
		"999000999000999",
		"150525053505450555",
		"010203040506070809",
		"918273645546372819",
	}

	for _, in := range inputs {
		t.Run(in, func(t *testing.T) {
			want := bruteForceDay09Part2(in)
			got, err := solveDay09Part2(context.Background(), in)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Fatalf("input %q: got %q, want %q", in, got, want)
			}
		})
	}
}
