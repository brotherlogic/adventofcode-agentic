package vault

import "testing"

func TestCanonicalKeysAndConstants(t *testing.T) {
	if KeyAuthCookie != "adventofcode-agentic/auth/cookie" {
		t.Errorf("KeyAuthCookie = %q, want %q", KeyAuthCookie, "adventofcode-agentic/auth/cookie")
	}
	if KeyCalendarPrefix != "adventofcode-agentic/aoc/calendar/" {
		t.Errorf("KeyCalendarPrefix = %q, want %q", KeyCalendarPrefix, "adventofcode-agentic/aoc/calendar/")
	}
	if KeyStuck != "adventofcode-agentic/state/stuck" {
		t.Errorf("KeyStuck = %q, want %q", KeyStuck, "adventofcode-agentic/state/stuck")
	}
	if KeyActiveIssue != "adventofcode-agentic/state/active_issue" {
		t.Errorf("KeyActiveIssue = %q, want %q", KeyActiveIssue, "adventofcode-agentic/state/active_issue")
	}
	if KeySolutions != "adventofcode-agentic/state/solutions" {
		t.Errorf("KeySolutions = %q, want %q", KeySolutions, "adventofcode-agentic/state/solutions")
	}
	if KeyAttemptsPrefix != "adventofcode-agentic/state/attempts/" {
		t.Errorf("KeyAttemptsPrefix = %q, want %q", KeyAttemptsPrefix, "adventofcode-agentic/state/attempts/")
	}
	if AlertIssueTitle != "Refresh AoC session cookie" {
		t.Errorf("AlertIssueTitle = %q, want %q", AlertIssueTitle, "Refresh AoC session cookie")
	}

	if got := KeyCalendar(2015); got != "adventofcode-agentic/aoc/calendar/2015" {
		t.Errorf("KeyCalendar(2015) = %q, want %q", got, "adventofcode-agentic/aoc/calendar/2015")
	}
	if got := KeyCalendar(2025); got != "adventofcode-agentic/aoc/calendar/2025" {
		t.Errorf("KeyCalendar(2025) = %q, want %q", got, "adventofcode-agentic/aoc/calendar/2025")
	}

	if got := KeySpec(2015, 1, 1); got != "adventofcode-agentic/aoc/spec/2015-1-1" {
		t.Errorf("KeySpec(2015, 1, 1) = %q, want %q", got, "adventofcode-agentic/aoc/spec/2015-1-1")
	}
	if got := KeySpec(2025, 12, 2); got != "adventofcode-agentic/aoc/spec/2025-12-2" {
		t.Errorf("KeySpec(2025, 12, 2) = %q, want %q", got, "adventofcode-agentic/aoc/spec/2025-12-2")
	}

	if got := KeyInput(2015, 1); got != "adventofcode-agentic/aoc/input/2015-1" {
		t.Errorf("KeyInput(2015, 1) = %q, want %q", got, "adventofcode-agentic/aoc/input/2015-1")
	}
	if got := KeyInput(2025, 12); got != "adventofcode-agentic/aoc/input/2025-12" {
		t.Errorf("KeyInput(2025, 12) = %q, want %q", got, "adventofcode-agentic/aoc/input/2025-12")
	}

	if got := KeyAttempts(2015, 1, 1); got != "adventofcode-agentic/state/attempts/2015-1-1" {
		t.Errorf("KeyAttempts(2015, 1, 1) = %q, want %q", got, "adventofcode-agentic/state/attempts/2015-1-1")
	}
	if got := KeyAttempts(2025, 12, 2); got != "adventofcode-agentic/state/attempts/2025-12-2" {
		t.Errorf("KeyAttempts(2025, 12, 2) = %q, want %q", got, "adventofcode-agentic/state/attempts/2025-12-2")
	}
}
