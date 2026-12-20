package web

import (
	"math"
	"testing"
	"time"
)

func TestFormatUnixPacific(t *testing.T) {
	tests := []struct {
		name    string
		unixSec int64
		want    string
	}{
		{name: "zero", unixSec: 0, want: "—"},
		{name: "negative_one", unixSec: -1, want: "—"},
		{name: "negative_one_day", unixSec: -86400, want: "—"},
		{name: "pst_and_day_rollover", unixSec: 1796707053, want: "2026-12-07 21:17:33 PST"},
		{name: "pdt_summer", unixSec: 1783545453, want: "2026-07-08 14:17:33 PDT"},
		{name: "dst_spring_forward_before", unixSec: 1772963999, want: "2026-03-08 01:59:59 PST"},
		{name: "dst_spring_forward_after", unixSec: 1772964000, want: "2026-03-08 03:00:00 PDT"},
		{name: "dst_fall_back_pdt", unixSec: 1793521800, want: "2026-11-01 01:30:00 PDT"},
		{name: "dst_fall_back_pst", unixSec: 1793525400, want: "2026-11-01 01:30:00 PST"},
		{name: "year_rollover", unixSec: 1767236400, want: "2025-12-31 19:00:00 PST"},
		{name: "month_rollover", unixSec: 1772330400, want: "2026-02-28 18:00:00 PST"},
		{name: "historical_2015_winter_pst", unixSec: 1448946000, want: "2015-11-30 21:00:00 PST"},
		{name: "historical_2015_summer_pdt", unixSec: 1436988600, want: "2015-07-15 12:30:00 PDT"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatUnixPacific(tc.unixSec); got != tc.want {
				t.Errorf("FormatUnixPacific(%d) = %q, want %q", tc.unixSec, got, tc.want)
			}
		})
	}
}

func TestFormatUnixISO(t *testing.T) {
	tests := []struct {
		name    string
		unixSec int64
		want    string
	}{
		{name: "zero", unixSec: 0, want: ""},
		{name: "negative_one", unixSec: -1, want: ""},
		{name: "negative_one_day", unixSec: -86400, want: ""},
		{name: "utc_timestamp", unixSec: 1796707053, want: "2026-12-08T05:17:33Z"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatUnixISO(tc.unixSec); got != tc.want {
				t.Errorf("formatUnixISO(%d) = %q, want %q", tc.unixSec, got, tc.want)
			}
		})
	}
}

func TestFormatUnixPacificDate(t *testing.T) {
	tests := []struct {
		name    string
		unixSec int64
		want    string
	}{
		{name: "zero", unixSec: 0, want: "—"},
		{name: "negative_one", unixSec: -1, want: "—"},
		{name: "negative_one_day", unixSec: -86400, want: "—"},
		{name: "pst_and_day_rollover", unixSec: 1796707053, want: "2026-12-07"},
		{name: "pst_rollover_before_midnight", unixSec: time.Date(2026, time.December, 8, 7, 59, 59, 0, time.UTC).Unix(), want: "2026-12-07"},
		{name: "pst_rollover_midnight", unixSec: time.Date(2026, time.December, 8, 8, 0, 0, 0, time.UTC).Unix(), want: "2026-12-08"},
		{name: "pdt_rollover_before_midnight", unixSec: time.Date(2026, time.July, 9, 6, 59, 59, 0, time.UTC).Unix(), want: "2026-07-08"},
		{name: "pdt_rollover_midnight", unixSec: time.Date(2026, time.July, 9, 7, 0, 0, 0, time.UTC).Unix(), want: "2026-07-09"},
		{name: "dst_spring_forward_before", unixSec: 1772963999, want: "2026-03-08"},
		{name: "dst_spring_forward_after", unixSec: 1772964000, want: "2026-03-08"},
		{name: "dst_fall_back_pdt", unixSec: 1793521800, want: "2026-11-01"},
		{name: "dst_fall_back_pst", unixSec: 1793525400, want: "2026-11-01"},
		{name: "year_rollover", unixSec: 1767236400, want: "2025-12-31"},
		{name: "max_predicted_unix", unixSec: maxPredictedUnix, want: "9999-12-31"},
		{name: "max_predicted_unix_plus_one", unixSec: maxPredictedUnix + 1, want: "—"},
		{name: "max_int64_overflow", unixSec: math.MaxInt64, want: "—"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatUnixPacificDate(tc.unixSec); got != tc.want {
				t.Errorf("FormatUnixPacificDate(%d) = %q, want %q", tc.unixSec, got, tc.want)
			}
		})
	}
}

