package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay06Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 6, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "1, 1\n1, 6\n8, 3\n3, 4\n5, 5\n8, 9\n",
			want:  "17",
		},
		{
			name:  "sample_crlf_and_blank_lines",
			input: "\r\n  1 ,  1 \r\n\r\n1, 6\r\n8, 3\r\n3, 4\r\n5, 5\r\n8, 9  \r\n\r\n",
			want:  "17",
		},
		{
			name:  "centered_finite_point",
			input: "0, 0\n4, 0\n0, 4\n4, 4\n2, 2\n",
			want:  "5",
		},
		{
			name:  "negative_coordinates",
			input: "-9, -19\n-9, -14\n-2, -17\n-7, -16\n-5, -15\n-2, -11\n",
			want:  "17",
		},
		{
			name:  "duplicate_interior_coordinate",
			input: "1, 1\n1, 6\n8, 3\n3, 4\n5, 5\n5, 5\n8, 9\n",
			want:  "9",
		},
		{
			name:  "single_point_infinite",
			input: "3, 4\n",
			want:  "0",
		},
		{
			name:  "two_points_all_infinite",
			input: "0, 0\n5, 5\n",
			want:  "0",
		},
		{
			name:  "four_corners_all_infinite",
			input: "0, 0\n0, 4\n4, 0\n4, 4\n",
			want:  "0",
		},
		{
			name:  "collinear_points_all_infinite",
			input: "0, 0\n2, 0\n4, 0\n",
			want:  "0",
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

func TestDay06Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_comma", input: "1 2\n"},
		{name: "extra_comma", input: "1, 2, 3\n"},
		{name: "non_numeric_x", input: "a, 2\n"},
		{name: "non_numeric_y", input: "1, b\n"},
		{name: "missing_y", input: "1,\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay06Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1, 1\n1, 6\n8, 3\n3, 4\n5, 5\n8, 9\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func bruteForceDay06Part2(t *testing.T, input string, limit int) string {
	t.Helper()
	if limit <= 0 {
		return "0"
	}
	pts, err := parseDay06Points(context.Background(), input)
	if err != nil {
		t.Fatalf("parseDay06Points failed: %v", err)
	}
	minX, maxX := pts[0].x, pts[0].x
	minY, maxY := pts[0].y, pts[0].y
	for _, p := range pts[1:] {
		if p.x < minX {
			minX = p.x
		}
		if p.x > maxX {
			maxX = p.x
		}
		if p.y < minY {
			minY = p.y
		}
		if p.y > maxY {
			maxY = p.y
		}
	}
	pad := limit/len(pts) + 2
	count := 0
	for y := minY - pad; y <= maxY+pad; y++ {
		for x := minX - pad; x <= maxX+pad; x++ {
			sum := 0
			for _, p := range pts {
				sum += absInt(x-p.x) + absInt(y-p.y)
			}
			if sum < limit {
				count++
			}
		}
	}
	return stringFromInt(count)
}

func stringFromInt(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [32]byte
	i := len(buf)
	neg := v < 0
	if neg {
		v = -v
	}
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func TestDay06Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 6, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part2WithLimitExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		limit int
		want  string
	}{
		{
			name:  "sample",
			input: "1, 1\n1, 6\n8, 3\n3, 4\n5, 5\n8, 9\n",
			limit: 32,
			want:  "16",
		},
		{
			name:  "sample_crlf_and_blank_lines",
			input: "\r\n  1 ,  1 \r\n\r\n1, 6\r\n8, 3\r\n3, 4\r\n5, 5\r\n8, 9  \r\n\r\n",
			limit: 32,
			want:  "16",
		},
		{
			name:  "negative_coordinates",
			input: "-9, -19\n-9, -14\n-2, -17\n-7, -16\n-5, -15\n-2, -11\n",
			limit: 32,
			want:  "16",
		},
		{
			name:  "single_point_limit_1",
			input: "0, 0\n",
			limit: 1,
			want:  "1",
		},
		{
			name:  "single_point_limit_2",
			input: "0, 0\n",
			limit: 2,
			want:  "5",
		},
		{
			name:  "single_point_limit_3",
			input: "0, 0\n",
			limit: 3,
			want:  "13",
		},
		{
			name:  "empty_region_threshold_too_small",
			input: "0, 0\n100, 0\n",
			limit: 100,
			want:  "0",
		},
		{
			name:  "zero_limit",
			input: "0, 0\n",
			limit: 0,
			want:  "0",
		},
		{
			name:  "even_count_wide_flat_median_interval",
			input: "0, 0\n10, 0\n",
			limit: 11,
			want:  "11",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay06Part2WithLimit(context.Background(), tc.input, tc.limit)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	crossChecks := []struct {
		name  string
		input string
		limit int
	}{
		{
			name:  "outside_bounding_box",
			input: "0, 0\n0, 1\n1, 0\n1, 1\n",
			limit: 10,
		},
		{
			name:  "duplicate_coordinates",
			input: "2, 2\n2, 2\n",
			limit: 5,
		},
		{
			name:  "asymmetric_cluster",
			input: "-3, 4\n0, 0\n1, -2\n5, 3\n1, 1\n",
			limit: 30,
		},
		{
			name:  "sample_tight_limit",
			input: "1, 1\n1, 6\n8, 3\n3, 4\n5, 5\n8, 9\n",
			limit: 29,
		},
	}

	for _, tc := range crossChecks {
		t.Run("bruteforce_"+tc.name, func(t *testing.T) {
			want := bruteForceDay06Part2(t, tc.input, tc.limit)
			got, err := solveDay06Part2WithLimit(context.Background(), tc.input, tc.limit)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestDay06Part2DefaultLimit(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_origin",
			input: "0, 0\n",
			want:  "199980001",
		},
		{
			name:  "two_points_exact_limit_boundary_empty",
			input: "0, 0\n10000, 0\n",
			want:  "0",
		},
		{
			name:  "two_points_one_under_limit",
			input: "0, 0\n9999, 0\n",
			want:  "10000",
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

func TestDay06Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_comma", input: "1 2\n"},
		{name: "extra_comma", input: "1, 2, 3\n"},
		{name: "non_numeric_x", input: "a, 2\n"},
		{name: "non_numeric_y", input: "1, b\n"},
		{name: "missing_y", input: "1,\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay06Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 6, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1, 1\n1, 6\n8, 3\n3, 4\n5, 5\n8, 9\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
