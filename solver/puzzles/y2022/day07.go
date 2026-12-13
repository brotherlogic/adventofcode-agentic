package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day07Part1MaxDirSize     int64 = 100000
	day07Part2TotalSpace     int64 = 70000000
	day07Part2RequiredUnused int64 = 30000000
)

func init() {
	registry.Register(2022, 7, 1, solveDay07Part1)
	registry.Register(2022, 7, 2, solveDay07Part2)
}

type day07Dir struct {
	parent  *day07Dir
	subdirs map[string]*day07Dir
	files   map[string]int64
}

func newDay07Dir(parent *day07Dir) *day07Dir {
	return &day07Dir{
		parent:  parent,
		subdirs: make(map[string]*day07Dir),
		files:   make(map[string]int64),
	}
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	root, err := parseDay07Filesystem(ctx, input)
	if err != nil {
		return "", err
	}

	_, sizes, err := collectDay07DirSizes(ctx, root)
	if err != nil {
		return "", err
	}

	var total int64
	for _, size := range sizes {
		if size <= day07Part1MaxDirSize {
			total += size
		}
	}
	return strconv.FormatInt(total, 10), nil
}

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	root, err := parseDay07Filesystem(ctx, input)
	if err != nil {
		return "", err
	}

	rootSize, sizes, err := collectDay07DirSizes(ctx, root)
	if err != nil {
		return "", err
	}

	needed := rootSize - (day07Part2TotalSpace - day07Part2RequiredUnused)
	best := rootSize
	for _, size := range sizes {
		if size >= needed && size < best {
			best = size
		}
	}
	return strconv.FormatInt(best, 10), nil
}

// parseDay07Filesystem builds a directory tree from terminal session output.
func parseDay07Filesystem(ctx context.Context, input string) (*day07Dir, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	root := newDay07Dir(nil)
	cur := root
	inLS := false
	sawEntry := false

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
		sawEntry = true

		fields := strings.Fields(line)
		if fields[0] == "$" {
			if len(fields) < 2 {
				return nil, fmt.Errorf("y2022 day07: line %d: missing command", i+1)
			}
			switch fields[1] {
			case "ls":
				if len(fields) != 2 {
					return nil, fmt.Errorf("y2022 day07: line %d: unexpected arguments to ls", i+1)
				}
				inLS = true
			case "cd":
				if len(fields) != 3 {
					return nil, fmt.Errorf("y2022 day07: line %d: expected single argument to cd", i+1)
				}
				inLS = false
				switch fields[2] {
				case "/":
					cur = root
				case "..":
					if cur.parent == nil {
						return nil, fmt.Errorf("y2022 day07: line %d: cannot cd .. from root", i+1)
					}
					cur = cur.parent
				default:
					child := cur.subdirs[fields[2]]
					if child == nil {
						child = newDay07Dir(cur)
						cur.subdirs[fields[2]] = child
					}
					cur = child
				}
			default:
				return nil, fmt.Errorf("y2022 day07: line %d: unknown command %q", i+1, fields[1])
			}
			continue
		}

		if !inLS {
			return nil, fmt.Errorf("y2022 day07: line %d: output line outside ls", i+1)
		}
		if len(fields) != 2 {
			return nil, fmt.Errorf("y2022 day07: line %d: expected 2 fields in ls output", i+1)
		}

		if fields[0] == "dir" {
			if cur.subdirs[fields[1]] == nil {
				cur.subdirs[fields[1]] = newDay07Dir(cur)
			}
			continue
		}

		size, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil || size < 0 {
			return nil, fmt.Errorf("y2022 day07: line %d: invalid file size %q", i+1, fields[0])
		}
		cur.files[fields[1]] = size
	}

	if !sawEntry {
		return nil, fmt.Errorf("y2022 day07: empty input")
	}

	return root, nil
}

// collectDay07DirSizes computes and returns the root size and the total size of every directory in the tree.
func collectDay07DirSizes(ctx context.Context, root *day07Dir) (int64, []int64, error) {
	var sizes []int64
	var visited int

	var walk func(dir *day07Dir) (int64, error)
	walk = func(dir *day07Dir) (int64, error) {
		if visited&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		visited++

		var sum int64
		for _, size := range dir.files {
			sum += size
		}
		for _, sub := range dir.subdirs {
			subSize, err := walk(sub)
			if err != nil {
				return 0, err
			}
			sum += subSize
		}

		sizes = append(sizes, sum)
		return sum, nil
	}

	rootSize, err := walk(root)
	if err != nil {
		return 0, nil, err
	}
	return rootSize, sizes, nil
}
