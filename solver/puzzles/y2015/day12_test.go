package y2015

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay12Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 12, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 12, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 12, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "flat_array", input: `[1,2,3]`, want: "6"},
		{name: "flat_object", input: `{"a":2,"b":4}`, want: "6"},
		{name: "nested_arrays", input: `[[[3]]]`, want: "3"},
		{name: "nested_object_with_negative", input: `{"a":{"b":4},"c":-1}`, want: "3"},
		{name: "object_with_array_zero", input: `{"a":[-1,1]}`, want: "0"},
		{name: "array_with_object_zero", input: `[-1,{"a":1}]`, want: "0"},
		{name: "empty_array", input: `[]`, want: "0"},
		{name: "empty_object", input: `{}`, want: "0"},
		{name: "whitespace_and_crlf", input: "  [1,2,3]\r\n", want: "6"},
		{name: "negative_only_sum", input: `[-10,-20]`, want: "-30"},
		{name: "strings_booleans_null_ignored", input: `{"a":"hello","b":true,"c":null,"d":5}`, want: "5"},
		{name: "strings_containing_numbers_ignored", input: `{"a":"123","10":4}`, want: "4"},
		{name: "deeply_nested_mixed", input: `{"x":[1,{"y":[-2,{"z":[100,-25]}]}],"w":[12,-6]}`, want: "80"},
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

func TestDay12Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 12, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "unclosed_array", input: `[1,2`},
		{name: "missing_object_value", input: `{"a":}`},
		{name: "not_json", input: `not-json`},
		{name: "trailing_tokens", input: `[1][2]`},
		{name: "non_integer_number", input: `[1.5]`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay12Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 12, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, `[1,2,3]`)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
