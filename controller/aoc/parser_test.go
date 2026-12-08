package aoc

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
)

func loadTestFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func TestIsAuthenticatedHTML(t *testing.T) {
	t.Parallel()

	if IsAuthenticatedHTML(nil) {
		t.Fatal("IsAuthenticatedHTML(nil) = true, want false")
	}

	cases := []struct {
		name string
		raw  string
		want bool
	}{
		{
			name: "authenticated user div without login link",
			raw:  `<html><body><header><div class="user">brotherlogic-automation <span class="star-count">0*</span></div></header></body></html>`,
			want: true,
		},
		{
			name: "unauthenticated with log in link",
			raw:  `<html><body><header><nav><a href="/2025/auth/login">[Log In]</a></nav></header></body></html>`,
			want: false,
		},
		{
			name: "user div plus auth login link rejected",
			raw:  `<html><body><header><a href="/2025/auth/login">[Log In]</a><div class="user">fake</div></header></body></html>`,
			want: false,
		},
		{
			name: "user div plus [Log In] text link rejected",
			raw:  `<html><body><header><a href="/login"> [Log In] </a><div class="user">fake</div></header></body></html>`,
			want: false,
		},
		{
			name: "missing user div",
			raw:  `<html><body><header><div class="username">nobody</div></header></body></html>`,
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			doc, err := html.Parse(strings.NewReader(tc.raw))
			if err != nil {
				t.Fatalf("html.Parse: %v", err)
			}
			if got := IsAuthenticatedHTML(doc); got != tc.want {
				t.Fatalf("IsAuthenticatedHTML() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseEventsHTML(t *testing.T) {
	t.Parallel()

	t.Run("fresh events 2015-2025 with zero stars", func(t *testing.T) {
		t.Parallel()
		raw := loadTestFixture(t, "events_fresh.html")
		got, err := ParseEventsHTML(raw)
		if err != nil {
			t.Fatalf("ParseEventsHTML(events_fresh.html) failed: %v", err)
		}
		if len(got.YearStars) != 11 {
			t.Fatalf("len(YearStars) = %d, want 11: %+v", len(got.YearStars), got.YearStars)
		}
		for year := int32(2015); year <= 2025; year++ {
			stars, ok := got.YearStars[year]
			if !ok {
				t.Fatalf("missing year %d in YearStars", year)
			}
			if stars != 0 {
				t.Fatalf("YearStars[%d] = %d, want 0", year, stars)
			}
		}
	})

	t.Run("partial stars across 25-day and 12-day eras", func(t *testing.T) {
		t.Parallel()
		raw := loadTestFixture(t, "events_partial.html")
		got, err := ParseEventsHTML(raw)
		if err != nil {
			t.Fatalf("ParseEventsHTML(events_partial.html) failed: %v", err)
		}
		want := map[int32]int32{
			2015: 50,
			2016: 12,
			2017: 0,
			2018: 0,
			2019: 0,
			2020: 0,
			2021: 0,
			2022: 0,
			2023: 0,
			2024: 1,
			2025: 7,
		}
		if len(got.YearStars) != len(want) {
			t.Fatalf("len(YearStars) = %d, want %d", len(got.YearStars), len(want))
		}
		for y, wantStars := range want {
			if got.YearStars[y] != wantStars {
				t.Fatalf("YearStars[%d] = %d, want %d", y, got.YearStars[y], wantStars)
			}
		}
	})

	t.Run("unauthenticated events returns ErrAuthExpired", func(t *testing.T) {
		t.Parallel()
		raw := loadTestFixture(t, "events_unauthenticated.html")
		if _, err := ParseEventsHTML(raw); !errors.Is(err, ErrAuthExpired) {
			t.Fatalf("ParseEventsHTML(unauth) = %v, want ErrAuthExpired", err)
		}
	})

	t.Run("empty or malformed authenticated events returns ErrParseFailed", func(t *testing.T) {
		t.Parallel()
		if _, err := ParseEventsHTML(nil); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseEventsHTML(nil) = %v, want ErrParseFailed", err)
		}
		malformed := []byte(`<html><body><div class="user">u</div><main><p>no events</p></main></body></html>`)
		if _, err := ParseEventsHTML(malformed); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseEventsHTML(malformed) = %v, want ErrParseFailed", err)
		}
	})
}

func TestParseCalendarHTML(t *testing.T) {
	t.Parallel()

	t.Run("2015 25-day calendar", func(t *testing.T) {
		t.Parallel()
		raw := loadTestFixture(t, "calendar_2015_25days.html")
		cal, err := ParseCalendarHTML(2015, raw)
		if err != nil {
			t.Fatalf("ParseCalendarHTML(2015) failed: %v", err)
		}
		if cal.Year != 2015 {
			t.Fatalf("cal.Year = %d, want 2015", cal.Year)
		}
		if len(cal.Stars) != 25 {
			t.Fatalf("len(cal.Stars) = %d, want 25", len(cal.Stars))
		}
		want := map[int32]int32{1: 2, 2: 2, 3: 1, 4: 0, 25: 0}
		for day := int32(1); day <= 25; day++ {
			gotStars, ok := cal.Stars[day]
			if !ok {
				t.Fatalf("day %d missing from StarCalendar", day)
			}
			expected := want[day]
			if gotStars != expected {
				t.Fatalf("cal.Stars[%d] = %d, want %d", day, gotStars, expected)
			}
		}
	})

	t.Run("2025 12-day calendar", func(t *testing.T) {
		t.Parallel()
		raw := loadTestFixture(t, "calendar_2025_12days.html")
		cal, err := ParseCalendarHTML(2025, raw)
		if err != nil {
			t.Fatalf("ParseCalendarHTML(2025) failed: %v", err)
		}
		if cal.Year != 2025 {
			t.Fatalf("cal.Year = %d, want 2025", cal.Year)
		}
		if len(cal.Stars) != 12 {
			t.Fatalf("len(cal.Stars) = %d, want 12", len(cal.Stars))
		}
		if cal.Stars[1] != 2 || cal.Stars[2] != 1 {
			t.Fatalf("unexpected early stars: day1=%d day2=%d", cal.Stars[1], cal.Stars[2])
		}
		for day := int32(3); day <= 12; day++ {
			if cal.Stars[day] != 0 {
				t.Fatalf("cal.Stars[%d] = %d, want 0", day, cal.Stars[day])
			}
		}
	})

	t.Run("unauthenticated calendar returns ErrAuthExpired", func(t *testing.T) {
		t.Parallel()
		raw := loadTestFixture(t, "day_unauthenticated.html")
		if _, err := ParseCalendarHTML(2015, raw); !errors.Is(err, ErrAuthExpired) {
			t.Fatalf("ParseCalendarHTML(unauth) = %v, want ErrAuthExpired", err)
		}
	})

	t.Run("missing calendar or invalid year returns ErrParseFailed", func(t *testing.T) {
		t.Parallel()
		raw := loadTestFixture(t, "day_malformed.html")
		if _, err := ParseCalendarHTML(2015, raw); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseCalendarHTML(missing) = %v, want ErrParseFailed", err)
		}
		emptyCal := []byte(`<html><body><div class="user">u</div><pre class="calendar"></pre></body></html>`)
		if _, err := ParseCalendarHTML(2015, emptyCal); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseCalendarHTML(empty calendar) = %v, want ErrParseFailed", err)
		}
		if _, err := ParseCalendarHTML(2014, loadTestFixture(t, "calendar_2015_25days.html")); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseCalendarHTML(2014) = %v, want ErrParseFailed", err)
		}
	})
}

