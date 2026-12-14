package y2024

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay06Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 6, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 6, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 6, 1) to be registered")
	}

	sampleLines := []string{
		"....#.....",
		".........#",
		"..........",
		"..#.......",
		".......#..",
		"..........",
		".#..^.....",
		"........#.",
		"#.........",
		"......#...",
	}
	sampleInput := strings.Join(sampleLines, "\n")

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "sample",
			input: sampleInput,
			want:  "41",
		},
		{
			name:  "immediate_exit_single_cell",
			input: "^",
			want:  "1",
		},
		{
			name:  "straight_line_exit_up",
			input: ".\n.\n^",
			want:  "3",
		},
		{
			name:  "start_facing_right",
			input: ">..",
			want:  "3",
		},
		{
			name:  "start_facing_down",
			input: "v\n.\n.",
			want:  "3",
		},
		{
			name:  "start_facing_left",
			input: "..<",
			want:  "3",
		},
		{
			name:  "corner_double_turn_180",
			input: ".#.\n..#\n.^.",
			want:  "2",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.Join(sampleLines, " \r\n") + "\r\n\r\n",
			want:  "41",
		},
		{
			name:    "empty_input",
			input:   "",
			wantErr: true,
		},
		{
			name:    "whitespace_only",
			input:   "   \n\t\r\n  ",
			wantErr: true,
		},
		{
			name:    "missing_guard",
			input:   "...\n.#.\n...",
			wantErr: true,
		},
		{
			name:    "multiple_guards",
			input:   "^..\n..v",
			wantErr: true,
		},
		{
			name:    "ragged_grid",
			input:   "...\n..",
			wantErr: true,
		},
		{
			name:    "invalid_character",
			input:   "...\n.^x\n...",
			wantErr: true,
		},
		{
			name:    "patrol_loop_boxed_in",
			input:   ".#.\n#^#\n.#.",
			wantErr: true,
		},
		{
			name:    "patrol_loop_cycle",
			input:   ".#...\n....#\n.^...\n#....\n...#.",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay06Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 6, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "....#.....\n.^........")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
