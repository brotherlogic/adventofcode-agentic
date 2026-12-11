package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day08DefaultWidth  = 25
	day08DefaultHeight = 6
	day08GlyphWidth    = 5
	day08GlyphHeight   = 6
)

func init() {
	registry.Register(2019, 8, 1, solveDay08Part1)
	registry.Register(2019, 8, 2, solveDay08Part2)
}

func parseDay08Layers(input string, width, height int) ([]string, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("y2019 day08: dimensions must be positive, got %dx%d", width, height)
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2019 day08: empty input")
	}

	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] < '0' || trimmed[i] > '9' {
			return nil, fmt.Errorf("y2019 day08: invalid pixel byte %q at index %d", trimmed[i], i)
		}
	}

	layerSize := width * height
	if len(trimmed)%layerSize != 0 {
		return nil, fmt.Errorf("y2019 day08: input length %d is not a multiple of layer size %d (%dx%d)", len(trimmed), layerSize, width, height)
	}

	numLayers := len(trimmed) / layerSize
	layers := make([]string, numLayers)
	for i := 0; i < numLayers; i++ {
		start := i * layerSize
		layers[i] = trimmed[start : start+layerSize]
	}

	return layers, nil
}

func solveDay08Part1WithDimensions(ctx context.Context, input string, width, height int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	layers, err := parseDay08Layers(input, width, height)
	if err != nil {
		return "", err
	}

	minZeros := width*height + 1
	bestProduct := 0

	for i, layer := range layers {
		if i&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		zeros, ones, twos := 0, 0, 0
		for j := 0; j < len(layer); j++ {
			switch layer[j] {
			case '0':
				zeros++
			case '1':
				ones++
			case '2':
				twos++
			}
		}

		if zeros < minZeros {
			minZeros = zeros
			bestProduct = ones * twos
		}
	}

	return strconv.Itoa(bestProduct), nil
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	return solveDay08Part1WithDimensions(ctx, input, day08DefaultWidth, day08DefaultHeight)
}

var day08Font5x6 = map[string]byte{
	".##..\n#..#.\n#..#.\n####.\n#..#.\n#..#.": 'A',
	"###..\n#..#.\n###..\n#..#.\n#..#.\n###..": 'B',
	".##..\n#..#.\n#....\n#....\n#..#.\n.##..": 'C',
	"####.\n#....\n###..\n#....\n#....\n####.": 'E',
	"####.\n#....\n###..\n#....\n#....\n#....": 'F',
	".##..\n#..#.\n#....\n#.##.\n#..#.\n.###.": 'G',
	"#..#.\n#..#.\n####.\n#..#.\n#..#.\n#..#.": 'H',
	".###.\n..#..\n..#..\n..#..\n..#..\n.###.": 'I',
	"###..\n.#...\n.#...\n.#...\n.#...\n###..": 'I',
	"..##.\n...#.\n...#.\n...#.\n#..#.\n.##..": 'J',
	"#..#.\n#.#..\n##...\n#.#..\n#.#..\n#..#.": 'K',
	"#....\n#....\n#....\n#....\n#....\n####.": 'L',
	".##..\n#..#.\n#..#.\n#..#.\n#..#.\n.##..": 'O',
	"###..\n#..#.\n#..#.\n###..\n#....\n#....": 'P',
	"###..\n#..#.\n#..#.\n###..\n#.#..\n#..#.": 'R',
	".###.\n#....\n#....\n.##..\n...#.\n###..": 'S',
	"#..#.\n#..#.\n#..#.\n#..#.\n#..#.\n.##..": 'U',
	"#...#\n#...#\n.#.#.\n..#..\n..#..\n..#..": 'Y',
	"####.\n...#.\n..#..\n.#...\n#....\n####.": 'Z',
}

func compositeDay08Image(ctx context.Context, input string, width, height int) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	layers, err := parseDay08Layers(input, width, height)
	if err != nil {
		return nil, err
	}

	layerSize := width * height
	pixels := make([]byte, layerSize)
	for i := range pixels {
		pixels[i] = '2'
	}

	for i, layer := range layers {
		if i&63 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		for j := 0; j < layerSize; j++ {
			px := layer[j]
			if px != '0' && px != '1' && px != '2' {
				return nil, fmt.Errorf("y2019 day08: invalid pixel %q at layer %d index %d (expected 0, 1, or 2)", px, i, j)
			}
			if pixels[j] == '2' && px != '2' {
				pixels[j] = px
			}
		}
	}

	return pixels, nil
}

func renderDay08Digits(pixels []byte, width, height int) string {
	var b strings.Builder
	b.Grow(height * (width + 1))
	for y := 0; y < height; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		start := y * width
		b.Write(pixels[start : start+width])
	}
	return b.String()
}

func cellDay08Glyph(pixels []byte, width, cell int) (string, bool) {
	var b strings.Builder
	b.Grow(day08GlyphHeight * (day08GlyphWidth + 1))
	startX := cell * day08GlyphWidth
	hasLit := false
	for y := 0; y < day08GlyphHeight; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		rowOffset := y * width
		for x := startX; x < startX+day08GlyphWidth; x++ {
			if pixels[rowOffset+x] == '1' {
				b.WriteByte('#')
				hasLit = true
			} else {
				b.WriteByte('.')
			}
		}
	}
	return b.String(), hasLit
}

func decodeDay08Pixels(pixels []byte, width, height int) (string, error) {
	if height != day08GlyphHeight || width <= 0 || width%day08GlyphWidth != 0 || len(pixels) != width*height {
		return "", fmt.Errorf("y2019 day08: image dimensions %dx%d (len %d) not divisible into %dx%d glyphs", width, height, len(pixels), day08GlyphWidth, day08GlyphHeight)
	}

	numCells := width / day08GlyphWidth
	var b strings.Builder
	b.Grow(numCells)
	for cell := 0; cell < numCells; cell++ {
		glyph, hasLit := cellDay08Glyph(pixels, width, cell)
		if !hasLit {
			continue
		}
		ch, ok := day08Font5x6[glyph]
		if !ok {
			return "", fmt.Errorf("y2019 day08: unrecognized glyph at cell %d", cell)
		}
		b.WriteByte(ch)
	}

	if b.Len() == 0 {
		return "", fmt.Errorf("y2019 day08: no glyphs rendered in image")
	}
	return b.String(), nil
}

func solveDay08Part2WithDimensions(ctx context.Context, input string, width, height int) (string, error) {
	pixels, err := compositeDay08Image(ctx, input, width, height)
	if err != nil {
		return "", err
	}
	return decodeDay08Pixels(pixels, width, height)
}

func solveDay08Part2(ctx context.Context, input string) (string, error) {
	return solveDay08Part2WithDimensions(ctx, input, day08DefaultWidth, day08DefaultHeight)
}
