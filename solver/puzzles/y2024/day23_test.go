package y2024

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day23SampleInput = `kh-tc
qp-kh
de-cg
ka-co
yn-aq
qp-ub
cg-tb
vc-aq
tb-ka
wh-tc
yn-cg
kh-ub
ta-co
de-co
tc-td
tb-wq
wh-td
ta-ka
td-qp
aq-cg
wq-ub
ub-vc
de-ta
wq-aq
wq-vc
wh-yn
ka-de
kh-ta
co-tc
wh-qp
tb-vc
td-yn
`

func TestDay23Part1Sample(t *testing.T) {
	got, err := solveDay23Part1(context.Background(), day23SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestDay23CountTrianglesSample(t *testing.T) {
	g, err := parseDay23Graph(context.Background(), day23SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	total, withT, err := countDay23Triangles(context.Background(), g)
	if err != nil {
		t.Fatalf("unexpected count error: %v", err)
	}
	if total != 12 {
		t.Fatalf("total triangles = %d, want 12", total)
	}
	if withT != 7 {
		t.Fatalf("triangles with t = %d, want 7", withT)
	}
}

func TestDay23Part1EdgeCases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single triangle with t node",
			input: "ta-ab\nab-cd\ncd-ta\n",
			want:  "1",
		},
		{
			name:  "single triangle without t node",
			input: "aa-bb\nbb-cc\ncc-aa\n",
			want:  "0",
		},
		{
			name:  "duplicate and reversed edges",
			input: "ta-ab\nab-ta\nta-ab\nab-cd\ncd-ta\nta-cd\n",
			want:  "1",
		},
		{
			name:  "self-loops ignored",
			input: "ta-ta\nta-ab\nab-ta\n",
			want:  "0",
		},
		{
			name:  "single self-loop only",
			input: "ta-ta\n",
			want:  "0",
		},
		{
			name:  "4-clique with one t node",
			input: "ta-ab\nta-cd\nta-ef\nab-cd\nab-ef\ncd-ef\n",
			want:  "3",
		},
		{
			name:  "4-clique with all t nodes",
			input: "ta-tb\nta-tc\nta-td\ntb-tc\ntb-td\ntc-td\n",
			want:  "4",
		},
		{
			name:  "t not at start of name",
			input: "at-bt\nbt-ct\nct-at\n",
			want:  "0",
		},
		{
			name:  "uppercase T not matched",
			input: "Ta-ab\nab-cd\ncd-Ta\n",
			want:  "0",
		},
		{
			name:  "4-cycle without chords",
			input: "ta-ab\nab-cd\ncd-ef\nef-ta\n",
			want:  "0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay23Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay23Part1Normalization(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(day23SampleInput), "\n")
	var b strings.Builder
	b.WriteString("\r\n  \r\n")
	for i, line := range lines {
		parts := strings.SplitN(line, "-", 2)
		b.WriteString("  " + parts[0] + " - " + parts[1] + "  ")
		switch i % 3 {
		case 0:
			b.WriteString("\r\n\r\n")
		case 1:
			b.WriteString("\r")
		default:
			b.WriteString("\n")
		}
	}

	got, err := solveDay23Part1(context.Background(), b.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestDay23Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \r\n\t \n"},
		{name: "missing dash", input: "ab\n"},
		{name: "multiple dashes", input: "a-b-c\n"},
		{name: "empty left endpoint", input: "-ab\n"},
		{name: "empty right endpoint", input: "ab-\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input, got nil", tc.name)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := solveDay23Part1(ctx, day23SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay23Registry(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 23, 1) to be registered in default registry")
	}
	got, err := fn(context.Background(), day23SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestDay23Part2Sample(t *testing.T) {
	got, err := solveDay23Part2(context.Background(), day23SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "co,de,ka,ta" {
		t.Fatalf("got %q, want %q", got, "co,de,ka,ta")
	}
}

func TestDay23Part2EdgeCases(t *testing.T) {
	var largeBuilder strings.Builder
	for i := 0; i < 13; i++ {
		for j := i + 1; j < 13; j++ {
			fmt.Fprintf(&largeBuilder, "p%02d-p%02d\n", i, j)
		}
	}
	for k := 0; k < 13; k++ {
		base := 4 * k
		for i := 0; i < 4; i++ {
			for j := i + 1; j < 4; j++ {
				fmt.Fprintf(&largeBuilder, "n%02d-n%02d\n", base+i, base+j)
			}
		}
		fmt.Fprintf(&largeBuilder, "p%02d-n%02d\np%02d-n%02d\n", k, base, k, base+1)
	}

	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single edge reversed",
			input: "zz-aa\n",
			want:  "aa,zz",
		},
		{
			name:  "duplicate and reversed edges",
			input: "cb-ab\nab-cb\nab-bb\nbb-cb\ncb-bb\n",
			want:  "ab,bb,cb",
		},
		{
			name:  "single self-loop only",
			input: "ta-ta\n",
			want:  "ta",
		},
		{
			name:  "disconnected components",
			input: "aa-bb\nbb-cc\ncc-aa\nxa-xb\nxa-xc\nxa-xd\nxb-xc\nxb-xd\nxc-xd\n",
			want:  "xa,xb,xc,xd",
		},
		{
			name: "overlapping cliques",
			input: "c-d\nc-e\nc-f\nc-g\nd-e\nd-f\nd-g\ne-f\ne-g\nf-g\n" +
				"a-c\na-d\na-e\n",
			want: "c,d,e,f,g",
		},
		{
			name:  "larger synthetic graph with planted 13-clique",
			input: largeBuilder.String(),
			want:  "p00,p01,p02,p03,p04,p05,p06,p07,p08,p09,p10,p11,p12",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay23Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay23Part2Normalization(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(day23SampleInput), "\n")
	var b strings.Builder
	b.WriteString("\r\n  \r\n")
	for i, line := range lines {
		parts := strings.SplitN(line, "-", 2)
		b.WriteString("  " + parts[0] + " - " + parts[1] + "  ")
		switch i % 3 {
		case 0:
			b.WriteString("\r\n\r\n")
		case 1:
			b.WriteString("\r")
		default:
			b.WriteString("\n")
		}
	}

	got, err := solveDay23Part2(context.Background(), b.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "co,de,ka,ta" {
		t.Fatalf("got %q, want %q", got, "co,de,ka,ta")
	}
}

func TestDay23Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \r\n\t \n"},
		{name: "missing dash", input: "ab\n"},
		{name: "multiple dashes", input: "a-b-c\n"},
		{name: "empty left endpoint", input: "-ab\n"},
		{name: "empty right endpoint", input: "ab-\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input, got nil", tc.name)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := solveDay23Part2(ctx, day23SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay23Part2Registry(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 23, 2) to be registered in default registry")
	}
	got, err := fn(context.Background(), day23SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "co,de,ka,ta" {
		t.Fatalf("got %q, want %q", got, "co,de,ka,ta")
	}
}
