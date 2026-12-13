package y2022

import (
	"context"
	"errors"
	"math/big"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day25SampleInput = `1=-0-2
12111
2=0=
21
2=01
111
20012
112
1=-1=
1-12
12
1=
122`

func TestDay25Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 25, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 25, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay25SNAFUConversion(t *testing.T) {
	cases := []struct {
		dec   string
		snafu string
	}{
		{"0", "0"},
		{"1", "1"},
		{"2", "2"},
		{"3", "1="},
		{"4", "1-"},
		{"5", "10"},
		{"6", "11"},
		{"7", "12"},
		{"8", "2="},
		{"9", "2-"},
		{"10", "20"},
		{"11", "21"},
		{"15", "1=0"},
		{"20", "1-0"},
		{"31", "111"},
		{"32", "112"},
		{"37", "122"},
		{"107", "1-12"},
		{"198", "2=0="},
		{"201", "2=01"},
		{"353", "1=-1="},
		{"906", "12111"},
		{"976", "2=-01"},
		{"1257", "20012"},
		{"1747", "1=-0-2"},
		{"2022", "1=11-2"},
		{"4890", "2=-1=0"},
		{"12345", "1-0---0"},
		{"314159265", "1121-1110-1=0"},
		{"-1", "-"},
		{"-2", "="},
		{"-3", "-2"},
		{"-8", "=2"},
		{"-4890", "=21-20"},
	}

	for _, tc := range cases {
		t.Run("dec_"+tc.dec, func(t *testing.T) {
			parsed, err := parseSNAFU(context.Background(), tc.snafu)
			if err != nil {
				t.Fatalf("parseSNAFU(%q) unexpected error: %v", tc.snafu, err)
			}
			if parsed.String() != tc.dec {
				t.Fatalf("parseSNAFU(%q) = %s, want %s", tc.snafu, parsed.String(), tc.dec)
			}

			wantBig, ok := new(big.Int).SetString(tc.dec, 10)
			if !ok {
				t.Fatalf("invalid decimal test case %q", tc.dec)
			}
			formatted := formatSNAFU(wantBig)
			if formatted != tc.snafu {
				t.Fatalf("formatSNAFU(%s) = %q, want %q", tc.dec, formatted, tc.snafu)
			}
		})
	}

	t.Run("large_arbitrary_precision", func(t *testing.T) {
		pow5 := new(big.Int).Exp(big.NewInt(5), big.NewInt(30), nil)
		large := new(big.Int).Add(pow5, big.NewInt(12345))

		snafu := formatSNAFU(large)
		parsed, err := parseSNAFU(context.Background(), snafu)
		if err != nil {
			t.Fatalf("parseSNAFU(%q) unexpected error: %v", snafu, err)
		}
		if parsed.Cmp(large) != 0 {
			t.Fatalf("round-trip mismatch: got %s, want %s", parsed.String(), large.String())
		}
	})
}

func TestDay25Part1Sample(t *testing.T) {
	got, err := solveDay25Part1(context.Background(), day25SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2=-1=0" {
		t.Fatalf("got %q, want %q", got, "2=-1=0")
	}
}

func TestDay25Part1EdgeCases(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "single_line",
			input: "2=-01",
			want:  "2=-01",
		},
		{
			name:  "sum_to_zero",
			input: "1=\n-2\n",
			want:  "0",
		},
		{
			name:  "leading_zeros",
			input: "001=\n",
			want:  "1=",
		},
		{
			name:  "crlf_blank_lines_and_spaces",
			input: "\r\n  " + strings.ReplaceAll(day25SampleInput, "\n", "  \r\n  ") + "\r\n\r\n",
			want:  "2=-1=0",
		},
		{
			name:    "empty_input",
			input:   "   \n\t\n",
			wantErr: true,
		},
		{
			name:    "invalid_digit_3",
			input:   "123",
			wantErr: true,
		},
		{
			name:    "invalid_letter",
			input:   "1a2",
			wantErr: true,
		},
		{
			name:    "invalid_plus",
			input:   "1+2",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay25Part1(context.Background(), tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay25Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay25Part1(ctx, day25SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}
