package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay04Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 4, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 4, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 4, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample_real_tie_alphabetical", input: "aaaaa-bbb-z-y-x-123[abxyz]", want: "123"},
		{name: "sample_real_all_tied", input: "a-b-c-d-e-f-g-h-987[abcde]", want: "987"},
		{name: "sample_real_oarel", input: "not-a-real-room-404[oarel]", want: "404"},
		{name: "sample_decoy", input: "totally-real-room-200[decoy]", want: "0"},
		{
			name: "sample_combined",
			input: "aaaaa-bbb-z-y-x-123[abxyz]\n" +
				"a-b-c-d-e-f-g-h-987[abcde]\n" +
				"not-a-real-room-404[oarel]\n" +
				"totally-real-room-200[decoy]\n",
			want: "1514",
		},
		{
			name: "crlf_whitespace_blank_lines",
			input: "  aaaaa-bbb-z-y-x-123[abxyz] \r\n\n" +
				"\ta-b-c-d-e-f-g-h-987[abcde]\r\n\r\n" +
				"  not-a-real-room-404[oarel]  \n" +
				"totally-real-room-200[decoy]\r\n",
			want: "1514",
		},
		{
			name:  "tie_order_valid_and_invalid",
			input: "zz-yy-xx-ww-vv-10[vwxyz]\nzz-yy-xx-ww-vv-20[zyxwv]\n",
			want:  "10",
		},
		{
			name:  "fewer_than_five_distinct_letters",
			input: "aaa-bbb-ccc-10[abcde]\n",
			want:  "0",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 4, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t  "},
		{name: "missing_checksum_brackets", input: "aaaaa-bbb-123"},
		{name: "missing_closing_bracket", input: "aaaaa-bbb-123[abxyz"},
		{name: "checksum_too_short", input: "aaaaa-bbb-z-y-x-123[abxy]"},
		{name: "checksum_too_long", input: "aaaaa-bbb-z-y-x-123[abxyzq]"},
		{name: "checksum_invalid_char", input: "aaaaa-bbb-z-y-x-123[abxy1]"},
		{name: "missing_dash_sector_separator", input: "123[abcde]"},
		{name: "non_numeric_sector_id", input: "aaaaa-bbb-z-y-x-abc[abxyz]"},
		{name: "negative_sector_id", input: "aaaaa-bbb-z-y-x--12[abxyz]"},
		{name: "uppercase_in_name", input: "aaaaa-BBB-z-y-x-123[abxyz]"},
		{name: "no_letters_in_name", input: "---123[abcde]"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 4, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "aaaaa-bbb-z-y-x-123[abxyz]")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
