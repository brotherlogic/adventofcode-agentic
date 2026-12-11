package y2020

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day04SampleBatch = `ecl:gry pid:860033327 eyr:2020 hcl:#fffffd
byr:1937 iyr:2017 cid:147 hgt:183cm

iyr:2013 ecl:amb cid:350 eyr:2023 pid:028048884
hcl:#cfa07d byr:1929

hcl:#ae17e1 iyr:2013
eyr:2024
ecl:brn pid:760753108 byr:1931
hgt:179cm

hcl:#cfa07d eyr:2025 pid:166559648
iyr:2011 ecl:brn hgt:59in
`

func TestDay04Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 4, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 4, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 4, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day04SampleBatch,
			want:  "2",
		},
		{
			name: "crlf_and_extra_blank_lines",
			input: "\r\n\r\n" +
				"ecl:gry  pid:860033327\teyr:2020 hcl:#fffffd\r\n" +
				"byr:1937 iyr:2017 cid:147 hgt:183cm\r\n\r\n\r\n" +
				"iyr:2013 ecl:amb cid:350 eyr:2023 pid:028048884\r\n" +
				"hcl:#cfa07d byr:1929\r\n\r\n" +
				"hcl:#ae17e1 iyr:2013\r\n" +
				"eyr:2024\r\n" +
				"ecl:brn   pid:760753108 byr:1931\r\n" +
				"hgt:179cm\r\n\r\n" +
				"hcl:#cfa07d eyr:2025 pid:166559648\r\n" +
				"iyr:2011 ecl:brn hgt:59in\r\n\r\n",
			want: "2",
		},
		{
			name:  "single_passport_all_fields_single_line",
			input: "byr:1937 iyr:2017 eyr:2020 hgt:183cm hcl:#fffffd ecl:gry pid:860033327 cid:147\n",
			want:  "1",
		},
		{
			name:  "single_passport_missing_only_cid",
			input: "byr:1931 iyr:2013 eyr:2024 hgt:179cm hcl:#ae17e1 ecl:brn pid:760753108\n",
			want:  "1",
		},
		{
			name: "all_invalid",
			input: "iyr:2013 ecl:amb cid:350 eyr:2023 pid:028048884 hcl:#cfa07d byr:1929\n\n" +
				"hcl:#cfa07d eyr:2025 pid:166559648 iyr:2011 ecl:brn hgt:59in\n",
			want: "0",
		},
		{
			name:  "no_trailing_newline",
			input: "byr:1931 iyr:2013 eyr:2024 hgt:179cm hcl:#ae17e1 ecl:brn pid:760753108",
			want:  "1",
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

func TestDay04Part1MissingEachRequiredField(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 4, 1) to be registered")
	}

	fields := []struct {
		key string
		val string
	}{
		{key: "byr", val: "1937"},
		{key: "iyr", val: "2017"},
		{key: "eyr", val: "2020"},
		{key: "hgt", val: "183cm"},
		{key: "hcl", val: "#fffffd"},
		{key: "ecl", val: "gry"},
		{key: "pid", val: "860033327"},
	}

	for _, omit := range fields {
		t.Run("missing_"+omit.key, func(t *testing.T) {
			var parts []string
			for _, f := range fields {
				if f.key == omit.key {
					continue
				}
				parts = append(parts, f.key+":"+f.val)
			}
			parts = append(parts, "cid:147")
			got, err := fn(context.Background(), strings.Join(parts, " "))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "0" {
				t.Fatalf("got %q, want %q", got, "0")
			}
		})
	}
}

func TestDay04Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 4, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n\n"},
		{name: "missing_colon", input: "byr1937 iyr:2017"},
		{name: "empty_key", input: ":1937"},
		{name: "empty_value", input: "byr:"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 4, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day04SampleBatch)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
