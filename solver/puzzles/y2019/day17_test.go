package y2019

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func buildDay17ASCIIProgram(view string) string {
	var parts []string
	for i := 0; i < len(view); i++ {
		parts = append(parts, fmt.Sprintf("104,%d", view[i]))
	}
	parts = append(parts, "99")
	return strings.Join(parts, ",")
}

func TestDay17SpecExample(t *testing.T) {
	baseView := strings.Join([]string{
		"..#..........",
		"..#..........",
		"#######...###",
		"#.#...#...#.#",
		"#############",
		"..#...#...#..",
		"..#####...^..",
	}, "\n")

	cases := []struct {
		name string
		view string
	}{
		{name: "single trailing newline", view: baseView + "\n"},
		{name: "double trailing newline", view: baseView + "\n\n"},
		{name: "no trailing newline", view: baseView},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(tc.view))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "76" {
				t.Fatalf("got %q, want %q", got, "76")
			}
		})
	}
}

func TestDay17RobotCharactersAndTumbling(t *testing.T) {
	robotChars := []byte{'^', 'v', '<', '>'}

	for _, ch := range robotChars {
		t.Run(fmt.Sprintf("robot %c at intersection center", ch), func(t *testing.T) {
			view := strings.Join([]string{
				".#.",
				fmt.Sprintf("#%c#", ch),
				".#.",
			}, "\n") + "\n\n"
			got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(view))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "1" {
				t.Fatalf("got %q, want %q", got, "1")
			}
		})

		t.Run(fmt.Sprintf("robot %c as intersection neighbor", ch), func(t *testing.T) {
			view := strings.Join([]string{
				".#.",
				fmt.Sprintf("%c##", ch),
				".#.",
			}, "\n") + "\n\n"
			got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(view))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "1" {
				t.Fatalf("got %q, want %q", got, "1")
			}
		})
	}

	t.Run("tumbling robot X breaks intersection", func(t *testing.T) {
		view := strings.Join([]string{
			".#.",
			"#X#",
			".#.",
		}, "\n") + "\n\n"
		got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(view))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("tumbling robot X neighbor breaks intersection", func(t *testing.T) {
		view := strings.Join([]string{
			".#.",
			"X##",
			".#.",
		}, "\n") + "\n\n"
		got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(view))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})
}

func TestDay17EdgeCasesAndRaggedRows(t *testing.T) {
	cases := []struct {
		name string
		view string
		want string
	}{
		{
			name: "corners and border scaffolds only",
			view: strings.Join([]string{
				"###",
				"#.#",
				"###",
			}, "\n") + "\n",
			want: "0",
		},
		{
			name: "T-junctions have only three neighbors",
			view: strings.Join([]string{
				".....",
				"..#..",
				".###.",
				".....",
			}, "\n") + "\n",
			want: "0",
		},
		{
			name: "ragged rows handled safely without panic",
			view: strings.Join([]string{
				".#",
				"###",
				".#...",
				".###.",
				"...#",
			}, "\n") + "\n",
			// Only (1,1) has four orthogonal scaffold neighbors; (3,3) has '.' above at (3,2).
			want: "1",
		},
		{
			name: "ragged shorter neighbor row does not panic",
			view: strings.Join([]string{
				"...",
				"#####",
				".#",
			}, "\n") + "\n",
			want: "0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(tc.view))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay17RelativeBaseAndSparseMemory(t *testing.T) {
	// Uses relative base (109), sparse memory at address 50000+, and relative outputs (204)
	// to emit ".#.\n###\n.#.\n\n".
	prog := strings.Join([]string{
		"109,50000",
		"21101,0,46,0",
		"21101,0,35,1",
		"21101,0,10,2",
		"204,0,204,1,204,0,204,2",
		"204,1,204,1,204,1,204,2",
		"204,0,204,1,204,0,204,2",
		"204,2",
		"99",
	}, ",")

	got, err := solveDay17Part1(context.Background(), prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestDay17ErrorsAndRegistry(t *testing.T) {
	errCases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "empty input",
			input:   "  \n ",
			wantErr: "empty input",
		},
		{
			name:    "malformed integer",
			input:   "1,abc,99",
			wantErr: "invalid integer",
		},
		{
			name:    "immediate halt",
			input:   "99",
			wantErr: "empty camera output",
		},
		{
			name:    "newlines only output",
			input:   "104,10,104,10,99",
			wantErr: "empty camera output",
		},
		{
			name:    "unexpected input request",
			input:   "3,50,99",
			wantErr: "unexpected input request",
		},
		{
			name:    "non-ASCII output above 127",
			input:   "104,200,99",
			wantErr: "non-ASCII",
		},
		{
			name:    "non-ASCII negative output",
			input:   "104,-1,99",
			wantErr: "non-ASCII",
		},
		{
			name:    "unexpected camera character",
			input:   "104,65,104,10,99",
			wantErr: "unexpected camera character",
		},
	}

	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := solveDay17Part1(context.Background(), tc.input)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay17Part1(ctx, buildDay17ASCIIProgram(".#.\n###\n.#.\n"))
		if err == nil {
			t.Fatalf("expected error on cancelled context, got nil")
		}
	})

	t.Run("registry registration", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 17, Part: 1})
		if !ok || fn == nil {
			t.Fatalf("expected (2019, 17, 1) to be registered")
		}
	})
}
