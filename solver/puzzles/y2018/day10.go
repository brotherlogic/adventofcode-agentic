package y2018

import (
	"context"
	"fmt"
	"math/bits"
	"regexp"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day10MaxPos      = int64(1_000_000_000_000)
	day10MaxVel      = int64(1_000_000_000)
	day10MaxTime     = int64(1_000_000_000)
	day10MaxWidth    = int64(10_000)
	day10MaxHeight   = int64(100)
	day10PlateauCap  = int64(100)
)

var day10LineRe = regexp.MustCompile(`^position=<\s*(-?\d+),\s*(-?\d+)>\s+velocity=<\s*(-?\d+),\s*(-?\d+)>$`)

func init() {
	registry.Register(2018, 10, 1, solveDay10Part1)
	registry.Register(2018, 10, 2, solveDay10Part2)
}

type day10Point struct {
	x, y   int64
	vx, vy int64
}

var day10Font6x10 = map[string]byte{
	"..##..\n.#..#.\n#....#\n#....#\n#....#\n######\n#....#\n#....#\n#....#\n#....#": 'A',
	"#####.\n#....#\n#....#\n#....#\n#####.\n#....#\n#....#\n#....#\n#....#\n#####.": 'B',
	".####.\n#....#\n#.....\n#.....\n#.....\n#.....\n#.....\n#.....\n#....#\n.####.": 'C',
	"######\n#.....\n#.....\n#.....\n#####.\n#.....\n#.....\n#.....\n#.....\n######": 'E',
	"######\n#.....\n#.....\n#.....\n#####.\n#.....\n#.....\n#.....\n#.....\n#.....": 'F',
	".####.\n#....#\n#.....\n#.....\n#.....\n#..###\n#....#\n#....#\n#...##\n.###.#": 'G',
	"#....#\n#....#\n#....#\n#....#\n######\n#....#\n#....#\n#....#\n#....#\n#....#": 'H',
	"...###\n....#.\n....#.\n....#.\n....#.\n....#.\n....#.\n#...#.\n#...#.\n.###..": 'J',
	"#....#\n#...#.\n#..#..\n#.#...\n##....\n##....\n#.#...\n#..#..\n#...#.\n#....#": 'K',
	"#.....\n#.....\n#.....\n#.....\n#.....\n#.....\n#.....\n#.....\n#.....\n######": 'L',
	"#....#\n##...#\n##...#\n#.#..#\n#.#..#\n#..#.#\n#..#.#\n#...##\n#...##\n#....#": 'N',
	"#####.\n#....#\n#....#\n#....#\n#####.\n#.....\n#.....\n#.....\n#.....\n#.....": 'P',
	"#####.\n#....#\n#....#\n#....#\n#####.\n#..#..\n#...#.\n#...#.\n#....#\n#....#": 'R',
	"#....#\n#....#\n.#..#.\n.#..#.\n..##..\n..##..\n.#..#.\n.#..#.\n#....#\n#....#": 'X',
	"######\n.....#\n.....#\n....#.\n...#..\n..#...\n.#....\n#.....\n#.....\n######": 'Z',
}

var day10FontSample8 = map[string]byte{
	"#...#\n#...#\n#...#\n#####\n#...#\n#...#\n#...#\n#...#": 'H',
	"###\n.#.\n.#.\n.#.\n.#.\n.#.\n.#.\n###":                   'I',
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func parseDay10Input(input string) ([]day10Point, error) {
	lines := strings.Split(input, "\n")
	points := make([]day10Point, 0, len(lines))

	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		m := day10LineRe.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("y2018 day10: line %d malformed: %q", i+1, line)
		}

		vals := make([]int64, 4)
		for j := 0; j < 4; j++ {
			v, err := strconv.ParseInt(m[j+1], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2018 day10: line %d invalid integer %q: %w", i+1, m[j+1], err)
			}
			vals[j] = v
		}

		if absInt64(vals[0]) > day10MaxPos || absInt64(vals[1]) > day10MaxPos {
			return nil, fmt.Errorf("y2018 day10: line %d position out of bounds", i+1)
		}
		if absInt64(vals[2]) > day10MaxVel || absInt64(vals[3]) > day10MaxVel {
			return nil, fmt.Errorf("y2018 day10: line %d velocity out of bounds", i+1)
		}

		points = append(points, day10Point{
			x:  vals[0],
			y:  vals[1],
			vx: vals[2],
			vy: vals[3],
		})
	}

	if len(points) == 0 {
		return nil, fmt.Errorf("y2018 day10: empty input")
	}
	return points, nil
}

func day10Bounds(points []day10Point, t int64) (minX, maxX, minY, maxY int64) {
	minX = points[0].x + t*points[0].vx
	maxX = minX
	minY = points[0].y + t*points[0].vy
	maxY = minY

	for _, p := range points[1:] {
		px := p.x + t*p.vx
		py := p.y + t*p.vy
		if px < minX {
			minX = px
		} else if px > maxX {
			maxX = px
		}
		if py < minY {
			minY = py
		} else if py > maxY {
			maxY = py
		}
	}
	return minX, maxX, minY, maxY
}

