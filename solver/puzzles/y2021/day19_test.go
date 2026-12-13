package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day19SampleInput = `--- scanner 0 ---
404,-588,-901
528,-643,409
-838,591,734
390,-675,-793
-537,-823,-458
-485,-357,347
-345,-311,381
-661,-816,-575
-876,649,763
-618,-824,-621
553,345,-567
474,580,667
-447,-329,318
-584,868,-557
544,-627,-890
564,392,-477
455,729,728
-892,524,684
-689,845,-530
423,-701,434
7,-33,-71
630,319,-379
443,580,662
-789,900,-551
459,-707,401

--- scanner 1 ---
686,422,578
605,423,415
515,917,-361
-336,658,858
95,138,22
-476,619,847
-340,-569,-846
567,-361,727
-460,603,-452
669,-402,600
729,430,532
-500,-761,534
-322,571,750
-466,-666,-811
-429,-592,574
-355,545,-477
703,-491,-529
-328,-685,520
413,935,-424
-391,539,-444
586,-435,557
-364,-763,-893
807,-499,-711
755,-354,-619
553,889,-390

--- scanner 2 ---
649,640,665
682,-795,504
-784,533,-524
-644,584,-595
-588,-843,648
-30,6,44
-674,560,763
500,723,-460
609,671,-379
-555,-800,653
-675,-892,-343
697,-426,-610
578,704,681
493,664,-388
-671,-858,530
-667,343,800
571,-461,-707
-138,-166,112
-889,563,-600
646,-828,498
640,759,510
-630,509,768
-681,-892,-333
673,-379,-804
-742,-814,-386
577,-820,562

--- scanner 3 ---
-589,542,597
605,-692,669
-500,565,-823
-660,373,557
-458,-679,-417
-488,449,543
-626,468,-788
338,-750,-386
528,-832,-391
562,-778,733
-938,-730,414
543,643,-506
-524,371,-870
407,773,750
-104,29,83
378,-903,-323
-778,-728,485
426,699,580
-438,-605,-362
-469,-447,-387
509,732,623
647,635,-688
-868,-804,481
614,-800,639
595,780,-596

--- scanner 4 ---
727,592,562
-293,-554,779
441,611,-461
-714,465,-776
-743,427,-804
-660,-479,-426
832,-632,460
927,-485,-438
408,393,-506
466,436,-512
110,16,151
-258,-428,682
-393,719,612
-211,-452,876
808,-476,-593
-575,615,604
-485,667,467
-680,325,-822
-627,-443,-432
872,-547,-609
833,512,582
807,604,487
839,-516,451
891,-625,532
-652,-548,-490
30,-46,-14
`

func TestDay19Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 19, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 19, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Rotations(t *testing.T) {
	if len(day19Rotations) != 24 {
		t.Fatalf("got %d rotations, want 24", len(day19Rotations))
	}

	probe := day19Point{x: 1, y: 2, z: 3}
	seenImages := make(map[day19Point]struct{}, 24)
	hasIdentity := false

	for i, r := range day19Rotations {
		if r.det() != 1 {
			t.Fatalf("rotation %d has det %d, want 1", i, r.det())
		}
		img := r.apply(probe)
		if _, dup := seenImages[img]; dup {
			t.Fatalf("duplicate rotation image %v at index %d", img, i)
		}
		seenImages[img] = struct{}{}
		if img == probe {
			hasIdentity = true
		}
	}
	if !hasIdentity {
		t.Fatalf("expected identity rotation in day19Rotations")
	}

	// Verify closure under composition using images of the asymmetric probe.
	for i, r1 := range day19Rotations {
		for j, r2 := range day19Rotations {
			composed := r1.apply(r2.apply(probe))
			if _, ok := seenImages[composed]; !ok {
				t.Fatalf("composition (%d, %d) produced %v outside rotation group", i, j, composed)
			}
		}
	}

	// Verify the 5 orientation variants of the same beacon arrangement from the spec.
	variants := [][]day19Point{
		{
			{x: -1, y: -1, z: 1},
			{x: -2, y: -2, z: 2},
			{x: -3, y: -3, z: 3},
			{x: -2, y: -3, z: 1},
			{x: 5, y: 6, z: -4},
			{x: 8, y: 0, z: 7},
		},
		{
			{x: 1, y: -1, z: 1},
			{x: 2, y: -2, z: 2},
			{x: 3, y: -3, z: 3},
			{x: 2, y: -1, z: 3},
			{x: -5, y: 4, z: -6},
			{x: -8, y: -7, z: 0},
		},
		{
			{x: -1, y: -1, z: -1},
			{x: -2, y: -2, z: -2},
			{x: -3, y: -3, z: -3},
			{x: -1, y: -3, z: -2},
			{x: 4, y: 6, z: 5},
			{x: -7, y: 0, z: 8},
		},
		{
			{x: 1, y: 1, z: -1},
			{x: 2, y: 2, z: -2},
			{x: 3, y: 3, z: -3},
			{x: 1, y: 3, z: -2},
			{x: -4, y: -6, z: 5},
			{x: 7, y: 0, z: 8},
		},
		{
			{x: 1, y: 1, z: 1},
			{x: 2, y: 2, z: 2},
			{x: 3, y: 3, z: 3},
			{x: 3, y: 1, z: 2},
			{x: -6, y: -4, z: -5},
			{x: 0, y: 7, z: -8},
		},
	}

	base := variants[0]
	for vi, v := range variants {
		matched := false
		for _, r := range day19Rotations {
			allMatch := true
			for k := range base {
				if r.apply(v[k]) != base[k] {
					allMatch = false
					break
				}
			}
			if allMatch {
				matched = true
				break
			}
		}
		if !matched {
			t.Fatalf("variant %d did not match base under any proper rotation", vi)
		}
	}
}

