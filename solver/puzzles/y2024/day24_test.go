package y2024

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day24SmallSampleInput = `x00: 1
x01: 1
x02: 1
y00: 0
y01: 1
y02: 0

x00 AND y00 -> z00
x01 XOR y01 -> z01
x02 OR y02 -> z02
`

const day24LargeSampleInput = `x00: 1
x01: 0
x02: 1
x03: 1
x04: 0
y00: 1
y01: 1
y02: 1
y03: 1
y04: 1

ntg XOR fgs -> mjb
y02 OR x01 -> tnw
kwq OR kpj -> z05
x00 OR x03 -> fst
tgd XOR rvg -> z01
vdt OR tnw -> bfw
bfw AND frj -> z10
ffh OR nrd -> bqk
y00 AND y03 -> djm
y03 OR y00 -> psh
bqk OR frj -> z08
tnw OR fst -> frj
gnj AND tgd -> z11
bfw XOR mjb -> z00
x03 OR x00 -> vdt
gnj AND wpb -> z02
x04 AND y00 -> kjc
djm OR pbm -> qhw
nrd AND vdt -> hwm
kjc AND fst -> rvg
y04 OR y02 -> fgs
y01 AND x02 -> pbm
ntg OR kjc -> kwq
psh XOR fgs -> tgd
qhw XOR tgd -> z09
pbm OR djm -> kpj
x03 XOR y03 -> ffh
x00 XOR y04 -> ntg
bfw OR bqk -> z06
nrd XOR fgs -> wpb
frj XOR qhw -> z04
bqk OR frj -> z07
y03 OR x01 -> nrd
hwm AND bqk -> z03
tgd XOR rvg -> z12
tnw OR pbm -> gnj
`

func TestDay24Part1SmallSample(t *testing.T) {
	got, err := solveDay24Part1(context.Background(), day24SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestDay24Part1LargeSample(t *testing.T) {
	got, err := solveDay24Part1(context.Background(), day24LargeSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2024" {
		t.Fatalf("got %q, want %q", got, "2024")
	}
}

func TestDay24SimulateLargeSample(t *testing.T) {
	got, err := simulateDay24(context.Background(), day24LargeSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := map[string]uint8{
		"bfw": 1,
		"bqk": 1,
		"djm": 1,
		"ffh": 0,
		"fgs": 1,
		"frj": 1,
		"fst": 1,
		"gnj": 1,
		"hwm": 1,
		"kjc": 0,
		"kpj": 1,
		"kwq": 0,
		"mjb": 1,
		"nrd": 1,
		"ntg": 0,
		"pbm": 1,
		"psh": 1,
		"qhw": 1,
		"rvg": 0,
		"tgd": 0,
		"tnw": 1,
		"vdt": 1,
		"wpb": 0,
		"z00": 0,
		"z01": 0,
		"z02": 0,
		"z03": 1,
		"z04": 0,
		"z05": 1,
		"z06": 1,
		"z07": 1,
		"z08": 1,
		"z09": 1,
		"z10": 1,
		"z11": 0,
		"z12": 0,
	}

	for wire, wantVal := range want {
		gotVal, ok := got[wire]
		if !ok {
			t.Fatalf("missing wire %q in simulation output", wire)
		}
		if gotVal != wantVal {
			t.Fatalf("wire %q = %d, want %d", wire, gotVal, wantVal)
		}
	}
}

func TestDay24Part1EdgeCases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "gates with identical inputs",
			input: `x00: 1

x00 XOR x00 -> z00
x00 AND x00 -> z01
x00 OR x00 -> z02
`,
			want: "6",
		},
		{
			name: "z wire given directly as initial value",
			input: `x00: 1
z00: 1

x00 AND x00 -> z01
`,
			want: "3",
		},
		{
			name: "zero gates with only initial z wires",
			input: `z00: 1
z01: 0
z02: 1
`,
			want: "5",
		},
		{
			name: "multi-level out-of-order gate chain",
			input: `a00: 1
b00: 0

g2 XOR b00 -> z01
g1 OR b00 -> g2
a00 AND a00 -> g1
a00 XOR b00 -> z00
`,
			want: "3",
		},
		{
			name: "high bit index above 63 uses arbitrary precision",
			input: `a: 1
b: 0

a OR b -> z64
a AND a -> z00
`,
			want: "18446744073709551617",
		},
		{
			name: "unused dangling branches ignored for output",
			input: `x00: 1
y00: 0
x01: 1

x00 XOR y00 -> unused1
unused1 AND x01 -> unused2
x00 AND y00 -> z00
x00 OR y00 -> z01
`,
			want: "2",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay24Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay24Part1Normalization(t *testing.T) {
	lines := strings.Split(strings.TrimSpace(day24LargeSampleInput), "\n")
	var b strings.Builder
	b.WriteString("\r\n  \r\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			b.WriteString("\r\n\t\r\n")
			continue
		}
		if strings.Contains(trimmed, ":") {
			parts := strings.SplitN(trimmed, ":", 2)
			b.WriteString("  " + strings.TrimSpace(parts[0]) + " :   " + strings.TrimSpace(parts[1]) + "  ")
		} else {
			parts := strings.SplitN(trimmed, "->", 2)
			fields := strings.Fields(parts[0])
			b.WriteString("  " + fields[0] + "   " + fields[1] + "\t" + fields[2] + "  ->  " + strings.TrimSpace(parts[1]) + "  ")
		}
		switch i % 3 {
		case 0:
			b.WriteString("\r\n\r\n")
		case 1:
			b.WriteString("\r")
		default:
			b.WriteString("\n")
		}
	}

	got, err := solveDay24Part1(context.Background(), b.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2024" {
		t.Fatalf("got %q, want %q", got, "2024")
	}
}

func TestDay24Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \r\n\t \n"},
		{name: "unrecognized line", input: "x00 1\n"},
		{name: "invalid initial value", input: "x00: 2\n"},
		{name: "empty initial wire name", input: ": 1\n"},
		{name: "missing initial value", input: "x00:\n"},
		{name: "malformed gate wrong token count", input: "x00 AND -> z00\n"},
		{name: "malformed gate extra token", input: "x00 AND y00 z01 -> z00\n"},
		{name: "unknown gate operator", input: "x00 NAND y00 -> z00\n"},
		{name: "missing gate output", input: "x00 AND y00 ->\n"},
		{name: "both colon and arrow", input: "x00: 1 -> z00\n"},
		{name: "duplicate initial wire", input: "x00: 1\nx00: 0\n"},
		{name: "duplicate gate output", input: "x00: 1\ny00: 0\nx00 AND y00 -> z00\nx00 OR y00 -> z00\n"},
		{name: "wire defined as both initial and gate output", input: "z00: 1\nx00: 1\nx00 AND x00 -> z00\n"},
		{name: "undefined input wire", input: "x00: 1\nx00 AND missing -> z00\n"},
		{name: "cycle in gates", input: "b: 1\na OR b -> c\nc OR b -> a\na AND b -> z00\n"},
		{name: "no z output wires", input: "x00: 1\ny00: 0\nx00 AND y00 -> a00\n"},
		{name: "invalid z wire name suffix", input: "x00: 1\nx00 AND x00 -> zfoo\n"},
		{name: "duplicate z bit index", input: "x00: 1\nx00 AND x00 -> z0\nx00 OR x00 -> z00\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay24Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input, got nil", tc.name)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := solveDay24Part1(ctx, day24LargeSampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay24Part1Registry(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 24, 1) to be registered in default registry")
	}
	got, err := fn(context.Background(), day24LargeSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2024" {
		t.Fatalf("got %q, want %q", got, "2024")
	}
}