func day10HalfPerimeter(points []day10Point, t int64) uint64 {
	minX, maxX, minY, maxY := day10Bounds(points, t)
	return uint64(maxX-minX) + uint64(maxY-minY)
}

func day10BoxArea(points []day10Point, t int64) (hi, lo uint64) {
	minX, maxX, minY, maxY := day10Bounds(points, t)
	w := uint64(maxX-minX) + 1
	h := uint64(maxY-minY) + 1
	return bits.Mul64(w, h)
}

func findDay10AlignmentTime(ctx context.Context, points []day10Point) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(points) <= 1 {
		return 0, nil
	}

	var t0 int64
	if day10HalfPerimeter(points, 1) >= day10HalfPerimeter(points, 0) {
		t0 = 0
	} else {
		lo, hi := int64(0), int64(1)
		for day10HalfPerimeter(points, hi+1) < day10HalfPerimeter(points, hi) {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
			if hi >= day10MaxTime {
				return 0, fmt.Errorf("y2018 day10: alignment time exceeds limit %d", day10MaxTime)
			}
			lo = hi
			hi *= 2
			if hi > day10MaxTime {
				hi = day10MaxTime
			}
		}

		for lo < hi {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
			mid := lo + (hi-lo)/2
			if day10HalfPerimeter(points, mid+1) >= day10HalfPerimeter(points, mid) {
				hi = mid
			} else {
				lo = mid + 1
			}
		}
		t0 = lo
	}

	// Refine locally around t0 and across any plateau of equal half-perimeter
	// to pick the exact second with minimum bounding-box area.
	start := max(int64(0), t0-2)
	end := min(day10MaxTime, t0+2)
	minPerim := day10HalfPerimeter(points, t0)

	bestT := start
	bestHi, bestLo := day10BoxArea(points, start)
	updateBest := func(t int64) {
		hi, lo := day10BoxArea(points, t)
		if hi < bestHi || (hi == bestHi && lo < bestLo) {
			bestHi, bestLo = hi, lo
			bestT = t
		}
	}

	for t := start + 1; t <= end; t++ {
		updateBest(t)
	}

	plateauEnd := min(day10MaxTime, t0+day10PlateauCap)
	for t := end + 1; t <= plateauEnd; t++ {
		if day10HalfPerimeter(points, t) != minPerim {
			break
		}
		updateBest(t)
	}

	return bestT, nil
}

func decodeDay10Message(points []day10Point, t int64) (string, error) {
	minX, maxX, minY, maxY := day10Bounds(points, t)
	width := maxX - minX + 1
	height := maxY - minY + 1

	if width <= 0 || height <= 0 || width > day10MaxWidth || height > day10MaxHeight {
		return "", fmt.Errorf("y2018 day10: aligned grid %dx%d out of renderable bounds", width, height)
	}

	var font map[string]byte
	switch height {
	case 10:
		font = day10Font6x10
	case 8:
		font = day10FontSample8
	default:
		return "", fmt.Errorf("y2018 day10: unsupported glyph height %d", height)
	}

	w := int(width)
	h := int(height)
	grid := make([]bool, w*h)
	colHasLit := make([]bool, w)

	for _, p := range points {
		gx := int((p.x + t*p.vx) - minX)
		gy := int((p.y + t*p.vy) - minY)
		grid[gy*w+gx] = true
		colHasLit[gx] = true
	}

	var msg strings.Builder
	var glyphBuf strings.Builder
	glyphIdx := 0

	for x := 0; x < w; {
		if !colHasLit[x] {
			x++
			continue
		}
		colStart := x
		for x < w && colHasLit[x] {
			x++
		}
		colEnd := x - 1
		glyphW := colEnd - colStart + 1

		glyphBuf.Reset()
		glyphBuf.Grow(h * (glyphW + 1))
		for row := 0; row < h; row++ {
			if row > 0 {
				glyphBuf.WriteByte('\n')
			}
			rowOffset := row * w
			for col := colStart; col <= colEnd; col++ {
				if grid[rowOffset+col] {
					glyphBuf.WriteByte('#')
				} else {
					glyphBuf.WriteByte('.')
				}
			}
		}

		ch, ok := font[glyphBuf.String()]
		if !ok {
			return "", fmt.Errorf("y2018 day10: unrecognized %dx%d glyph at index %d", glyphW, h, glyphIdx)
		}
		msg.WriteByte(ch)
		glyphIdx++
	}

	if msg.Len() == 0 {
		return "", fmt.Errorf("y2018 day10: no glyphs rendered")
	}
	return msg.String(), nil
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	points, err := parseDay10Input(input)
	if err != nil {
		return "", err
	}

	alignTime, err := findDay10AlignmentTime(ctx, points)
	if err != nil {
		return "", err
	}

	return decodeDay10Message(points, alignTime)
}

func solveDay10Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	points, err := parseDay10Input(input)
	if err != nil {
		return "", err
	}

	alignTime, err := findDay10AlignmentTime(ctx, points)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(alignTime, 10), nil
}
