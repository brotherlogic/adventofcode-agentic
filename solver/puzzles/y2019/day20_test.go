package y2019

import (
	"context"
	"strings"
	"testing"
)

const day20Sample1 = "" +
	"         A           \n" +
	"         A           \n" +
	"  #######.#########  \n" +
	"  #######.........#  \n" +
	"  #######.#######.#  \n" +
	"  #######.#######.#  \n" +
	"  #######.#######.#  \n" +
	"  #####  B    ###.#  \n" +
	"BC...##  C    ###.#  \n" +
	"  ##.##       ###.#  \n" +
	"  ##...DE  F  ###.#  \n" +
	"  #####    G  ###.#  \n" +
	"  #########.#####.#  \n" +
	"DE..#######...###.#  \n" +
	"  #.#########.###.#  \n" +
	"FG..#########.....#  \n" +
	"  ###########.#####  \n" +
	"             Z       \n" +
	"             Z       \n"

const day20Sample2 = "" +
	"                   A               \n" +
	"                   A               \n" +
	"  #################.#############  \n" +
	"  #.#...#...................#.#.#  \n" +
	"  #.#.#.###.###.###.#########.#.#  \n" +
	"  #.#.#.......#...#.....#.#.#...#  \n" +
	"  #.#########.###.#####.#.#.###.#  \n" +
	"  #.............#.#.....#.......#  \n" +
	"  ###.###########.###.#####.#.#.#  \n" +
	"  #.....#        A   C    #.#.#.#  \n" +
	"  #######        S   P    #####.#  \n" +
	"  #.#...#                 #......VT\n" +
	"  #.#.#.#                 #.#####  \n" +
	"  #...#.#               YN....#.#  \n" +
	"  #.###.#                 #####.#  \n" +
	"DI....#.#                 #.....#  \n" +
	"  #####.#                 #.###.#  \n" +
	"ZZ......#               QG....#..AS\n" +
	"  ###.###                 #######  \n" +
	"JO..#.#.#                 #.....#  \n" +
	"  #.#.#.#                 ###.#.#  \n" +
	"  #...#..DI             BU....#..LF\n" +
	"  #####.#                 #.#####  \n" +
	"YN......#               VT..#....QG\n" +
	"  #.###.#                 #.###.#  \n" +
	"  #.#...#                 #.....#  \n" +
	"  ###.###    J L     J    #.#.###  \n" +
	"  #.....#    O F     P    #.#...#  \n" +
	"  #.###.#####.#.#####.#####.###.#  \n" +
	"  #...#.#.#...#.....#.....#.#...#  \n" +
	"  #.#####.###.###.#.#.#########.#  \n" +
	"  #...#.#.....#...#.#.#.#.....#.#  \n" +
	"  #.###.#####.###.###.#.#.#######  \n" +
	"  #.#.........#...#.............#  \n" +
	"  #########.###.###.#############  \n" +
	"           B   J   C               \n" +
	"           U   P   P               \n"

const day20Part2Sample = "" +
	"             Z L X W       C                 \n" +
	"             Z P Q B       K                 \n" +
	"  ###########.#.#.#.#######.###############  \n" +
	"  #...#.......#.#.......#.#.......#.#.#...#  \n" +
	"  ###.#.#.#.#.#.#.#.###.#.#.#######.#.#.###  \n" +
	"  #.#...#.#.#...#.#.#...#...#...#.#.......#  \n" +
	"  #.###.#######.###.###.#.###.###.#.#######  \n" +
	"  #...#.......#.#...#...#.............#...#  \n" +
	"  #.#########.#######.#.#######.#######.###  \n" +
	"  #...#.#    F       R I       Z    #.#.#.#  \n" +
	"  #.###.#    D       E C       H    #.#.#.#  \n" +
	"  #.#...#                           #...#.#  \n" +
	"  #.###.#                           #.###.#  \n" +
	"  #.#....OA                       WB..#.#..ZH\n" +
	"  #.###.#                           #.#.#.#  \n" +
	"CJ......#                           #.....#  \n" +
	"  #######                           #######  \n" +
	"  #.#....CK                         #......IC\n" +
	"  #.###.#                           #.###.#  \n" +
	"  #.....#                           #...#.#  \n" +
	"  ###.###                           #.#.#.#  \n" +
	"XF....#.#                         RF..#.#.#  \n" +
	"  #####.#                           #######  \n" +
	"  #......CJ                       NM..#...#  \n" +
	"  ###.#.#                           #.###.#  \n" +
	"RE....#.#                           #......RF\n" +
	"  ###.###        X   X       L      #.#.#.#  \n" +
	"  #.....#        F   Q       P      #.#.#.#  \n" +
	"  ###.###########.###.#######.#########.###  \n" +
	"  #.....#...#.....#.......#...#.....#.#...#  \n" +
	"  #####.#.###.#######.#######.###.###.#.#.#  \n" +
	"  #.......#.......#.#.#.#.#...#...#...#.#.#  \n" +
	"  #####.###.#####.#.#.#.#.###.###.#.###.###  \n" +
	"  #.......#.....#.#...#...............#...#  \n" +
	"  #############.#.#.###.###################  \n" +
	"               A O F   N                     \n" +
	"               A A D   M                     \n"

