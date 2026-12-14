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
	registry.Register(2024, 9, 2, solveDay09Part2)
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

type day09File struct {
	id     int
	pos    int
	length int
}

type day09Span struct {
	pos    int
	length int
}

func parseDay09Segments(ctx context.Context, input string) ([]day09File, []day09Span, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	s := strings.TrimSpace(input)
	if s == "" {
		return nil, nil, nil
	}

	files := make([]day09File, 0, (len(s)+1)/2)
	spans := make([]day09Span, 0, len(s)/2)
	pos := 0
	for i := 0; i < len(s); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}
		ch := s[i]
		if ch < '0' || ch > '9' {
			return nil, nil, fmt.Errorf("y2024 day09: invalid disk map character %q at index %d", ch, i)
		}
		length := int(ch - '0')
		if i%2 == 0 {
			if length > 0 {
				files = append(files, day09File{
					id:     i / 2,
					pos:    pos,
					length: length,
				})
			}
		} else if length > 0 {
			// Coalesce adjacent free spans separated by a zero-length file so whole files see the full contiguous gap.
			if n := len(spans); n > 0 && spans[n-1].pos+spans[n-1].length == pos {
				spans[n-1].length += length
			} else {
				spans = append(spans, day09Span{
					pos:    pos,
					length: length,
				})
			}
		}
		pos += length
	}

	return files, spans, nil
}

func solveDay09Part2(ctx context.Context, input string) (string, error) {
	files, spans, err := parseDay09Segments(ctx, input)
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "0", nil
	}

	var treeCap int
	var tree []int
	if len(spans) > 0 {
		treeCap = 1
		for treeCap < len(spans) {
			treeCap <<= 1
		}
		tree = make([]int, 2*treeCap)
		for i, sp := range spans {
			tree[treeCap+i] = sp.length
		}
		for node := treeCap - 1; node >= 1; node-- {
			tree[node] = max(tree[2*node], tree[2*node+1])
		}
	}

	for i := len(files) - 1; i >= 0; i-- {
		if (len(files)-1-i)&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		need := files[i].length
		if need <= 0 || len(spans) == 0 || tree[1] < need {
			continue
		}

		node := 1
		for node < treeCap {
			if tree[2*node] >= need {
				node = 2 * node
			} else {
				node = 2*node + 1
			}
		}

		idx := node - treeCap
		if spans[idx].pos < files[i].pos {
			files[i].pos = spans[idx].pos
			spans[idx].pos += need
			spans[idx].length -= need
			tree[node] = spans[idx].length
			for p := node >> 1; p >= 1; p >>= 1 {
				tree[p] = max(tree[2*p], tree[2*p+1])
			}
		}
	}

	var checksum int64
	for i, f := range files {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		n := int64(f.length)
		checksum += int64(f.id) * (n*int64(f.pos) + n*(n-1)/2)
	}

	return strconv.FormatInt(checksum, 10), nil
}
