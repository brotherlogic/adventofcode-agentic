package y2023

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

const day25SampleInput = `jqt: rhn xhk nvd
rsh: frs pzl lsr
xhk: hfx
cmg: qnr nvd lhk bvb
rhn: xhk bvb hfx
bvb: xhk hfx
pzl: lsr hfx nvd
qnr: nvd
ntq: jqt hfx bvb xhk
nvd: lhk
lsr: lhk
rzs: qnr cmg lsr rsh
frs: qnr lhk lsr
`

func TestDay25Part1Sample(t *testing.T) {
	ctx := context.Background()

	got, err := solveDay25Part1(ctx, day25SampleInput)
	if err != nil {
		t.Fatalf("solveDay25Part1 failed: %v", err)
	}
	if got != "54" {
		t.Fatalf("got %q, want %q", got, "54")
	}

	// Verify CRLF line endings, blank lines, extra whitespace, and duplicate reverse edges.
	crlf := strings.ReplaceAll(day25SampleInput, "\n", "\r\n")
	crlf = "\r\n  \r\n" + crlf + "\r\nrhn:   jqt  \r\n  \r\n"
	gotCRLF, err := solveDay25Part1(ctx, crlf)
	if err != nil {
		t.Fatalf("solveDay25Part1 CRLF failed: %v", err)
	}
	if gotCRLF != "54" {
		t.Fatalf("CRLF got %q, want %q", gotCRLF, "54")
	}
}

func appendCliqueLines(b *strings.Builder, prefix string, size int) {
	for i := 0; i < size-1; i++ {
		fmt.Fprintf(b, "%s%d:", prefix, i)
		for j := i + 1; j < size; j++ {
			fmt.Fprintf(b, " %s%d", prefix, j)
		}
		b.WriteByte('\n')
	}
}

func appendRingChordLines(b *strings.Builder, prefix string, size int) {
	for i := 0; i < size; i++ {
		fmt.Fprintf(b, "%s%d: %s%d %s%d %s%d\n",
			prefix, i,
			prefix, (i+1)%size,
			prefix, (i+2)%size,
			prefix, (i+3)%size,
		)
	}
}

func TestDay25Part1SyntheticGraphs(t *testing.T) {
	ctx := context.Background()

	t.Run("two_k5_three_disjoint_bridges", func(t *testing.T) {
		var b strings.Builder
		appendCliqueLines(&b, "a", 5)
		appendCliqueLines(&b, "b", 5)
		b.WriteString("a0: b0\na1: b1\na2: b2\n")

		got, err := solveDay25Part1(ctx, b.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "25" {
			t.Fatalf("got %q, want %q", got, "25")
		}
	})

	t.Run("asymmetric_k5_k7", func(t *testing.T) {
		var b strings.Builder
		appendCliqueLines(&b, "a", 5)
		appendCliqueLines(&b, "b", 7)
		b.WriteString("a0: b0\na1: b1\na2: b2\n")

		got, err := solveDay25Part1(ctx, b.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "35" {
			t.Fatalf("got %q, want %q", got, "35")
		}
	})

	t.Run("shared_endpoint_cut", func(t *testing.T) {
		var b strings.Builder
		appendCliqueLines(&b, "a", 5)
		appendCliqueLines(&b, "b", 5)
		b.WriteString("a0: b0 b1 b2\n")

		got, err := solveDay25Part1(ctx, b.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "25" {
			t.Fatalf("got %q, want %q", got, "25")
		}
	})

	t.Run("long_tail_farthest_node_same_side", func(t *testing.T) {
		var b strings.Builder
		// Chain of 6 K5 cliques linked by 4 edges between adjacent cliques (30 nodes total).
		// Node c0_0 is vertex 0; the BFS-farthest nodes are in c5_* on the same side.
		for c := 0; c < 6; c++ {
			appendCliqueLines(&b, fmt.Sprintf("c%d_", c), 5)
			if c > 0 {
				for k := 0; k < 4; k++ {
					fmt.Fprintf(&b, "c%d_%d: c%d_%d\n", c-1, k, c, k)
				}
			}
		}
		// Side B (K6 = 6 nodes) attached directly to c0_* via 3 bridges.
		appendCliqueLines(&b, "b", 6)
		b.WriteString("c0_0: b0\nc0_1: b1\nc0_2: b2\n")

		got, err := solveDay25Part1(ctx, b.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "180" {
			t.Fatalf("got %q, want %q", got, "180")
		}
	})

	t.Run("large_400_node_graph", func(t *testing.T) {
		var b strings.Builder
		appendRingChordLines(&b, "x", 200)
		appendRingChordLines(&b, "y", 200)
		b.WriteString("x0: y0\nx67: y67\nx133: y133\n")

		got, err := solveDay25Part1(ctx, b.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "40000" {
			t.Fatalf("got %q, want %q", got, "40000")
		}
	})
}

func TestDay25Part1ErrorsAndCancellation(t *testing.T) {
	ctx := context.Background()

	errorCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "missing_colon", input: "aaa bbb ccc\n"},
		{name: "empty_node_name", input: ": bbb ccc\n"},
		{name: "no_neighbors", input: "aaa:   \n"},
		{name: "multiple_colons", input: "aaa: bbb: ccc\n"},
		{
			name: "disconnected_components",
			input: func() string {
				var b strings.Builder
				appendCliqueLines(&b, "a", 5)
				appendCliqueLines(&b, "b", 5)
				return b.String()
			}(),
		},
		{
			name: "min_cut_less_than_3",
			input: func() string {
				var b strings.Builder
				appendCliqueLines(&b, "a", 5)
				appendCliqueLines(&b, "b", 5)
				b.WriteString("a0: b0\na1: b1\n")
				return b.String()
			}(),
		},
		{
			name: "min_cut_greater_than_3",
			input: func() string {
				var b strings.Builder
				appendCliqueLines(&b, "a", 5)
				return b.String()
			}(),
		},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay25Part1(ctx, tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		canceledCtx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay25Part1(canceledCtx, day25SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
