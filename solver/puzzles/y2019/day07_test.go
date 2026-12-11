package y2019

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay07Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 7, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 7, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestNextPermutationCount(t *testing.T) {
	p := []int64{0, 1, 2, 3, 4}
	seen := make(map[string]struct{}, 120)

	for {
		if len(p) != 5 {
			t.Fatalf("unexpected permutation length %d", len(p))
		}
		var parts [5]string
		for i, v := range p {
			parts[i] = strconv.FormatInt(v, 10)
		}
		key := strings.Join(parts[:], ",")
		if _, dup := seen[key]; dup {
			t.Fatalf("duplicate permutation generated: %s", key)
		}
		seen[key] = struct{}{}

		if !nextPermutation(p) {
			break
		}
	}

	if len(seen) != 120 {
		t.Fatalf("expected 120 unique permutations, got %d", len(seen))
	}
}

func TestRunAmplifierSeriesExamples(t *testing.T) {
	tests := []struct {
		name    string
		program string
		phases  []int64
		want    int64
	}{
		{
			name:    "sample_1_optimal",
			program: "3,15,3,16,1002,16,10,16,1,16,15,15,4,15,99,0,0",
			phases:  []int64{4, 3, 2, 1, 0},
			want:    43210,
		},
		{
			name:    "sample_1_31240",
			program: "3,15,3,16,1002,16,10,16,1,16,15,15,4,15,99,0,0",
			phases:  []int64{3, 1, 2, 4, 0},
			want:    31240,
		},
		{
			name:    "sample_2_optimal",
			program: "3,23,3,24,1002,24,10,24,1002,23,-1,23,101,5,23,23,1,24,23,23,4,23,99,0,0",
			phases:  []int64{0, 1, 2, 3, 4},
			want:    54321,
		},
		{
			name:    "sample_3_optimal",
			program: "3,31,3,32,1002,32,10,32,1001,31,-2,31,1007,31,0,33,1002,33,7,33,1,33,31,31,1,32,31,31,4,31,99,0,0,0",
			phases:  []int64{1, 0, 4, 3, 2},
			want:    65210,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			program, err := parseDay05Program(context.Background(), tc.program)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			got, err := runAmplifierSeries(context.Background(), program, tc.phases)
			if err != nil {
				t.Fatalf("runAmplifierSeries failed: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestSolveDay07Part1Examples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample_1",
			input: "3,15,3,16,1002,16,10,16,1,16,15,15,4,15,99,0,0",
			want:  "43210",
		},
		{
			name:  "sample_2_with_whitespace",
			input: "  3,23,3,24,1002,24,10,24,1002,23,-1,23,101,5,23,23,1,24,23,23,4,23,99,0,0\n",
			want:  "54321",
		},
		{
			name:  "sample_3",
			input: "\n3,31,3,32,1002,32,10,32,1001,31,-2,31,1007,31,0,33,1002,33,7,33,1,33,31,31,1,32,31,31,4,31,99,0,0,0\n",
			want:  "65210",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay07Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay07Part1 failed: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay07Part1NegativeSignals(t *testing.T) {
	input := "3,19,3,20,1002,20,10,20,1001,19,-5,19,1,20,19,19,4,19,99,0,0"
	got, err := solveDay07Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("solveDay07Part1 failed: %v", err)
	}
	if got != "-12345" {
		t.Fatalf("got %q, want %q", got, "-12345")
	}
}

func TestDay07Part1MemoryIsolation(t *testing.T) {
	program, err := parseDay05Program(context.Background(), "3,15,3,16,1002,16,10,16,1,16,15,15,4,15,99,0,0")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	orig := append([]int64(nil), program...)

	got1, err := runAmplifierSeries(context.Background(), program, []int64{4, 3, 2, 1, 0})
	if err != nil {
		t.Fatalf("first run failed: %v", err)
	}
	if got1 != 43210 {
		t.Fatalf("first run got %d, want 43210", got1)
	}
	if !slices.Equal(program, orig) {
		t.Fatalf("caller program slice mutated: got %v, want %v", program, orig)
	}

	got2, err := runAmplifierSeries(context.Background(), program, []int64{0, 1, 2, 3, 4})
	if err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	if got2 != 1234 {
		t.Fatalf("second run got %d, want 1234", got2)
	}
	if !slices.Equal(program, orig) {
		t.Fatalf("caller program slice mutated after second run: got %v, want %v", program, orig)
	}
}

func TestSolveDay07Part1Errors(t *testing.T) {
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name    string
		ctx     context.Context
		input   string
		wantErr error
	}{
		{
			name:  "empty_input",
			ctx:   context.Background(),
			input: "   \n",
		},
		{
			name:  "non_integer_token",
			ctx:   context.Background(),
			input: "3,15,abc,16,99",
		},
		{
			name:  "zero_outputs",
			ctx:   context.Background(),
			input: "99",
		},
		{
			name:  "multiple_outputs",
			ctx:   context.Background(),
			input: "3,9,3,10,4,9,4,10,99,0,0",
		},
		{
			name:  "invalid_opcode",
			ctx:   context.Background(),
			input: "42,0,0,0,99",
		},
		{
			name:    "canceled_context",
			ctx:     canceledCtx,
			input:   "3,15,3,16,1002,16,10,16,1,16,15,15,4,15,99,0,0",
			wantErr: context.Canceled,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := solveDay07Part1(tc.ctx, tc.input)
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error wrapping %v, got %v", tc.wantErr, err)
			}
		})
	}
}