func TestDay20Part1Sample1(t *testing.T) {
	got, err := solveDay20Part1(context.Background(), day20Sample1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "23" {
		t.Fatalf("got %q, want %q", got, "23")
	}
}

func TestDay20Part1Sample2(t *testing.T) {
	got, err := solveDay20Part1(context.Background(), day20Sample2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "58" {
		t.Fatalf("got %q, want %q", got, "58")
	}
}

func TestDay20Part1DirectPath(t *testing.T) {
	input := strings.Join([]string{
		"  #####  ",
		"AA....ZZ ",
		"  #####  ",
	}, "\n")
	got, err := solveDay20Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestDay20Part1CRLFAndBlankLines(t *testing.T) {
	crlf := "\r\n\r\n" + strings.ReplaceAll(day20Sample1, "\n", "\r\n") + "\r\n"
	got, err := solveDay20Part1(context.Background(), crlf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "23" {
		t.Fatalf("got %q, want %q", got, "23")
	}
}

func TestDay20Part1RaggedLines(t *testing.T) {
	lines := strings.Split(strings.TrimSuffix(day20Sample1, "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	ragged := strings.Join(lines, "\n")

	got, err := solveDay20Part1(context.Background(), ragged)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "23" {
		t.Fatalf("got %q, want %q", got, "23")
	}
}

func TestDay20Part1Errors(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		if _, err := solveDay20Part1(context.Background(), "   \n\n"); err == nil {
			t.Fatal("expected error for empty input")
		}
	})

	t.Run("missing AA", func(t *testing.T) {
		input := strings.Join([]string{
			"  ###  ",
			"  ..ZZ ",
			"  ###  ",
		}, "\n")
		if _, err := solveDay20Part1(context.Background(), input); err == nil {
			t.Fatal("expected error when AA is missing")
		}
	})

	t.Run("missing ZZ", func(t *testing.T) {
		input := strings.Join([]string{
			"  ###  ",
			"AA..   ",
			"  ###  ",
		}, "\n")
		if _, err := solveDay20Part1(context.Background(), input); err == nil {
			t.Fatal("expected error when ZZ is missing")
		}
	})

	t.Run("unpaired portal", func(t *testing.T) {
		input := strings.Join([]string{
			"  #####  ",
			"AA.BC#ZZ ",
			"  #####  ",
		}, "\n")
		if _, err := solveDay20Part1(context.Background(), input); err == nil {
			t.Fatal("expected error for unpaired portal")
		}
	})

	t.Run("unreachable ZZ", func(t *testing.T) {
		input := strings.Join([]string{
			"  #####  ",
			"AA.#..ZZ ",
			"  #####  ",
		}, "\n")
		if _, err := solveDay20Part1(context.Background(), input); err == nil {
			t.Fatal("expected error when ZZ is unreachable")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := solveDay20Part1(ctx, day20Sample1); err == nil {
			t.Fatal("expected error for cancelled context")
		}
	})
}

func TestDay20Part2Sample1(t *testing.T) {
	got, err := solveDay20Part2(context.Background(), day20Sample1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "26" {
		t.Fatalf("got %q, want %q", got, "26")
	}
}

func TestDay20Part2Sample2Unreachable(t *testing.T) {
	if _, err := solveDay20Part2(context.Background(), day20Sample2); err == nil {
		t.Fatal("expected error when ZZ is unreachable in recursive maze")
	}
}

func TestDay20Part2Sample3(t *testing.T) {
	got, err := solveDay20Part2(context.Background(), day20Part2Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "396" {
		t.Fatalf("got %q, want %q", got, "396")
	}
}

func TestDay20Part2DirectPath(t *testing.T) {
	input := strings.Join([]string{
		"  #####  ",
		"AA....ZZ ",
		"  #####  ",
	}, "\n")
	got, err := solveDay20Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestDay20Part2CRLFAndRaggedLines(t *testing.T) {
	lines := strings.Split(strings.TrimSuffix(day20Part2Sample, "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	raggedCRLF := "\r\n\r\n" + strings.Join(lines, "\r\n") + "\r\n\r\n"

	got, err := solveDay20Part2(context.Background(), raggedCRLF)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "396" {
		t.Fatalf("got %q, want %q", got, "396")
	}
}

func TestDay20Part2Errors(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		if _, err := solveDay20Part2(context.Background(), "   \n\n"); err == nil {
			t.Fatal("expected error for empty input")
		}
	})

	t.Run("missing AA", func(t *testing.T) {
		input := strings.Join([]string{
			"  ###  ",
			"  ..ZZ ",
			"  ###  ",
		}, "\n")
		if _, err := solveDay20Part2(context.Background(), input); err == nil {
			t.Fatal("expected error when AA is missing")
		}
	})

	t.Run("missing ZZ", func(t *testing.T) {
		input := strings.Join([]string{
			"  ###  ",
			"AA..   ",
			"  ###  ",
		}, "\n")
		if _, err := solveDay20Part2(context.Background(), input); err == nil {
			t.Fatal("expected error when ZZ is missing")
		}
	})

	t.Run("unpaired portal", func(t *testing.T) {
		input := strings.Join([]string{
			"  #####  ",
			"AA.BC#ZZ ",
			"  #####  ",
		}, "\n")
		if _, err := solveDay20Part2(context.Background(), input); err == nil {
			t.Fatal("expected error for unpaired portal")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := solveDay20Part2(ctx, day20Part2Sample); err == nil {
			t.Fatal("expected error for cancelled context")
		}
	})
}
