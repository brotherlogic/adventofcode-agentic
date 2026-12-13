package y2021

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day22SmallSampleInput = `on x=10..12,y=10..12,z=10..12
on x=11..13,y=11..13,z=11..13
off x=9..11,y=9..11,z=9..11
on x=10..10,y=10..10,z=10..10
`

const day22LargeSampleInput = `on x=-20..26,y=-36..17,z=-47..7
on x=-20..33,y=-21..23,z=-26..28
on x=-22..28,y=-29..23,z=-38..16
on x=-46..7,y=-6..46,z=-50..-1
on x=-49..1,y=-3..46,z=-24..28
on x=2..47,y=-22..22,z=-23..27
on x=-27..23,y=-28..26,z=-21..29
on x=-39..5,y=-6..47,z=-3..44
on x=-30..21,y=-8..43,z=-13..34
on x=-22..26,y=-27..20,z=-29..19
off x=-48..-32,y=26..41,z=-47..-37
on x=-12..35,y=6..50,z=-50..-2
off x=-48..-32,y=-32..-16,z=-15..-5
on x=-18..26,y=-33..15,z=-7..46
off x=-40..-22,y=-38..-28,z=23..41
on x=-16..35,y=-41..10,z=-47..6
off x=-32..-23,y=11..30,z=-14..3
on x=-49..-5,y=-3..45,z=-29..18
off x=18..30,y=-20..-8,z=-3..13
on x=-41..9,y=-7..43,z=-33..15
on x=-54112..-39298,y=-85059..-49293,z=-27449..7877
on x=967..23432,y=45373..81175,z=27513..53682
`

const day22Part2SampleInput = `on x=-5..47,y=-31..22,z=-19..33
on x=-44..5,y=-27..21,z=-14..35
on x=-49..-1,y=-11..42,z=-10..38
on x=-20..34,y=-40..6,z=-44..1
off x=26..39,y=40..50,z=-2..11
on x=-41..5,y=-41..6,z=-36..8
off x=-43..-33,y=-45..-28,z=7..25
on x=-33..15,y=-32..19,z=-34..11
off x=35..47,y=-46..-34,z=-11..5
on x=-14..36,y=-6..44,z=-16..29
on x=-57795..-6158,y=29564..72030,z=20435..90618
on x=36731..105352,y=-21140..28532,z=16094..90401
on x=30999..107136,y=-53464..15513,z=8553..71215
on x=13528..83982,y=-99403..-27377,z=-24141..23996
on x=-72682..-12347,y=18159..111354,z=7391..80950
on x=-1060..80757,y=-65301..-20884,z=-103788..-16709
on x=-83015..-9461,y=-72160..-8347,z=-81239..-26856
on x=-52752..22273,y=-49450..9096,z=54442..119054
on x=-29982..40483,y=-108474..-28371,z=-24328..38471
on x=-4958..62750,y=40422..118853,z=-7672..65583
on x=55694..108686,y=-43367..46958,z=-26781..48729
on x=-98497..-18186,y=-63569..3412,z=1232..88485
on x=-726..56291,y=-62629..13224,z=18033..85226
on x=-110886..-34664,y=-81338..-8658,z=8914..63723
on x=-55829..24974,y=-16897..54165,z=-121762..-28058
on x=-65152..-11147,y=22489..91432,z=-58782..1780
on x=-120100..-32970,y=-46592..27473,z=-11695..61039
on x=-18631..37533,y=-124565..-50804,z=-35667..28308
on x=-57817..18248,y=49321..117703,z=5745..55881
on x=14781..98692,y=-1341..70827,z=15753..70151
on x=-34419..55919,y=-19626..40991,z=39015..114138
on x=-60785..11593,y=-56135..2999,z=-95368..-26915
on x=-32178..58085,y=17647..101866,z=-91405..-8878
on x=-53655..12091,y=50097..105568,z=-75335..-4862
on x=-111166..-40997,y=-71714..2688,z=5609..50954
on x=-16602..70118,y=-98693..-44401,z=5197..76897
on x=16383..101554,y=4615..83635,z=-44907..18747
off x=-95822..-15171,y=-19987..48940,z=10804..104439
on x=-89813..-14614,y=16069..88491,z=-3297..45228
on x=41075..99376,y=-20427..49978,z=-52012..13762
on x=-21330..50085,y=-17944..62733,z=-112280..-30197
on x=-16478..35915,y=36008..118594,z=-7885..47086
off x=-98156..-27851,y=-49952..43171,z=-99005..-8456
off x=2032..69770,y=-71013..4824,z=7471..94418
on x=43670..120875,y=-42068..12382,z=-24787..38892
off x=37514..111226,y=-45862..25743,z=-16714..54663
off x=25699..97951,y=-30668..59918,z=-15349..69697
off x=-44271..17935,y=-9516..60759,z=49131..112598
on x=-61695..-5813,y=40978..94975,z=8655..80240
off x=-101086..-9439,y=-7088..67543,z=33935..83858
off x=18020..114017,y=-48931..32606,z=21474..89843
off x=-77139..10506,y=-89994..-18797,z=-80..59318
off x=8476..79288,y=-75520..11602,z=-96624..-24783
on x=-47488..-1262,y=24338..100707,z=16292..72967
off x=-84341..13987,y=2429..92914,z=-90671..-1318
off x=-37810..49457,y=-71013..-7894,z=-105357..-13188
off x=-27365..46395,y=31009..98017,z=15428..76570
off x=-70369..-16548,y=22648..78696,z=-1892..86821
on x=-53470..21291,y=-120233..-33476,z=-44150..38147
off x=-93533..-4276,y=-16170..68771,z=-104985..-24507
`

