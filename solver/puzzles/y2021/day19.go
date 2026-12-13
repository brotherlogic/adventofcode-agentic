package y2021

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 19, 1, solveDay19Part1)
	registry.Register(2021, 19, 2, solveDay19Part2)
}

// day19Point represents a 3D integer coordinate in scanner or world space.
type day19Point struct {
	x, y, z int
}

func (p day19Point) add(o day19Point) day19Point {
	return day19Point{x: p.x + o.x, y: p.y + o.y, z: p.z + o.z}
}

func (p day19Point) sub(o day19Point) day19Point {
	return day19Point{x: p.x - o.x, y: p.y - o.y, z: p.z - o.z}
}

func (p day19Point) distSq(o day19Point) int64 {
	dx := int64(p.x - o.x)
	dy := int64(p.y - o.y)
	dz := int64(p.z - o.z)
	return dx*dx + dy*dy + dz*dz
}

func day19AbsInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func (p day19Point) manhattanDist(o day19Point) int64 {
	return day19AbsInt64(int64(p.x)-int64(o.x)) +
		day19AbsInt64(int64(p.y)-int64(o.y)) +
		day19AbsInt64(int64(p.z)-int64(o.z))
}

func (p day19Point) coords() [3]int {
	return [3]int{p.x, p.y, p.z}
}

// day19Rot represents one of the 24 proper 3D axis-aligned rotations.
type day19Rot struct {
	axis [3]int
	sign [3]int
}

func (r day19Rot) apply(p day19Point) day19Point {
	c := p.coords()
	return day19Point{
		x: r.sign[0] * c[r.axis[0]],
		y: r.sign[1] * c[r.axis[1]],
		z: r.sign[2] * c[r.axis[2]],
	}
}

func (r day19Rot) det() int {
	a := r.axis
	// Permutation parity via sign of (a1-a0)*(a2-a0)*(a2-a1) divided by 2.
	inversions := 0
	for i := 0; i < 3; i++ {
		for j := i + 1; j < 3; j++ {
			if a[i] > a[j] {
				inversions++
			}
		}
	}
	permSign := 1
	if inversions%2 == 1 {
		permSign = -1
	}
	return permSign * r.sign[0] * r.sign[1] * r.sign[2]
}

var day19Rotations = buildDay19Rotations()

func buildDay19Rotations() [24]day19Rot {
	perms := [][3]int{
		{0, 1, 2},
		{0, 2, 1},
		{1, 0, 2},
		{1, 2, 0},
		{2, 0, 1},
		{2, 1, 0},
	}
	signs := [2]int{1, -1}

	var rots [24]day19Rot
	idx := 0
	for _, perm := range perms {
		for _, sx := range signs {
			for _, sy := range signs {
				for _, sz := range signs {
					r := day19Rot{
						axis: perm,
						sign: [3]int{sx, sy, sz},
					}
					if r.det() == 1 {
						rots[idx] = r
						idx++
					}
				}
			}
		}
	}
	return rots
}

type day19Scanner struct {
	id      int
	beacons []day19Point
	dists   []int64
}

func parseDay19ScannerHeader(line string) (int, error) {
	const prefix = "--- scanner "
	const suffix = " ---"
	if !strings.HasPrefix(line, prefix) || !strings.HasSuffix(line, suffix) {
		return 0, fmt.Errorf("y2021 day19: malformed scanner header %q", line)
	}
	rawID := strings.TrimSpace(line[len(prefix) : len(line)-len(suffix)])
	if rawID == "" {
		return 0, fmt.Errorf("y2021 day19: empty scanner ID in header %q", line)
	}
	id, err := strconv.Atoi(rawID)
	if err != nil {
		return 0, fmt.Errorf("y2021 day19: invalid scanner ID %q: %w", rawID, err)
	}
	return id, nil
}

func parseDay19Point(line string) (day19Point, error) {
	parts := strings.Split(line, ",")
	if len(parts) != 3 {
		return day19Point{}, fmt.Errorf("y2021 day19: expected 3 coordinates in %q, got %d", line, len(parts))
	}
	x, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return day19Point{}, fmt.Errorf("y2021 day19: invalid x coordinate in %q: %w", line, err)
	}
	y, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return day19Point{}, fmt.Errorf("y2021 day19: invalid y coordinate in %q: %w", line, err)
	}
	z, err := strconv.Atoi(strings.TrimSpace(parts[2]))
	if err != nil {
		return day19Point{}, fmt.Errorf("y2021 day19: invalid z coordinate in %q: %w", line, err)
	}
	return day19Point{x: x, y: y, z: z}, nil
}

func day19PairwiseDists(beacons []day19Point) []int64 {
	n := len(beacons)
	if n < 2 {
		return nil
	}
	dists := make([]int64, 0, n*(n-1)/2)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			dists = append(dists, beacons[i].distSq(beacons[j]))
		}
	}
	slices.Sort(dists)
	return dists
}

