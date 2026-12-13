package y2021

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 24, 1, solveDay24Part1)
	registry.Register(2021, 24, 2, solveDay24Part2)
}

type day24Reg uint8

const (
	day24RegW day24Reg = iota
	day24RegX
	day24RegY
	day24RegZ
)

type day24Op uint8

const (
	day24OpInp day24Op = iota
	day24OpAdd
	day24OpMul
	day24OpDiv
	day24OpMod
	day24OpEql
)

type day24Inst struct {
	op     day24Op
	a      day24Reg
	bIsReg bool
	bReg   day24Reg
	bVal   int64
}

func parseDay24Reg(tok string) (day24Reg, bool) {
	switch tok {
	case "w":
		return day24RegW, true
	case "x":
		return day24RegX, true
	case "y":
		return day24RegY, true
	case "z":
		return day24RegZ, true
	default:
		return 0, false
	}
}

func parseDay24Program(input string) ([]day24Inst, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	prog := make([]day24Inst, 0, len(lines))

	for lineNum, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		var op day24Op
		switch fields[0] {
		case "inp":
			op = day24OpInp
		case "add":
			op = day24OpAdd
		case "mul":
			op = day24OpMul
		case "div":
			op = day24OpDiv
		case "mod":
			op = day24OpMod
		case "eql":
			op = day24OpEql
		default:
			return nil, fmt.Errorf("y2021 day24: line %d: unknown instruction %q", lineNum+1, fields[0])
		}

		expectedFields := 3
		if op == day24OpInp {
			expectedFields = 2
		}
		if len(fields) != expectedFields {
			return nil, fmt.Errorf("y2021 day24: line %d: %s expects %d fields, got %d", lineNum+1, fields[0], expectedFields, len(fields))
		}

		aReg, ok := parseDay24Reg(fields[1])
		if !ok {
			return nil, fmt.Errorf("y2021 day24: line %d: invalid register %q", lineNum+1, fields[1])
		}

		inst := day24Inst{op: op, a: aReg}
		if op != day24OpInp {
			if bReg, ok := parseDay24Reg(fields[2]); ok {
				inst.bIsReg = true
				inst.bReg = bReg
			} else {
				val, err := strconv.ParseInt(fields[2], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("y2021 day24: line %d: invalid operand %q: %w", lineNum+1, fields[2], err)
				}
				inst.bVal = val
			}
		}
		prog = append(prog, inst)
	}

	if len(prog) == 0 {
		return nil, errors.New("y2021 day24: empty ALU program")
	}
	return prog, nil
}

func execDay24Inst(regs *[4]int64, inst day24Inst) error {
	var rhs int64
	if inst.bIsReg {
		rhs = regs[inst.bReg]
	} else {
		rhs = inst.bVal
	}

	switch inst.op {
	case day24OpAdd:
		regs[inst.a] += rhs
	case day24OpMul:
		regs[inst.a] *= rhs
	case day24OpDiv:
		if rhs == 0 {
			return errors.New("y2021 day24: division by zero")
		}
		regs[inst.a] /= rhs
	case day24OpMod:
		if regs[inst.a] < 0 || rhs <= 0 {
			return fmt.Errorf("y2021 day24: invalid mod operands %d %% %d", regs[inst.a], rhs)
		}
		regs[inst.a] %= rhs
	case day24OpEql:
		if regs[inst.a] == rhs {
			regs[inst.a] = 1
		} else {
			regs[inst.a] = 0
		}
	default:
		return fmt.Errorf("y2021 day24: unexpected op %d", inst.op)
	}
	return nil
}

func runDay24ALU(prog []day24Inst, inputs []int64) ([4]int64, error) {
	var regs [4]int64
	inIdx := 0
	for _, inst := range prog {
		if inst.op == day24OpInp {
			if inIdx >= len(inputs) {
				return regs, errors.New("y2021 day24: insufficient input values")
			}
			regs[inst.a] = inputs[inIdx]
			inIdx++
			continue
		}
		if err := execDay24Inst(&regs, inst); err != nil {
			return regs, err
		}
	}
	return regs, nil
}

