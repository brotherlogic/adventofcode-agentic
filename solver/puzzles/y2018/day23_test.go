package y2018

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day23Sample = `pos=<0,0,0>, r=4
pos=<1,0,0>, r=1
pos=<4,0,0>, r=3
pos=<0,2,0>, r=1
pos=<0,5,0>, r=3
pos=<0,0,3>, r=1
pos=<1,1,1>, r=1
pos=<1,1,2>, r=1
pos=<1,3,1>, r=1
`

func TestDay23Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 23, 1) to be registered")
	}
}

func TestSolveDay23Part1Sample(t *testing.T) {
	got, err := solveDay23Part1(context.Background(), day23Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestSolveDay23Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single nanobot",
			input: "pos=<10,-20,30>, r=0\n",
			want:  "1",
		},
		{
			name: "strongest not first with negative coordinates",
			input: "" +
				"pos=<-10,-10,-10>, r=2\n" +
				"pos=<-2,0,3>, r=1\n" +
				"pos=<-3,1,-1>, r=5\n" +
				"pos=<-3,1,-6>, r=0\n" +
				"pos=<-3,1,-7>, r=0\n",
			want: "2",
		},
		{
			name: "radius zero counts exact coincident bots only",
			input: "" +
				"pos=<5,-5,5>, r=0\n" +
				"pos=<5,-5,5>, r=0\n" +
				"pos=<5,-5,6>, r=0\n",
			want: "2",
		},
		{
			name: "exact distance boundary",
			input: "" +
				"pos=<0,0,0>, r=10\n" +
				"pos=<3,-4,3>, r=1\n" +
				"pos=<3,-4,4>, r=1\n",
			want: "2",
		},
		{
			name: "large int64 coordinates",
			input: "" +
				"pos=<50000000000,-50000000000,50000000000>, r=300000000000\n" +
				"pos=<-50000000000,50000000000,-50000000000>, r=1\n" +
				"pos=<-50000000001,50000000000,-50000000000>, r=1\n",
			want: "2",
		},
		{
			name:  "crlf and extra whitespace",
			input: "\r\n  pos=< 0, 0, 0 >, r= 4 \r\n\r\n\tpos=<4,0,0>, r=3\r\n  pos=<0,5,0>, r=3  \r\n",
			want:  "2",
		},
	}

	for _, tc := range tests {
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

func TestDay23InRangeExtremeInt64(t *testing.T) {
	center := day23Bot{x: math.MaxInt64, y: 0, z: 0, r: math.MaxInt64}
	outOfRange := day23Bot{x: math.MinInt64, y: 0, z: 0, r: 0}
	if day23InRange(center, outOfRange) {
		t.Fatalf("expected MinInt64 vs MaxInt64 to exceed MaxInt64 radius")
	}

	inRange := day23Bot{x: 0, y: 0, z: 0, r: 0}
	if !day23InRange(center, inRange) {
		t.Fatalf("expected distance MaxInt64 to be within MaxInt64 radius")
	}
}

func TestSolveDay23Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay23Part1(ctx, day23Sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestSolveDay23Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n "},
		{name: "malformed line", input: "not a nanobot"},
		{name: "missing radius", input: "pos=<0,0,0>"},
		{name: "wrong coordinate count", input: "pos=<0,0>, r=4"},
		{name: "four coordinates", input: "pos=<0,0,0,0>, r=4"},
		{name: "non-numeric coordinate", input: "pos=<0,a,0>, r=4"},
		{name: "non-numeric radius", input: "pos=<0,0,0>, r=four"},
		{name: "negative radius", input: "pos=<0,0,0>, r=-1"},
		{name: "trailing garbage", input: "pos=<0,0,0>, r=4 extra"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for invalid input %q, got nil", tc.input)
			}
		})
	}
}

const day23Part2Sample = `pos=<10,12,12>, r=2
pos=<12,14,12>, r=2
pos=<16,12,12>, r=4
pos=<14,14,14>, r=6
pos=<50,50,50>, r=200
pos=<10,10,10>, r=5
`

func TestDay23Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 23, 2) to be registered")
	}
}

