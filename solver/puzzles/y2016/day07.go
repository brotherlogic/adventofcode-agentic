package y2016

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 7, 1, solveDay07Part1)
	registry.Register(2016, 7, 2, solveDay07Part2)
}

type day07IP struct {
	supernets []string
	hypernets []string
}

func parseDay07IP(lineNum int, line string) (day07IP, error) {
	var ip day07IP
	inHypernet := false
	start := 0

	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '[':
			if inHypernet {
				return day07IP{}, fmt.Errorf("y2016 day07: line %d nested '['", lineNum)
			}
			if i > start {
				ip.supernets = append(ip.supernets, line[start:i])
			}
			inHypernet = true
			start = i + 1
		case ']':
			if !inHypernet {
				return day07IP{}, fmt.Errorf("y2016 day07: line %d unmatched ']'", lineNum)
			}
			if i > start {
				ip.hypernets = append(ip.hypernets, line[start:i])
			}
			inHypernet = false
			start = i + 1
		}
	}

	if inHypernet {
		return day07IP{}, fmt.Errorf("y2016 day07: line %d unclosed '['", lineNum)
	}
	if start < len(line) {
		ip.supernets = append(ip.supernets, line[start:])
	}

	return ip, nil
}

func parseDay07IPs(input string) ([]day07IP, error) {
	rawLines := strings.Split(input, "\n")
	ips := make([]day07IP, 0, len(rawLines))

	for i, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		ip, err := parseDay07IP(i+1, line)
		if err != nil {
			return nil, err
		}
		ips = append(ips, ip)
	}

	if len(ips) == 0 {
		return nil, fmt.Errorf("y2016 day07: empty input")
	}

	return ips, nil
}

func hasABBA(s string) bool {
	runes := []rune(s)
	for i := 0; i+3 < len(runes); i++ {
		if runes[i] != runes[i+1] && runes[i] == runes[i+3] && runes[i+1] == runes[i+2] {
			return true
		}
	}
	return false
}

func supportsTLS(ip day07IP) bool {
	for _, h := range ip.hypernets {
		if hasABBA(h) {
			return false
		}
	}
	for _, s := range ip.supernets {
		if hasABBA(s) {
			return true
		}
	}
	return false
}

type day07ABA struct {
	a rune
	b rune
}

func supportsSSL(ip day07IP) bool {
	if len(ip.supernets) == 0 || len(ip.hypernets) == 0 {
		return false
	}
	neededBABs := make(map[day07ABA]struct{})
	for _, s := range ip.supernets {
		runes := []rune(s)
		for i := 0; i+2 < len(runes); i++ {
			if runes[i] != runes[i+1] && runes[i] == runes[i+2] {
				neededBABs[day07ABA{a: runes[i+1], b: runes[i]}] = struct{}{}
			}
		}
	}
	if len(neededBABs) == 0 {
		return false
	}
	for _, h := range ip.hypernets {
		runes := []rune(h)
		for i := 0; i+2 < len(runes); i++ {
			if runes[i] != runes[i+1] && runes[i] == runes[i+2] {
				if _, ok := neededBABs[day07ABA{a: runes[i], b: runes[i+1]}]; ok {
					return true
				}
			}
		}
	}
	return false
}

func countDay07IPs(ctx context.Context, input string, match func(day07IP) bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	ips, err := parseDay07IPs(input)
	if err != nil {
		return "", err
	}

	count := 0
	for i, ip := range ips {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if match(ip) {
			count++
		}
	}

	return strconv.Itoa(count), nil
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	return countDay07IPs(ctx, input, supportsTLS)
}

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	return countDay07IPs(ctx, input, supportsSSL)
}
