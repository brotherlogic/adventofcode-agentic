package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day18MaxKeys     = 26
	day18StartNode   = 26
	day18NodeCount   = 27
	day18AllKeysMask = (1 << day18MaxKeys) - 1
)

func init() {
	registry.Register(2019, 18, 1, solveDay18Part1)
}

type day18Vault struct {
	grid        []string
	startR      int
	startC      int
	keyPos      [day18MaxKeys][2]int
	presentKeys []uint8
	allKeysMask uint32
}

type day18Edge struct {
	to         uint8
	dist       int
	reqDoors   uint32
	keysOnPath uint32
}

type day18BFSNode struct {
	r          int
	c          int
	dist       int
	reqDoors   uint32
	keysOnPath uint32
}

type day18HeapItem struct {
	state uint32
	dist  int
}

type day18MinHeap []day18HeapItem

func (h *day18MinHeap) push(item day18HeapItem) {
	*h = append(*h, item)
	i := len(*h) - 1
	for i > 0 {
		p := (i - 1) >> 1
		if (*h)[p].dist <= (*h)[i].dist {
			break
		}
		(*h)[p], (*h)[i] = (*h)[i], (*h)[p]
		i = p
	}
}

func (h *day18MinHeap) pop() day18HeapItem {
	n := len(*h) - 1
	top := (*h)[0]
	(*h)[0] = (*h)[n]
	*h = (*h)[:n]
	i := 0
	for {
		l := (i << 1) + 1
		if l >= n {
			break
		}
		smallest := l
		r := l + 1
		if r < n && (*h)[r].dist < (*h)[l].dist {
			smallest = r
		}
		if (*h)[i].dist <= (*h)[smallest].dist {
			break
		}
		(*h)[i], (*h)[smallest] = (*h)[smallest], (*h)[i]
		i = smallest
	}
	return top
}

func parseDay18Grid(input string) (day18Vault, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	startIdx := 0
	for startIdx < len(lines) && strings.TrimSpace(lines[startIdx]) == "" {
		startIdx++
	}
	endIdx := len(lines)
	for endIdx > startIdx && strings.TrimSpace(lines[endIdx-1]) == "" {
		endIdx--
	}

	grid := lines[startIdx:endIdx]
	if len(grid) == 0 {
		return day18Vault{}, fmt.Errorf("y2019 day18: empty input")
	}

	vault := day18Vault{
		grid:   grid,
		startR: -1,
		startC: -1,
	}
	var seenKey [day18MaxKeys]bool

	for r, row := range grid {
		if len(row) == 0 {
			return day18Vault{}, fmt.Errorf("y2019 day18: empty row %d", r)
		}
		for c := 0; c < len(row); c++ {
			ch := row[c]
			switch {
			case ch == '#' || ch == '.':
			case ch == '@':
				if vault.startR != -1 {
					return day18Vault{}, fmt.Errorf("y2019 day18: multiple entrances")
				}
				vault.startR = r
				vault.startC = c
			case ch >= 'a' && ch <= 'z':
				k := int(ch - 'a')
				if seenKey[k] {
					return day18Vault{}, fmt.Errorf("y2019 day18: duplicate key %q", ch)
				}
				seenKey[k] = true
				vault.keyPos[k] = [2]int{r, c}
				vault.allKeysMask |= uint32(1) << k
			case ch >= 'A' && ch <= 'Z':
			default:
				return day18Vault{}, fmt.Errorf("y2019 day18: invalid character %q at (%d,%d)", ch, r, c)
			}
		}
	}

	if vault.startR == -1 {
		return day18Vault{}, fmt.Errorf("y2019 day18: missing entrance '@'")
	}

	for k := 0; k < day18MaxKeys; k++ {
		if seenKey[k] {
			vault.presentKeys = append(vault.presentKeys, uint8(k))
		}
	}
	return vault, nil
}

func day18HasDominantMask(existing []uint32, candidate uint32) bool {
	for _, m := range existing {
		if (m & candidate) == m {
			return true
		}
	}
	return false
}

