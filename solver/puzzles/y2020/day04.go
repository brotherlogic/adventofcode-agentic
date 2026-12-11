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

func solveDay04Part1(ctx context.Context, input string) (string, error) {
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
		if hasRequiredDay04Fields(passport) {
			valid++
		}
	}

	return strconv.Itoa(valid), nil
}