func TestParseDay19Scanners(t *testing.T) {
	t.Run("valid_crlf_and_dedup", func(t *testing.T) {
		raw := "\r\n--- scanner 0 ---\r\n1,2,3\r\n1,2,3\r\n-4,5,6\r\n\r\n--- scanner 2 ---\r\n7,8,9\r\n"
		scanners, err := parseDay19Scanners(context.Background(), raw)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if len(scanners) != 2 {
			t.Fatalf("got %d scanners, want 2", len(scanners))
		}
		if scanners[0].id != 0 || len(scanners[0].beacons) != 2 {
			t.Fatalf("scanner 0 got id=%d len=%d, want id=0 len=2", scanners[0].id, len(scanners[0].beacons))
		}
		if scanners[1].id != 2 || len(scanners[1].beacons) != 1 {
			t.Fatalf("scanner 1 got id=%d len=%d, want id=2 len=1", scanners[1].id, len(scanners[1].beacons))
		}
	})

	t.Run("invalid", func(t *testing.T) {
		invalidCases := []struct {
			name  string
			input string
		}{
			{name: "empty", input: "   \n\t\n"},
			{name: "points_before_header", input: "1,2,3\n--- scanner 0 ---\n4,5,6\n"},
			{name: "malformed_header", input: "--- scanner x ---\n1,2,3\n"},
			{name: "duplicate_scanner_id", input: "--- scanner 0 ---\n1,2,3\n--- scanner 0 ---\n4,5,6\n"},
			{name: "two_dimensional", input: "--- scanner 0 ---\n1,2\n"},
			{name: "non_integer_coord", input: "--- scanner 0 ---\n1,two,3\n"},
		}
		for _, tc := range invalidCases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := parseDay19Scanners(context.Background(), tc.input); err == nil {
					t.Fatalf("expected error for %s, got nil", tc.name)
				}
			})
		}
	})
}

