package y2023

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day19Sample = "" +
	"px{a<2006:qkq,m>2090:A,rfg}\n" +
	"pv{a>1716:R,A}\n" +
	"lnx{m>1548:A,A}\n" +
	"rfg{s<537:gd,x>2440:R,A}\n" +
	"qs{s>3448:A,lnx}\n" +
	"qkq{x<1416:A,crn}\n" +
	"crn{x>2662:A,R}\n" +
	"in{s<1351:px,qqz}\n" +
	"qqz{s>2770:qs,m<1801:hdj,R}\n" +
	"gd{a>3333:R,R}\n" +
	"hdj{m>838:A,pv}\n" +
	"\n" +
	"{x=787,m=2655,a=1222,s=2876}\n" +
	"{x=1679,m=44,a=2067,s=496}\n" +
	"{x=2036,m=264,a=79,s=2244}\n" +
	"{x=2461,m=1339,a=466,s=291}\n" +
	"{x=2127,m=1623,a=2188,s=1013}\n"

func TestDay19Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 19, 1) solver to be registered")
	}
}

func TestSolveDay19Part1SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample",
			input: day19Sample,
			want:  "19114",
		},
		{
			name: "crlf and extra blank lines",
			input: "\r\n\r\n" +
				strings.ReplaceAll(strings.ReplaceAll(day19Sample, "\n\n", "\r\n\r\n\r\n"), "\n", "\r\n") +
				"\r\n",
			want: "19114",
		},
		{
			name: "strict inequality less-than boundary",
			input: "" +
				"in{x<10:A,R}\n" +
				"\n" +
				"{x=9,m=1,a=1,s=1}\n" +
				"{x=10,m=1,a=1,s=1}\n" +
				"{x=11,m=1,a=1,s=1}\n",
			want: "12",
		},
		{
			name: "strict inequality greater-than boundary",
			input: "" +
				"in{x>10:A,R}\n" +
				"\n" +
				"{x=9,m=1,a=1,s=1}\n" +
				"{x=10,m=1,a=1,s=1}\n" +
				"{x=11,m=1,a=1,s=1}\n",
			want: "14",
		},
		{
			name: "all categories and non-standard key order",
			input: "" +
				"in{x>1:mcheck,R}\n" +
				"mcheck{m<5:acheck,R}\n" +
				"acheck{a>2:scheck,R}\n" +
				"scheck{s<10:A,R}\n" +
				"\n" +
				"{s=9,a=3,m=4,x=2}\n" +
				"{s=10,a=3,m=4,x=2}\n",
			want: "18",
		},
		{
			name: "all parts rejected",
			input: "" +
				"in{R}\n" +
				"\n" +
				"{x=10,m=20,a=30,s=40}\n" +
				"{x=1,m=2,a=3,s=4}\n",
			want: "0",
		},
		{
			name: "single immediate acceptance",
			input: "" +
				"in{A}\n" +
				"\n" +
				"{x=10,m=20,a=30,s=40}\n",
			want: "100",
		},
		{
			name: "negative and large int64 rating values",
			input: "" +
				"in{x>-5:A,R}\n" +
				"\n" +
				"{x=3000000000,m=1000000000,a=-10,s=5}\n" +
				"{x=-5,m=1,a=1,s=1}\n",
			want: "3999999995",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay19Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay19Part1 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay19Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "   \r\n\t\n  ",
		},
		{
			name:  "missing blank-line separator",
			input: "in{A}\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "missing parts section",
			input: "in{A}\n\n",
		},
		{
			name:  "missing workflows section",
			input: "\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "unexpected blank line inside parts section",
			input: "in{A}\n\n{x=1,m=2,a=3,s=4}\n\n{x=2,m=3,a=4,s=5}\n",
		},
		{
			name:  "workflow missing braces",
			input: "in\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "workflow empty name",
			input: "{A}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "reserved workflow name A",
			input: "A{R}\nin{A}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "reserved workflow name R",
			input: "R{A}\nin{R}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "duplicate workflow name",
			input: "in{A}\nin{R}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "workflow empty rule list",
			input: "in{}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "malformed rule operator",
			input: "in{x=1:A,R}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "malformed rule category",
			input: "in{z>1:A,R}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "malformed rule threshold number",
			input: "in{x>abc:A,R}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "malformed rule empty target",
			input: "in{x>1:,R}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "unknown target workflow",
			input: "in{missing}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "missing in workflow",
			input: "foo{A}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "workflow with no matching rule",
			input: "in{x>10:A}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "workflow cycle",
			input: "in{a}\na{in}\n\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "part missing braces",
			input: "in{A}\n\nx=1,m=2,a=3,s=4\n",
		},
		{
			name:  "part unknown category",
			input: "in{A}\n\n{x=1,m=2,a=3,z=4}\n",
		},
		{
			name:  "part duplicate category",
			input: "in{A}\n\n{x=1,x=2,a=3,s=4}\n",
		},
		{
			name:  "part missing category",
			input: "in{A}\n\n{x=1,m=2,a=3}\n",
		},
		{
			name:  "part non-integer value",
			input: "in{A}\n\n{x=1,m=two,a=3,s=4}\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay19Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay19Part1(ctx, day19Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

func TestDay19Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 19, 2) solver to be registered")
	}
}

