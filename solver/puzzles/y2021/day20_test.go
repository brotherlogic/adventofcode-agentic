package y2021

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day20SampleAlgoWrapped = `..#.#..#####.#.#.#.###.##.....###.##.#..###.####..#####..#....#..#..##..##
#..######.###...####..#..#####..##..#.#####...##.#.#..#.##..#.#......#.###
.######.###.####...#.##.##..#..#..#####.....#.#....###..#.##......#.....#.
.#..#..##..#...##.######.####.####.#.#...#.......#..#.#.#...####.##.#.....
.#..#...##.#.##..#...##.#.##..###.#......#.#.......#.#.#.####.###.##...#..
...####.#..#..#.##.#....##..#.####....##...##..#...#......#.#.......#.....
..##..####..#...#.#.#...##..#.#..###..#####........#..####......#..#`

const day20SampleImage = `#..#.
#....
##..#
..#..
..###`

const day20SampleInput = day20SampleAlgoWrapped + "\n\n" + day20SampleImage + "\n"

func day20CountLit(img day20Image) int {
	count := 0
	for _, p := range img.pixels {
		if p == 1 {
			count++
		}
	}
	return count
}

func TestSolveDay20Part1Sample(t *testing.T) {
	got, err := solveDay20Part1(context.Background(), day20SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "35" {
		t.Fatalf("got %q, want %q", got, "35")
	}

	algo, img, err := parseDay20Input(day20SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	after1, err := enhanceDay20(context.Background(), algo, img, 1)
	if err != nil {
		t.Fatalf("unexpected step 1 error: %v", err)
	}
	if after1.bg != 0 {
		t.Fatalf("got bg=%d after 1 step, want 0", after1.bg)
	}
	if got1 := day20CountLit(after1); got1 != 24 {
		t.Fatalf("after 1 step got %d lit pixels, want 24", got1)
	}

	after2, err := enhanceDay20(context.Background(), algo, after1, 1)
	if err != nil {
		t.Fatalf("unexpected step 2 error: %v", err)
	}
	if after2.bg != 0 {
		t.Fatalf("got bg=%d after 2 steps, want 0", after2.bg)
	}
	if got2 := day20CountLit(after2); got2 != 35 {
		t.Fatalf("after 2 steps got %d lit pixels, want 35", got2)
	}
}

func TestSolveDay20Part1SingleLineAlgoAndCRLF(t *testing.T) {
	singleLineAlgo := strings.ReplaceAll(day20SampleAlgoWrapped, "\n", "")
	input := "\r\n" + singleLineAlgo + "\r\n\r\n" + strings.ReplaceAll(day20SampleImage, "\n", "\r\n") + "\r\n\r\n"

	got, err := solveDay20Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "35" {
		t.Fatalf("got %q, want %q", got, "35")
	}
}

func TestSolveDay20Part1FlashingBackgroundAndBitOrder(t *testing.T) {
	// algo[0] = '#' flips dark infinite background to light on step 1;
	// algo[511] = '.' flips it back to dark on step 2.
	// algo[510] = '#' (binary 111111110) lights only the pixel whose bottom-right
	// neighbor is dark, verifying row-major MSB-to-LSB 3x3 bit order.
	buf := []byte(strings.Repeat(".", 512))
	buf[0] = '#'
	buf[510] = '#'

	input := string(buf) + "\n\n#\n"
	got, err := solveDay20Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestSolveDay20Part1InfiniteLitError(t *testing.T) {
	buf := []byte(strings.Repeat(".", 512))
	buf[0] = '#'
	buf[511] = '#'

	input := string(buf) + "\n\n#\n"
	if _, err := solveDay20Part1(context.Background(), input); err == nil {
		t.Fatal("expected error when infinite background remains lit after enhancement")
	}
}

func TestSolveDay20Part1InvalidInputs(t *testing.T) {
	validAlgo := strings.Repeat(".", 512)
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\n  \n"},
		{name: "missing blank separator", input: validAlgo + "\n#..\n"},
		{name: "missing image section", input: validAlgo + "\n\n"},
		{name: "algo too short", input: strings.Repeat(".", 511) + "\n\n#\n"},
		{name: "algo too long", input: strings.Repeat(".", 513) + "\n\n#\n"},
		{name: "invalid algo char", input: "x" + strings.Repeat(".", 511) + "\n\n#\n"},
		{name: "invalid image char", input: validAlgo + "\n\n#x#\n"},
		{name: "ragged image rows", input: validAlgo + "\n\n#..\n#.\n"},
		{name: "blank line inside image", input: validAlgo + "\n\n#..\n\n..#\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay20Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input", tc.name)
			}
		})
	}
}

func TestSolveDay20Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay20Part1(ctx, day20SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay20RegistryRegistration(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatal("expected (2021, 20, 1) to be registered")
	}

	got, err := fn(context.Background(), day20SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "35" {
		t.Fatalf("got %q, want %q", got, "35")
	}
}

func TestSolveDay20Part2Sample(t *testing.T) {
	got, err := solveDay20Part2(context.Background(), day20SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3351" {
		t.Fatalf("got %q, want %q", got, "3351")
	}
}

func TestSolveDay20Part2SingleLineAlgoAndCRLF(t *testing.T) {
	singleLineAlgo := strings.ReplaceAll(day20SampleAlgoWrapped, "\n", "")
	input := "\r\n" + singleLineAlgo + "\r\n\r\n" + strings.ReplaceAll(day20SampleImage, "\n", "\r\n") + "\r\n\r\n"

	got, err := solveDay20Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3351" {
		t.Fatalf("got %q, want %q", got, "3351")
	}
}

func TestSolveDay20Part2FlashingBackground(t *testing.T) {
	buf := []byte(strings.Repeat(".", 512))
	buf[0] = '#'

	input := string(buf) + "\n\n#\n"
	got, err := solveDay20Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestSolveDay20Part2InfiniteLitError(t *testing.T) {
	buf := []byte(strings.Repeat(".", 512))
	buf[0] = '#'
	buf[511] = '#'

	input := string(buf) + "\n\n#\n"
	if _, err := solveDay20Part2(context.Background(), input); err == nil {
		t.Fatal("expected error when infinite background remains lit after enhancement")
	}
}

func TestSolveDay20Part2InvalidInputs(t *testing.T) {
	validAlgo := strings.Repeat(".", 512)
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\n  \n"},
		{name: "missing blank separator", input: validAlgo + "\n#..\n"},
		{name: "missing image section", input: validAlgo + "\n\n"},
		{name: "algo too short", input: strings.Repeat(".", 511) + "\n\n#\n"},
		{name: "algo too long", input: strings.Repeat(".", 513) + "\n\n#\n"},
		{name: "invalid algo char", input: "x" + strings.Repeat(".", 511) + "\n\n#\n"},
		{name: "invalid image char", input: validAlgo + "\n\n#x#\n"},
		{name: "ragged image rows", input: validAlgo + "\n\n#..\n#.\n"},
		{name: "blank line inside image", input: validAlgo + "\n\n#..\n\n..#\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay20Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input", tc.name)
			}
		})
	}
}

func TestSolveDay20Part2CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay20Part2(ctx, day20SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay20Part2RegistryRegistration(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatal("expected (2021, 20, 2) to be registered")
	}

	got, err := fn(context.Background(), day20SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3351" {
		t.Fatalf("got %q, want %q", got, "3351")
	}
}
