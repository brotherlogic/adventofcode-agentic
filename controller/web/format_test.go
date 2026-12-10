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
