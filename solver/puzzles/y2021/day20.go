package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 20, 1, solveDay20Part1)
	registry.Register(2021, 20, 2, solveDay20Part2)
}

// day20Image represents a finite bounding box of pixels surrounded by an
// infinite uniform background of value bg (0 for '.', 1 for '#').
type day20Image struct {
	width  int
	height int
	pixels []uint8
	bg     uint8
}

func parseDay20Pixel(b byte) (uint8, error) {
	switch b {
	case '.':
		return 0, nil
	case '#':
		return 1, nil
	default:
		return 0, fmt.Errorf("invalid pixel character %q", b)
	}
}

func parseDay20Input(input string) ([512]uint8, day20Image, error) {
	var algo [512]uint8

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	start := 0
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	end := len(lines)
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	lines = lines[start:end]
	if len(lines) == 0 {
		return algo, day20Image{}, fmt.Errorf("empty input")
	}

	blankIdx := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			blankIdx = i
			break
		}
	}
	if blankIdx <= 0 {
		return algo, day20Image{}, fmt.Errorf("missing blank line separating algorithm and image")
	}

	var algoBuilder strings.Builder
	for _, line := range lines[:blankIdx] {
		algoBuilder.WriteString(strings.TrimSpace(line))
	}
	algoStr := algoBuilder.String()
	if len(algoStr) != len(algo) {
		return algo, day20Image{}, fmt.Errorf("algorithm length %d, want %d", len(algoStr), len(algo))
	}
	for i := 0; i < len(algo); i++ {
		bit, err := parseDay20Pixel(algoStr[i])
		if err != nil {
			return algo, day20Image{}, fmt.Errorf("algorithm index %d: %w", i, err)
		}
		algo[i] = bit
	}

	imgStart := blankIdx + 1
	for imgStart < len(lines) && strings.TrimSpace(lines[imgStart]) == "" {
		imgStart++
	}
	if imgStart >= len(lines) {
		return algo, day20Image{}, fmt.Errorf("missing input image")
	}

	rawRows := lines[imgStart:]
	height := len(rawRows)
	width := 0
	var pixels []uint8

	for r, raw := range rawRows {
		row := strings.TrimSpace(raw)
		if row == "" {
			return algo, day20Image{}, fmt.Errorf("unexpected blank line inside image at row %d", r)
		}
		if r == 0 {
			width = len(row)
			if width == 0 {
				return algo, day20Image{}, fmt.Errorf("empty image row")
			}
			pixels = make([]uint8, 0, width*height)
		} else if len(row) != width {
			return algo, day20Image{}, fmt.Errorf("image row %d length %d, want %d", r, len(row), width)
		}

		for c := 0; c < len(row); c++ {
			bit, err := parseDay20Pixel(row[c])
			if err != nil {
				return algo, day20Image{}, fmt.Errorf("image (%d,%d): %w", r, c, err)
			}
			pixels = append(pixels, bit)
		}
	}

	return algo, day20Image{
		width:  width,
		height: height,
		pixels: pixels,
		bg:     0,
	}, nil
}

func enhanceDay20(ctx context.Context, algo [512]uint8, img day20Image, steps int) (day20Image, error) {
	cur := img
	for step := 0; step < steps; step++ {
		if err := ctx.Err(); err != nil {
			return day20Image{}, err
		}

		nextW := cur.width + 2
		nextH := cur.height + 2
		nextPixels := make([]uint8, nextW*nextH)

		for nr := 0; nr < nextH; nr++ {
			if err := ctx.Err(); err != nil {
				return day20Image{}, err
			}
			r := nr - 1
			rowOffset := nr * nextW
			for nc := 0; nc < nextW; nc++ {
				c := nc - 1
				idx := 0
				for dr := -1; dr <= 1; dr++ {
					rr := r + dr
					for dc := -1; dc <= 1; dc++ {
						cc := c + dc
						bit := cur.bg
						if rr >= 0 && rr < cur.height && cc >= 0 && cc < cur.width {
							bit = cur.pixels[rr*cur.width+cc]
						}
						idx = (idx << 1) | int(bit)
					}
				}
				nextPixels[rowOffset+nc] = algo[idx]
			}
		}

		nextBg := algo[0]
		if cur.bg != 0 {
			nextBg = algo[511]
		}

		cur = day20Image{
			width:  nextW,
			height: nextH,
			pixels: nextPixels,
			bg:     nextBg,
		}
	}
	return cur, nil
}

func solveDay20(ctx context.Context, input string, steps int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	algo, img, err := parseDay20Input(input)
	if err != nil {
		return "", err
	}

	result, err := enhanceDay20(ctx, algo, img, steps)
	if err != nil {
		return "", err
	}
	if result.bg != 0 {
		return "", fmt.Errorf("infinite lit pixels after %d enhancement steps", steps)
	}

	lit := 0
	for _, p := range result.pixels {
		if p == 1 {
			lit++
		}
	}
	return strconv.Itoa(lit), nil
}

func solveDay20Part1(ctx context.Context, input string) (string, error) {
	return solveDay20(ctx, input, 2)
}

func solveDay20Part2(ctx context.Context, input string) (string, error) {
	return solveDay20(ctx, input, 50)
}