func buildDay18Adjacency(ctx context.Context, vault day18Vault) ([day18NodeCount][day18MaxKeys][]day18Edge, error) {
	var adj [day18NodeCount][day18MaxKeys][]day18Edge

	rows := len(vault.grid)
	maxCols := 0
	for _, row := range vault.grid {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	sources := make([]int, 0, 1+len(vault.presentKeys))
	sources = append(sources, day18StartNode)
	for _, k := range vault.presentKeys {
		sources = append(sources, int(k))
	}

	dr := [4]int{-1, 1, 0, 0}
	dc := [4]int{0, 0, -1, 1}
	totalCells := rows * maxCols
	seenMasks := make([][]uint32, totalCells)
	queue := make([]day18BFSNode, 0, 256)

	for _, u := range sources {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return adj, err
			}
		}

		for i := range seenMasks {
			if len(seenMasks[i]) > 0 {
				seenMasks[i] = seenMasks[i][:0]
			}
		}
		queue = queue[:0]

		sr, sc := vault.startR, vault.startC
		if u < day18MaxKeys {
			sr, sc = vault.keyPos[u][0], vault.keyPos[u][1]
		}
		startCell := sr*maxCols + sc
		seenMasks[startCell] = append(seenMasks[startCell], 0)
		queue = append(queue, day18BFSNode{r: sr, c: sc})

		for head := 0; head < len(queue); head++ {
			if ctx != nil && (head&1023) == 0 {
				if err := ctx.Err(); err != nil {
					return adj, err
				}
			}

			cur := queue[head]
			for dir := 0; dir < 4; dir++ {
				nr := cur.r + dr[dir]
				nc := cur.c + dc[dir]
				if nr < 0 || nr >= rows || nc < 0 || nc >= len(vault.grid[nr]) {
					continue
				}
				ch := vault.grid[nr][nc]
				if ch == '#' {
					continue
				}

				nReq := cur.reqDoors
				if ch >= 'A' && ch <= 'Z' {
					doorBit := uint32(1) << (ch - 'A')
					if (vault.allKeysMask & doorBit) == 0 {
						continue
					}
					nReq |= doorBit
				}

				cell := nr*maxCols + nc
				if day18HasDominantMask(seenMasks[cell], nReq) {
					continue
				}
				seenMasks[cell] = append(seenMasks[cell], nReq)

				nDist := cur.dist + 1
				nKeys := cur.keysOnPath
				if ch >= 'a' && ch <= 'z' {
					v := int(ch - 'a')
					if v != u {
						adj[u][v] = append(adj[u][v], day18Edge{
							to:         uint8(v),
							dist:       nDist,
							reqDoors:   nReq,
							keysOnPath: nKeys,
						})
					}
					nKeys |= uint32(1) << v
				}

				queue = append(queue, day18BFSNode{
					r:          nr,
					c:          nc,
					dist:       nDist,
					reqDoors:   nReq,
					keysOnPath: nKeys,
				})
			}
		}
	}

	return adj, nil
}

func solveDay18Part1(ctx context.Context, input string) (string, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return "", err
		}
	}

	vault, err := parseDay18Grid(input)
	if err != nil {
		return "", err
	}
	if vault.allKeysMask == 0 {
		return "0", nil
	}

	adj, err := buildDay18Adjacency(ctx, vault)
	if err != nil {
		return "", err
	}

	startState := uint32(day18StartNode) << day18MaxKeys
	best := make(map[uint32]int, 16384)
	best[startState] = 0

	var pq day18MinHeap
	pq.push(day18HeapItem{state: startState, dist: 0})

	pops := 0
	for len(pq) > 0 {
		if ctx != nil && (pops&4095) == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		pops++

		cur := pq.pop()
		if prev, ok := best[cur.state]; ok && cur.dist > prev {
			continue
		}

		pos := cur.state >> day18MaxKeys
		mask := cur.state & day18AllKeysMask
		if mask == vault.allKeysMask {
			return strconv.Itoa(cur.dist), nil
		}

		for _, v := range vault.presentKeys {
			vBit := uint32(1) << v
			if (mask & vBit) != 0 {
				continue
			}

			for _, e := range adj[pos][v] {
				if (e.reqDoors & mask) != e.reqDoors {
					continue
				}
				if (e.keysOnPath & ^mask) != 0 {
					// A valid shorter or equal path to v passes through an uncollected key,
					// so decomposing via that intermediate key dominates any longer edge to v.
					break
				}

				nextDist := cur.dist + e.dist
				nextState := (uint32(v) << day18MaxKeys) | (mask | vBit)
				if prev, ok := best[nextState]; !ok || nextDist < prev {
					best[nextState] = nextDist
					pq.push(day18HeapItem{state: nextState, dist: nextDist})
				}
				break
			}
		}
	}

	return "", fmt.Errorf("y2019 day18: not all keys are reachable")
}