func TestFormatPace(t *testing.T) {
	tests := []struct {
		name        string
		paceSeconds float64
		want        string
	}{
		{name: "zero", paceSeconds: 0, want: "—"},
		{name: "negative_one", paceSeconds: -1, want: "—"},
		{name: "negative_sixty", paceSeconds: -60, want: "—"},
		{name: "nan", paceSeconds: math.NaN(), want: "—"},
		{name: "pos_inf", paceSeconds: math.Inf(1), want: "—"},
		{name: "neg_inf", paceSeconds: math.Inf(-1), want: "—"},
		{name: "sub_minute_half", paceSeconds: 0.5, want: "<1m/star"},
		{name: "sub_minute_30", paceSeconds: 30, want: "<1m/star"},
		{name: "sub_minute_59_6", paceSeconds: 59.6, want: "<1m/star"},
		{name: "exact_minute", paceSeconds: 60, want: "1m/star"},
		{name: "minutes_45", paceSeconds: 2700, want: "45m/star"},
		{name: "minutes_59", paceSeconds: 3599, want: "59m/star"},
		{name: "hour_rounding_boundary", paceSeconds: 3599.6, want: "1h 0m/star"},
		{name: "exact_hour", paceSeconds: 3600, want: "1h 0m/star"},
		{name: "hours_and_minutes", paceSeconds: 8100, want: "2h 15m/star"},
		{name: "almost_day", paceSeconds: 86399, want: "23h 59m/star"},
		{name: "day_rounding_boundary", paceSeconds: 86399.6, want: "1d 0h/star"},
		{name: "exact_day", paceSeconds: 86400, want: "1d 0h/star"},
		{name: "days_and_hours", paceSeconds: 97200, want: "1d 3h/star"},
		{name: "multi_days_and_hours", paceSeconds: 266400, want: "3d 2h/star"},
		{name: "max_int64_overflow", paceSeconds: float64(math.MaxInt64), want: "—"},
		{name: "max_float64_overflow", paceSeconds: math.MaxFloat64, want: "—"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatPace(tc.paceSeconds); got != tc.want {
				t.Errorf("FormatPace(%v) = %q, want %q", tc.paceSeconds, got, tc.want)
			}
		})
	}
}

func TestFormatAttempts(t *testing.T) {
	tests := []struct {
		name     string
		attempts int64
		want     string
	}{
		{name: "negative", attempts: -1, want: "—"},
		{name: "zero", attempts: 0, want: "—"},
		{name: "one_singular", attempts: 1, want: "1 attempt"},
		{name: "two_plural", attempts: 2, want: "2 attempts"},
		{name: "many", attempts: 412, want: "412 attempts"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatAttempts(tc.attempts); got != tc.want {
				t.Errorf("FormatAttempts(%d) = %q, want %q", tc.attempts, got, tc.want)
			}
		})
	}
}

func TestFormatAverageAttempts(t *testing.T) {
	tests := []struct {
		name string
		avg  float64
		want string
	}{
		{name: "zero", avg: 0, want: "—"},
		{name: "negative", avg: -1, want: "—"},
		{name: "nan", avg: math.NaN(), want: "—"},
		{name: "pos_inf", avg: math.Inf(1), want: "—"},
		{name: "neg_inf", avg: math.Inf(-1), want: "—"},
		{name: "exact_one", avg: 1.0, want: "1.00"},
		{name: "one_point_five", avg: 1.5, want: "1.50"},
		{name: "repeating", avg: 2.3333, want: "2.33"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatAverageAttempts(tc.avg); got != tc.want {
				t.Errorf("FormatAverageAttempts(%v) = %q, want %q", tc.avg, got, tc.want)
			}
		})
	}
}

