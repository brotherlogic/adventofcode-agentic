package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day25SampleInput = `v...>>.vv>
.vv>>.vv..
>>.>v>...v
>>v>>.>.v.
v>v.vv.v..
>.>>..v...
.vv..>.>v.
v.v..>>v.v
....v..v.>
`

func TestDay25Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 25, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 25, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay25StepExamples(t *testing.T) {
	ctx := context.Background()

	t.Run("single_row_east_herd", func(t *testing.T) {
		g, err := parseDay25Grid(ctx, "...>>>>>...\n")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}

		if !g.step() {
			t.Fatalf("expected movement on step 1")
		}
		if got, want := g.format(), "...>>>>.>..\n"; got != want {
			t.Fatalf("after step 1:\ngot:\n%s\nwant:\n%s", got, want)
		}

		if !g.step() {
			t.Fatalf("expected movement on step 2")
		}
		if got, want := g.format(), "...>>>.>.>.\n"; got != want {
			t.Fatalf("after step 2:\ngot:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("east_before_south", func(t *testing.T) {
		input := strings.Join([]string{
			"..........",
			".>v....v..",
			".......>..",
			"..........",
		}, "\n")
		g, err := parseDay25Grid(ctx, input)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}

		if !g.step() {
			t.Fatalf("expected movement on step 1")
		}
		want := strings.Join([]string{
			"..........",
			".>........",
			"..v....v>.",
			"..........",
		}, "\n") + "\n"
		if got := g.format(); got != want {
			t.Fatalf("after step 1:\ngot:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("wrap_around_7x7", func(t *testing.T) {
		input := strings.Join([]string{
			"...>...",
			".......",
			"......>",
			"v.....>",
			"......>",
			".......",
			"..vvv..",
		}, "\n")
		g, err := parseDay25Grid(ctx, input)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}

		wants := []string{
			strings.Join([]string{
				"..vv>..",
				".......",
				">......",
				"v.....>",
				">......",
				".......",
				"....v..",
			}, "\n") + "\n",
			strings.Join([]string{
				"....v>.",
				"..vv...",
				".>.....",
				"......>",
				"v>.....",
				".......",
				".......",
			}, "\n") + "\n",
			strings.Join([]string{
				"......>",
				"..v.v..",
				"..>v...",
				">......",
				"..>....",
				"v......",
				".......",
			}, "\n") + "\n",
			strings.Join([]string{
				">......",
				"..v....",
				"..>.v..",
				".>.v...",
				"...>...",
				".......",
				"v......",
			}, "\n") + "\n",
		}

		for i, want := range wants {
			if !g.step() {
				t.Fatalf("step %d: expected movement", i+1)
			}
			if got := g.format(); got != want {
				t.Fatalf("after step %d:\ngot:\n%s\nwant:\n%s", i+1, got, want)
			}
		}
	})

	t.Run("main_sample_intermediates", func(t *testing.T) {
		g, err := parseDay25Grid(ctx, day25SampleInput)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}

		checkpoints := map[int]string{
			1: strings.Join([]string{
				"....>.>v.>",
				"v.v>.>v.v.",
				">v>>..>v..",
				">>v>v>.>.v",
				".>v.v...v.",
				"v>>.>vvv..",
				"..v...>>..",
				"vv...>>vv.",
				">.v.v..v.v",
			}, "\n") + "\n",
			2: strings.Join([]string{
				">.v.v>>..v",
				"v.v.>>vv..",
				">v>.>.>.v.",
				">>v>v.>v>.",
				".>..v....v",
				".>v>>.v.v.",
				"v....v>v>.",
				".vv..>>v..",
				"v>.....vv.",
			}, "\n") + "\n",
			3: strings.Join([]string{
				"v>v.v>.>v.",
				"v...>>.v.v",
				">vv>.>v>..",
				">>v>v.>.v>",
				"..>....v..",
				".>.>v>v..v",
				"..v..v>vv>",
				"v.v..>>v..",
				".v>....v..",
			}, "\n") + "\n",
			4: strings.Join([]string{
				"v>..v.>>..",
				"v.v.>.>.v.",
				">vv.>>.v>v",
				">>.>..v>.>",
				"..v>v...v.",
				"..>>.>vv..",
				">.v.vv>v.v",
				".....>>vv.",
				"vvv>...v..",
			}, "\n") + "\n",
			5: strings.Join([]string{
				"vv>...>v>.",
				"v.v.v>.>v.",
				">.v.>.>.>v",
				">v>.>..v>>",
				"..v>v.v...",
				"..>.>>vvv.",
				".>...v>v..",
				"..v.v>>v.v",
				"v.v.>...v.",
			}, "\n") + "\n",
			10: strings.Join([]string{
				"..>..>>vv.",
				"v.....>>.v",
				"..v.v>>>v>",
				"v>.>v.>>>.",
				"..v>v.vv.v",
				".v.>>>.v..",
				"v.v..>v>..",
				"..v...>v.>",
				".vv..v>vv.",
			}, "\n") + "\n",
			20: strings.Join([]string{
				"v>.....>>.",
				">vv>.....v",
				".>v>v.vv>>",
				"v>>>v.>v.>",
				"....vv>v..",
				".v.>>>vvv.",
				"..v..>>vv.",
				"v.v...>>.v",
				"..v.....v>",
			}, "\n") + "\n",
			30: strings.Join([]string{
				".vv.v..>>>",
				"v>...v...>",
				">.v>.>vv.>",
				">v>.>.>v.>",
				".>..v.vv..",
				"..v>..>>v.",
				"....v>..>v",
				"v.v...>vv>",
				"v.v...>vvv",
			}, "\n") + "\n",
			40: strings.Join([]string{
				">>v>v..v..",
				"..>>v..vv.",
				"..>>>v.>.v",
				"..>>>>vvv>",
				"v.....>...",
				"v.v...>v>>",
				">vv.....v>",
				".>v...v.>v",
				"vvv.v..v.>",
			}, "\n") + "\n",
			50: strings.Join([]string{
				"..>>v>vv.v",
				"..v.>>vv..",
				"v.>>v>>v..",
				"..>>>>>vv.",
				"vvv....>vv",
				"..v....>>>",
				"v>.......>",
				".vv>....v>",
				".>v.vv.v..",
			}, "\n") + "\n",
			55: strings.Join([]string{
				"..>>v>vv..",
				"..v.>>vv..",
				"..>>v>>vv.",
				"..>>>>>vv.",
				"v......>vv",
				"v>v....>>v",
				"vvv...>..>",
				">vv.....>.",
				".>v.vv.v..",
			}, "\n") + "\n",
			56: strings.Join([]string{
				"..>>v>vv..",
				"..v.>>vv..",
				"..>>v>>vv.",
				"..>>>>>vv.",
				"v......>vv",
				"v>v....>>v",
				"vvv....>.>",
				">vv......>",
				".>v.vv.v..",
			}, "\n") + "\n",
			57: strings.Join([]string{
				"..>>v>vv..",
				"..v.>>vv..",
				"..>>v>>vv.",
				"..>>>>>vv.",
				"v......>vv",
				"v>v....>>v",
				"vvv.....>>",
				">vv......>",
				".>v.vv.v..",
			}, "\n") + "\n",
			58: strings.Join([]string{
				"..>>v>vv..",
				"..v.>>vv..",
				"..>>v>>vv.",
				"..>>>>>vv.",
				"v......>vv",
				"v>v....>>v",
				"vvv.....>>",
				">vv......>",
				".>v.vv.v..",
			}, "\n") + "\n",
		}

		for step := 1; step <= 58; step++ {
			moved := g.step()
			if step < 58 && !moved {
				t.Fatalf("step %d: expected movement, got none", step)
			}
			if step == 58 && moved {
				t.Fatalf("step 58: expected no movement, got movement")
			}
			if want, ok := checkpoints[step]; ok {
				if got := g.format(); got != want {
					t.Fatalf("after step %d:\ngot:\n%s\nwant:\n%s", step, got, want)
				}
			}
		}
	})
}

