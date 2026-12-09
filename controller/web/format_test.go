package web

import "testing"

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