func TestParseSpecHTML(t *testing.T) {
	t.Parallel()

	t.Run("part 1 only renders clean markdown and locks part 2", func(t *testing.T) {
		t.Parallel()
		raw := loadTestFixture(t, "day_part1_only.html")
		spec, err := ParseSpecHTML(2015, 1, 1, raw)
		if err != nil {
			t.Fatalf("ParseSpecHTML(part1) failed: %v", err)
		}
		if spec.Year != 2015 || spec.Day != 1 || spec.Part != 1 {
			t.Fatalf("unexpected Spec coordinates: %+v", spec)
		}

		mustContain := []string{
			"## --- Day 1: Not Quite Lisp ---",
			"floor `0`",
			"Special symbols: <tag> & \"quoted\" and tick ``a`b``.",
			"[about](https://adventofcode.com/2015/about)",
			"- `(())` and `()()` both result in floor `0`.",
			"- `(((` and `(()(()(` both result in floor `3`.",
			"```\n  leading two spaces\n    indented four   \n  trailing two spaces  \n\nafter blank line\n```",
			"take **Santa**?",
		}
		for _, sub := range mustContain {
			if !strings.Contains(spec.Prose, sub) {
				t.Fatalf("spec prose missing %q\n--- prose ---\n%s", sub, spec.Prose)
			}
		}

		mustExclude := []string{
			"ignore-script",
			"#cccccc",
			"Sidebar chrome",
			"Footer chrome",
			"brotherlogic-automation",
			"get your puzzle input",
			"[Submit]",
		}
		for _, sub := range mustExclude {
			if strings.Contains(spec.Prose, sub) {
				t.Fatalf("spec prose leaked chrome %q\n--- prose ---\n%s", sub, spec.Prose)
			}
		}

		if _, err := ParseSpecHTML(2015, 1, 2, raw); !errors.Is(err, ErrPart2Locked) {
			t.Fatalf("ParseSpecHTML(part2 on part1-only) = %v, want ErrPart2Locked", err)
		}
	})

	t.Run("part 1 and part 2 cleanly separated", func(t *testing.T) {
		t.Parallel()
		raw := loadTestFixture(t, "day_part1_and_part2.html")

		p1, err := ParseSpecHTML(2015, 1, 1, raw)
		if err != nil {
			t.Fatalf("ParseSpecHTML(part1) failed: %v", err)
		}
		if !strings.Contains(p1.Prose, "## --- Day 1: Not Quite Lisp ---") {
			t.Fatalf("part 1 missing heading: %s", p1.Prose)
		}
		if strings.Contains(p1.Prose, "Part Two") || strings.Contains(p1.Prose, "232") {
			t.Fatalf("part 1 leaked part 2 or answer text: %s", p1.Prose)
		}

		p2, err := ParseSpecHTML(2015, 1, 2, raw)
		if err != nil {
			t.Fatalf("ParseSpecHTML(part2) failed: %v", err)
		}
		if !strings.Contains(p2.Prose, "## --- Part Two ---") {
			t.Fatalf("part 2 missing heading: %s", p2.Prose)
		}
		if !strings.Contains(p2.Prose, "**position**") || !strings.Contains(p2.Prose, "- `()())` causes him") {
			t.Fatalf("part 2 missing expected body: %s", p2.Prose)
		}
		if strings.Contains(p2.Prose, "Day 1: Not Quite Lisp") || strings.Contains(p2.Prose, "232") || strings.Contains(p2.Prose, "[Submit]") {
			t.Fatalf("part 2 leaked part 1, answer, or form: %s", p2.Prose)
		}
	})

	t.Run("unauthenticated and malformed", func(t *testing.T) {
		t.Parallel()
		if _, err := ParseSpecHTML(2015, 1, 1, loadTestFixture(t, "day_unauthenticated.html")); !errors.Is(err, ErrAuthExpired) {
			t.Fatalf("ParseSpecHTML(unauth) = %v, want ErrAuthExpired", err)
		}
		if _, err := ParseSpecHTML(2015, 1, 1, loadTestFixture(t, "day_malformed.html")); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseSpecHTML(malformed) = %v, want ErrParseFailed", err)
		}
		if _, err := ParseSpecHTML(2015, 1, 1, nil); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseSpecHTML(nil) = %v, want ErrParseFailed", err)
		}
		if _, err := ParseSpecHTML(2015, 1, 3, loadTestFixture(t, "day_part1_only.html")); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseSpecHTML(part=3) = %v, want ErrParseFailed", err)
		}
	})
}