func TestSolveDay22Part1SmallSample(t *testing.T) {
	got, err := solveDay22Part1(context.Background(), day22SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "39" {
		t.Fatalf("got %q, want %q", got, "39")
	}
}

func TestSolveDay22Part1LargeSample(t *testing.T) {
	got, err := solveDay22Part1(context.Background(), day22LargeSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "590784" {
		t.Fatalf("got %q, want %q", got, "590784")
	}
}

func TestSolveDay22Part1PartialOverlapAndBounds(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "partial overlap with init bounds",
			input: "on x=-60..-49,y=-50..-50,z=50..55\n",
			want:  "2",
		},
		{
			name: "completely outside bounds",
			input: strings.Join([]string{
				"on x=-100..-51,y=0..10,z=0..10",
				"on x=51..100,y=-10..10,z=-10..10",
			}, "\n"),
			want: "0",
		},
		{
			name: "turn off all previously on cubes",
			input: strings.Join([]string{
				"on x=-10..10,y=-10..10,z=-10..10",
				"off x=-20..20,y=-20..20,z=-20..20",
			}, "\n"),
			want: "0",
		},
		{
			name:  "exact boundary single cube",
			input: "on x=-50..-50,y=50..50,z=-50..-50\n",
			want:  "1",
		},
	}

	for _, tc := range cases {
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

func bruteForceDay22Part1(t *testing.T, input string) string {
	t.Helper()
	steps, err := parseDay22Input(input)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	var grid [101][101][101]bool
	for _, st := range steps {
		x1 := max(st.cuboid.x1, -50)
		x2 := min(st.cuboid.x2, 50)
		y1 := max(st.cuboid.y1, -50)
		y2 := min(st.cuboid.y2, 50)
		z1 := max(st.cuboid.z1, -50)
		z2 := min(st.cuboid.z2, 50)
		if x1 > x2 || y1 > y2 || z1 > z2 {
			continue
		}
		for x := x1; x <= x2; x++ {
			for y := y1; y <= y2; y++ {
				for z := z1; z <= z2; z++ {
					grid[x+50][y+50][z+50] = st.on
				}
			}
		}
	}

	var count int
	for x := range grid {
		for y := range grid[x] {
			for z := range grid[x][y] {
				if grid[x][y][z] {
					count++
				}
			}
		}
	}
	return strconv.Itoa(count)
}

func TestSolveDay22Part1MatchesBruteForceGrid(t *testing.T) {
	overlapAndRemoval := strings.Join([]string{
		"on x=-55..5,y=-10..10,z=-5..5",
		"off x=-5..10,y=-2..2,z=-1..3",
		"on x=0..60,y=8..12,z=4..8",
		"off x=-60..60,y=-10..-5,z=-10..10",
		"on x=-50..-50,y=-10..-10,z=-5..-5",
	}, "\n")

	cases := []struct {
		name  string
		input string
	}{
		{name: "small sample", input: day22SmallSampleInput},
		{name: "large sample", input: day22LargeSampleInput},
		{name: "partial overlaps and complete removals", input: overlapAndRemoval},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay22Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := bruteForceDay22Part1(t, tc.input)
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestSolveDay22Part1WhitespaceAndCRLF(t *testing.T) {
	input := "\r\n  on   x=10..12,y=10..12,z=10..12  \r\n\r\n" +
		"  on x=11..13,y=11..13,z=11..13\r\n" +
		"  off x=9..11,y=9..11,z=9..11  \r\n\r\n" +
		"  on x=10..10,y=10..10,z=10..10\r\n\r\n"

	got, err := solveDay22Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "39" {
		t.Fatalf("got %q, want %q", got, "39")
	}
}

func TestSolveDay22Part1InvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n  "},
		{name: "invalid action", input: "toggle x=1..2,y=1..2,z=1..2\n"},
		{name: "missing axis", input: "on x=1..2,y=1..2\n"},
		{name: "wrong axis order", input: "on y=1..2,x=1..2,z=1..2\n"},
		{name: "missing range separator", input: "on x=1,y=1..2,z=1..2\n"},
		{name: "non-integer coordinate", input: "on x=a..2,y=1..2,z=1..2\n"},
		{name: "inverted range", input: "on x=12..10,y=1..2,z=1..2\n"},
		{name: "extra trailing field", input: "on x=1..2,y=1..2,z=1..2 extra\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input", tc.name)
			}
		})
	}
}