func TestDay25Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 25, 1) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day25SampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day25SampleInput,
			want:  "58",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "58",
		},
		{
			name:  "all_empty",
			input: "...\n...\n",
			want:  "1",
		},
		{
			name:  "single_cell_east",
			input: ">\n",
			want:  "1",
		},
		{
			name:  "single_cell_south",
			input: "v\n",
			want:  "1",
		},
		{
			name:  "full_east_row",
			input: ">>>\n",
			want:  "1",
		},
		{
			name:  "full_south_col",
			input: "v\nv\nv\n",
			want:  "1",
		},
		{
			name:  "blocked_1x2",
			input: ">v\n",
			want:  "1",
		},
		{
			name:  "blocked_2x2",
			input: ">v\nv>\n",
			want:  "1",
		},
		{
			name:  "moves_once_then_stops",
			input: ">.v\n",
			want:  "2",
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

func TestDay25Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 25, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "jagged_rows", input: ">.\n>\n"},
		{name: "invalid_left_arrow", input: "<.\n"},
		{name: "invalid_up_arrow", input: "^.\n"},
		{name: "invalid_letter", input: "v.x\n"},
		{name: "space_inside_line", input: "> .\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay25Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 25, 1) to be registered")
	}

	t.Run("pre_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := fn(ctx, day25SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})

	t.Run("deadline_exceeded_infinite_loop", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := fn(ctx, ">.\n")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got err=%v, want context.DeadlineExceeded", err)
		}
	})
}
