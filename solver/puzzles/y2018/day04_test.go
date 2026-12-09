package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day04Sample = "" +
	"[1518-11-01 00:00] Guard #10 begins shift\n" +
	"[1518-11-01 00:05] falls asleep\n" +
	"[1518-11-01 00:25] wakes up\n" +
	"[1518-11-01 00:30] falls asleep\n" +
	"[1518-11-01 00:55] wakes up\n" +
	"[1518-11-01 23:58] Guard #99 begins shift\n" +
	"[1518-11-02 00:40] falls asleep\n" +
	"[1518-11-02 00:50] wakes up\n" +
	"[1518-11-03 00:05] Guard #10 begins shift\n" +
	"[1518-11-03 00:24] falls asleep\n" +
	"[1518-11-03 00:29] wakes up\n" +
	"[1518-11-04 00:02] Guard #99 begins shift\n" +
	"[1518-11-04 00:36] falls asleep\n" +
	"[1518-11-04 00:46] wakes up\n" +
	"[1518-11-05 00:03] Guard #99 begins shift\n" +
	"[1518-11-05 00:45] falls asleep\n" +
	"[1518-11-05 00:55] wakes up\n"

func TestDay04Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 4, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 4, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 4, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "full_sample_chronological",
			input: day04Sample,
			want:  "240",
		},
		{
			name: "full_sample_unsorted",
			input: "" +
				"[1518-11-04 00:46] wakes up\n" +
				"[1518-11-01 00:25] wakes up\n" +
				"[1518-11-03 00:05] Guard #10 begins shift\n" +
				"[1518-11-05 00:55] wakes up\n" +
				"[1518-11-01 23:58] Guard #99 begins shift\n" +
				"[1518-11-01 00:30] falls asleep\n" +
				"[1518-11-02 00:50] wakes up\n" +
				"[1518-11-01 00:00] Guard #10 begins shift\n" +
				"[1518-11-04 00:36] falls asleep\n" +
				"[1518-11-03 00:29] wakes up\n" +
				"[1518-11-01 00:55] wakes up\n" +
				"[1518-11-05 00:03] Guard #99 begins shift\n" +
				"[1518-11-02 00:40] falls asleep\n" +
				"[1518-11-04 00:02] Guard #99 begins shift\n" +
				"[1518-11-01 00:05] falls asleep\n" +
				"[1518-11-05 00:45] falls asleep\n" +
				"[1518-11-03 00:24] falls asleep\n",
			want: "240",
		},
		{
			name: "before_midnight_shift_start",
			input: "" +
				"[1518-11-01 23:58] Guard #42 begins shift\n" +
				"[1518-11-02 00:10] falls asleep\n" +
				"[1518-11-02 00:20] wakes up\n" +
				"[1518-11-02 23:59] Guard #42 begins shift\n" +
				"[1518-11-03 00:15] falls asleep\n" +
				"[1518-11-03 00:25] wakes up\n",
			want: "630",
		},
		{
			name: "minute_wake_boundary_exclusive",
			input: "" +
				"[1518-11-01 00:00] Guard #7 begins shift\n" +
				"[1518-11-01 00:05] falls asleep\n" +
				"[1518-11-01 00:10] wakes up\n" +
				"[1518-11-01 00:10] falls asleep\n" +
				"[1518-11-01 00:15] wakes up\n" +
				"[1518-11-02 00:00] Guard #7 begins shift\n" +
				"[1518-11-02 00:09] falls asleep\n" +
				"[1518-11-02 00:10] wakes up\n",
			want: "63",
		},
		{
			name: "guard_with_higher_single_minute_peak_but_lower_total",
			input: "" +
				"[1518-11-01 00:00] Guard #99 begins shift\n" +
				"[1518-11-01 00:40] falls asleep\n" +
				"[1518-11-01 00:45] wakes up\n" +
				"[1518-11-02 00:00] Guard #99 begins shift\n" +
				"[1518-11-02 00:40] falls asleep\n" +
				"[1518-11-02 00:45] wakes up\n" +
				"[1518-11-03 00:00] Guard #99 begins shift\n" +
				"[1518-11-03 00:40] falls asleep\n" +
				"[1518-11-03 00:45] wakes up\n" +
				"[1518-11-04 00:00] Guard #10 begins shift\n" +
				"[1518-11-04 00:00] falls asleep\n" +
				"[1518-11-04 00:20] wakes up\n" +
				"[1518-11-05 00:00] Guard #10 begins shift\n" +
				"[1518-11-05 00:15] falls asleep\n" +
				"[1518-11-05 00:25] wakes up\n",
			want: "150",
		},
		{
			name: "guard_shift_with_no_sleep",
			input: "" +
				"[1518-11-01 00:00] Guard #5 begins shift\n" +
				"[1518-11-02 00:00] Guard #8 begins shift\n" +
				"[1518-11-02 00:12] falls asleep\n" +
				"[1518-11-02 00:18] wakes up\n",
			want: "96",
		},
		{
			name: "blank_lines_and_crlf",
			input: "" +
				"  [1518-11-01 00:00] Guard #10 begins shift  \r\n" +
				"\r\n" +
				"[1518-11-01 00:05] falls asleep\r\n" +
				"[1518-11-01 00:25] wakes up\r\n" +
				"[1518-11-01 00:30] falls asleep\r\n" +
				"[1518-11-01 00:55] wakes up\r\n" +
				"[1518-11-01 23:58] Guard #99 begins shift\r\n" +
				"[1518-11-02 00:40] falls asleep\r\n" +
				"[1518-11-02 00:50] wakes up\r\n" +
				"[1518-11-03 00:05] Guard #10 begins shift\r\n" +
				"[1518-11-03 00:24] falls asleep\r\n" +
				"[1518-11-03 00:29] wakes up\r\n" +
				"[1518-11-04 00:02] Guard #99 begins shift\r\n" +
				"[1518-11-04 00:36] falls asleep\r\n" +
				"[1518-11-04 00:46] wakes up\r\n" +
				"[1518-11-05 00:03] Guard #99 begins shift\r\n" +
				"[1518-11-05 00:45] falls asleep\r\n" +
				"[1518-11-05 00:55] wakes up\r\n",
			want: "240",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay04Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 4, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_brackets", input: "1518-11-01 00:00 Guard #10 begins shift"},
		{name: "malformed_timestamp_short", input: "[1518-11-01 00] Guard #10 begins shift"},
		{name: "malformed_timestamp_month", input: "[1518-13-01 00:00] Guard #10 begins shift"},
		{name: "malformed_timestamp_hour", input: "[1518-11-01 24:00] Guard #10 begins shift"},
		{name: "malformed_timestamp_minute", input: "[1518-11-01 00:60] Guard #10 begins shift"},
		{name: "unknown_event", input: "[1518-11-01 00:00] Guard #10 eats lunch"},
		{name: "invalid_guard_id_zero", input: "[1518-11-01 00:00] Guard #0 begins shift"},
		{name: "invalid_guard_id_non_numeric", input: "[1518-11-01 00:00] Guard #abc begins shift"},
		{name: "sleep_before_any_guard", input: "[1518-11-01 00:05] falls asleep\n[1518-11-01 00:10] wakes up\n"},
		{name: "wake_without_sleep", input: "[1518-11-01 00:00] Guard #10 begins shift\n[1518-11-01 00:10] wakes up\n"},
		{name: "double_sleep", input: "[1518-11-01 00:00] Guard #10 begins shift\n[1518-11-01 00:05] falls asleep\n[1518-11-01 00:10] falls asleep\n"},
		{name: "unclosed_sleep_at_eof", input: "[1518-11-01 00:00] Guard #10 begins shift\n[1518-11-01 00:05] falls asleep\n"},
		{name: "unclosed_sleep_before_next_shift", input: "[1518-11-01 00:00] Guard #10 begins shift\n[1518-11-01 00:05] falls asleep\n[1518-11-02 00:00] Guard #20 begins shift\n"},
		{name: "sleep_outside_midnight_hour", input: "[1518-11-01 23:58] Guard #10 begins shift\n[1518-11-01 23:59] falls asleep\n[1518-11-02 00:10] wakes up\n"},
		{name: "wake_on_different_day", input: "[1518-11-01 00:00] Guard #10 begins shift\n[1518-11-01 00:05] falls asleep\n[1518-11-02 00:10] wakes up\n"},
		{name: "no_sleep_records", input: "[1518-11-01 00:00] Guard #10 begins shift\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay04Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 4, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day04Sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay04Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 4, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 4, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 4, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "full_sample_chronological",
			input: day04Sample,
			want:  "4455",
		},
		{
			name: "full_sample_unsorted",
			input: "" +
				"[1518-11-04 00:46] wakes up\n" +
				"[1518-11-01 00:25] wakes up\n" +
				"[1518-11-03 00:05] Guard #10 begins shift\n" +
				"[1518-11-05 00:55] wakes up\n" +
				"[1518-11-01 23:58] Guard #99 begins shift\n" +
				"[1518-11-01 00:30] falls asleep\n" +
				"[1518-11-02 00:50] wakes up\n" +
				"[1518-11-01 00:00] Guard #10 begins shift\n" +
				"[1518-11-04 00:36] falls asleep\n" +
				"[1518-11-03 00:29] wakes up\n" +
				"[1518-11-01 00:55] wakes up\n" +
				"[1518-11-05 00:03] Guard #99 begins shift\n" +
				"[1518-11-02 00:40] falls asleep\n" +
				"[1518-11-04 00:02] Guard #99 begins shift\n" +
				"[1518-11-01 00:05] falls asleep\n" +
				"[1518-11-05 00:45] falls asleep\n" +
				"[1518-11-03 00:24] falls asleep\n",
			want: "4455",
		},
		{
			name: "strategy2_beats_higher_total_guard",
			input: "" +
				"[1518-11-01 00:00] Guard #99 begins shift\n" +
				"[1518-11-01 00:40] falls asleep\n" +
				"[1518-11-01 00:45] wakes up\n" +
				"[1518-11-02 00:00] Guard #99 begins shift\n" +
				"[1518-11-02 00:42] falls asleep\n" +
				"[1518-11-02 00:47] wakes up\n" +
				"[1518-11-03 00:00] Guard #99 begins shift\n" +
				"[1518-11-03 00:44] falls asleep\n" +
				"[1518-11-03 00:49] wakes up\n" +
				"[1518-11-04 00:00] Guard #10 begins shift\n" +
				"[1518-11-04 00:00] falls asleep\n" +
				"[1518-11-04 00:20] wakes up\n" +
				"[1518-11-05 00:00] Guard #10 begins shift\n" +
				"[1518-11-05 00:15] falls asleep\n" +
				"[1518-11-05 00:25] wakes up\n",
			want: "4356",
		},
		{
			name: "before_midnight_shift_start",
			input: "" +
				"[1518-11-01 23:58] Guard #42 begins shift\n" +
				"[1518-11-02 00:10] falls asleep\n" +
				"[1518-11-02 00:16] wakes up\n" +
				"[1518-11-02 23:59] Guard #42 begins shift\n" +
				"[1518-11-03 00:15] falls asleep\n" +
				"[1518-11-03 00:20] wakes up\n",
			want: "630",
		},
		{
			name: "minute_wake_boundary_exclusive",
			input: "" +
				"[1518-11-01 00:00] Guard #7 begins shift\n" +
				"[1518-11-01 00:05] falls asleep\n" +
				"[1518-11-01 00:10] wakes up\n" +
				"[1518-11-01 00:10] falls asleep\n" +
				"[1518-11-01 00:15] wakes up\n" +
				"[1518-11-02 00:00] Guard #7 begins shift\n" +
				"[1518-11-02 00:09] falls asleep\n" +
				"[1518-11-02 00:10] wakes up\n",
			want: "63",
		},
		{
			name: "guard_shift_with_no_sleep",
			input: "" +
				"[1518-11-01 00:00] Guard #5 begins shift\n" +
				"[1518-11-02 00:00] Guard #8 begins shift\n" +
				"[1518-11-02 00:12] falls asleep\n" +
				"[1518-11-02 00:18] wakes up\n" +
				"[1518-11-03 00:00] Guard #8 begins shift\n" +
				"[1518-11-03 00:17] falls asleep\n" +
				"[1518-11-03 00:20] wakes up\n",
			want: "136",
		},
		{
			name: "blank_lines_and_crlf",
			input: "" +
				"  [1518-11-01 00:00] Guard #10 begins shift  \r\n" +
				"\r\n" +
				"[1518-11-01 00:05] falls asleep\r\n" +
				"[1518-11-01 00:25] wakes up\r\n" +
				"[1518-11-01 00:30] falls asleep\r\n" +
				"[1518-11-01 00:55] wakes up\r\n" +
				"[1518-11-01 23:58] Guard #99 begins shift\r\n" +
				"[1518-11-02 00:40] falls asleep\r\n" +
				"[1518-11-02 00:50] wakes up\r\n" +
				"[1518-11-03 00:05] Guard #10 begins shift\r\n" +
				"[1518-11-03 00:24] falls asleep\r\n" +
				"[1518-11-03 00:29] wakes up\r\n" +
				"[1518-11-04 00:02] Guard #99 begins shift\r\n" +
				"[1518-11-04 00:36] falls asleep\r\n" +
				"[1518-11-04 00:46] wakes up\r\n" +
				"[1518-11-05 00:03] Guard #99 begins shift\r\n" +
				"[1518-11-05 00:45] falls asleep\r\n" +
				"[1518-11-05 00:55] wakes up\r\n",
			want: "4455",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay04Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 4, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_brackets", input: "1518-11-01 00:00 Guard #10 begins shift"},
		{name: "malformed_timestamp_short", input: "[1518-11-01 00] Guard #10 begins shift"},
		{name: "malformed_timestamp_month", input: "[1518-13-01 00:00] Guard #10 begins shift"},
		{name: "malformed_timestamp_hour", input: "[1518-11-01 24:00] Guard #10 begins shift"},
		{name: "malformed_timestamp_minute", input: "[1518-11-01 00:60] Guard #10 begins shift"},
		{name: "unknown_event", input: "[1518-11-01 00:00] Guard #10 eats lunch"},
		{name: "invalid_guard_id_zero", input: "[1518-11-01 00:00] Guard #0 begins shift"},
		{name: "invalid_guard_id_non_numeric", input: "[1518-11-01 00:00] Guard #abc begins shift"},
		{name: "sleep_before_any_guard", input: "[1518-11-01 00:05] falls asleep\n[1518-11-01 00:10] wakes up\n"},
		{name: "wake_without_sleep", input: "[1518-11-01 00:00] Guard #10 begins shift\n[1518-11-01 00:10] wakes up\n"},
		{name: "double_sleep", input: "[1518-11-01 00:00] Guard #10 begins shift\n[1518-11-01 00:05] falls asleep\n[1518-11-01 00:10] falls asleep\n"},
		{name: "unclosed_sleep_at_eof", input: "[1518-11-01 00:00] Guard #10 begins shift\n[1518-11-01 00:05] falls asleep\n"},
		{name: "unclosed_sleep_before_next_shift", input: "[1518-11-01 00:00] Guard #10 begins shift\n[1518-11-01 00:05] falls asleep\n[1518-11-02 00:00] Guard #20 begins shift\n"},
		{name: "sleep_outside_midnight_hour", input: "[1518-11-01 23:58] Guard #10 begins shift\n[1518-11-01 23:59] falls asleep\n[1518-11-02 00:10] wakes up\n"},
		{name: "wake_on_different_day", input: "[1518-11-01 00:00] Guard #10 begins shift\n[1518-11-01 00:05] falls asleep\n[1518-11-02 00:10] wakes up\n"},
		{name: "no_sleep_records", input: "[1518-11-01 00:00] Guard #10 begins shift\n"},
		{name: "zero_duration_sleep", input: "[1518-11-01 00:00] Guard #10 begins shift\n[1518-11-01 00:10] falls asleep\n[1518-11-01 00:10] wakes up\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay04Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 4, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day04Sample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