func TestDay19SampleLayout(t *testing.T) {
	scanners, err := parseDay19Scanners(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	positions, beacons, err := alignDay19Scanners(context.Background(), scanners, 12)
	if err != nil {
		t.Fatalf("align error: %v", err)
	}

	if len(beacons) != 79 {
		t.Fatalf("got %d beacons, want 79", len(beacons))
	}

	wantPositions := map[int]day19Point{
		0: {x: 0, y: 0, z: 0},
		1: {x: 68, y: -1246, z: -43},
		2: {x: 1105, y: -1205, z: 1229},
		3: {x: -92, y: -2380, z: -20},
		4: {x: -20, y: -1133, z: 1061},
	}
	for id, want := range wantPositions {
		got, ok := positions[id]
		if !ok {
			t.Fatalf("missing scanner %d position", id)
		}
		if got != want {
			t.Fatalf("scanner %d position = %v, want %v", id, got, want)
		}
	}
}

func TestSolveDay19Part1Sample(t *testing.T) {
	got, err := solveDay19Part1(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "79" {
		t.Fatalf("got %q, want %q", got, "79")
	}
}

func TestSolveDay19Part1EdgeCases(t *testing.T) {
	t.Run("single_scanner_unique_beacons", func(t *testing.T) {
		input := "--- scanner 0 ---\n1,2,3\n4,5,6\n1,2,3\n"
		got, err := solveDay19Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2" {
			t.Fatalf("got %q, want %q", got, "2")
		}
	})

	t.Run("scanners_out_of_order", func(t *testing.T) {
		blocks := strings.Split(strings.TrimSpace(day19SampleInput), "\n\n")
		if len(blocks) != 5 {
			t.Fatalf("expected 5 scanner blocks, got %d", len(blocks))
		}
		reordered := strings.Join([]string{blocks[3], blocks[1], blocks[4], blocks[0], blocks[2]}, "\n\n")
		got, err := solveDay19Part1(context.Background(), reordered)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "79" {
			t.Fatalf("got %q, want %q", got, "79")
		}
	})

	t.Run("unalignable_scanners", func(t *testing.T) {
		input := "--- scanner 0 ---\n0,0,0\n1,0,0\n\n--- scanner 1 ---\n100,200,300\n"
		if _, err := solveDay19Part1(context.Background(), input); err == nil {
			t.Fatalf("expected error for unalignable scanners, got nil")
		}
	})
}

func TestSolveDay19Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay19Part1(ctx, day19SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay19Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 19, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 19, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19ManhattanDist(t *testing.T) {
	tests := []struct {
		name string
		a, b day19Point
		want int64
	}{
		{
			name: "sample_scanners_2_and_3",
			a:    day19Point{x: 1105, y: -1205, z: 1229},
			b:    day19Point{x: -92, y: -2380, z: -20},
			want: 3621,
		},
		{
			name: "identical_points",
			a:    day19Point{x: 42, y: -17, z: 99},
			b:    day19Point{x: 42, y: -17, z: 99},
			want: 0,
		},
		{
			name: "mixed_signs",
			a:    day19Point{x: -10, y: 20, z: -30},
			b:    day19Point{x: 15, y: -25, z: 35},
			want: 135,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.a.manhattanDist(tc.b); got != tc.want {
				t.Fatalf("%v.manhattanDist(%v) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
			if got := tc.b.manhattanDist(tc.a); got != tc.want {
				t.Fatalf("%v.manhattanDist(%v) = %d, want %d (symmetry)", tc.b, tc.a, got, tc.want)
			}
		})
	}
}

func TestSolveDay19Part2Sample(t *testing.T) {
	got, err := solveDay19Part2(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3621" {
		t.Fatalf("got %q, want %q", got, "3621")
	}
}

func TestSolveDay19Part2EdgeCases(t *testing.T) {
	t.Run("single_scanner", func(t *testing.T) {
		input := "--- scanner 0 ---\n1,2,3\n4,5,6\n"
		got, err := solveDay19Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("scanners_out_of_order", func(t *testing.T) {
		blocks := strings.Split(strings.TrimSpace(day19SampleInput), "\n\n")
		if len(blocks) != 5 {
			t.Fatalf("expected 5 scanner blocks, got %d", len(blocks))
		}
		reordered := strings.Join([]string{blocks[3], blocks[1], blocks[4], blocks[0], blocks[2]}, "\n\n")
		got, err := solveDay19Part2(context.Background(), reordered)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3621" {
			t.Fatalf("got %q, want %q", got, "3621")
		}
	})

	t.Run("unalignable_scanners", func(t *testing.T) {
		input := "--- scanner 0 ---\n0,0,0\n1,0,0\n\n--- scanner 1 ---\n100,200,300\n"
		if _, err := solveDay19Part2(context.Background(), input); err == nil {
			t.Fatalf("expected error for unalignable scanners, got nil")
		}
	})

	t.Run("empty_input", func(t *testing.T) {
		if _, err := solveDay19Part2(context.Background(), "   \n\t\n"); err == nil {
			t.Fatalf("expected error for empty input, got nil")
		}
	})
}

func TestSolveDay19Part2CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay19Part2(ctx, day19SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
