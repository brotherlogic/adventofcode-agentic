package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 15, 1, solveDay15Part1)
	registry.Register(2023, 15, 2, solveDay15Part2)
}

func solveDay15Part1(ctx context.Context, input string) (string, error) {
	steps, err := parseDay15Steps(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for i, step := range steps {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		total += int64(hashDay15(step))
	}

	return strconv.FormatInt(total, 10), nil
}

func parseDay15Steps(ctx context.Context, input string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	cleaned := strings.NewReplacer("\r", "", "\n", "").Replace(input)
	if strings.TrimSpace(cleaned) == "" {
		return nil, fmt.Errorf("y2023 day15: empty input")
	}

	steps := strings.Split(cleaned, ",")
	for i, step := range steps {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if step == "" {
			return nil, fmt.Errorf("y2023 day15: empty step at index %d", i)
		}
		for j := 0; j < len(step); j++ {
			if step[j] > 127 {
				return nil, fmt.Errorf("y2023 day15: non-ASCII byte 0x%02x in step %d", step[j], i)
			}
		}
	}

	return steps, nil
}

func hashDay15(step string) int {
	cur := 0
	for i := 0; i < len(step); i++ {
		cur = ((cur + int(step[i])) * 17) & 0xff
	}
	return cur
}

type day15Lens struct {
	label string
	focal int
}

func isValidDay15Label(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		b := s[i]
		if !((b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')) {
			return false
		}
	}
	return true
}

func solveDay15Part2(ctx context.Context, input string) (string, error) {
	steps, err := parseDay15Steps(ctx, input)
	if err != nil {
		return "", err
	}

	var boxes [256][]day15Lens
	for i, step := range steps {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		if strings.HasSuffix(step, "-") {
			label := step[:len(step)-1]
			if !isValidDay15Label(label) {
				return "", fmt.Errorf("y2023 day15: invalid label %q in step %d", label, i)
			}
			boxIdx := hashDay15(label)
			box := boxes[boxIdx]
			for idx, lens := range box {
				if lens.label == label {
					boxes[boxIdx] = append(box[:idx], box[idx+1:]...)
					break
				}
			}
			continue
		}

		if eq := strings.IndexByte(step, '='); eq != -1 {
			label := step[:eq]
			focalStr := step[eq+1:]
			if !isValidDay15Label(label) {
				return "", fmt.Errorf("y2023 day15: invalid label %q in step %d", label, i)
			}
			if len(focalStr) != 1 || focalStr[0] < '1' || focalStr[0] > '9' {
				return "", fmt.Errorf("y2023 day15: invalid focal length %q in step %d", focalStr, i)
			}
			focal := int(focalStr[0] - '0')
			boxIdx := hashDay15(label)
			box := boxes[boxIdx]
			replaced := false
			for idx := range box {
				if box[idx].label == label {
					box[idx].focal = focal
					replaced = true
					break
				}
			}
			if !replaced {
				boxes[boxIdx] = append(box, day15Lens{label: label, focal: focal})
			}
			continue
		}

		return "", fmt.Errorf("y2023 day15: invalid step %q at index %d", step, i)
	}

	var total int64
	for boxIdx := range boxes {
		for slotIdx, lens := range boxes[boxIdx] {
			total += int64(boxIdx+1) * int64(slotIdx+1) * int64(lens.focal)
		}
	}

	return strconv.FormatInt(total, 10), nil
}
