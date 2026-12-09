package y2018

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
	registry.Register(2018, 4, 1, solveDay04Part1)
	registry.Register(2018, 4, 2, solveDay04Part2)
}

type day04EventKind int

const (
	day04WakeUp day04EventKind = iota
	day04BeginShift
	day04FallAsleep
)

type day04Record struct {
	year    int
	month   int
	day     int
	hour    int
	minute  int
	kind    day04EventKind
	guardID int
}

type day04GuardSleep struct {
	total   int
	minutes [60]int
}

func parseDay04Digits(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

func parseDay04Timestamp(ts string) (year, month, day, hour, minute int, err error) {
	if len(ts) != 16 || ts[4] != '-' || ts[7] != '-' || ts[10] != ' ' || ts[13] != ':' {
		return 0, 0, 0, 0, 0, fmt.Errorf("y2018 day04: malformed timestamp %q", ts)
	}

	var ok bool
	if year, ok = parseDay04Digits(ts[0:4]); !ok {
		return 0, 0, 0, 0, 0, fmt.Errorf("y2018 day04: invalid year in %q", ts)
	}
	if month, ok = parseDay04Digits(ts[5:7]); !ok || month < 1 || month > 12 {
		return 0, 0, 0, 0, 0, fmt.Errorf("y2018 day04: invalid month in %q", ts)
	}
	if day, ok = parseDay04Digits(ts[8:10]); !ok || day < 1 || day > 31 {
		return 0, 0, 0, 0, 0, fmt.Errorf("y2018 day04: invalid day in %q", ts)
	}
	if hour, ok = parseDay04Digits(ts[11:13]); !ok || hour > 23 {
		return 0, 0, 0, 0, 0, fmt.Errorf("y2018 day04: invalid hour in %q", ts)
	}
	if minute, ok = parseDay04Digits(ts[14:16]); !ok || minute > 59 {
		return 0, 0, 0, 0, 0, fmt.Errorf("y2018 day04: invalid minute in %q", ts)
	}

	return year, month, day, hour, minute, nil
}

func parseDay04Records(ctx context.Context, input string) ([]day04Record, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	records := make([]day04Record, 0, len(lines))

	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		if len(line) < 20 || line[0] != '[' || line[17] != ']' || line[18] != ' ' {
			return nil, fmt.Errorf("y2018 day04: malformed record %q", line)
		}

		year, month, day, hour, minute, err := parseDay04Timestamp(line[1:17])
		if err != nil {
			return nil, err
		}

		event := strings.TrimSpace(line[19:])
		rec := day04Record{
			year:   year,
			month:  month,
			day:    day,
			hour:   hour,
			minute: minute,
		}

		switch {
		case event == "falls asleep":
			rec.kind = day04FallAsleep
		case event == "wakes up":
			rec.kind = day04WakeUp
		case strings.HasPrefix(event, "Guard #") && strings.HasSuffix(event, " begins shift"):
			idStr := strings.TrimSuffix(strings.TrimPrefix(event, "Guard #"), " begins shift")
			guardID, ok := parseDay04Digits(idStr)
			if !ok || guardID <= 0 {
				return nil, fmt.Errorf("y2018 day04: invalid guard ID in %q", line)
			}
			rec.kind = day04BeginShift
			rec.guardID = guardID
		default:
			return nil, fmt.Errorf("y2018 day04: unknown event in %q", line)
		}

		records = append(records, rec)
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("y2018 day04: empty input")
	}

	slices.SortFunc(records, func(a, b day04Record) int {
		if c := cmp.Compare(a.year, b.year); c != 0 {
			return c
		}
		if c := cmp.Compare(a.month, b.month); c != 0 {
			return c
		}
		if c := cmp.Compare(a.day, b.day); c != 0 {
			return c
		}
		if c := cmp.Compare(a.hour, b.hour); c != 0 {
			return c
		}
		if c := cmp.Compare(a.minute, b.minute); c != 0 {
			return c
		}
		return cmp.Compare(a.kind, b.kind)
	})

	return records, nil
}

