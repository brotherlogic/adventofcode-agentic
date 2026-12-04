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
		{name: "2024 day 25 part 2", key: &pb.PuzzleKey{Year: 2024, Day: 25, Part: 2}},
		{name: "2025 day 12 part 2", key: &pb.PuzzleKey{Year: 2025, Day: 12, Part: 2}},
		{name: "2026 day 12 part 1", key: &pb.PuzzleKey{Year: 2026, Day: 12, Part: 1}},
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
		{name: "2025 day 13", key: &pb.PuzzleKey{Year: 2025, Day: 13, Part: 1}},
		{name: "2025 day 25", key: &pb.PuzzleKey{Year: 2025, Day: 25, Part: 2}},
		{name: "2026 day 13", key: &pb.PuzzleKey{Year: 2026, Day: 13, Part: 2}},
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

func TestDaysInYear(t *testing.T) {
	if FirstAoCYear != 2015 {
		t.Fatalf("FirstAoCYear = %d, want 2015", FirstAoCYear)
	}

	cases := []struct {
		year int32
		want int32
	}{
		{year: 0, want: 0},
		{year: -1, want: 0},
		{year: 2014, want: 0},
		{year: 2015, want: 25},
		{year: 2020, want: 25},
		{year: 2024, want: 25},
		{year: 2025, want: 12},
		{year: 2026, want: 12},
		{year: 2030, want: 12},
	}

	for _, tc := range cases {
		if got := DaysInYear(tc.year); got != tc.want {
			t.Errorf("DaysInYear(%d) = %d, want %d", tc.year, got, tc.want)
		}
	}
}

func TestMaxStarsInYear(t *testing.T) {
	cases := []struct {
		year int32
		want int32
	}{
		{year: 2014, want: 0},
		{year: 2015, want: 50},
		{year: 2024, want: 50},
		{year: 2025, want: 24},
		{year: 2026, want: 24},
	}

	for _, tc := range cases {
		if got := MaxStarsInYear(tc.year); got != tc.want {
			t.Errorf("MaxStarsInYear(%d) = %d, want %d", tc.year, got, tc.want)
		}
	}
}

func TestValidateAoCKey(t *testing.T) {
	valid := []struct {
		name string
		year int32
		day  int32
		part int32
	}{
		{name: "2015 day 1 part 1", year: 2015, day: 1, part: 1},
		{name: "2015 day 25 part 2", year: 2015, day: 25, part: 2},
		{name: "2024 day 25 part 2", year: 2024, day: 25, part: 2},
		{name: "2025 day 1 part 1", year: 2025, day: 1, part: 1},
		{name: "2025 day 12 part 2", year: 2025, day: 12, part: 2},
		{name: "2026 day 12 part 1", year: 2026, day: 12, part: 1},
	}

	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			if err := ValidateAoCKey(tc.year, tc.day, tc.part); err != nil {
				t.Fatalf("ValidateAoCKey(%d, %d, %d) unexpected error: %v", tc.year, tc.day, tc.part, err)
			}
		})
	}

	invalid := []struct {
		name string
		year int32
		day  int32
		part int32
	}{
		{name: "smoke puzzle", year: 0, day: 0, part: 1},
		{name: "year 2014", year: 2014, day: 1, part: 1},
		{name: "negative year", year: -1, day: 1, part: 1},
		{name: "2015 day 0", year: 2015, day: 0, part: 1},
		{name: "2015 day 26", year: 2015, day: 26, part: 1},
		{name: "2024 day 26", year: 2024, day: 26, part: 2},
		{name: "2025 day 0", year: 2025, day: 0, part: 1},
		{name: "2025 day 13", year: 2025, day: 13, part: 1},
		{name: "2025 day 25", year: 2025, day: 25, part: 2},
		{name: "part 0", year: 2015, day: 1, part: 0},
		{name: "part 3", year: 2015, day: 1, part: 3},
		{name: "negative part", year: 2015, day: 1, part: -1},
	}

	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			if err := ValidateAoCKey(tc.year, tc.day, tc.part); err == nil {
				t.Fatalf("ValidateAoCKey(%d, %d, %d) expected error, got nil", tc.year, tc.day, tc.part)
			}
		})
	}
}

func TestKeyString(t *testing.T) {
	cases := []struct {
		year int32
		day  int32
		part int32
		want string
	}{
		{year: 2015, day: 1, part: 1, want: "2015-1-1"},
		{year: 2025, day: 12, part: 2, want: "2025-12-2"},
		{year: 0, day: 0, part: 1, want: "0-0-1"},
	}

	for _, tc := range cases {
		if got := KeyString(tc.year, tc.day, tc.part); got != tc.want {
			t.Errorf("KeyString(%d, %d, %d) = %q, want %q", tc.year, tc.day, tc.part, got, tc.want)
		}
	}
}
