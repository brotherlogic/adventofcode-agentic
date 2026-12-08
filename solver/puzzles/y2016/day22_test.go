package y2016

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay22Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 22, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 22, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay22Part1ViablePairs(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "standard_df_with_headers_empty_normal_and_wall",
			input: strings.Join([]string{
				"root@ebhq-gridcenter# df -h",
				"Filesystem              Size  Used  Avail  Use%",
				"/dev/grid/node-x0-y0     10T    8T     2T   80%",
				"/dev/grid/node-x0-y1     11T    6T     5T   54%",
				"/dev/grid/node-x0-y2     32T   28T     4T   87%",
				"/dev/grid/node-x1-y0      9T    7T     2T   77%",
				"/dev/grid/node-x1-y1      8T    0T     8T    0%",
				"/dev/grid/node-x1-y2     11T    7T     4T   63%",
				"/dev/grid/node-x2-y0     10T    6T     4T   60%",
				"/dev/grid/node-x2-y1      9T    8T     1T   88%",
				"/dev/grid/node-x2-y2      9T    6T     3T   66%",
			}, "\n") + "\n",
			// Non-empty nodes (used):
			// (0,0)=8T -> fits into (1,1)=8T (1)
			// (0,1)=6T -> fits into (1,1)=8T (1)
			// (0,2)=28T -> fits nowhere (0)
			// (1,0)=7T -> fits into (1,1)=8T (1)
			// (1,2)=7T -> fits into (1,1)=8T (1)
			// (2,0)=6T -> fits into (1,1)=8T (1)
			// (2,1)=8T -> fits into (1,1)=8T (1)
			// (2,2)=6T -> fits into (1,1)=8T (1)
			// Total = 7
			want: "7",
		},
		{
			name: "symmetric_and_asymmetric_pairs",
			input: strings.Join([]string{
				"/dev/grid/node-x0-y0   20T   5T   15T   25%",
				"/dev/grid/node-x1-y0   20T   6T   14T   30%",
				"/dev/grid/node-x2-y0   20T  15T    5T   75%",
			}, "\n"),
			// (0,0) used 5T fits in (1,0) 14T and (2,0) 5T -> 2 (excludes self 15T)
			// (1,0) used 6T fits in (0,0) 15T -> 1 (excludes self 14T)
			// (2,0) used 15T fits in (0,0) 15T -> 1
			// Total = 4
			want: "4",
		},
		{
			name: "self_fitting_node_excluded",
			input: strings.Join([]string{
				"/dev/grid/node-x0-y0   100T   10T   90T   10%",
				"/dev/grid/node-x0-y1    15T    5T    5T   33%",
			}, "\n"),
			// (0,0) used 10T fits in self (excluded), does not fit in (0,1) 5T -> 0
			// (0,1) used 5T fits in (0,0) 90T, fits in self (excluded) -> 1
			want: "1",
		},
		{
			name: "empty_node_never_source_but_valid_destination",
			input: strings.Join([]string{
				"/dev/grid/node-x0-y0   10T    0T   10T    0%",
				"/dev/grid/node-x0-y1   10T    5T    5T   50%",
				"/dev/grid/node-x1-y0   10T   10T    0T  100%",
			}, "\n"),
			// (0,0) used 0T -> 0
			// (0,1) used 5T -> fits in (0,0) 10T (self excluded) -> 1
			// (1,0) used 10T -> fits in (0,0) 10T -> 1
			want: "2",
		},
		{
			name: "exact_boundary_fit_and_off_by_one",
			input: strings.Join([]string{
				"/dev/grid/node-x0-y0   10T    5T    4T   50%",
				"/dev/grid/node-x0-y1   10T    6T    5T   60%",
			}, "\n"),
			// (0,0) used 5T == (0,1) avail 5T -> counts (1)
			// (0,1) used 6T > (0,0) avail 4T -> does not count (0)
			want: "1",
		},
		{
			name: "non_adjacent_nodes_count",
			input: strings.Join([]string{
				"/dev/grid/node-x0-y0    10T   3T   1T   30%",
				"/dev/grid/node-x10-y10  10T   1T   4T   10%",
			}, "\n"),
			// (0,0) used 3T <= (10,10) avail 4T -> 1
			// (10,10) used 1T <= (0,0) avail 1T -> 1
			want: "2",
		},
		{
			name: "crlf_extra_whitespace_blank_lines_no_headers",
			input: "\r\n  /dev/grid/node-x0-y0   10T   4T   6T   40%  \r\n\r\n" +
				"\t/dev/grid/node-x1-y2   12T   6T   6T   50%\t\r\n\r\n",
			want: "2",
		},
		{
			name:  "single_node_returns_zero",
			input: "/dev/grid/node-x0-y0   10T   5T   5T   50%\n",
			want:  "0",
		},
		{
			name: "all_empty_nodes_returns_zero",
			input: strings.Join([]string{
				"/dev/grid/node-x0-y0   10T   0T   10T   0%",
				"/dev/grid/node-x0-y1   15T   0T   15T   0%",
				"/dev/grid/node-x1-y0   20T   0T   20T   0%",
			}, "\n"),
			want: "0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay22Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay22Part1MatchesBruteForce(t *testing.T) {
	nodes := []gridNode{
		{x: 0, y: 0, size: 90, used: 0, avail: 90, usePct: 0},
		{x: 0, y: 1, size: 90, used: 65, avail: 25, usePct: 72},
		{x: 1, y: 0, size: 90, used: 25, avail: 65, usePct: 27},
		{x: 1, y: 1, size: 90, used: 25, avail: 25, usePct: 27},
		{x: 10, y: 12, size: 500, used: 490, avail: 10, usePct: 98},
		{x: 11, y: 12, size: 90, used: 10, avail: 80, usePct: 11},
		{x: 12, y: 12, size: 90, used: 80, avail: 10, usePct: 88},
		{x: 20, y: 0, size: 90, used: 65, avail: 25, usePct: 72},
	}

	var want int64
	for i, a := range nodes {
		if a.used == 0 {
			continue
		}
		for j, b := range nodes {
			if i == j {
				continue
			}
			if a.used <= b.avail {
				want++
			}
		}
	}

	got := countViablePairs(nodes)
	if got != want {
		t.Fatalf("countViablePairs() = %d, brute force = %d", got, want)
	}
}