func runDay24Block(block []day24Inst, regs [4]int64, digit int64) ([4]int64, error) {
	for _, inst := range block {
		if inst.op == day24OpInp {
			regs[inst.a] = digit
			continue
		}
		if err := execDay24Inst(&regs, inst); err != nil {
			return regs, err
		}
	}
	return regs, nil
}

func splitDay24Blocks(prog []day24Inst) ([]day24Inst, [][]day24Inst) {
	var preamble []day24Inst
	var blocks [][]day24Inst
	for _, inst := range prog {
		if inst.op == day24OpInp {
			blocks = append(blocks, []day24Inst{inst})
		} else if len(blocks) == 0 {
			preamble = append(preamble, inst)
		} else {
			last := len(blocks) - 1
			blocks[last] = append(blocks[last], inst)
		}
	}
	return preamble, blocks
}

type day24MonadBlock struct {
	divZ int64
	addX int64
	addY int64
}

func instMatchesLit(inst day24Inst, op day24Op, a day24Reg, val int64) bool {
	return inst.op == op && inst.a == a && !inst.bIsReg && inst.bVal == val
}

func instMatchesReg(inst day24Inst, op day24Op, a, b day24Reg) bool {
	return inst.op == op && inst.a == a && inst.bIsReg && inst.bReg == b
}

func extractDay24MonadBlocks(blocks [][]day24Inst) ([]day24MonadBlock, bool) {
	if len(blocks) == 0 {
		return nil, false
	}
	out := make([]day24MonadBlock, len(blocks))
	for i, b := range blocks {
		if len(b) != 18 {
			return nil, false
		}
		if b[0].op != day24OpInp || b[0].a != day24RegW ||
			!instMatchesLit(b[1], day24OpMul, day24RegX, 0) ||
			!instMatchesReg(b[2], day24OpAdd, day24RegX, day24RegZ) ||
			!instMatchesLit(b[3], day24OpMod, day24RegX, 26) ||
			b[4].op != day24OpDiv || b[4].a != day24RegZ || b[4].bIsReg ||
			b[5].op != day24OpAdd || b[5].a != day24RegX || b[5].bIsReg ||
			!instMatchesReg(b[6], day24OpEql, day24RegX, day24RegW) ||
			!instMatchesLit(b[7], day24OpEql, day24RegX, 0) ||
			!instMatchesLit(b[8], day24OpMul, day24RegY, 0) ||
			!instMatchesLit(b[9], day24OpAdd, day24RegY, 25) ||
			!instMatchesReg(b[10], day24OpMul, day24RegY, day24RegX) ||
			!instMatchesLit(b[11], day24OpAdd, day24RegY, 1) ||
			!instMatchesReg(b[12], day24OpMul, day24RegZ, day24RegY) ||
			!instMatchesLit(b[13], day24OpMul, day24RegY, 0) ||
			!instMatchesReg(b[14], day24OpAdd, day24RegY, day24RegW) ||
			b[15].op != day24OpAdd || b[15].a != day24RegY || b[15].bIsReg ||
			!instMatchesReg(b[16], day24OpMul, day24RegY, day24RegX) ||
			!instMatchesReg(b[17], day24OpAdd, day24RegZ, day24RegY) {
			return nil, false
		}
		out[i] = day24MonadBlock{
			divZ: b[4].bVal,
			addX: b[5].bVal,
			addY: b[15].bVal,
		}
	}
	return out, true
}

