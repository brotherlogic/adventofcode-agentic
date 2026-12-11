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

const day04Part2InvalidBatch = `eyr:1972 cid:100
hcl:#18171d ecl:amb hgt:170 pid:186cm iyr:2018 byr:1926

iyr:2019
hcl:#602927 eyr:1967 hgt:170cm
ecl:grn pid:012533040 byr:1946

hcl:dab227 iyr:2012
ecl:brn hgt:182cm pid:021572410 eyr:2020 byr:1992 cid:277

hgt:59cm ecl:zzz
eyr:2038 hcl:74454a iyr:2023
pid:3556412378 byr:2007
`

const day04Part2ValidBatch = `pid:087499704 hgt:74in ecl:grn iyr:2012 eyr:2030 byr:1980
hcl:#623a2f

eyr:2029 ecl:blu cid:129 byr:1989
iyr:2014 pid:896056539 hcl:#a97842 hgt:165cm

hcl:#888785
hgt:164cm byr:2001 iyr:2015 cid:88
pid:545766238 ecl:hzl
eyr:2022

iyr:2010 hgt:158cm hcl:#b6652a ecl:blu byr:1944 eyr:2021 pid:093154719
`

func TestDay04Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 4, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 4, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part2FieldValidators(t *testing.T) {
	t.Run("year", func(t *testing.T) {
		tests := []struct {
			name string
			val  string
			min  int
			max  int
			want bool
		}{
			{name: "byr_min", val: "1920", min: 1920, max: 2002, want: true},
			{name: "byr_max", val: "2002", min: 1920, max: 2002, want: true},
			{name: "byr_below_min", val: "1919", min: 1920, max: 2002, want: false},
			{name: "byr_above_max", val: "2003", min: 1920, max: 2002, want: false},
			{name: "iyr_min", val: "2010", min: 2010, max: 2020, want: true},
			{name: "iyr_max", val: "2020", min: 2010, max: 2020, want: true},
			{name: "iyr_below_min", val: "2009", min: 2010, max: 2020, want: false},
			{name: "iyr_above_max", val: "2021", min: 2010, max: 2020, want: false},
			{name: "eyr_min", val: "2020", min: 2020, max: 2030, want: true},
			{name: "eyr_max", val: "2030", min: 2020, max: 2030, want: true},
			{name: "eyr_below_min", val: "2019", min: 2020, max: 2030, want: false},
			{name: "eyr_above_max", val: "2031", min: 2020, max: 2030, want: false},
			{name: "three_digits", val: "192", min: 192, max: 2002, want: false},
			{name: "five_digits_leading_zero", val: "01920", min: 1920, max: 2002, want: false},
			{name: "plus_sign", val: "+1920", min: 1920, max: 2002, want: false},
			{name: "minus_sign", val: "-1920", min: -2002, max: 2002, want: false},
			{name: "non_digit", val: "192a", min: 1920, max: 2002, want: false},
			{name: "empty", val: "", min: 1920, max: 2002, want: false},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				if got := isValidDay04Year(tc.val, tc.min, tc.max); got != tc.want {
					t.Fatalf("isValidDay04Year(%q, %d, %d) = %v, want %v", tc.val, tc.min, tc.max, got, tc.want)
				}
			})
		}
	})

	t.Run("height", func(t *testing.T) {
		tests := []struct {
			val  string
			want bool
		}{
			{val: "150cm", want: true},
			{val: "190cm", want: true},
			{val: "193cm", want: true},
			{val: "59in", want: true},
			{val: "60in", want: true},
			{val: "76in", want: true},
			{val: "149cm", want: false},
			{val: "194cm", want: false},
			{val: "58in", want: false},
			{val: "77in", want: false},
			{val: "190in", want: false},
			{val: "190", want: false},
			{val: "cm", want: false},
			{val: "in", want: false},
			{val: "+160cm", want: false},
			{val: "-60in", want: false},
			{val: "160mm", want: false},
			{val: "15a0cm", want: false},
			{val: "", want: false},
		}
		for _, tc := range tests {
			t.Run(tc.val, func(t *testing.T) {
				if got := isValidDay04Height(tc.val); got != tc.want {
					t.Fatalf("isValidDay04Height(%q) = %v, want %v", tc.val, got, tc.want)
				}
			})
		}
	})

	t.Run("hair_color", func(t *testing.T) {
		tests := []struct {
			val  string
			want bool
		}{
			{val: "#123abc", want: true},
			{val: "#000000", want: true},
			{val: "#abcdef", want: true},
			{val: "#123abz", want: false},
			{val: "123abc", want: false},
			{val: "#123ab", want: false},
			{val: "#123abcd", want: false},
			{val: "#123ABC", want: false},
			{val: "", want: false},
		}
		for _, tc := range tests {
			t.Run(tc.val, func(t *testing.T) {
				if got := isValidDay04HairColor(tc.val); got != tc.want {
					t.Fatalf("isValidDay04HairColor(%q) = %v, want %v", tc.val, got, tc.want)
				}
			})
		}
	})

	t.Run("eye_color", func(t *testing.T) {
		tests := []struct {
			val  string
			want bool
		}{
			{val: "amb", want: true},
			{val: "blu", want: true},
			{val: "brn", want: true},
			{val: "gry", want: true},
			{val: "grn", want: true},
			{val: "hzl", want: true},
			{val: "oth", want: true},
			{val: "wat", want: false},
			{val: "AMB", want: false},
			{val: "", want: false},
			{val: "ambblu", want: false},
		}
		for _, tc := range tests {
			t.Run(tc.val, func(t *testing.T) {
				if got := isValidDay04EyeColor(tc.val); got != tc.want {
					t.Fatalf("isValidDay04EyeColor(%q) = %v, want %v", tc.val, got, tc.want)
				}
			})
		}
	})

	t.Run("passport_id", func(t *testing.T) {
		tests := []struct {
			val  string
			want bool
		}{
			{val: "000000001", want: true},
			{val: "012345678", want: true},
			{val: "999999999", want: true},
			{val: "0123456789", want: false},
			{val: "12345678", want: false},
			{val: "00000000a", want: false},
			{val: "+12345678", want: false},
			{val: "", want: false},
		}
		for _, tc := range tests {
			t.Run(tc.val, func(t *testing.T) {
				if got := isValidDay04PassportID(tc.val); got != tc.want {
					t.Fatalf("isValidDay04PassportID(%q) = %v, want %v", tc.val, got, tc.want)
				}
			})
		}
	})
}

