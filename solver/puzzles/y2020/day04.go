package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 4, 1, solveDay04Part1)
	registry.Register(2020, 4, 2, solveDay04Part2)
}

var day04RequiredFields = []string{"byr", "iyr", "eyr", "hgt", "hcl", "ecl", "pid"}

func parseDay04Passports(ctx context.Context, input string) ([]map[string]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	var passports []map[string]string
	var current map[string]string

	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			if current != nil {
				passports = append(passports, current)
				current = nil
			}
			continue
		}

		if current == nil {
			current = make(map[string]string)
		}

		for _, token := range strings.Fields(line) {
			key, val, ok := strings.Cut(token, ":")
			if !ok || key == "" || val == "" {
				return nil, fmt.Errorf("y2020 day04: line %d invalid field %q", i+1, token)
			}
			current[key] = val
		}
	}

	if current != nil {
		passports = append(passports, current)
	}

	if len(passports) == 0 {
		return nil, fmt.Errorf("y2020 day04: empty input")
	}

	return passports, nil
}

func hasRequiredDay04Fields(passport map[string]string) bool {
	for _, field := range day04RequiredFields {
		if _, ok := passport[field]; !ok {
			return false
		}
	}
	return true
}

func isAllASCIIDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isValidDay04Year(val string, min, max int) bool {
	if len(val) != 4 || !isAllASCIIDigits(val) {
		return false
	}
	n, err := strconv.Atoi(val)
	return err == nil && n >= min && n <= max
}

func isValidDay04Height(val string) bool {
	var numStr string
	var min, max int
	switch {
	case strings.HasSuffix(val, "cm"):
		numStr = strings.TrimSuffix(val, "cm")
		min, max = 150, 193
	case strings.HasSuffix(val, "in"):
		numStr = strings.TrimSuffix(val, "in")
		min, max = 59, 76
	default:
		return false
	}
	if !isAllASCIIDigits(numStr) {
		return false
	}
	n, err := strconv.Atoi(numStr)
	return err == nil && n >= min && n <= max
}

func isValidDay04HairColor(val string) bool {
	if len(val) != 7 || val[0] != '#' {
		return false
	}
	for i := 1; i < len(val); i++ {
		c := val[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func isValidDay04EyeColor(val string) bool {
	switch val {
	case "amb", "blu", "brn", "gry", "grn", "hzl", "oth":
		return true
	default:
		return false
	}
}

func isValidDay04PassportID(val string) bool {
	return len(val) == 9 && isAllASCIIDigits(val)
}

func isValidDay04Passport(passport map[string]string) bool {
	if !hasRequiredDay04Fields(passport) {
		return false
	}
	return isValidDay04Year(passport["byr"], 1920, 2002) &&
		isValidDay04Year(passport["iyr"], 2010, 2020) &&
		isValidDay04Year(passport["eyr"], 2020, 2030) &&
		isValidDay04Height(passport["hgt"]) &&
		isValidDay04HairColor(passport["hcl"]) &&
		isValidDay04EyeColor(passport["ecl"]) &&
		isValidDay04PassportID(passport["pid"])
}

func countValidDay04Passports(ctx context.Context, input string, validFn func(map[string]string) bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	passports, err := parseDay04Passports(ctx, input)
	if err != nil {
		return "", err
	}

	valid := 0
	for i, passport := range passports {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if validFn(passport) {
			valid++
		}
	}

	return strconv.Itoa(valid), nil
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	return countValidDay04Passports(ctx, input, hasRequiredDay04Fields)
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	return countValidDay04Passports(ctx, input, isValidDay04Passport)
}