func solveDay24MonadStack(blocks []day24MonadBlock, maximize bool) (digits []int64, applicable bool, solvable bool) {
	type stackEntry struct {
		idx  int
		addY int64
	}
	type pairConstraint struct {
		pushIdx int
		popIdx  int
		delta   int64
	}

	var stack []stackEntry
	var pairs []pairConstraint
	for i, b := range blocks {
		if b.addY < 0 {
			return nil, false, false
		}
		switch b.divZ {
		case 1:
			// Push always occurs and stays in base-26 digit range only when
			// addX >= 10 (cannot equal w in 1..9) and addY <= 16 (w+addY <= 25).
			if b.addX < 10 || b.addY > 16 {
				return nil, false, false
			}
			stack = append(stack, stackEntry{idx: i, addY: b.addY})
		case 26:
			if len(stack) == 0 {
				return nil, false, false
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			pairs = append(pairs, pairConstraint{
				pushIdx: top.idx,
				popIdx:  i,
				delta:   top.addY + b.addX,
			})
		default:
			return nil, false, false
		}
	}
	if len(stack) != 0 {
		return nil, false, false
	}

	digits = make([]int64, len(blocks))
	for _, p := range pairs {
		lo := max(int64(1), 1-p.delta)
		hi := min(int64(9), 9-p.delta)
		if lo > hi {
			return nil, true, false
		}
		if maximize {
			digits[p.pushIdx] = hi
			digits[p.popIdx] = hi + p.delta
		} else {
			digits[p.pushIdx] = lo
			digits[p.popIdx] = lo + p.delta
		}
	}
	return digits, true, true
}

type day24MonadKey struct {
	idx int
	z   int64
}

func solveDay24MonadDFS(ctx context.Context, blocks []day24MonadBlock, maximize bool) ([]int64, error) {
	n := len(blocks)
	maxZ := make([]int64, n+1)
	maxZ[n] = 1
	for k := n - 1; k >= 0; k-- {
		if maxZ[k+1] == 0 || maxZ[k+1] > math.MaxInt64/blocks[k].divZ {
			maxZ[k] = 0
		} else {
			maxZ[k] = maxZ[k+1] * blocks[k].divZ
		}
	}

	digits := make([]int64, n)
	dead := make(map[day24MonadKey]struct{})
	var visits uint64

	var dfs func(idx int, z int64) (bool, error)
	dfs = func(idx int, z int64) (bool, error) {
		visits++
		if visits&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}
		if z < 0 || (maxZ[idx] > 0 && z >= maxZ[idx]) {
			return false, nil
		}
		if idx == n {
			return z == 0, nil
		}
		key := day24MonadKey{idx: idx, z: z}
		if _, seen := dead[key]; seen {
			return false, nil
		}

		b := blocks[idx]
		for step := 0; step < 9; step++ {
			d := int64(9 - step)
			if !maximize {
				d = int64(1 + step)
			}
			nz := z / b.divZ
			if (z%26)+b.addX != d {
				nz = nz*26 + d + b.addY
			}
			ok, err := dfs(idx+1, nz)
			if err != nil {
				return false, err
			}
			if ok {
				digits[idx] = d
				return true, nil
			}
		}

		dead[key] = struct{}{}
		return false, nil
	}

	ok, err := dfs(0, 0)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("y2021 day24: no valid model number found")
	}
	return digits, nil
}

type day24GeneralKey struct {
	idx  int
	regs [4]int64
}

func computeDay24LiveIn(blocks [][]day24Inst) [][4]bool {
	n := len(blocks)
	liveIn := make([][4]bool, n)
	live := [4]bool{false, false, false, true} // z is live after the last block
	for k := n - 1; k >= 0; k-- {
		b := blocks[k]
		for i := len(b) - 1; i >= 0; i-- {
			inst := b[i]
			switch inst.op {
			case day24OpInp:
				live[inst.a] = false
			case day24OpDiv:
				if inst.bIsReg {
					live[inst.bReg] = true
				}
			case day24OpMod:
				live[inst.a] = true
				if inst.bIsReg {
					live[inst.bReg] = true
				}
			case day24OpMul:
				if !inst.bIsReg && inst.bVal == 0 {
					live[inst.a] = false
				} else if live[inst.a] && inst.bIsReg {
					live[inst.bReg] = true
				}
			case day24OpAdd, day24OpEql:
				if live[inst.a] && inst.bIsReg {
					live[inst.bReg] = true
				}
			}
		}
		liveIn[k] = live
	}
	return liveIn
}

