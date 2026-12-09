package y2018

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

var day13SpecExample = strings.TrimPrefix(`
/->-\        
|   |  /----\
| /-+--+-\  |
| | |  | v  |
\-+-/  \-+--/
  \------/   `, "\n")

func TestDay13Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 13, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 13, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part1StraightCollision(t *testing.T) {
	input := "|\nv\n|\n|\n|\n^\n|\n"
	got, err := solveDay13Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "0,3" {
		t.Fatalf("got %q, want %q", got, "0,3")
	}
}

func TestDay13Part1SpecExample(t *testing.T) {
	got, err := solveDay13Part1(context.Background(), day13SpecExample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7,3" {
		t.Fatalf("got %q, want %q", got, "7,3")
	}
}

func TestDay13Part1AdjacentHeadOnCollision(t *testing.T) {
	input := "-><-"
	got, err := solveDay13Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2,0" {
		t.Fatalf("got %q, want %q", got, "2,0")
	}
}

func TestDay13Part1TickOrderAndIntersectionCycle(t *testing.T) {
	t.Run("top-to-bottom order", func(t *testing.T) {
		input := "v \n>-\n"
		got, err := solveDay13Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0,1" {
			t.Fatalf("got %q, want %q", got, "0,1")
		}
	})

	t.Run("left-to-right order", func(t *testing.T) {
		input := ">>-"
		got, err := solveDay13Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1,0" {
			t.Fatalf("got %q, want %q", got, "1,0")
		}
	})

	t.Run("intersection turn cycle wraps after three turns", func(t *testing.T) {
		// Cart 1 starts at (0,2) moving right:
		// Tick 1: (1,2) '-'
		// Tick 2: (2,2) '+' -> 1st turn: left -> up
		// Tick 3: (2,1) '+' -> 2nd turn: straight -> up
		// Tick 4: (2,0) '/' -> curve -> right
		// Tick 5: (3,0) '+' -> 3rd turn: right -> down
		// Tick 6: (3,1) '+' -> 4th turn: left (wrapped) -> right
		// Tick 7: moves from (3,1) to (4,1), colliding with Cart 2 coming from (11,1).
		input := strings.TrimPrefix(`
  /+         
  ++-------< 
>-+          `, "\n")
		got, err := solveDay13Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "4,1" {
			t.Fatalf("got %q, want %q", got, "4,1")
		}
	})
}

func TestDay13Part1LeadingSpacesAndCRLF(t *testing.T) {
	crlfInput := "  ->-<-\r\n  |   |\r\n"
	got, err := solveDay13Part1(context.Background(), crlfInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4,0" {
		t.Fatalf("got %q, want %q", got, "4,0")
	}
}

func TestDay13Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n  \n"},
		{name: "zero carts", input: "/-\\\n|-|\n\\-/\n"},
		{name: "one cart", input: "/>-\\\n|  |\n\\--/\n"},
		{name: "invalid character", input: ">-<*\n"},
		{name: "cart runs off track bounds", input: ">\n<\n"},
		{name: "cart runs onto space", input: "> <\n"},
		{name: "horizontal cart on vertical track", input: ">|\n<\n"},
		{name: "vertical cart on horizontal track", input: "v\n-\n^\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay13Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input, got nil", tc.name)
			}
		})
	}
}

func TestDay13Part1ContextCancellation(t *testing.T) {
	t.Run("already canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay13Part1(ctx, day13SpecExample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})

	t.Run("canceled during non-colliding loop", func(t *testing.T) {
		loop := strings.TrimPrefix(`
/->-\  /->-\
|   |  |   |
\---/  \---/`, "\n")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
		defer cancel()

		_, err := solveDay13Part1(ctx, loop)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got err=%v, want context.DeadlineExceeded", err)
		}
	})
}

var day13Part2SpecExample = strings.TrimPrefix(`
/>-<\  
|   |  
| /<+-\
| | | v
\>+</ |
  |   ^
  \<->/`, "\n")

func TestDay13Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 13, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 13, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part2SpecExample(t *testing.T) {
	got, err := solveDay13Part2(context.Background(), day13Part2SpecExample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6,4" {
		t.Fatalf("got %q, want %q", got, "6,4")
	}
}

func TestDay13Part2LastCartFinishesTick(t *testing.T) {
	input := "->-<-\n>---\n"
	got, err := solveDay13Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1,1" {
		t.Fatalf("got %q, want %q", got, "1,1")
	}
}

func TestDay13Part2InstantRemovalAllowsThirdCartToPass(t *testing.T) {
	input := strings.TrimPrefix(`
 >+<-
  ^  
  |  `, "\n")
	got, err := solveDay13Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2,0" {
		t.Fatalf("got %q, want %q", got, "2,0")
	}
}

func TestDay13Part2UnmovedCrashedCartDoesNotMove(t *testing.T) {
	input := ">>-<"
	got, err := solveDay13Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2,0" {
		t.Fatalf("got %q, want %q", got, "2,0")
	}
}

func TestDay13Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n  \n"},
		{name: "zero carts", input: "/-\\\n|-|\n\\-/\n"},
		{name: "one cart", input: "/>-\\\n|  |\n\\--/\n"},
		{name: "even number of carts crashing", input: "->-<-\n"},
		{name: "even number of carts in loops", input: "/->-\\\n\\---/\n/->-\\\n\\---/\n"},
		{name: "invalid character", input: ">><*\n"},
		{name: "cart runs off track bounds", input: ">>-\n>\n"},
		{name: "cart runs onto space", input: ">>-\n> <\n"},
		{name: "horizontal cart on vertical track", input: ">>-\n>|\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay13Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input, got nil", tc.name)
			}
		})
	}
}

func TestDay13Part2ContextCancellation(t *testing.T) {
	t.Run("already canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay13Part2(ctx, day13Part2SpecExample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})

	t.Run("canceled during non-colliding loops", func(t *testing.T) {
		loop := strings.TrimPrefix(`
/->-\  /->-\  /->-\
|   |  |   |  |   |
\---/  \---/  \---/`, "\n")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
		defer cancel()

		_, err := solveDay13Part2(ctx, loop)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got err=%v, want context.DeadlineExceeded", err)
		}
	})
}
