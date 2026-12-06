// Package vault provides canonical pstore key builders, request coalescing,
// and eligible puzzle selection for Advent of Code state management.
package vault

import "fmt"

const (
	// KeyAuthCookie stores the serialized StoredCookieState in pstore.
	KeyAuthCookie = "adventofcode-agentic/auth/cookie"

	// KeyCalendarPrefix is the pstore key prefix for per-year StoredStarCalendar records.
	KeyCalendarPrefix = "adventofcode-agentic/aoc/calendar/"

	// KeyStuck stores the serialized StoredStuckMap in pstore.
	KeyStuck = "adventofcode-agentic/state/stuck"

	// KeyActiveIssue stores the serialized StoredActiveIssue in pstore.
	KeyActiveIssue = "adventofcode-agentic/state/active_issue"

	// KeySolutions stores the serialized StoredSolutionsMap in pstore.
	KeySolutions = "adventofcode-agentic/state/solutions"

	// KeyAttemptsPrefix is the pstore key prefix for per-puzzle StoredPuzzleAttempts records.
	KeyAttemptsPrefix = "adventofcode-agentic/state/attempts/"

	// AlertIssueTitle is the canonical GitHub alert issue title for expired cookies.
	AlertIssueTitle = "Refresh AoC session cookie"
)

// KeyCalendar returns the canonical pstore key for a year's star calendar.
func KeyCalendar(year int32) string {
	return fmt.Sprintf("%s%d", KeyCalendarPrefix, year)
}

// KeySpec returns the canonical write-once pstore key for puzzle prose.
func KeySpec(year, day, part int32) string {
	return fmt.Sprintf("adventofcode-agentic/aoc/spec/%d-%d-%d", year, day, part)
}

// KeyInput returns the canonical write-once pstore key for raw puzzle input.
func KeyInput(year, day int32) string {
	return fmt.Sprintf("adventofcode-agentic/aoc/input/%d-%d", year, day)
}

// KeyAttempts returns the canonical pstore key for a puzzle's retry attempt history.
func KeyAttempts(year, day, part int32) string {
	return fmt.Sprintf("%s%d-%d-%d", KeyAttemptsPrefix, year, day, part)
}
