package puzzle

import (
	"testing"
	"time"
)

func TestReleaseTime(t *testing.T) {
	nyLoc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("LoadLocation failed: %v", err)
	}

	cases := []struct {
		name    string
		year    int32
		day     int32
		wantUTC time.Time
	}{
		{
			name:    "2025 day 1",
			year:    2025,
			day:     1,
			wantUTC: time.Date(2025, time.December, 1, 5, 0, 0, 0, time.UTC),
		},
		{
			name:    "2024 day 25",
			year:    2024,
			day:     25,
			wantUTC: time.Date(2024, time.December, 25, 5, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ReleaseTime(tc.year, tc.day)
			if !got.Equal(tc.wantUTC) {
				t.Fatalf("ReleaseTime(%d, %d) = %v, want %v", tc.year, tc.day, got, tc.wantUTC)
			}
			wantNY := time.Date(int(tc.year), time.December, int(tc.day), 0, 0, 0, 0, nyLoc)
			if got.Location().String() != nyLoc.String() || !got.Equal(wantNY) {
				t.Fatalf("ReleaseTime(%d, %d) location/time = %v (%s), want %v (%s)",
					tc.year, tc.day, got, got.Location(), wantNY, nyLoc)
			}
		})
	}
}

func TestIsEligibleAt(t *testing.T) {
	nyLoc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("LoadLocation failed: %v", err)
	}

	cases := []struct {
		name string
		year int32
		day  int32
		now  time.Time
		want bool
	}{
		{
			name: "2025-12-01 00:00:00 EST blocks 2025 day 1",
			year: 2025,
			day:  1,
			now:  time.Date(2025, time.December, 1, 0, 0, 0, 0, nyLoc),
			want: false,
		},
		{
			name: "2025-12-01 00:00:00 EST allows 2024 day 25",
			year: 2024,
			day:  25,
			now:  time.Date(2025, time.December, 1, 0, 0, 0, 0, nyLoc),
			want: true,
		},
		{
			name: "2025-12-01 23:59:59 EST blocks 2025 day 1",
			year: 2025,
			day:  1,
			now:  time.Date(2025, time.December, 1, 23, 59, 59, 0, nyLoc),
			want: false,
		},
		{
			name: "2025-12-02 00:00:00 EST exact 24h boundary allows 2025 day 1",
			year: 2025,
			day:  1,
			now:  time.Date(2025, time.December, 2, 0, 0, 0, 0, nyLoc),
			want: true,
		},
		{
			name: "2025-12-02 00:00:00 UTC (19:00 EST Dec 1) blocks 2025 day 1",
			year: 2025,
			day:  1,
			now:  time.Date(2025, time.December, 2, 0, 0, 0, 0, time.UTC),
			want: false,
		},
		{
			name: "2025-12-02 05:00:00 UTC (00:00 EST Dec 2) allows 2025 day 1",
			year: 2025,
			day:  1,
			now:  time.Date(2025, time.December, 2, 5, 0, 0, 0, time.UTC),
			want: true,
		},
		{
			name: "2025-12-13 00:00:00 EST allows 2025 day 12",
			year: 2025,
			day:  12,
			now:  time.Date(2025, time.December, 13, 0, 0, 0, 0, nyLoc),
			want: true,
		},
		{
			name: "2025-12-13 00:00:00 EST blocks 2025 day 13 (12-day cap)",
			year: 2025,
			day:  13,
			now:  time.Date(2025, time.December, 13, 0, 0, 0, 0, nyLoc),
			want: false,
		},
		{
			name: "2026-01-01 EST blocks year 2014",
			year: 2014,
			day:  1,
			now:  time.Date(2026, time.January, 1, 0, 0, 0, 0, nyLoc),
			want: false,
		},
		{
			name: "2026-01-01 EST blocks 2015 day 0",
			year: 2015,
			day:  0,
			now:  time.Date(2026, time.January, 1, 0, 0, 0, 0, nyLoc),
			want: false,
		},
		{
			name: "2026-01-01 EST blocks 2024 day 26",
			year: 2024,
			day:  26,
			now:  time.Date(2026, time.January, 1, 0, 0, 0, 0, nyLoc),
			want: false,
		},
		{
			name: "2026-01-01 EST blocks 2025 day 13",
			year: 2025,
			day:  13,
			now:  time.Date(2026, time.January, 1, 0, 0, 0, 0, nyLoc),
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsEligibleAt(tc.year, tc.day, tc.now); got != tc.want {
				t.Fatalf("IsEligibleAt(%d, %d, %v) = %v, want %v", tc.year, tc.day, tc.now, got, tc.want)
			}
		})
	}
}

func TestLatestEligibleYear(t *testing.T) {
	nyLoc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatalf("LoadLocation failed: %v", err)
	}

	cases := []struct {
		name string
		now  time.Time
		want int32
	}{
		{
			name: "2025-12-01 00:00:00 EST",
			now:  time.Date(2025, time.December, 1, 0, 0, 0, 0, nyLoc),
			want: 2024,
		},
		{
			name: "2025-12-01 23:59:59 EST",
			now:  time.Date(2025, time.December, 1, 23, 59, 59, 0, nyLoc),
			want: 2024,
		},
		{
			name: "2025-12-02 00:00:00 EST",
			now:  time.Date(2025, time.December, 2, 0, 0, 0, 0, nyLoc),
			want: 2025,
		},
		{
			name: "2025-12-02 00:00:00 UTC",
			now:  time.Date(2025, time.December, 2, 0, 0, 0, 0, time.UTC),
			want: 2024,
		},
		{
			name: "2026-01-01 00:00:00 UTC",
			now:  time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			want: 2025,
		},
		{
			name: "2026-06-15 12:00:00 EST",
			now:  time.Date(2026, time.June, 15, 12, 0, 0, 0, nyLoc),
			want: 2025,
		},
		{
			name: "2015-12-01 23:59:59 EST",
			now:  time.Date(2015, time.December, 1, 23, 59, 59, 0, nyLoc),
			want: 2014,
		},
		{
			name: "2015-12-02 00:00:00 EST",
			now:  time.Date(2015, time.December, 2, 0, 0, 0, 0, nyLoc),
			want: 2015,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := LatestEligibleYear(tc.now); got != tc.want {
				t.Fatalf("LatestEligibleYear(%v) = %d, want %d", tc.now, got, tc.want)
			}
		})
	}
}
