package y2022

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay07Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 7, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 7, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

const day07SpecExample = `$ cd /
$ ls
dir a
14848514 b.txt
8504156 c.dat
dir d
$ cd a
$ ls
dir e
29116 f
2557 g
62596 h.lst
$ cd e
$ ls
584 i
$ cd ..
$ cd ..
$ cd d
$ ls
4060174 j
8033020 d.log
5626152 d.ext
7214296 k`

func TestDay07Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 7, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_example",
			input: day07SpecExample,
			want:  "95437",
		},
		{
			name: "root_included_when_at_most_100000",
			input: "$ cd /\n$ ls\n500 a.txt\ndir sub\n$ cd sub\n$ ls\n1000 b.txt\n",
			want:  "2500",
		},
		{
			name: "boundary_exact_100000_included_and_100001_excluded",
			input: "$ cd /\n$ ls\ndir ok\ndir big\n$ cd ok\n$ ls\n100000 small.bin\n$ cd ..\n$ cd big\n$ ls\n100001 large.bin\n",
			want:  "100000",
		},
		{
			name: "duplicate_dir_names_in_different_subtrees",
			input: "$ cd /\n$ ls\ndir a\ndir b\n$ cd a\n$ ls\ndir sub\n$ cd sub\n$ ls\n100 x.txt\n$ cd /\n$ cd b\n$ ls\ndir sub\n$ cd sub\n$ ls\n200 y.txt\n",
			want:  "900",
		},
		{
			name: "repeated_ls_is_idempotent",
			input: "$ cd /\n$ ls\ndir a\n500 root.txt\n$ cd a\n$ ls\n1000 f.txt\n$ ls\n1000 f.txt\n",
			want:  "2500",
		},
		{
			name: "empty_directories_and_zero_qualifying",
			input: "$ cd /\n$ ls\n100001 huge.bin\ndir empty\n$ cd empty\n$ ls\n",
			want:  "0",
		},
		{
			name:  "cd_root_mid_session_and_crlf",
			input: "$ cd /\r\n$ ls\r\ndir a\r\ndir b\r\n$ cd a\r\n$ ls\r\n10 x.txt\r\n$ cd /\r\n$ cd b\r\n$ ls\r\n20 y.txt\r\n\r\n",
			want:  "60",
		},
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

func TestDay07Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 7, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \r\n\t  "},
		{name: "listing_before_ls", input: "123 file.txt"},
		{name: "cd_parent_at_root", input: "$ cd /\n$ cd .."},
		{name: "unknown_command", input: "$ pwd"},
		{name: "cd_missing_arg", input: "$ cd"},
		{name: "cd_extra_args", input: "$ cd a b"},
		{name: "ls_extra_args", input: "$ ls foo"},
		{name: "ls_output_single_token", input: "$ ls\n123"},
		{name: "ls_output_negative_size", input: "$ ls\n-5 a.txt"},
		{name: "ls_output_non_integer_size", input: "$ ls\nabc file.txt"},
		{name: "ls_output_extra_tokens", input: "$ ls\n123 a b"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay07Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 7, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "$ cd /\n$ ls\n584 i\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay07Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 7, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 7, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 7, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_example",
			input: day07SpecExample,
			want:  "24933642",
		},
		{
			name:  "exact_needed_threshold",
			input: "$ cd /\n$ ls\n30000001 root.bin\ndir small\ndir exact\n$ cd small\n$ ls\n9999999 s.bin\n$ cd ..\n$ cd exact\n$ ls\n10000000 e.bin\n",
			want:  "10000000",
		},
		{
			name:  "root_is_smallest_qualifying",
			input: "$ cd /\n$ ls\n45000000 root.bin\ndir sub\n$ cd sub\n$ ls\n1000000 small.bin\n",
			want:  "46000000",
		},
		{
			name:  "nested_subdirectory_chosen_over_parent",
			input: "$ cd /\n$ ls\n30000000 root.bin\ndir a\n$ cd a\n$ ls\n5000000 a.bin\ndir b\n$ cd b\n$ ls\n10000000 b.bin\ndir c\n$ cd c\n$ ls\n6000000 c.bin\n",
			want:  "16000000",
		},
		{
			name:  "duplicate_dir_names_in_different_subtrees",
			input: "$ cd /\n$ ls\n32000000 root.bin\ndir a\ndir b\n$ cd a\n$ ls\ndir sub\n$ cd sub\n$ ls\n7000000 x.bin\n$ cd /\n$ cd b\n$ ls\ndir sub\n$ cd sub\n$ ls\n9000000 y.bin\n",
			want:  "9000000",
		},
		{
			name:  "repeated_ls_is_idempotent",
			input: "$ cd /\n$ ls\n35000000 root.bin\ndir a\n$ cd a\n$ ls\n10000000 f.bin\n$ ls\n10000000 f.bin\n",
			want:  "10000000",
		},
		{
			name:  "crlf_and_cd_root_mid_session",
			input: "$ cd /\r\n$ ls\r\n32000000 root.bin\r\ndir a\r\ndir b\r\n$ cd a\r\n$ ls\r\n7000000 x.bin\r\n$ cd /\r\n$ cd b\r\n$ ls\r\n9000000 y.bin\r\n\r\n",
			want:  "9000000",
		},
		{
			name:  "already_enough_unused_space",
			input: "$ cd /\n$ ls\n1000 root.txt\ndir sub\n$ cd sub\n$ ls\n500 sub.txt\n",
			want:  "500",
		},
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

func TestDay07Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 7, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \r\n\t  "},
		{name: "listing_before_ls", input: "123 file.txt"},
		{name: "cd_parent_at_root", input: "$ cd /\n$ cd .."},
		{name: "unknown_command", input: "$ pwd"},
		{name: "cd_missing_arg", input: "$ cd"},
		{name: "cd_extra_args", input: "$ cd a b"},
		{name: "ls_extra_args", input: "$ ls foo"},
		{name: "ls_output_single_token", input: "$ ls\n123"},
		{name: "ls_output_negative_size", input: "$ ls\n-5 a.txt"},
		{name: "ls_output_non_integer_size", input: "$ ls\nabc file.txt"},
		{name: "ls_output_extra_tokens", input: "$ ls\n123 a b"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay07Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 7, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "$ cd /\n$ ls\n584 i\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}
