package y2019

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day23NumComputers       = 50
	day23NATAddr      int64 = 255
)

func init() {
	registry.Register(2019, 23, 1, solveDay23Part1)
}

type day23Packet struct {
	dest int64
	x    int64
	y    int64
}

// day23NIC wraps an Intcode VM with non-blocking FIFO packet queues.
type day23NIC struct {
	addr    int64
	vm      *day09IntcodeVM
	halted  bool
	inQueue []int64
	inHead  int
	outBuf  [3]int64
	outLen  int
}

func newDay23NIC(program []int64, addr int64) (*day23NIC, error) {
	vm, err := newDay09IntcodeVM(program)
	if err != nil {
		return nil, fmt.Errorf("y2019 day23: %w", err)
	}
	return &day23NIC{
		addr:    addr,
		vm:      vm,
		inQueue: []int64{addr},
	}, nil
}

func (n *day23NIC) enqueuePacket(x, y int64) {
	n.inQueue = append(n.inQueue, x, y)
}

func (n *day23NIC) popInput() int64 {
	if n.inHead >= len(n.inQueue) {
		return -1
	}
	val := n.inQueue[n.inHead]
	n.inHead++
	if n.inHead == len(n.inQueue) {
		n.inQueue = n.inQueue[:0]
		n.inHead = 0
	} else if n.inHead >= 64 && n.inHead*2 >= len(n.inQueue) {
		remaining := copy(n.inQueue, n.inQueue[n.inHead:])
		n.inQueue = n.inQueue[:remaining]
		n.inHead = 0
	}
	return val
}

// step executes a single Intcode instruction on the NIC.
func (n *day23NIC) step() (day23Packet, bool, error) {
	if n.halted {
		return day23Packet{}, false, nil
	}

	vm := n.vm
	inst, err := vm.readMem(vm.ip)
	if err != nil {
		return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: %w", n.addr, err)
	}
	if inst < 0 {
		return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: negative instruction %d at ip=%d", n.addr, inst, vm.ip)
	}

	opcode := inst % 100
	modes := inst / 100

	switch opcode {
	case 99:
		if modes != 0 {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: invalid halt instruction %d at ip=%d", n.addr, inst, vm.ip)
		}
		n.halted = true
		return day23Packet{}, false, nil

	case 1, 2, 7, 8:
		mode1 := modes % 10
		mode2 := (modes / 10) % 10
		mode3 := (modes / 100) % 10
		if modes/1000 != 0 {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: unexpected mode digits in instruction %d at ip=%d", n.addr, inst, vm.ip)
		}

		v1, err := vm.readParam(1, mode1)
		if err != nil {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: %w", n.addr, err)
		}
		v2, err := vm.readParam(2, mode2)
		if err != nil {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: %w", n.addr, err)
		}
		dst, err := vm.resolveWriteAddr(3, mode3)
		if err != nil {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: %w", n.addr, err)
		}

		var res int64
		switch opcode {
		case 1:
			res = v1 + v2
		case 2:
			res = v1 * v2
		case 7:
			if v1 < v2 {
				res = 1
			}
		case 8:
			if v1 == v2 {
				res = 1
			}
		}
		if err := vm.writeMem(dst, res); err != nil {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: %w", n.addr, err)
		}
		vm.ip += 4

	case 5, 6:
		mode1 := modes % 10
		mode2 := (modes / 10) % 10
		if modes/100 != 0 {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: unexpected mode digits in instruction %d at ip=%d", n.addr, inst, vm.ip)
		}

		v1, err := vm.readParam(1, mode1)
		if err != nil {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: %w", n.addr, err)
		}
		v2, err := vm.readParam(2, mode2)
		if err != nil {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: %w", n.addr, err)
		}

		if (opcode == 5 && v1 != 0) || (opcode == 6 && v1 == 0) {
			if v2 < 0 {
				return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: negative jump target %d at ip=%d", n.addr, v2, vm.ip)
			}
			vm.ip = v2
		} else {
			vm.ip += 3
		}

	case 3:
		mode1 := modes % 10
		if modes/10 != 0 {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: unexpected mode digits in instruction %d at ip=%d", n.addr, inst, vm.ip)
		}
		dst, err := vm.resolveWriteAddr(1, mode1)
		if err != nil {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: %w", n.addr, err)
		}
		if err := vm.writeMem(dst, n.popInput()); err != nil {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: %w", n.addr, err)
		}
		vm.ip += 2

	case 4:
		mode1 := modes % 10
		if modes/10 != 0 {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: unexpected mode digits in instruction %d at ip=%d", n.addr, inst, vm.ip)
		}
		v1, err := vm.readParam(1, mode1)
		if err != nil {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: %w", n.addr, err)
		}
		vm.ip += 2
		n.outBuf[n.outLen] = v1
		n.outLen++
		if n.outLen == 3 {
			n.outLen = 0
			return day23Packet{
				dest: n.outBuf[0],
				x:    n.outBuf[1],
				y:    n.outBuf[2],
			}, true, nil
		}

	case 9:
		mode1 := modes % 10
		if modes/10 != 0 {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: unexpected mode digits in instruction %d at ip=%d", n.addr, inst, vm.ip)
		}
		v1, err := vm.readParam(1, mode1)
		if err != nil {
			return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: %w", n.addr, err)
		}
		vm.relBase += v1
		vm.ip += 2

	default:
		return day23Packet{}, false, fmt.Errorf("y2019 day23: nic %d: unknown opcode %d at ip=%d", n.addr, opcode, vm.ip)
	}

	return day23Packet{}, false, nil
}

func solveDay23Part1Network(ctx context.Context, program []int64, numComputers int, targetAddr int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if numComputers <= 0 {
		return 0, fmt.Errorf("y2019 day23: invalid computer count %d", numComputers)
	}
	if len(program) == 0 {
		return 0, fmt.Errorf("y2019 day23: empty program")
	}

	nics := make([]*day23NIC, numComputers)
	for i := 0; i < numComputers; i++ {
		nic, err := newDay23NIC(program, int64(i))
		if err != nil {
			return 0, err
		}
		nics[i] = nic
	}

	active := numComputers
	for round := 0; active > 0; round++ {
		if round&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		for _, nic := range nics {
			if nic.halted {
				continue
			}

			pkt, hasPkt, err := nic.step()
			if err != nil {
				return 0, err
			}
			if nic.halted {
				active--
				continue
			}
			if !hasPkt {
				continue
			}

			if pkt.dest == targetAddr {
				return pkt.y, nil
			}
			if pkt.dest < 0 || pkt.dest >= int64(numComputers) {
				return 0, fmt.Errorf("y2019 day23: nic %d sent packet to out-of-range address %d", nic.addr, pkt.dest)
			}
			nics[pkt.dest].enqueuePacket(pkt.x, pkt.y)
		}
	}

	return 0, fmt.Errorf("y2019 day23: all %d computers halted before any packet reached address %d", numComputers, targetAddr)
}

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day23: %w", err)
	}

	y, err := solveDay23Part1Network(ctx, program, day23NumComputers, day23NATAddr)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(y, 10), nil
}