func TestParseSubmitHTML(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		fixture     string
		wantOutcome SubmitOutcome
		wantWait    time.Duration
		wantContain string
	}{
		{
			name:        "correct",
			fixture:     "submit_correct.html",
			wantOutcome: OutcomeCorrect,
			wantWait:    0,
			wantContain: "That's the right answer!",
		},
		{
			name:        "final day part 2 completion",
			fixture:     "submit_final_day_part2.html",
			wantOutcome: OutcomeCorrect,
			wantWait:    0,
			wantContain: "You've finished every puzzle in Advent of Code",
		},
		{
			name:        "too high with one minute wait",
			fixture:     "submit_too_high.html",
			wantOutcome: OutcomeTooHigh,
			wantWait:    time.Minute,
			wantContain: "your answer is too high",
		},
		{
			name:        "too low with 5 minutes wait",
			fixture:     "submit_too_low.html",
			wantOutcome: OutcomeTooLow,
			wantWait:    5 * time.Minute,
			wantContain: "your answer is too low",
		},
		{
			name:        "wrong without explicit wait defaults to 60s",
			fixture:     "submit_wrong.html",
			wantOutcome: OutcomeWrong,
			wantWait:    DefaultSubmitCooldown,
			wantContain: "That's not the right answer.",
		},
		{
			name:        "wrong with 1m 23s wait",
			fixture:     "submit_wrong_wait_1m23s.html",
			wantOutcome: OutcomeWrong,
			wantWait:    83 * time.Second,
			wantContain: "You have 1m 23s left to wait.",
		},
		{
			name:        "rate limited with 42s wait",
			fixture:     "submit_rate_limited.html",
			wantOutcome: OutcomeRateLimited,
			wantWait:    42 * time.Second,
			wantContain: "You gave an answer too recently",
		},
		{
			name:        "already solved",
			fixture:     "submit_already_solved.html",
			wantOutcome: OutcomeAlreadySolved,
			wantWait:    0,
			wantContain: "Did you already complete it?",
		},
		{
			name:        "unauthenticated returns OutcomeAuthExpired",
			fixture:     "submit_unauthenticated.html",
			wantOutcome: OutcomeAuthExpired,
			wantWait:    0,
			wantContain: "To play, please identify yourself",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			raw := loadTestFixture(t, tc.fixture)
			got, err := ParseSubmitHTML(raw)
			if err != nil {
				t.Fatalf("ParseSubmitHTML(%s) failed: %v", tc.fixture, err)
			}
			if got.Outcome != tc.wantOutcome {
				t.Fatalf("Outcome = %q, want %q", got.Outcome, tc.wantOutcome)
			}
			if got.WaitDuration != tc.wantWait {
				t.Fatalf("WaitDuration = %v, want %v", got.WaitDuration, tc.wantWait)
			}
			if !strings.Contains(got.RawMessage, tc.wantContain) {
				t.Fatalf("RawMessage = %q, want substring %q", got.RawMessage, tc.wantContain)
			}
		})
	}

	t.Run("standalone already completed phrase and default rate limit cooldown", func(t *testing.T) {
		t.Parallel()
		alreadyHTML := []byte(`<html><body><div class="user">u</div><main><article><p>Did you already complete it?</p></article></main></body></html>`)
		got, err := ParseSubmitHTML(alreadyHTML)
		if err != nil {
			t.Fatalf("ParseSubmitHTML(already) failed: %v", err)
		}
		if got.Outcome != OutcomeAlreadySolved {
			t.Fatalf("Outcome = %q, want %q", got.Outcome, OutcomeAlreadySolved)
		}

		rateHTML := []byte(`<html><body><div class="user">u</div><main><article><p>You gave an answer too recently; please try again later.</p></article></main></body></html>`)
		gotRate, err := ParseSubmitHTML(rateHTML)
		if err != nil {
			t.Fatalf("ParseSubmitHTML(rate) failed: %v", err)
		}
		if gotRate.Outcome != OutcomeRateLimited || gotRate.WaitDuration != DefaultSubmitCooldown {
			t.Fatalf("got = %+v, want OutcomeRateLimited with %v", gotRate, DefaultSubmitCooldown)
		}
	})

	t.Run("malformed, empty, and missing article return ErrParseFailed", func(t *testing.T) {
		t.Parallel()
		if _, err := ParseSubmitHTML(loadTestFixture(t, "submit_malformed.html")); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseSubmitHTML(submit_malformed.html) = %v, want ErrParseFailed", err)
		}
		if _, err := ParseSubmitHTML(nil); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseSubmitHTML(nil) = %v, want ErrParseFailed", err)
		}
		if _, err := ParseSubmitHTML([]byte("   \n\t ")); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseSubmitHTML(blank) = %v, want ErrParseFailed", err)
		}
		noArticle := []byte(`<html><body><div class="user">u</div><main><p>No article tag</p></main></body></html>`)
		if _, err := ParseSubmitHTML(noArticle); !errors.Is(err, ErrParseFailed) {
			t.Fatalf("ParseSubmitHTML(noArticle) = %v, want ErrParseFailed", err)
		}
	})
}

