package y2015

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day14SampleInput = `Comet can fly 14 km/s for 10 seconds, but then must rest for 127 seconds.
Dancer can fly 16 km/s for 11 seconds, but then must rest for 162 seconds.`

func TestDay14Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 14, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 14, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14DistanceAt(t *testing.T) {
	comet := day14Reindeer{name: "Comet", speed: 14, flySec: 10, restSec: 127}
	dancer := day14Reindeer{name: "Dancer", speed: 16, flySec: 11, restSec: 162}

	tests := []struct {
		seconds    int
		wantComet  int
		wantDancer int
	}{
		{seconds: 0, wantComet: 0, wantDancer: 0},
		{seconds: 1, wantComet: 14, wantDancer: 16},
		{seconds: 10, wantComet: 140, wantDancer: 160},
		{seconds: 11, wantComet: 140, wantDancer: 176},
		{seconds: 12, wantComet: 140, wantDancer: 176},
		{seconds: 137, wantComet: 140, wantDancer: 176},
		{seconds: 138, wantComet: 154, wantDancer: 176},
		{seconds: 173, wantComet: 280, wantDancer: 176},
		{seconds: 174, wantComet: 280, wantDancer: 192},
		{seconds: 1000, wantComet: 1120, wantDancer: 1056},
		{seconds: 2503, wantComet: 2660, wantDancer: 2640},
	}

	for _, tc := range tests {
		if got := day14DistanceAt(comet, tc.seconds); got != tc.wantComet {
			t.Errorf("Comet at %ds: got %d, want %d", tc.seconds, got, tc.wantComet)
		}
		if got := day14DistanceAt(dancer, tc.seconds); got != tc.wantDancer {
			t.Errorf("Dancer at %ds: got %d, want %d", tc.seconds, got, tc.wantDancer)
		}
	}

	reindeer := []day14Reindeer{comet, dancer}
	if got := day14MaxDistanceAt(reindeer, 1000); got != 1120 {
		t.Errorf("max distance at 1000s: got %d, want 1120", got)
	}
	if got := day14MaxDistanceAt(reindeer, 2503); got != 2660 {
		t.Errorf("max distance at 2503s: got %d, want 2660", got)
	}
}

