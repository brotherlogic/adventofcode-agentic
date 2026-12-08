package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay17Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 17, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 17, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17OpenDoors(t *testing.T) {
	tests := []struct {
		name     string
		passcode string
		path     string
		want     uint8
	}{
		{
			name:     "initial_hijkl",
			passcode: "hijkl",
			path:     "",
			want:     day17DoorUp | day17DoorDown | day17DoorLeft,
		},
		{
			name:     "step_D",
			passcode: "hijkl",
			path:     "D",
			want:     day17DoorUp | day17DoorLeft | day17DoorRight,
		},
		{
			name:     "step_DR",
			passcode: "hijkl",
			path:     "DR",
			want:     0,
		},
		{
			name:     "step_DU",
			passcode: "hijkl",
			path:     "DU",
			want:     day17DoorRight,
		},
		{
			name:     "step_DUR",
			passcode: "hijkl",
			path:     "DUR",
			want:     0,
		},
	}

	var buf []byte
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got uint8
			got, buf = day17OpenDoors(buf, tc.passcode, tc.path)
			if got != tc.want {
				t.Fatalf("got mask %04b, want %04b", got, tc.want)
			}
		})
	}
}

func TestDay17Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 17, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "ihgpwlah", input: "ihgpwlah", want: "DDRRRD"},
		{name: "kglvqrro", input: "kglvqrro", want: "DDUDRLRRUDRD"},
		{name: "ulqzkmiv", input: "ulqzkmiv", want: "DRURDRUDDLLDLUURRDULRLDUUDDDRR"},
		{name: "trimmed_whitespace", input: "  ihgpwlah\n", want: "DDRRRD"},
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

func TestDay17Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 17, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "unreachable_vault", input: "hijkl"},
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t"},
		{name: "internal_space", input: "ihgp wlah"},
		{name: "internal_newline", input: "ihgp\nwlah"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q", tc.input)
			}
		})
	}
}

func TestDay17Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 17, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := fn(ctx, "ihgpwlah"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay17Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 17, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 17, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 17, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "ihgpwlah", input: "ihgpwlah", want: "370"},
		{name: "kglvqrro", input: "kglvqrro", want: "492"},
		{name: "ulqzkmiv", input: "ulqzkmiv", want: "830"},
		{name: "trimmed_whitespace", input: "  ihgpwlah\n", want: "370"},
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

func TestDay17Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 17, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "unreachable_vault", input: "hijkl"},
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t"},
		{name: "internal_space", input: "ihgp wlah"},
		{name: "internal_newline", input: "ihgp\nwlah"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q", tc.input)
			}
		})
	}
}

func TestDay17Part2ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 17, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := fn(ctx, "ihgpwlah"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