func TestParseWaitDuration(t *testing.T) {
	t.Parallel()

	cases := []struct {
		text   string
		want   time.Duration
		wantOK bool
	}{
		{text: "You have 1m 23s left to wait.", want: 83 * time.Second, wantOK: true},
		{text: "You have 42s left to wait.", want: 42 * time.Second, wantOK: true},
		{text: "You have 4m left to wait.", want: 4 * time.Minute, wantOK: true},
		{text: "Please wait one minute before trying again.", want: time.Minute, wantOK: true},
		{text: "Please wait 5 minutes before trying again.", want: 5 * time.Minute, wantOK: true},
		{text: "Please wait 1 minute", want: time.Minute, wantOK: true},
		{text: "Please wait 30 seconds before trying again.", want: 30 * time.Second, wantOK: true},
		{text: "Wait 1 second.", want: time.Second, wantOK: true},
		{text: "You have 0s left to wait.", want: 0, wantOK: false},
		{text: "That's not the right answer.", want: 0, wantOK: false},
	}

	for _, tc := range cases {
		got, ok := parseWaitDuration(tc.text)
		if got != tc.want || ok != tc.wantOK {
			t.Fatalf("parseWaitDuration(%q) = (%v, %v), want (%v, %v)", tc.text, got, ok, tc.want, tc.wantOK)
		}
	}
}
