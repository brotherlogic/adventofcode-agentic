package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 13, 1, solveDay13Part1)
}

type day13Point struct {
	x int
	y int
}

type day13Fold struct {
	axis byte
	pos  int
}

type day13Input struct {
	dots  map[day13Point]struct{}
	folds []day13Fold
}

func parseDay13Input(ctx context.Context, input string) (*day13Input, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	dots := make(map[day13Point]struct{})
	var folds []day13Fold
	inFolds := false

	lines := strings.Split(input, "\n")
	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "fold along ") {
			inFolds = true
			spec := strings.TrimPrefix(line, "fold along ")
			axisStr, posStr, ok := strings.Cut(spec, "=")
			if !ok || len(axisStr) != 1 || (axisStr[0] != 'x' && axisStr[0] != 'y') {
				return nil, fmt.Errorf("y2021 day13: line %d invalid fold instruction %q", i+1, line)
			}
			pos, err := strconv.Atoi(posStr)
			if err != nil || pos < 0 {
				return nil, fmt.Errorf("y2021 day13: line %d invalid fold position %q", i+1, posStr)
			}
			folds = append(folds, day13Fold{axis: axisStr[0], pos: pos})
			continue
		}

		if inFolds {
			return nil, fmt.Errorf("y2021 day13: line %d dot coordinate after fold instruction %q", i+1, line)
		}

		xStr, yStr, ok := strings.Cut(line, ",")
		if !ok || strings.Contains(yStr, ",") {
			return nil, fmt.Errorf("y2021 day13: line %d invalid coordinate %q", i+1, line)
		}
		x, err := strconv.Atoi(xStr)
		if err != nil || x < 0 {
			return nil, fmt.Errorf("y2021 day13: line %d invalid x coordinate %q", i+1, xStr)
		}
		y, err := strconv.Atoi(yStr)
		if err != nil || y < 0 {
			return nil, fmt.Errorf("y2021 day13: line %d invalid y coordinate %q", i+1, yStr)
		}

		dots[day13Point{x: x, y: y}] = struct{}{}
	}

	if len(dots) == 0 {
		return nil, fmt.Errorf("y2021 day13: missing dots")
	}
	if len(folds) == 0 {
		return nil, fmt.Errorf("y2021 day13: missing fold instructions")
	}

	return &day13Input{
		dots:  dots,
		folds: folds,
	}, nil
}

func applyDay13Fold(ctx context.Context, dots map[day13Point]struct{}, fold day13Fold) (map[day13Point]struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	next := make(map[day13Point]struct{}, len(dots))
	count := 0
	for p := range dots {
		if count&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		count++

		switch fold.axis {
		case 'x':
			if p.x == fold.pos {
				return nil, fmt.Errorf("y2021 day13: dot %d,%d lies on fold line x=%d", p.x, p.y, fold.pos)
			}
			if p.x > fold.pos {
				p.x = 2*fold.pos - p.x
			}
		case 'y':
			if p.y == fold.pos {
				return nil, fmt.Errorf("y2021 day13: dot %d,%d lies on fold line y=%d", p.x, p.y, fold.pos)
			}
			if p.y > fold.pos {
				p.y = 2*fold.pos - p.y
			}
		default:
			return nil, fmt.Errorf("y2021 day13: invalid fold axis %q", fold.axis)
		}

		next[p] = struct{}{}
	}

	return next, nil
}

func solveDay13Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	parsed, err := parseDay13Input(ctx, input)
	if err != nil {
		return "", err
	}

	folded, err := applyDay13Fold(ctx, parsed.dots, parsed.folds[0])
	if err != nil {
		return "", err
	}

	return strconv.Itoa(len(folded)), nil
}
