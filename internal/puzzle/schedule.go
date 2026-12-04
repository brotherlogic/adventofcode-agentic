package puzzle

import (
	"fmt"
	"time"
	_ "time/tzdata" // Embed tzdata so America/New_York resolves in distroless images.
)

var nyLoc = mustLoadNYLocation()

func mustLoadNYLocation() *time.Location {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(fmt.Sprintf("puzzle: failed to load America/New_York timezone: %v", err))
	}
	return loc
}

// ReleaseTime returns the official Advent of Code puzzle release timestamp
// (00:00:00 America/New_York on December day of year).
func ReleaseTime(year, day int32) time.Time {
	return time.Date(int(year), time.December, int(day), 0, 0, 0, 0, nyLoc)
}

// IsEligibleAt reports whether (year, day) is a valid AoC puzzle day whose
// global 24-hour release buffer (ReleaseTime + 24h in America/New_York) has elapsed at now.
func IsEligibleAt(year, day int32, now time.Time) bool {
	maxDay := DaysInYear(year)
	if maxDay == 0 || day < 1 || day > maxDay {
		return false
	}
	eligibleAt := ReleaseTime(year, day).Add(24 * time.Hour)
	return !now.In(nyLoc).Before(eligibleAt)
}

// LatestEligibleYear returns the newest calendar year in America/New_York time
// that has at least Day 1 eligible at now.
func LatestEligibleYear(now time.Time) int32 {
	nyNow := now.In(nyLoc)
	year := int32(nyNow.Year())
	if IsEligibleAt(year, 1, nyNow) {
		return year
	}
	return year - 1
}
