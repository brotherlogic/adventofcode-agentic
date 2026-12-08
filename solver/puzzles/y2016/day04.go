package y2016

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 4, 1, solveDay04Part1)
	registry.Register(2016, 4, 2, solveDay04Part2)
}

type day04Room struct {
	name     string
	sectorID int64
	checksum string
}

func isLowerASCII(b byte) bool {
	return 'a' <= b && b <= 'z'
}

func parseDay04Room(lineNum int, line string) (day04Room, error) {
	openIdx := strings.IndexByte(line, '[')
	if openIdx <= 0 || line[len(line)-1] != ']' {
		return day04Room{}, fmt.Errorf("y2016 day04: line %d missing valid checksum brackets", lineNum)
	}

	checksum := line[openIdx+1 : len(line)-1]
	if len(checksum) != 5 {
		return day04Room{}, fmt.Errorf("y2016 day04: line %d checksum must be 5 letters", lineNum)
	}
	for i := 0; i < len(checksum); i++ {
		if !isLowerASCII(checksum[i]) {
			return day04Room{}, fmt.Errorf("y2016 day04: line %d invalid checksum character %q", lineNum, checksum[i])
		}
	}

	prefix := line[:openIdx]
	lastDash := strings.LastIndexByte(prefix, '-')
	if lastDash <= 0 {
		return day04Room{}, fmt.Errorf("y2016 day04: line %d missing dash before sector ID", lineNum)
	}

	name := prefix[:lastDash]
	sectorStr := prefix[lastDash+1:]
	if sectorStr == "" {
		return day04Room{}, fmt.Errorf("y2016 day04: line %d empty sector ID", lineNum)
	}
	for i := 0; i < len(sectorStr); i++ {
		if sectorStr[i] < '0' || sectorStr[i] > '9' {
			return day04Room{}, fmt.Errorf("y2016 day04: line %d invalid sector ID %q", lineNum, sectorStr)
		}
	}

	sectorID, err := strconv.ParseInt(sectorStr, 10, 64)
	if err != nil {
		return day04Room{}, fmt.Errorf("y2016 day04: line %d sector ID: %w", lineNum, err)
	}

	if name == "" || name[0] == '-' || name[len(name)-1] == '-' {
		return day04Room{}, fmt.Errorf("y2016 day04: line %d invalid dash placement in room name", lineNum)
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == '-' {
			if name[i-1] == '-' {
				return day04Room{}, fmt.Errorf("y2016 day04: line %d consecutive dashes in room name", lineNum)
			}
			continue
		}
		if !isLowerASCII(c) {
			return day04Room{}, fmt.Errorf("y2016 day04: line %d invalid character %q in room name", lineNum, c)
		}
	}

	return day04Room{
		name:     name,
		sectorID: sectorID,
		checksum: checksum,
	}, nil
}

func parseDay04Rooms(input string) ([]day04Room, error) {
	rawLines := strings.Split(input, "\n")
	rooms := make([]day04Room, 0, len(rawLines))

	for i, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		room, err := parseDay04Room(i+1, line)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}

	if len(rooms) == 0 {
		return nil, fmt.Errorf("y2016 day04: empty input")
	}

	return rooms, nil
}

func computeDay04Checksum(name string) string {
	var counts [26]int
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == '-' {
			continue
		}
		counts[c-'a']++
	}

	type letterCount struct {
		ch    byte
		count int
	}
	entries := make([]letterCount, 0, 26)
	for i, count := range counts {
		if count > 0 {
			entries = append(entries, letterCount{
				ch:    byte('a' + i),
				count: count,
			})
		}
	}

	if len(entries) < 5 {
		return ""
	}

	slices.SortFunc(entries, func(a, b letterCount) int {
		if a.count != b.count {
			return cmp.Compare(b.count, a.count)
		}
		return cmp.Compare(a.ch, b.ch)
	})

	var buf [5]byte
	for i := 0; i < 5; i++ {
		buf[i] = entries[i].ch
	}
	return string(buf[:])
}

func isRealDay04Room(room day04Room) bool {
	return computeDay04Checksum(room.name) == room.checksum
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	rooms, err := parseDay04Rooms(input)
	if err != nil {
		return "", err
	}

	var sum int64
	for i, room := range rooms {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if isRealDay04Room(room) {
			sum += room.sectorID
		}
	}

	return strconv.FormatInt(sum, 10), nil
}

func decryptDay04Name(name string, sectorID int64) string {
	shift := int(sectorID % 26)
	if shift < 0 {
		shift += 26
	}

	out := make([]byte, len(name))
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == '-' {
			out[i] = ' '
			continue
		}
		out[i] = byte('a' + (int(c-'a')+shift)%26)
	}
	return string(out)
}

func day04NorthPoleMatchTier(decrypted string) int {
	switch {
	case decrypted == "northpole object storage":
		return 1
	case strings.Contains(decrypted, "northpole") && strings.Contains(decrypted, "object"):
		return 2
	case strings.Contains(decrypted, "north") && strings.Contains(decrypted, "pole") && strings.Contains(decrypted, "object"):
		return 3
	case strings.Contains(decrypted, "northpole"):
		return 4
	default:
		return 0
	}
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	rooms, err := parseDay04Rooms(input)
	if err != nil {
		return "", err
	}

	bestTier := 0
	var bestSectorID int64
	for i, room := range rooms {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if !isRealDay04Room(room) {
			continue
		}

		tier := day04NorthPoleMatchTier(decryptDay04Name(room.name, room.sectorID))
		if tier == 1 {
			return strconv.FormatInt(room.sectorID, 10), nil
		}
		if tier > 0 && (bestTier == 0 || tier < bestTier) {
			bestTier = tier
			bestSectorID = room.sectorID
		}
	}

	if bestTier == 0 {
		return "", fmt.Errorf("y2016 day04: northpole object storage room not found")
	}
	return strconv.FormatInt(bestSectorID, 10), nil
}