func buildDay04SleepStats(ctx context.Context, records []day04Record) (map[int]*day04GuardSleep, error) {
	stats := make(map[int]*day04GuardSleep)
	currentGuard := 0
	asleep := false
	var sleepRec day04Record

	for i, rec := range records {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		switch rec.kind {
		case day04BeginShift:
			if asleep {
				return nil, fmt.Errorf("y2018 day04: guard #%d still asleep before guard #%d begins shift", currentGuard, rec.guardID)
			}
			currentGuard = rec.guardID
		case day04FallAsleep:
			if currentGuard == 0 {
				return nil, fmt.Errorf("y2018 day04: falls asleep before any guard shift")
			}
			if asleep {
				return nil, fmt.Errorf("y2018 day04: guard #%d fell asleep while already asleep", currentGuard)
			}
			if rec.hour != 0 {
				return nil, fmt.Errorf("y2018 day04: falls asleep outside midnight hour (%02d:%02d)", rec.hour, rec.minute)
			}
			asleep = true
			sleepRec = rec
		case day04WakeUp:
			if currentGuard == 0 || !asleep {
				return nil, fmt.Errorf("y2018 day04: wakes up without prior sleep")
			}
			if rec.hour != 0 {
				return nil, fmt.Errorf("y2018 day04: wakes up outside midnight hour (%02d:%02d)", rec.hour, rec.minute)
			}
			if rec.year != sleepRec.year || rec.month != sleepRec.month || rec.day != sleepRec.day {
				return nil, fmt.Errorf("y2018 day04: guard #%d woke up on different date", currentGuard)
			}
			if rec.minute < sleepRec.minute {
				return nil, fmt.Errorf("y2018 day04: wake minute %d precedes sleep minute %d", rec.minute, sleepRec.minute)
			}

			entry := stats[currentGuard]
			if entry == nil {
				entry = &day04GuardSleep{}
				stats[currentGuard] = entry
			}
			for m := sleepRec.minute; m < rec.minute; m++ {
				entry.minutes[m]++
				entry.total++
			}
			asleep = false
		}
	}

	if asleep {
		return nil, fmt.Errorf("y2018 day04: guard #%d unclosed sleep at end of input", currentGuard)
	}

	return stats, nil
}

func loadDay04SleepStats(ctx context.Context, input string) (map[int]*day04GuardSleep, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	records, err := parseDay04Records(ctx, input)
	if err != nil {
		return nil, err
	}

	return buildDay04SleepStats(ctx, records)
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	stats, err := loadDay04SleepStats(ctx, input)
	if err != nil {
		return "", err
	}

	bestGuard := 0
	bestTotal := 0
	for guardID, stat := range stats {
		if stat.total > bestTotal || (stat.total == bestTotal && stat.total > 0 && guardID < bestGuard) {
			bestGuard = guardID
			bestTotal = stat.total
		}
	}

	if bestTotal == 0 {
		return "", fmt.Errorf("y2018 day04 part1: no sleep records found")
	}

	bestStat := stats[bestGuard]
	bestMinute := 0
	bestMinuteCount := -1
	for m := 0; m < 60; m++ {
		if bestStat.minutes[m] > bestMinuteCount {
			bestMinuteCount = bestStat.minutes[m]
			bestMinute = m
		}
	}

	return strconv.Itoa(bestGuard * bestMinute), nil
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	stats, err := loadDay04SleepStats(ctx, input)
	if err != nil {
		return "", err
	}

	bestGuard := 0
	bestMinute := 0
	bestCount := 0
	for guardID, stat := range stats {
		for m := 0; m < 60; m++ {
			count := stat.minutes[m]
			if count > bestCount || (count == bestCount && count > 0 && (guardID < bestGuard || (guardID == bestGuard && m < bestMinute))) {
				bestGuard = guardID
				bestMinute = m
				bestCount = count
			}
		}
	}

	if bestCount == 0 {
		return "", fmt.Errorf("y2018 day04 part2: no sleep records found")
	}

	return strconv.Itoa(bestGuard * bestMinute), nil
}