func maskDay24Regs(regs [4]int64, live [4]bool) [4]int64 {
	var masked [4]int64
	for r := 0; r < 4; r++ {
		if live[r] {
			masked[r] = regs[r]
		}
	}
	return masked
}

func solveDay24GeneralDFS(ctx context.Context, preamble []day24Inst, blocks [][]day24Inst, maximize bool) ([]int64, error) {
	initRegs, err := runDay24ALU(preamble, nil)
	if err != nil {
		return nil, err
	}

	n := len(blocks)
	liveIn := computeDay24LiveIn(blocks)
	digits := make([]int64, n)
	dead := make(map[day24GeneralKey]struct{})
	var visits uint64

	var dfs func(idx int, regs [4]int64) (bool, error)
	dfs = func(idx int, regs [4]int64) (bool, error) {
		visits++
		if visits&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}
		if idx == n {
			return regs[day24RegZ] == 0, nil
		}

		masked := maskDay24Regs(regs, liveIn[idx])
		key := day24GeneralKey{idx: idx, regs: masked}
		if _, seen := dead[key]; seen {
			return false, nil
		}

		for step := 0; step < 9; step++ {
			d := int64(9 - step)
			if !maximize {
				d = int64(1 + step)
			}
			nextRegs, runErr := runDay24Block(blocks[idx], masked, d)
			if runErr != nil {
				continue
			}
			ok, err := dfs(idx+1, nextRegs)
			if err != nil {
				return false, err
			}
			if ok {
				digits[idx] = d
				return true, nil
			}
		}

		dead[key] = struct{}{}
		return false, nil
	}

	ok, err := dfs(0, initRegs)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("y2021 day24: no valid model number found")
	}
	return digits, nil
}

func formatDay24Digits(digits []int64) string {
	var b strings.Builder
	b.Grow(len(digits))
	for _, d := range digits {
		b.WriteByte(byte('0' + d))
	}
	return b.String()
}

func canRunDay24MonadDFS(blocks []day24MonadBlock) bool {
	for _, b := range blocks {
		if b.divZ < 1 || b.addY < -1 {
			return false
		}
	}
	return true
}

func solveDay24(ctx context.Context, input string, maximize bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	prog, err := parseDay24Program(input)
	if err != nil {
		return "", err
	}

	preamble, blocks := splitDay24Blocks(prog)
	if len(blocks) == 0 {
		return "", errors.New("y2021 day24: program has no inp instructions")
	}

	var digits []int64
	if len(preamble) == 0 {
		if monadBlocks, ok := extractDay24MonadBlocks(blocks); ok {
			if stackDigits, applicable, solvable := solveDay24MonadStack(monadBlocks, maximize); applicable {
				if !solvable {
					return "", errors.New("y2021 day24: no valid model number found")
				}
				if regs, runErr := runDay24ALU(prog, stackDigits); runErr == nil && regs[day24RegZ] == 0 {
					digits = stackDigits
				}
			}
			if digits == nil && canRunDay24MonadDFS(monadBlocks) {
				dfsDigits, dfsErr := solveDay24MonadDFS(ctx, monadBlocks, maximize)
				if dfsErr != nil {
					return "", dfsErr
				}
				digits = dfsDigits
			}
		}
	}

	if digits == nil {
		generalDigits, genErr := solveDay24GeneralDFS(ctx, preamble, blocks, maximize)
		if genErr != nil {
			return "", genErr
		}
		digits = generalDigits
	}

	regs, err := runDay24ALU(prog, digits)
	if err != nil {
		return "", err
	}
	if regs[day24RegZ] != 0 {
		return "", fmt.Errorf("y2021 day24: internal verification failed, got z=%d", regs[day24RegZ])
	}
	return formatDay24Digits(digits), nil
}

func solveDay24Part1(ctx context.Context, input string) (string, error) {
	return solveDay24(ctx, input, true)
}

func solveDay24Part2(ctx context.Context, input string) (string, error) {
	return solveDay24(ctx, input, false)
}