func TestDay14Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 14, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_two_reindeer_sample",
			input: day14SampleInput,
			want:  "2660",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(day14SampleInput, "\n", "\r\n\r\n") + "\r\n",
			want:  "2660",
		},
		{
			name:  "singular_second_grammar",
			input: "Dasher can fly 10 km/s for 1 second, but then must rest for 1 second.",
			want:  "12520",
		},
		{
			name:  "single_reindeer",
			input: "Comet can fly 14 km/s for 10 seconds, but then must rest for 127 seconds.",
			want:  "2660",
		},
		{
			name: "tie_distances",
			input: strings.Join([]string{
				"Alpha can fly 10 km/s for 5 seconds, but then must rest for 5 seconds.",
				"Beta can fly 10 km/s for 5 seconds, but then must rest for 5 seconds.",
			}, "\n"),
			want: "12530",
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

func TestDay14Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 14, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_trailing_period", input: "Comet can fly 14 km/s for 10 seconds, but then must rest for 127 seconds"},
		{name: "malformed_missing_can_fly", input: "Comet flies 14 km/s for 10 seconds, but then must rest for 127 seconds."},
		{name: "malformed_missing_rest_clause", input: "Comet can fly 14 km/s for 10 seconds."},
		{name: "malformed_missing_kms", input: "Comet can fly 14 mph for 10 seconds, but then must rest for 127 seconds."},
		{name: "empty_name", input: " can fly 14 km/s for 10 seconds, but then must rest for 127 seconds."},
		{name: "negative_speed", input: "Comet can fly -14 km/s for 10 seconds, but then must rest for 127 seconds."},
		{name: "non_numeric_speed", input: "Comet can fly fast km/s for 10 seconds, but then must rest for 127 seconds."},
		{name: "zero_fly_duration", input: "Comet can fly 14 km/s for 0 seconds, but then must rest for 127 seconds."},
		{name: "negative_fly_duration", input: "Comet can fly 14 km/s for -5 seconds, but then must rest for 127 seconds."},
		{name: "zero_rest_duration", input: "Comet can fly 14 km/s for 10 seconds, but then must rest for 0 seconds."},
		{name: "negative_rest_duration", input: "Comet can fly 14 km/s for 10 seconds, but then must rest for -3 seconds."},
		{name: "non_numeric_rest", input: "Comet can fly 14 km/s for 10 seconds, but then must rest for many seconds."},
		{name: "bad_fly_unit", input: "Comet can fly 14 km/s for 10 minutes, but then must rest for 127 seconds."},
		{name: "bad_rest_unit", input: "Comet can fly 14 km/s for 10 seconds, but then must rest for 127 minutes."},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := fn(ctx, day14SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestDay14Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 14, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 14, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14PointsAt(t *testing.T) {
	comet := day14Reindeer{name: "Comet", speed: 14, flySec: 10, restSec: 127}
	dancer := day14Reindeer{name: "Dancer", speed: 16, flySec: 11, restSec: 162}
	reindeer := []day14Reindeer{comet, dancer}

	tests := []struct {
		seconds int
		want    []int
	}{
		{seconds: 0, want: []int{0, 0}},
		{seconds: 1, want: []int{0, 1}},
		{seconds: 139, want: []int{0, 139}},
		{seconds: 140, want: []int{1, 139}},
		{seconds: 1000, want: []int{312, 689}},
		{seconds: 2503, want: []int{945, 1564}},
	}

	for _, tc := range tests {
		got := day14PointsAt(reindeer, tc.seconds)
		if !slices.Equal(got, tc.want) {
			t.Errorf("points at %ds: got %v, want %v", tc.seconds, got, tc.want)
		}
	}

	if got := day14MaxPointsAt(reindeer, 1000); got != 689 {
		t.Errorf("max points at 1000s: got %d, want 689", got)
	}
	if got := day14MaxPointsAt(reindeer, 2503); got != 1564 {
		t.Errorf("max points at 2503s: got %d, want 1564", got)
	}

	tied := []day14Reindeer{
		{name: "Alpha", speed: 10, flySec: 5, restSec: 5},
		{name: "Beta", speed: 10, flySec: 5, restSec: 5},
	}
	if got := day14PointsAt(tied, 10); !slices.Equal(got, []int{10, 10}) {
		t.Errorf("tied points at 10s: got %v, want [10 10]", got)
	}
	if got := day14MaxPointsAt(tied, 10); got != 10 {
		t.Errorf("tied max points at 10s: got %d, want 10", got)
	}
}

func TestDay14Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 14, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_two_reindeer_sample",
			input: day14SampleInput,
			want:  "1564",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(day14SampleInput, "\n", "\r\n\r\n") + "\r\n",
			want:  "1564",
		},
		{
			name:  "singular_second_grammar",
			input: "Dasher can fly 10 km/s for 1 second, but then must rest for 1 second.",
			want:  "2503",
		},
		{
			name:  "single_reindeer",
			input: "Comet can fly 14 km/s for 10 seconds, but then must rest for 127 seconds.",
			want:  "2503",
		},
		{
			name: "tie_all_seconds",
			input: strings.Join([]string{
				"Alpha can fly 10 km/s for 5 seconds, but then must rest for 5 seconds.",
				"Beta can fly 10 km/s for 5 seconds, but then must rest for 5 seconds.",
			}, "\n"),
			want: "2503",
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

func TestDay14Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 14, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_trailing_period", input: "Comet can fly 14 km/s for 10 seconds, but then must rest for 127 seconds"},
		{name: "malformed_missing_can_fly", input: "Comet flies 14 km/s for 10 seconds, but then must rest for 127 seconds."},
		{name: "malformed_missing_rest_clause", input: "Comet can fly 14 km/s for 10 seconds."},
		{name: "malformed_missing_kms", input: "Comet can fly 14 mph for 10 seconds, but then must rest for 127 seconds."},
		{name: "empty_name", input: " can fly 14 km/s for 10 seconds, but then must rest for 127 seconds."},
		{name: "negative_speed", input: "Comet can fly -14 km/s for 10 seconds, but then must rest for 127 seconds."},
		{name: "non_numeric_speed", input: "Comet can fly fast km/s for 10 seconds, but then must rest for 127 seconds."},
		{name: "zero_fly_duration", input: "Comet can fly 14 km/s for 0 seconds, but then must rest for 127 seconds."},
		{name: "negative_fly_duration", input: "Comet can fly 14 km/s for -5 seconds, but then must rest for 127 seconds."},
		{name: "zero_rest_duration", input: "Comet can fly 14 km/s for 10 seconds, but then must rest for 0 seconds."},
		{name: "negative_rest_duration", input: "Comet can fly 14 km/s for 10 seconds, but then must rest for -3 seconds."},
		{name: "non_numeric_rest", input: "Comet can fly 14 km/s for 10 seconds, but then must rest for many seconds."},
		{name: "bad_fly_unit", input: "Comet can fly 14 km/s for 10 minutes, but then must rest for 127 seconds."},
		{name: "bad_rest_unit", input: "Comet can fly 14 km/s for 10 seconds, but then must rest for 127 minutes."},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := fn(ctx, day14SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