func TestSolveDay22Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay22Part1(ctx, day22SmallSampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay22RegistryRegistration(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatal("expected (2021, 22, 1) to be registered")
	}

	got, err := fn(context.Background(), day22SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "39" {
		t.Fatalf("got %q, want %q", got, "39")
	}

	fn2, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 22, Part: 2})
	if !ok || fn2 == nil {
		t.Fatal("expected (2021, 22, 2) to be registered")
	}

	got2, err := fn2(context.Background(), day22Part2SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got2 != "2758514936282235" {
		t.Fatalf("got %q, want %q", got2, "2758514936282235")
	}
}

func TestSolveDay22Part2Sample(t *testing.T) {
	got, err := solveDay22Part2(context.Background(), day22Part2SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2758514936282235" {
		t.Fatalf("got %q, want %q", got, "2758514936282235")
	}

	gotPart1, err := solveDay22Part1(context.Background(), day22Part2SampleInput)
	if err != nil {
		t.Fatalf("unexpected part 1 error: %v", err)
	}
	if gotPart1 != "474140" {
		t.Fatalf("part 1 got %q, want %q", gotPart1, "474140")
	}
}

func TestSolveDay22Part2SmallSample(t *testing.T) {
	got, err := solveDay22Part2(context.Background(), day22SmallSampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "39" {
		t.Fatalf("got %q, want %q", got, "39")
	}
}

func TestSolveDay22Part2EdgeCases(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "large 64-bit cuboid outside init bounds",
			input: "on x=100000..101999,y=100000..101999,z=100000..101999\n",
			want:  "8000000000",
		},
		{
			name: "nested hole carved inside cuboid",
			input: strings.Join([]string{
				"on x=0..9,y=0..9,z=0..9",
				"off x=2..7,y=2..7,z=2..7",
			}, "\n"),
			want: "784",
		},
		{
			name: "complete removal by enclosing off step",
			input: strings.Join([]string{
				"on x=-1000..1000,y=-1000..1000,z=-1000..1000",
				"off x=-1000..1000,y=-1000..1000,z=-1000..1000",
			}, "\n"),
			want: "0",
		},
		{
			name: "overlapping cuboids across negative and positive coordinates",
			input: strings.Join([]string{
				"on x=-500..500,y=0..9,z=0..9",
				"on x=0..1000,y=0..9,z=0..9",
			}, "\n"),
			want: "150100",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay22Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func bruteForceDay22UnboundedBox(t *testing.T, input string, offset int64) string {
	t.Helper()
	steps, err := parseDay22Input(input)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	const size = 21
	var grid [size][size][size]bool
	for _, st := range steps {
		for x := st.cuboid.x1; x <= st.cuboid.x2; x++ {
			for y := st.cuboid.y1; y <= st.cuboid.y2; y++ {
				for z := st.cuboid.z1; z <= st.cuboid.z2; z++ {
					grid[x-offset][y-offset][z-offset] = st.on
				}
			}
		}
	}

	var count int
	for x := range grid {
		for y := range grid[x] {
			for z := range grid[x][y] {
				if grid[x][y][z] {
					count++
				}
			}
		}
	}
	return strconv.Itoa(count)
}

func TestSolveDay22Part2MatchesBruteForceGrid(t *testing.T) {
	input := strings.Join([]string{
		"on x=100..115,y=102..118,z=100..110",
		"off x=105..110,y=105..112,z=102..108",
		"on x=108..120,y=100..110,z=105..120",
		"off x=100..104,y=110..120,z=100..120",
		"on x=106..106,y=106..106,z=106..106",
	}, "\n")

	got, err := solveDay22Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := bruteForceDay22UnboundedBox(t, input, 100)
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSolveDay22Part2WhitespaceAndCRLF(t *testing.T) {
	input := "\r\n  on   x=100..102,y=100..102,z=100..102  \r\n\r\n" +
		"  off x=101..101,y=101..101,z=101..101\r\n\r\n"

	got, err := solveDay22Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "26" {
		t.Fatalf("got %q, want %q", got, "26")
	}
}

func TestSolveDay22Part2InvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "invalid action", input: "toggle x=1..2,y=1..2,z=1..2\n"},
		{name: "inverted range", input: "on x=12..10,y=1..2,z=1..2\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input", tc.name)
			}
		})
	}
}

func TestSolveDay22Part2CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay22Part2(ctx, day22Part2SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
