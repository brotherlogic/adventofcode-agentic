package puzzle

import (
	"testing"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"google.golang.org/protobuf/proto"
)

func TestValidateKey(t *testing.T) {
	valid := []struct {
		name string
		key  *pb.PuzzleKey
	}{
		{name: "day 0 smoke puzzle", key: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1}},
		{name: "2015 day 1 part 1", key: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}},
		{name: "2015 day 1 part 2", key: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2}},
		{name: "2025 day 25 part 2", key: &pb.PuzzleKey{Year: 2025, Day: 25, Part: 2}},
		{name: "year 1 day 1 part 1", key: &pb.PuzzleKey{Year: 1, Day: 1, Part: 1}},
	}

	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			if err := ValidateKey(tc.key); err != nil {
				t.Fatalf("ValidateKey(%v) unexpected error: %v", tc.key, err)
			}
		})
	}

	invalid := []struct {
		name string
		key  *pb.PuzzleKey
	}{
		{name: "nil key", key: nil},
		{name: "day 0 part 2", key: &pb.PuzzleKey{Year: 0, Day: 0, Part: 2}},
		{name: "day 0 part 0", key: &pb.PuzzleKey{Year: 0, Day: 0, Part: 0}},
		{name: "year 0 nonzero day part 1", key: &pb.PuzzleKey{Year: 0, Day: 1, Part: 1}},
		{name: "year 0 nonzero day part 2", key: &pb.PuzzleKey{Year: 0, Day: 1, Part: 2}},
		{name: "negative year", key: &pb.PuzzleKey{Year: -1, Day: 1, Part: 1}},
		{name: "positive year day 0", key: &pb.PuzzleKey{Year: 2015, Day: 0, Part: 1}},
		{name: "negative day", key: &pb.PuzzleKey{Year: 2015, Day: -5, Part: 1}},
		{name: "day 26", key: &pb.PuzzleKey{Year: 2015, Day: 26, Part: 1}},
		{name: "part 0", key: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 0}},
		{name: "part 3", key: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 3}},
		{name: "negative part", key: &pb.PuzzleKey{Year: 2015, Day: 1, Part: -1}},
	}

	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			if err := ValidateKey(tc.key); err == nil {
				t.Fatalf("ValidateKey(%v) expected error, got nil", tc.key)
			}
		})
	}
}

func TestCompareKeys(t *testing.T) {
	cases := []struct {
		name string
		a    *pb.PuzzleKey
		b    *pb.PuzzleKey
		want int
	}{
		{
			name: "equal",
			a:    &pb.PuzzleKey{Year: 2024, Day: 3, Part: 2},
			b:    &pb.PuzzleKey{Year: 2024, Day: 3, Part: 2},
			want: 0,
		},
		{
			name: "year less",
			a:    &pb.PuzzleKey{Year: 2015, Day: 25, Part: 2},
			b:    &pb.PuzzleKey{Year: 2016, Day: 1, Part: 1},
			want: -1,
		},
		{
			name: "year greater",
			a:    &pb.PuzzleKey{Year: 2020, Day: 1, Part: 1},
			b:    &pb.PuzzleKey{Year: 2019, Day: 25, Part: 2},
			want: 1,
		},
		{
			name: "day less",
			a:    &pb.PuzzleKey{Year: 2024, Day: 2, Part: 2},
			b:    &pb.PuzzleKey{Year: 2024, Day: 3, Part: 1},
			want: -1,
		},
		{
			name: "day greater",
			a:    &pb.PuzzleKey{Year: 2024, Day: 10, Part: 1},
			b:    &pb.PuzzleKey{Year: 2024, Day: 2, Part: 2},
			want: 1,
		},
		{
			name: "part less",
			a:    &pb.PuzzleKey{Year: 2024, Day: 5, Part: 1},
			b:    &pb.PuzzleKey{Year: 2024, Day: 5, Part: 2},
			want: -1,
		},
		{
			name: "part greater",
			a:    &pb.PuzzleKey{Year: 2024, Day: 5, Part: 2},
			b:    &pb.PuzzleKey{Year: 2024, Day: 5, Part: 1},
			want: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CompareKeys(tc.a, tc.b); got != tc.want {
				t.Fatalf("CompareKeys(%v, %v) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestNormalizeKeys(t *testing.T) {
	t.Run("nil slice", func(t *testing.T) {
		got, err := NormalizeKeys(nil)
		if err != nil {
			t.Fatalf("NormalizeKeys(nil) unexpected error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("NormalizeKeys(nil) len = %d, want 0", len(got))
		}
	})

	t.Run("empty slice", func(t *testing.T) {
		got, err := NormalizeKeys([]*pb.PuzzleKey{})
		if err != nil {
			t.Fatalf("NormalizeKeys([]) unexpected error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("NormalizeKeys([]) len = %d, want 0", len(got))
		}
	})

	t.Run("sorts deduplicates and clones without mutating input", func(t *testing.T) {
		k1 := &pb.PuzzleKey{Year: 2024, Day: 2, Part: 1}
		k2 := &pb.PuzzleKey{Year: 0, Day: 0, Part: 1}
		k3 := &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2}
		k4 := &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}
		k5 := &pb.PuzzleKey{Year: 0, Day: 0, Part: 1}
		k6 := &pb.PuzzleKey{Year: 2024, Day: 2, Part: 1}
		input := []*pb.PuzzleKey{k1, k2, k3, k4, k5, k6}

		got, err := NormalizeKeys(input)
		if err != nil {
			t.Fatalf("NormalizeKeys unexpected error: %v", err)
		}

		want := []*pb.PuzzleKey{
			{Year: 0, Day: 0, Part: 1},
			{Year: 2015, Day: 1, Part: 1},
			{Year: 2015, Day: 1, Part: 2},
			{Year: 2024, Day: 2, Part: 1},
		}
		if len(got) != len(want) {
			t.Fatalf("NormalizeKeys len = %d, want %d (%v)", len(got), len(want), got)
		}
		for i := range want {
			if !proto.Equal(got[i], want[i]) {
				t.Fatalf("got[%d] = %v, want %v", i, got[i], want[i])
			}
		}

		// Verify input slice order was not mutated.
		if input[0] != k1 || input[1] != k2 || input[2] != k3 || input[3] != k4 || input[4] != k5 || input[5] != k6 {
			t.Fatalf("input slice order was mutated: %v", input)
		}

		// Verify defensive copy: mutating output does not affect input and vice versa.
		got[0].Year = 9999
		if k2.Year != 0 {
			t.Fatalf("mutating output affected input key: k2.Year = %d", k2.Year)
		}
		k4.Day = 99
		if got[1].Day != 1 {
			t.Fatalf("mutating input affected output key: got[1].Day = %d", got[1].Day)
		}
	})

	t.Run("invalid elements return error", func(t *testing.T) {
		badSlices := [][]*pb.PuzzleKey{
			{nil},
			{{Year: 0, Day: 0, Part: 1}, nil},
			{{Year: 0, Day: 0, Part: 2}},
			{{Year: 2024, Day: 26, Part: 1}},
		}
		for i, keys := range badSlices {
			got, err := NormalizeKeys(keys)
			if err == nil {
				t.Fatalf("case %d: NormalizeKeys(%v) expected error, got %v", i, keys, got)
			}
			if got != nil {
				t.Fatalf("case %d: NormalizeKeys(%v) expected nil slice on error, got %v", i, keys, got)
			}
		}
	})
}