func parseDay19Scanners(ctx context.Context, input string) ([]day19Scanner, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	var scanners []day19Scanner
	seenIDs := make(map[int]struct{})
	var seenBeacons map[day19Point]struct{}
	curIdx := -1

	for i, raw := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "---") {
			id, err := parseDay19ScannerHeader(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			if _, dup := seenIDs[id]; dup {
				return nil, fmt.Errorf("line %d: y2021 day19: duplicate scanner ID %d", i+1, id)
			}
			seenIDs[id] = struct{}{}
			scanners = append(scanners, day19Scanner{id: id})
			curIdx = len(scanners) - 1
			seenBeacons = make(map[day19Point]struct{})
			continue
		}

		if curIdx < 0 {
			return nil, fmt.Errorf("line %d: y2021 day19: beacon coordinate before scanner header", i+1)
		}

		pt, err := parseDay19Point(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		if _, dup := seenBeacons[pt]; !dup {
			seenBeacons[pt] = struct{}{}
			scanners[curIdx].beacons = append(scanners[curIdx].beacons, pt)
		}
	}

	if len(scanners) == 0 {
		return nil, fmt.Errorf("y2021 day19: empty input")
	}

	for i := range scanners {
		scanners[i].dists = day19PairwiseDists(scanners[i].beacons)
	}
	return scanners, nil
}

// day19SharedDistCount returns the multiset intersection size of two sorted distance slices.
func day19SharedDistCount(a, b []int64) int {
	count := 0
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			count++
			i++
			j++
		case a[i] < b[j]:
			i++
		default:
			j++
		}
	}
	return count
}

func matchDay19Scanners(ctx context.Context, aligned []day19Point, candidate []day19Point, minOverlap int) (day19Rot, day19Point, bool, error) {
	if len(aligned) < minOverlap || len(candidate) < minOverlap {
		return day19Rot{}, day19Point{}, false, nil
	}

	rotated := make([]day19Point, len(candidate))
	counts := make(map[day19Point]int, len(aligned)*len(candidate)/4)

	for _, r := range day19Rotations {
		if err := ctx.Err(); err != nil {
			return day19Rot{}, day19Point{}, false, err
		}

		for i, p := range candidate {
			rotated[i] = r.apply(p)
		}

		clear(counts)
		for _, a := range aligned {
			for _, bRot := range rotated {
				offset := a.sub(bRot)
				c := counts[offset] + 1
				if c >= minOverlap {
					return r, offset, true, nil
				}
				counts[offset] = c
			}
		}
	}

	return day19Rot{}, day19Point{}, false, nil
}

func alignDay19Scanners(ctx context.Context, scanners []day19Scanner, minOverlap int) (map[int]day19Point, map[day19Point]struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if len(scanners) == 0 {
		return nil, nil, fmt.Errorf("y2021 day19: no scanners provided")
	}

	anchorIdx := 0
	for i, s := range scanners {
		if s.id == 0 {
			anchorIdx = i
			break
		}
	}

	n := len(scanners)
	alignedBeacons := make([][]day19Point, n)
	aligned := make([]bool, n)
	positions := make(map[int]day19Point, n)

	aligned[anchorIdx] = true
	alignedBeacons[anchorIdx] = slices.Clone(scanners[anchorIdx].beacons)
	positions[scanners[anchorIdx].id] = day19Point{}

	minPairs := minOverlap * (minOverlap - 1) / 2
	queue := make([]int, 1, n)
	queue[0] = anchorIdx

	for head := 0; head < len(queue); head++ {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		cur := queue[head]

		for cand := 0; cand < n; cand++ {
			if aligned[cand] {
				continue
			}
			if day19SharedDistCount(scanners[cur].dists, scanners[cand].dists) < minPairs {
				continue
			}

			rot, offset, ok, err := matchDay19Scanners(ctx, alignedBeacons[cur], scanners[cand].beacons, minOverlap)
			if err != nil {
				return nil, nil, err
			}
			if !ok {
				continue
			}

			transformed := make([]day19Point, len(scanners[cand].beacons))
			for i, pt := range scanners[cand].beacons {
				transformed[i] = rot.apply(pt).add(offset)
			}
			aligned[cand] = true
			alignedBeacons[cand] = transformed
			positions[scanners[cand].id] = offset
			queue = append(queue, cand)
		}
	}

	if len(queue) != n {
		return nil, nil, fmt.Errorf("y2021 day19: aligned %d of %d scanners", len(queue), n)
	}

	beaconSet := make(map[day19Point]struct{})
	for _, pts := range alignedBeacons {
		for _, pt := range pts {
			beaconSet[pt] = struct{}{}
		}
	}
	return positions, beaconSet, nil
}

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	scanners, err := parseDay19Scanners(ctx, input)
	if err != nil {
		return "", err
	}
	_, beacons, err := alignDay19Scanners(ctx, scanners, 12)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(len(beacons)), nil
}

func maxDay19ScannerDistance(positions map[int]day19Point) int64 {
	pts := make([]day19Point, 0, len(positions))
	for _, pt := range positions {
		pts = append(pts, pt)
	}
	var maxDist int64
	for i := 0; i < len(pts); i++ {
		for j := i + 1; j < len(pts); j++ {
			if d := pts[i].manhattanDist(pts[j]); d > maxDist {
				maxDist = d
			}
		}
	}
	return maxDist
}

func solveDay19Part2(ctx context.Context, input string) (string, error) {
	scanners, err := parseDay19Scanners(ctx, input)
	if err != nil {
		return "", err
	}
	positions, _, err := alignDay19Scanners(ctx, scanners, 12)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(maxDay19ScannerDistance(positions), 10), nil
}