func TestDay22Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "   \n\r\n",
		},
		{
			name: "headers_only",
			input: strings.Join([]string{
				"root@ebhq-gridcenter# df -h",
				"Filesystem              Size  Used  Avail  Use%",
			}, "\n"),
		},
		{
			name:  "wrong_field_count_too_few",
			input: "/dev/grid/node-x0-y0   10T   4T   6T",
		},
		{
			name:  "wrong_field_count_too_many",
			input: "/dev/grid/node-x0-y0   10T   4T   6T   40%   extra",
		},
		{
			name:  "invalid_node_path_prefix",
			input: "/dev/sda1   10T   4T   6T   40%",
		},
		{
			name:  "invalid_node_path_missing_y",
			input: "/dev/grid/node-x0   10T   4T   6T   40%",
		},
		{
			name:  "negative_x_coordinate",
			input: "/dev/grid/node-x-1-y0   10T   4T   6T   40%",
		},
		{
			name:  "negative_y_coordinate",
			input: "/dev/grid/node-x0-y-1   10T   4T   6T   40%",
		},
		{
			name:  "missing_t_suffix",
			input: "/dev/grid/node-x0-y0   10   4T   6T   40%",
		},
		{
			name:  "missing_percent_suffix",
			input: "/dev/grid/node-x0-y0   10T   4T   6T   40",
		},
		{
			name:  "non_numeric_used",
			input: "/dev/grid/node-x0-y0   10T   abcT   6T   40%",
		},
		{
			name:  "negative_avail",
			input: "/dev/grid/node-x0-y0   10T   4T   -6T   40%",
		},
		{
			name: "duplicate_coordinates",
			input: strings.Join([]string{
				"/dev/grid/node-x1-y2   10T   4T   6T   40%",
				"/dev/grid/node-x1-y2   12T   5T   7T   41%",
			}, "\n"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay22Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay22Part1(ctx, "/dev/grid/node-x0-y0   10T   4T   6T   40%\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