func TestDay04Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 4, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "all_invalid_spec",
			input: day04Part2InvalidBatch,
			want:  "0",
		},
		{
			name:  "all_valid_spec",
			input: day04Part2ValidBatch,
			want:  "4",
		},
		{
			name:  "combined_spec",
			input: day04Part2InvalidBatch + "\n" + day04Part2ValidBatch,
			want:  "4",
		},
		{
			name: "crlf_extra_blank_lines_no_trailing_newline",
			input: "\r\n\r\n" +
				"pid:087499704\thgt:74in  ecl:grn iyr:2012 eyr:2030 byr:1980\r\n" +
				"hcl:#623a2f\r\n\r\n\r\n" +
				"eyr:1972 cid:100\r\n" +
				"hcl:#18171d ecl:amb hgt:170 pid:186cm iyr:2018 byr:1926\r\n\r\n" +
				"iyr:2010 hgt:158cm hcl:#b6652a ecl:blu byr:1944 eyr:2021 pid:093154719",
			want: "2",
		},
		{
			name:  "missing_required_field_with_valid_values",
			input: "byr:1980 iyr:2012 eyr:2030 hgt:74in hcl:#623a2f ecl:grn cid:999\n",
			want:  "0",
		},
		{
			name:  "missing_cid_and_arbitrary_cid",
			input: "byr:1980 iyr:2012 eyr:2030 hgt:74in hcl:#623a2f ecl:grn pid:087499704\n\nbyr:1980 iyr:2012 eyr:2030 hgt:74in hcl:#623a2f ecl:grn pid:087499704 cid:arbitrary\n",
			want:  "2",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 4, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n\n"},
		{name: "missing_colon", input: "byr1980 iyr:2012"},
		{name: "empty_key", input: ":1980"},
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

func TestDay04Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 4, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day04Part2ValidBatch)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
