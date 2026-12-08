package y2016

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay14Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 14, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 14, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14ParseSalt(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "plain", input: "abc", want: "abc"},
		{name: "trailing_newline", input: "abc\n", want: "abc"},
		{name: "surrounding_whitespace_crlf", input: "  abc\r\n", want: "abc"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDay14Salt(tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay14ScanDigest(t *testing.T) {
	mustDigest := func(t *testing.T, hexStr string) [md5.Size]byte {
		t.Helper()
		b, err := hex.DecodeString(hexStr)
		if err != nil {
			t.Fatalf("DecodeString(%q): %v", hexStr, err)
		}
		if len(b) != md5.Size {
			t.Fatalf("decoded length = %d, want %d", len(b), md5.Size)
		}
		var out [md5.Size]byte
		copy(out[:], b)
		return out
	}

	tests := []struct {
		name      string
		hexDigest string
		want      day14HashInfo
	}{
		{
			name:      "no_triplet",
			hexDigest: "0123456789abcdef0123456789abcdef",
			want:      day14HashInfo{triplet: -1, quintMask: 0},
		},
		{
			name:      "triplet_at_start",
			hexDigest: "000123456789abcdef0123456789abcd",
			want:      day14HashInfo{triplet: 0, quintMask: 0},
		},
		{
			name:      "triplet_at_end",
			hexDigest: "0123456789abcdef0123456789abcfff",
			want:      day14HashInfo{triplet: 0xf, quintMask: 0},
		},
		{
			name:      "multiple_triplets_uses_first",
			hexDigest: "01aaa234bbb567ccc890ddd123456789",
			want:      day14HashInfo{triplet: 0xa, quintMask: 0},
		},
		{
			name:      "triplet_888_then_quintuplet_99999",
			hexDigest: "01888234567899999abcdef012345678",
			want:      day14HashInfo{triplet: 8, quintMask: 1 << 9},
		},
		{
			name:      "single_quintuplet_eeeee",
			hexDigest: "0123456789abcdeeeee0123456789abc",
			want:      day14HashInfo{triplet: 0xe, quintMask: 1 << 0xe},
		},
		{
			name:      "run_of_six_and_multiple_quintuplets",
			hexDigest: "0111111234567aaaaabbbbb890123456",
			want:      day14HashInfo{triplet: 1, quintMask: (1 << 1) | (1 << 0xa) | (1 << 0xb)},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := day14ScanDigest(mustDigest(t, tc.hexDigest))
			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestDay14Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 14, 1) to be registered")
	}

	t.Run("sample_hash_milestones", func(t *testing.T) {
		info18 := day14ScanDigest(md5.Sum([]byte("abc" + strconv.Itoa(18))))
		if info18.triplet != 8 {
			t.Fatalf("abc18 triplet = %d, want 8", info18.triplet)
		}

		info816 := day14ScanDigest(md5.Sum([]byte("abc" + strconv.Itoa(816))))
		if info816.quintMask&(1<<0xe) == 0 {
			t.Fatalf("abc816 quintMask = %#x, expected bit 0xe", info816.quintMask)
		}

		info200 := day14ScanDigest(md5.Sum([]byte("abc" + strconv.Itoa(200))))
		if info200.quintMask&(1<<9) == 0 {
			t.Fatalf("abc200 quintMask = %#x, expected bit 9", info200.quintMask)
		}
	})

	t.Run("sample_key_indices", func(t *testing.T) {
		cases := []struct {
			nth  int
			want int
		}{
			{nth: 1, want: 39},
			{nth: 2, want: 92},
			{nth: 64, want: 22728},
		}
		for _, tc := range cases {
			got, err := day14NthKeyIndex(context.Background(), "abc", tc.nth)
			if err != nil {
				t.Fatalf("nth=%d unexpected error: %v", tc.nth, err)
			}
			if got != tc.want {
				t.Fatalf("nth=%d got %d, want %d", tc.nth, got, tc.want)
			}
		}
	})

	t.Run("sample_registered_solver", func(t *testing.T) {
		for _, input := range []string{"abc", "abc\n", "  abc\r\n"} {
			got, err := fn(context.Background(), input)
			if err != nil {
				t.Fatalf("input=%q unexpected error: %v", input, err)
			}
			if got != "22728" {
				t.Fatalf("input=%q got %q, want %q", input, got, "22728")
			}
		}
	})
}

func TestDay14Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 14, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay14Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 14, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "abc")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay14Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 14, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 14, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14StretchDigest(t *testing.T) {
	cases := []struct {
		extra int
		want  string
	}{
		{extra: 0, want: "577571be4de9dcce85a041ba0410f29f"},
		{extra: 1, want: "eec80a0c92dc8a0777c619d9bb51e910"},
		{extra: 2, want: "16062ce768787384c81fe17a7a60c7e3"},
		{extra: 2016, want: "a107ff634856bb300138cac6568c0f24"},
	}

	buf := make([]byte, len("abc"), len("abc")+20)
	copy(buf, "abc")

	for _, tc := range cases {
		t.Run("extra_"+strconv.Itoa(tc.extra), func(t *testing.T) {
			sum := day14StretchedDigest(buf, "abc", 0, tc.extra)
			got := hex.EncodeToString(sum[:])
			if got != tc.want {
				t.Fatalf("extra=%d got %q, want %q", tc.extra, got, tc.want)
			}
		})
	}
}

func TestDay14Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 14, 2) to be registered")
	}

	t.Run("sample_stretched_milestones", func(t *testing.T) {
		buf := make([]byte, len("abc"), len("abc")+20)
		copy(buf, "abc")

		info5 := day14ScanDigest(day14StretchedDigest(buf, "abc", 5, day14Part2ExtraHashes))
		if info5.triplet != 2 {
			t.Fatalf("abc5 stretched triplet = %d, want 2", info5.triplet)
		}

		info10 := day14ScanDigest(day14StretchedDigest(buf, "abc", 10, day14Part2ExtraHashes))
		if info10.triplet != 0xe {
			t.Fatalf("abc10 stretched triplet = %d, want 0xe", info10.triplet)
		}

		info89 := day14ScanDigest(day14StretchedDigest(buf, "abc", 89, day14Part2ExtraHashes))
		if info89.quintMask&(1<<0xe) == 0 {
			t.Fatalf("abc89 stretched quintMask = %#x, expected bit 0xe", info89.quintMask)
		}

		info22551 := day14ScanDigest(day14StretchedDigest(buf, "abc", 22551, day14Part2ExtraHashes))
		if info22551.triplet != 0xf {
			t.Fatalf("abc22551 stretched triplet = %d, want 0xf", info22551.triplet)
		}

		info22859 := day14ScanDigest(day14StretchedDigest(buf, "abc", 22859, day14Part2ExtraHashes))
		if info22859.quintMask&(1<<0xf) == 0 {
			t.Fatalf("abc22859 stretched quintMask = %#x, expected bit 0xf", info22859.quintMask)
		}
	})

	t.Run("sample_key_indices", func(t *testing.T) {
		got, err := day14NthKeyIndexStretched(context.Background(), "abc", 1, day14Part2ExtraHashes)
		if err != nil {
			t.Fatalf("nth=1 unexpected error: %v", err)
		}
		if got != 10 {
			t.Fatalf("nth=1 got %d, want 10", got)
		}
	})

	t.Run("sample_registered_solver", func(t *testing.T) {
		got, err := fn(context.Background(), "abc\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "22551" {
			t.Fatalf("got %q, want %q", got, "22551")
		}
	})
}

func TestDay14Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 14, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay14Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 14, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "abc")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