func TestFormatFirstTryPct(t *testing.T) {
	tests := []struct {
		name string
		pct  float64
		want string
	}{
		{name: "negative", pct: -0.1, want: "—"},
		{name: "over_100", pct: 100.1, want: "—"},
		{name: "nan", pct: math.NaN(), want: "—"},
		{name: "pos_inf", pct: math.Inf(1), want: "—"},
		{name: "neg_inf", pct: math.Inf(-1), want: "—"},
		{name: "zero", pct: 0.0, want: "0.0%"},
		{name: "fifty", pct: 50.0, want: "50.0%"},
		{name: "decimal", pct: 94.24, want: "94.2%"},
		{name: "hundred", pct: 100.0, want: "100.0%"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatFirstTryPct(tc.pct); got != tc.want {
				t.Errorf("FormatFirstTryPct(%v) = %q, want %q", tc.pct, got, tc.want)
			}
		})
	}
}

func TestComputeAttemptStats(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		got := computeAttemptStats(nil)
		if got.CountedSolutions != 0 || got.FirstTryCount != 0 {
			t.Fatalf("empty stats counts = (%d, %d), want (0, 0)", got.CountedSolutions, got.FirstTryCount)
		}
		if got.TotalAttempts != nil || got.AverageAttempts != nil || got.FirstTryPct != nil {
			t.Fatalf("empty stats pointers = (%v, %v, %v), want all nil", got.TotalAttempts, got.AverageAttempts, got.FirstTryPct)
		}
		if got.TotalDisplay != "—" || got.AverageDisplay != "—" || got.FirstTryDisplay != "—" {
			t.Fatalf("empty stats displays = (%q, %q, %q), want all —", got.TotalDisplay, got.AverageDisplay, got.FirstTryDisplay)
		}
	})

	t.Run("ignores_zero_and_negative", func(t *testing.T) {
		got := computeAttemptStats([]int32{0, -3, 0})
		if got.CountedSolutions != 0 || got.TotalAttempts != nil || got.TotalDisplay != "—" || got.AverageDisplay != "—" || got.FirstTryDisplay != "—" {
			t.Fatalf("zero/negative stats = %+v, want empty — stats", got)
		}
	})

	t.Run("mix_1_1_4", func(t *testing.T) {
		got := computeAttemptStats([]int32{0, 1, -1, 1, 4})
		if got.CountedSolutions != 3 {
			t.Fatalf("CountedSolutions = %d, want 3", got.CountedSolutions)
		}
		if got.TotalAttempts == nil || *got.TotalAttempts != 6 {
			t.Fatalf("TotalAttempts = %v, want 6", got.TotalAttempts)
		}
		if got.TotalDisplay != "6 attempts" {
			t.Fatalf("TotalDisplay = %q, want %q", got.TotalDisplay, "6 attempts")
		}
		if got.AverageAttempts == nil || math.Abs(*got.AverageAttempts-2.0) > 1e-9 {
			t.Fatalf("AverageAttempts = %v, want 2.0", got.AverageAttempts)
		}
		if got.AverageDisplay != "2.00" {
			t.Fatalf("AverageDisplay = %q, want %q", got.AverageDisplay, "2.00")
		}
		if got.FirstTryCount != 2 {
			t.Fatalf("FirstTryCount = %d, want 2", got.FirstTryCount)
		}
		wantPct := (2.0 / 3.0) * 100.0
		if got.FirstTryPct == nil || math.Abs(*got.FirstTryPct-wantPct) > 1e-9 {
			t.Fatalf("FirstTryPct = %v, want %v", got.FirstTryPct, wantPct)
		}
		if got.FirstTryDisplay != "66.7%" {
			t.Fatalf("FirstTryDisplay = %q, want %q", got.FirstTryDisplay, "66.7%")
		}
	})

	t.Run("single_first_try", func(t *testing.T) {
		got := computeAttemptStats([]int32{1})
		if got.TotalAttempts == nil || *got.TotalAttempts != 1 || got.TotalDisplay != "1 attempt" {
			t.Fatalf("Total = (%v, %q), want (1, %q)", got.TotalAttempts, got.TotalDisplay, "1 attempt")
		}
		if got.AverageAttempts == nil || *got.AverageAttempts != 1.0 || got.AverageDisplay != "1.00" {
			t.Fatalf("Average = (%v, %q), want (1.0, %q)", got.AverageAttempts, got.AverageDisplay, "1.00")
		}
		if got.FirstTryCount != 1 || got.FirstTryPct == nil || *got.FirstTryPct != 100.0 || got.FirstTryDisplay != "100.0%" {
			t.Fatalf("FirstTry = (%d, %v, %q), want (1, 100.0, %q)", got.FirstTryCount, got.FirstTryPct, got.FirstTryDisplay, "100.0%")
		}
	})
}
