package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 8, 1, solveDay08Part1)
	registry.Register(2018, 8, 2, solveDay08Part2)
}

type day08Node struct {
	children []*day08Node
	metadata []int
	value    int64
}

type day08ParseFrame struct {
	node              *day08Node
	remainingChildren int
	numMetadata       int
}

func readDay08Header(nums []int, pos int) (day08ParseFrame, int, error) {
	if pos+2 > len(nums) {
		return day08ParseFrame{}, 0, fmt.Errorf("y2018 day08: truncated node header at index %d", pos)
	}

	cCount, mCount := nums[pos], nums[pos+1]
	nextPos := pos + 2
	remaining := len(nums) - nextPos

	if cCount < 0 || mCount < 0 {
		return day08ParseFrame{}, 0, fmt.Errorf("y2018 day08: negative header count (%d, %d) at index %d", cCount, mCount, pos)
	}
	if cCount > remaining/2 || mCount > remaining {
		return day08ParseFrame{}, 0, fmt.Errorf("y2018 day08: insufficient tokens for node header (%d, %d) at index %d", cCount, mCount, pos)
	}

	node := &day08Node{
		children: make([]*day08Node, 0, cCount),
	}
	return day08ParseFrame{
		node:              node,
		remainingChildren: cCount,
		numMetadata:       mCount,
	}, nextPos, nil
}

func parseDay08Tree(ctx context.Context, input string) (*day08Node, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil, fmt.Errorf("y2018 day08: empty input")
	}

	nums := make([]int, len(fields))
	for i, f := range fields {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		v, err := strconv.Atoi(f)
		if err != nil {
			return nil, fmt.Errorf("y2018 day08: invalid integer %q at index %d: %w", f, i, err)
		}
		nums[i] = v
	}

	rootFrame, pos, err := readDay08Header(nums, 0)
	if err != nil {
		return nil, err
	}
	root := rootFrame.node
	stack := []day08ParseFrame{rootFrame}

	for iter := 0; len(stack) > 0; iter++ {
		if iter&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		top := &stack[len(stack)-1]
		if top.remainingChildren > 0 {
			childFrame, nextPos, err := readDay08Header(nums, pos)
			if err != nil {
				return nil, err
			}
			pos = nextPos
			top.node.children = append(top.node.children, childFrame.node)
			top.remainingChildren--
			stack = append(stack, childFrame)
			continue
		}

		if pos+top.numMetadata > len(nums) {
			return nil, fmt.Errorf("y2018 day08: truncated metadata entries at index %d", pos)
		}
		top.node.metadata = nums[pos : pos+top.numMetadata]
		pos += top.numMetadata
		stack = stack[:len(stack)-1]
	}

	if pos != len(nums) {
		return nil, fmt.Errorf("y2018 day08: unexpected trailing numbers")
	}

	return root, nil
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	root, err := parseDay08Tree(ctx, input)
	if err != nil {
		return "", err
	}

	var sum int64
	stack := []*day08Node{root}
	for iter := 0; len(stack) > 0; iter++ {
		if iter&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, m := range n.metadata {
			sum += int64(m)
		}
		stack = append(stack, n.children...)
	}

	return strconv.FormatInt(sum, 10), nil
}

func solveDay08Part2(ctx context.Context, input string) (string, error) {
	root, err := parseDay08Tree(ctx, input)
	if err != nil {
		return "", err
	}

	order := make([]*day08Node, 0, 64)
	stack := []*day08Node{root}
	for iter := 0; len(stack) > 0; iter++ {
		if iter&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		order = append(order, n)
		stack = append(stack, n.children...)
	}

	for iter, i := 0, len(order)-1; i >= 0; iter, i = iter+1, i-1 {
		if iter&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		n := order[i]
		if len(n.children) == 0 {
			var sum int64
			for _, m := range n.metadata {
				sum += int64(m)
			}
			n.value = sum
			continue
		}

		var sum int64
		for _, m := range n.metadata {
			if m >= 1 && m <= len(n.children) {
				sum += n.children[m-1].value
			}
		}
		n.value = sum
	}

	return strconv.FormatInt(root.value, 10), nil
}
