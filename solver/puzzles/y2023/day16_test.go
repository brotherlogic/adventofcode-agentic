package y2023

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day16Sample = "" +
	`.|...\....` + "\n" +
	`|.-.\.....` + "\n" +
	`.....|-...` + "\n" +
	`........|.` + "\n" +
	`..........` + "\n" +
	`.........\` + "\n" +
	`..../.\\..` + "\n" +
	`.-.-/..|..` + "\n" +
	`.|....-|.\` + "\n" +
	`..//.|....` + "\n"

func TestDay16Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 16, 1) solver to be registered")
	}
}

func TestSolveDay16Part1SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample",
			input: day16Sample,
			want:  "46",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n" +
				`.|...\....` + "\r\n" +
				`|.-.\.....` + "\r\n" +
				`.....|-...` + "\r\n" +
				`........|.` + "\r\n" +
				`..........` + "\r\n" +
				`.........\` + "\r\n" +
				`..../.\\..` + "\r\n" +
				`.-.-/..|..` + "\r\n" +
				`.|....-|.\` + "\r\n" +
				`..//.|....` + "\r\n\r\n",
			want: "46",
		},
		{
			name:  "single empty tile",
			input: ".",
			want:  "1",
		},
		{
			name:  "single forward slash mirror",
			input: "/",
			want:  "1",
		},
		{
			name:  "single backslash mirror",
			input: `\`,
			want:  "1",
		},
		{
			name:  "single vertical splitter",
			input: "|",
			want:  "1",
		},
		{
			name:  "single horizontal splitter",
			input: "-",
			want:  "1",
		},
		{
			name:  "immediate backslash reflection goes down",
			input: "\\.\n..",
			want:  "2",
		},
		{
			name:  "immediate slash reflection exits top",
			input: "/.\n..",
			want:  "1",
		},
		{
			name:  "vertical splitter at origin splits down",
			input: "|.\n..\n..",
			want:  "3",
		},
		{
			name:  "horizontal splitter pointy end passes through",
			input: "-..",
			want:  "3",
		},
		{
			name: "closed loop cycle terminates",
			input: "" +
				`..|..` + "\n" +
				`./-\.` + "\n" +
				`.\-/.` + "\n",
			want: "9",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay16Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay16Part1 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay16Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace and newlines only",
			input: "  \r\n\t\n  ",
		},
		{
			name:  "ragged rows",
			input: "...\n..",
		},
		{
			name:  "invalid tile",
			input: ".#.\n...",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay16Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay16Part1(ctx, day16Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

func TestDay16Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 16, 2) solver to be registered")
	}
}

func TestSolveDay16Part2SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample",
			input: day16Sample,
			want:  "51",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n" +
				`.|...\....` + "\r\n" +
				`|.-.\.....` + "\r\n" +
				`.....|-...` + "\r\n" +
				`........|.` + "\r\n" +
				`..........` + "\r\n" +
				`.........\` + "\r\n" +
				`..../.\\..` + "\r\n" +
				`.-.-/..|..` + "\r\n" +
				`.|....-|.\` + "\r\n" +
				`..//.|....` + "\r\n\r\n",
			want: "51",
		},
		{
			name:  "single empty tile",
			input: ".",
			want:  "1",
		},
		{
			name:  "single row horizontal beam",
			input: ".....",
			want:  "5",
		},
		{
			name:  "single column vertical beam",
			input: ".\n.\n.\n.",
			want:  "4",
		},
		{
			name: "best start from bottom edge",
			input: "" +
				`/-\` + "\n" +
				`...` + "\n" +
				`...` + "\n",
			want: "9",
		},
		{
			name: "best start from right edge",
			input: "" +
				`/..` + "\n" +
				`|..` + "\n" +
				`\..` + "\n",
			want: "9",
		},
		{
			name: "corner alternative direction beats part 1 start",
			input: "" +
				`\.\` + "\n" +
				`...` + "\n",
			want: "4",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay16Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay16Part2 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay16Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace and newlines only",
			input: "  \r\n\t\n  ",
		},
		{
			name:  "ragged rows",
			input: "...\n..",
		},
		{
			name:  "invalid tile",
			input: ".#.\n...",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay16Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay16Part2(ctx, day16Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}