func TestSolveDay19Part2SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample",
			input: day19Sample,
			want:  "167409079868000",
		},
		{
			name: "crlf and extra blank lines",
			input: "\r\n\r\n" +
				strings.ReplaceAll(strings.ReplaceAll(day19Sample, "\n\n", "\r\n\r\n\r\n"), "\n", "\r\n") +
				"\r\n",
			want: "167409079868000",
		},
		{
			name:  "workflow-only input without parts section",
			input: strings.Split(day19Sample, "\n\n")[0] + "\n",
			want:  "167409079868000",
		},
		{
			name:  "immediate accept all combinations",
			input: "in{A}\n",
			want:  "256000000000000",
		},
		{
			name:  "immediate reject all combinations",
			input: "in{R}\n",
			want:  "0",
		},
		{
			name:  "strict less-than boundary x<1",
			input: "in{x<1:A,R}\n",
			want:  "0",
		},
		{
			name:  "strict less-than boundary x<2",
			input: "in{x<2:A,R}\n",
			want:  "64000000000",
		},
		{
			name:  "strict less-than boundary x<4000",
			input: "in{x<4000:A,R}\n",
			want:  "255936000000000",
		},
		{
			name:  "strict less-than boundary x<4001",
			input: "in{x<4001:A,R}\n",
			want:  "256000000000000",
		},
		{
			name:  "strict less-than above range x<10000",
			input: "in{x<10000:A,R}\n",
			want:  "256000000000000",
		},
		{
			name:  "strict less-than negative threshold x<-5",
			input: "in{x<-5:A,R}\n",
			want:  "0",
		},
		{
			name:  "strict greater-than boundary x>4000",
			input: "in{x>4000:A,R}\n",
			want:  "0",
		},
		{
			name:  "strict greater-than boundary x>3999",
			input: "in{x>3999:A,R}\n",
			want:  "64000000000",
		},
		{
			name:  "strict greater-than boundary x>1",
			input: "in{x>1:A,R}\n",
			want:  "255936000000000",
		},
		{
			name:  "strict greater-than boundary x>0",
			input: "in{x>0:A,R}\n",
			want:  "256000000000000",
		},
		{
			name:  "extreme int64 min threshold without underflow",
			input: "in{x<-9223372036854775808:A,R}\n",
			want:  "0",
		},
		{
			name:  "extreme int64 max threshold without overflow",
			input: "in{x>9223372036854775807:A,R}\n",
			want:  "0",
		},
		{
			name: "multi-category narrowing across x m a s",
			input: "" +
				"in{x>10:b1,R}\n" +
				"b1{x<21:b2,R}\n" +
				"b2{m>100:b3,R}\n" +
				"b3{m<111:b4,R}\n" +
				"b4{a>5:b5,R}\n" +
				"b5{a<10:b6,R}\n" +
				"b6{s>3990:b7,R}\n" +
				"b7{s<3996:A,R}\n",
			want: "2000",
		},
		{
			name: "dag diamond shared non-cycle target",
			input: "" +
				"in{x<101:left,right}\n" +
				"left{m<11:leaf,R}\n" +
				"right{m<21:leaf,R}\n" +
				"leaf{a<6:A,R}\n",
			want: "1580000000",
		},
		{
			name:  "exhaustive conditional partition without unconditional fallback",
			input: "in{x<1001:A,x>1000:R}\n",
			want:  "64000000000000",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay19Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay19Part2 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay19Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "   \r\n\t\n  ",
		},
		{
			name:  "missing workflows section",
			input: "\n{x=1,m=2,a=3,s=4}\n",
		},
		{
			name:  "workflow missing braces",
			input: "in\n",
		},
		{
			name:  "workflow empty name",
			input: "{A}\n",
		},
		{
			name:  "reserved workflow name A",
			input: "A{R}\nin{A}\n",
		},
		{
			name:  "reserved workflow name R",
			input: "R{A}\nin{R}\n",
		},
		{
			name:  "duplicate workflow name",
			input: "in{A}\nin{R}\n",
		},
		{
			name:  "workflow empty rule list",
			input: "in{}\n",
		},
		{
			name:  "malformed rule operator",
			input: "in{x=1:A,R}\n",
		},
		{
			name:  "malformed rule category",
			input: "in{z>1:A,R}\n",
		},
		{
			name:  "malformed rule threshold number",
			input: "in{x>abc:A,R}\n",
		},
		{
			name:  "malformed rule empty target",
			input: "in{x>1:,R}\n",
		},
		{
			name:  "unknown target workflow",
			input: "in{missing}\n",
		},
		{
			name:  "missing in workflow",
			input: "foo{A}\n",
		},
		{
			name:  "workflow with no matching rule for remaining sub-range",
			input: "in{x>10:A}\n",
		},
		{
			name:  "unconditional workflow cycle",
			input: "in{a}\na{in}\n",
		},
		{
			name:  "conditional workflow cycle reachable by non-empty sub-range",
			input: "in{x<100:a,R}\na{m<100:in,R}\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay19Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay19Part2(ctx, day19Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}