func TestSolveDay23Part2Sample(t *testing.T) {
	got, err := solveDay23Part2(context.Background(), day23Part2Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "36" {
		t.Fatalf("got %q, want %q", got, "36")
	}
}

func TestSolveDay23Part2EdgeCases(t *testing.T) {
	// Build a diagonal-plane near-miss stress case: 50 bots covering x+y+z <= 100_000_000
	// (specifically centered at (0,0,0) with r=100_000_000) and 1 bot at (200_000_000,0,0)
	// with r=99_999_999 (so x+y+z >= 100_000_001). Max bots = 50 at origin (dist 0).
	var diagBuilder strings.Builder
	for i := 0; i < 50; i++ {
		fmt.Fprintf(&diagBuilder, "pos=<0,0,0>, r=%d\n", 100000000+i)
	}
	diagBuilder.WriteString("pos=<200000000,0,0>, r=99999999\n")

	// Also build a tilted diagonal near-miss where 20 bots overlap at (50_000_000, 50_000_000, 0)
	// and another 10 bots overlap separately at (200_000_000, 0, 0), plus near-miss planes.
	var tiltedDiagBuilder strings.Builder
	for i := 0; i < 20; i++ {
		off := int64(i - 10)
		fmt.Fprintf(&tiltedDiagBuilder, "pos=<%d,%d,%d>, r=%d\n", 50000000+off, 50000000-off, off, 30000000+int64(absInt64ForTest(off))*3)
	}
	for i := 0; i < 10; i++ {
		fmt.Fprintf(&tiltedDiagBuilder, "pos=<200000000,0,0>, r=%d\n", 10000000+i)
	}
	// Extra near-miss bot: touches x+y+z >= 100_000_001 from the other side
	tiltedDiagBuilder.WriteString("pos=<100000001,100000000,100000000>, r=200000000\n")

	// Synthetic AoC-scale test: ~1000 bots with coordinates in [-1e8, 1e8],
	// ~950 bots overlapping known target (12345678, -23456789, 34567890)
	// with minimum distance to origin bounded cleanly by one tight bot.
	rng := rand.New(rand.NewSource(2018232))
	var scaleBuilder strings.Builder
	tx, ty, tz := int64(12345678), int64(-23456789), int64(34567890)
	// Target Manhattan distance = 12345678 + 23456789 + 34567890 = 70370357.
	// Place one bot at (tx+5, ty-5, tz+5) with r=15 and another at (tx-5, ty+5, tz-5) with r=15?
	// Better: place 950 random bots that all reach (tx, ty, tz) with extra slack, and ensure
	// one tight bot forces exact minimum distance at (tx, ty, tz) by placing it at (tx+10, ty+10, tz+10), r=30
	// (only points with x+y+z >= tx+ty+tz and close to (tx,ty,tz) reach it), wait:
	// (12345678, -23456789, 34567890) has x >= 0, y <= 0, z >= 0.
	// If we put a bot at (tx + 100, ty - 100, tz + 100) with r = 300,
	// any point in range satisfies |x-tx-100| + |y-ty+100| + |z-tz-100| <= 300.
	// Note |x|+|y|+|z| >= x - y + z = (tx - ty + tz) + 300 - ((tx+100-x) + (y-(ty-100)) + (tz+100-z))
	// Wait: x - y + z = (tx+100 - (tx+100-x)) - (ty-100 + (y-ty+100)) + (tz+100 - (tz+100-z))
	// = (tx - ty + tz + 300) - ((tx+100-x) + (y-ty+100) + (tz+100-z))
	// >= (tx - ty + tz + 300) - (|tx+100-x| + |y-ty+100| + |tz+100-z|) >= tx - ty + tz!
	// And (tx, ty, tz) achieves equality = tx - ty + tz = 70370357!
	fmt.Fprintf(&scaleBuilder, "pos=<%d,%d,%d>, r=300\n", tx+100, ty-100, tz+100)
	for i := 1; i < 950; i++ {
		bx := rng.Int63n(200000001) - 100000000
		by := rng.Int63n(200000001) - 100000000
		bz := rng.Int63n(200000001) - 100000000
		dist := absInt64ForTest(bx-tx) + absInt64ForTest(by-ty) + absInt64ForTest(bz-tz)
		r := dist + rng.Int63n(5000000)
		fmt.Fprintf(&scaleBuilder, "pos=<%d,%d,%d>, r=%d\n", bx, by, bz, r)
	}
	for i := 0; i < 50; i++ {
		// Outliers far away from (tx, ty, tz) with small radius
		bx := int64(500000000) + rng.Int63n(10000000)
		by := int64(500000000) + rng.Int63n(10000000)
		bz := int64(500000000) + rng.Int63n(10000000)
		fmt.Fprintf(&scaleBuilder, "pos=<%d,%d,%d>, r=%d\n", bx, by, bz, rng.Int63n(1000))
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single nanobot reaching origin",
			input: "pos=<10,0,0>, r=10\n",
			want:  "0",
		},
		{
			name:  "single nanobot not reaching origin",
			input: "pos=<10,-20,30>, r=5\n",
			want:  "55",
		},
		{
			name:  "single nanobot radius zero",
			input: "pos=<-3,4,-5>, r=0\n",
			want:  "12",
		},
		{
			name: "two disjoint equal-size clusters picks closer cluster",
			input: "" +
				"pos=<100,0,0>, r=5\n" +
				"pos=<105,0,0>, r=5\n" +
				"pos=<20,0,0>, r=2\n" +
				"pos=<22,0,0>, r=2\n",
			want: "20",
		},
		{
			name: "overlapping region with multiple optimal points picks min distance",
			input: "" +
				"pos=<10,0,0>, r=4\n" +
				"pos=<12,0,0>, r=4\n",
			want: "8",
		},
		{
			name: "non-Helly pairwise-intersecting 4-bot clique",
			input: "" +
				"pos=<1,1,0>, r=1\n" +
				"pos=<1,0,1>, r=1\n" +
				"pos=<0,1,1>, r=1\n" +
				"pos=<0,0,0>, r=1\n",
			want: "1",
		},
		{
			name: "negative coordinates tie-breaking around origin",
			input: "" +
				"pos=<-5,-5,-5>, r=20\n" +
				"pos=<5,5,5>, r=20\n" +
				"pos=<-4,2,-3>, r=2\n",
			want: "7",
		},
		{
			name: "large coordinates within octa-bounds range",
			input: "" +
				"pos=<100000000000,-100000000000,100000000000>, r=200000000000\n" +
				"pos=<100000000010,-100000000000,100000000000>, r=10\n",
			want: "300000000000",
		},
		{
			name: "extreme int64 coordinates exceeding 5e17 reaching origin",
			input: "" +
				"pos=<5000000000000000000,0,0>, r=5000000000000000000\n" +
				"pos=<-5000000000000000000,0,0>, r=5000000000000000000\n",
			want: "0",
		},
		{
			name:  "extreme MaxInt64 coordinate radius zero",
			input: fmt.Sprintf("pos=<%d,0,0>, r=0\n", math.MaxInt64),
			want:  "9223372036854775807",
		},
		{
			name:  "diagonal-plane near-miss stress case",
			input: diagBuilder.String(),
			want:  "0",
		},
		{
			name:  "tilted diagonal overlap",
			input: tiltedDiagBuilder.String(),
			want:  "100000001",
		},
		{
			name: "tilted diagonal true near-miss",
			input: strings.ReplaceAll(
				tiltedDiagBuilder.String(),
				"pos=<100000001,100000000,100000000>, r=200000000",
				"pos=<100000001,100000000,100000000>, r=150000000",
			),
			want: "70000000",
		},
		{
			name:  "synthetic 1000-bot AoC-scale",
			input: scaleBuilder.String(),
			want:  "70370357",
		},
	}

	for _, tc := range tests {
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

func absInt64ForTest(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func bruteForceDay23Part2(bots []day23Bot) string {
	var minX, maxX, minY, maxY, minZ, maxZ int64
	for _, b := range bots {
		if b.x < minX {
			minX = b.x
		}
		if b.x > maxX {
			maxX = b.x
		}
		if b.y < minY {
			minY = b.y
		}
		if b.y > maxY {
			maxY = b.y
		}
		if b.z < minZ {
			minZ = b.z
		}
		if b.z > maxZ {
			maxZ = b.z
		}
	}

	bestCount := -1
	var bestDist int64
	for x := minX; x <= maxX; x++ {
		for y := minY; y <= maxY; y++ {
			for z := minZ; z <= maxZ; z++ {
				cnt := 0
				for _, b := range bots {
					if absInt64ForTest(x-b.x)+absInt64ForTest(y-b.y)+absInt64ForTest(z-b.z) <= b.r {
						cnt++
					}
				}
				d := absInt64ForTest(x) + absInt64ForTest(y) + absInt64ForTest(z)
				if cnt > bestCount || (cnt == bestCount && d < bestDist) {
					bestCount = cnt
					bestDist = d
				}
			}
		}
	}
	return fmt.Sprintf("%d", bestDist)
}

func TestSolveDay23Part2MatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for trial := 0; trial < 80; trial++ {
		n := 1 + rng.Intn(14)
		bots := make([]day23Bot, n)
		var sb strings.Builder
		for i := 0; i < n; i++ {
			x := int64(rng.Intn(13) - 6)
			y := int64(rng.Intn(13) - 6)
			z := int64(rng.Intn(13) - 6)
			r := int64(rng.Intn(9))
			bots[i] = day23Bot{x: x, y: y, z: z, r: r}
			fmt.Fprintf(&sb, "pos=<%d,%d,%d>, r=%d\n", x, y, z, r)
		}

		want := bruteForceDay23Part2(bots)
		got, err := solveDay23Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("trial %d: unexpected error: %v", trial, err)
		}
		if got != want {
			t.Fatalf("trial %d: got %q, want %q\ninput:\n%s", trial, got, want, sb.String())
		}
	}
}

func TestSolveDay23Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay23Part2(ctx, day23Part2Sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestSolveDay23Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n "},
		{name: "malformed line", input: "not a nanobot"},
		{name: "negative radius", input: "pos=<0,0,0>, r=-1"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for invalid input %q, got nil", tc.input)
			}
		})
	}
}
