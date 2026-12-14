package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 9, 1, solveDay09Part1)
}

func parseDay09DiskMap(ctx context.Context, input string) ([]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s := strings.TrimSpace(input)
	if s == "" {
		return nil, nil
	}

	totalBlocks := 0
	for i := 0; i < len(s); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		ch := s[i]
		if ch < '0' || ch > '9' {
			return nil, fmt.Errorf("y2024 day09: invalid disk map character %q at index %d", ch, i)
		}
		totalBlocks += int(ch - '0')
	}

	disk := make([]int, 0, totalBlocks)
	for i := 0; i < len(s); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		length := int(s[i] - '0')
		val := -1
		if i%2 == 0 {
			val = i / 2
		}
		for k := 0; k < length; k++ {
			disk = append(disk, val)
		}
	}

	return disk, nil
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	disk, err := parseDay09DiskMap(ctx, input)
	if err != nil {
		return "", err
	}
	if len(disk) == 0 {
		return "0", nil
	}

	left := 0
	right := len(disk) - 1
	steps := 0
	for left < right {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		steps++

		if disk[left] != -1 {
			left++
			continue
		}
		if disk[right] == -1 {
			right--
			continue
		}

		disk[left] = disk[right]
		disk[right] = -1
		left++
		right--
	}

	var checksum int64
	for pos, id := range disk {
		if pos&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if id < 0 {
			continue
		}
		checksum += int64(pos) * int64(id)
	}

	return strconv.FormatInt(checksum, 10), nil
}
