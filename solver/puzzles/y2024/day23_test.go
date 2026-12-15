package y2024

import (
	"context"
	"errors"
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
