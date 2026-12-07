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

func TestDay12Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 12, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 12, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 12, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "flat_array", input: `[1,2,3]`, want: "6"},
		{name: "array_with_red_object", input: `[1,{"c":"red","b":2},3]`, want: "4"},
		{name: "root_red_object", input: `{"d":"red","e":[1,2,3,4],"f":5}`, want: "0"},
		{name: "array_with_red_element", input: `[1,"red",5]`, want: "6"},
		{name: "red_as_object_key", input: `{"red":5,"b":3}`, want: "8"},
		{name: "red_inside_array_value", input: `{"a":["red",2],"b":5}`, want: "7"},
		{name: "nested_red_object", input: `{"a":{"c":"red","d":10},"b":5}`, want: "5"},
		{name: "outer_red_ignores_descendants", input: `{"a":"red","b":{"c":10,"d":[1,2]}}`, want: "0"},
		{name: "case_sensitive_red", input: `{"a":"RED","b":5}`, want: "5"},
		{name: "exact_string_red_only", input: `{"a":"redder","b":5}`, want: "5"},
		{name: "deep_nested_mixed", input: `[1,{"a":[1,{"b":"red","c":100},2],"d":3},4]`, want: "11"},
		{name: "negative_with_red_object", input: `[-10,{"a":"red","b":50},-5]`, want: "-15"},
		{name: "whitespace_and_crlf", input: "  [1,{\"c\":\"red\",\"b\":2},3]\r\n", want: "4"},
		{name: "empty_object", input: `{}`, want: "0"},
		{name: "empty_array", input: `[]`, want: "0"},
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

func TestDay12Part2InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 12, 2) to be registered")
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

func TestDay12Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 12, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, `[1,2,3]`)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
