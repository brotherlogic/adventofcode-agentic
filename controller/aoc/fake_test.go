package aoc

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestFakeClientOperations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const sess = "valid-session"
	f := NewFakeClient()
	var client AoCClient = f

	// Missing entries return ErrNotFound.
	if _, err := client.FetchEvents(ctx, sess); !errors.Is(err, ErrNotFound) {
		t.Fatalf("FetchEvents missing = %v, want ErrNotFound", err)
	}
	if _, err := client.FetchSpec(ctx, sess, 2015, 1, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("FetchSpec missing = %v, want ErrNotFound", err)
	}
	if _, err := client.FetchInput(ctx, sess, 2015, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("FetchInput missing = %v, want ErrNotFound", err)
	}
	if _, err := client.FetchStars(ctx, sess, 2015); !errors.Is(err, ErrNotFound) {
		t.Fatalf("FetchStars missing = %v, want ErrNotFound", err)
	}

	// Program Events, Spec, Input, Stars.
	eventInput := &EventSummary{YearStars: map[int32]int32{2015: 10, 2024: 50}}
	f.SetEvents(eventInput)
	eventInput.YearStars[2015] = 99 // Mutate caller map to verify defensive copy.

	f.SetSpec(2015, 1, 1, &Spec{Year: 2015, Day: 1, Part: 1, Prose: "Santa floors"})
	rawInput := []byte("(())")
	f.SetInput(2015, 1, rawInput)
	rawInput[0] = 'X' // Mutate caller slice to verify defensive copy.

	f.SetStars(2015, &StarCalendar{Year: 2015, Stars: map[int32]int32{1: 2, 2: 1}})

	ev, err := client.FetchEvents(ctx, sess)
	if err != nil {
		t.Fatalf("FetchEvents failed: %v", err)
	}
	if ev.YearStars[2015] != 10 || ev.YearStars[2024] != 50 {
		t.Fatalf("YearStars = %v, want {2015:10, 2024:50}", ev.YearStars)
	}
	ev.YearStars[2015] = 0
	ev2, _ := client.FetchEvents(ctx, sess)
	if ev2.YearStars[2015] != 10 {
		t.Fatalf("internal YearStars map mutated to %v", ev2.YearStars)
	}

	spec, err := client.FetchSpec(ctx, sess, 2015, 1, 1)
	if err != nil {
		t.Fatalf("FetchSpec failed: %v", err)
	}
	if spec.Prose != "Santa floors" {
		t.Fatalf("Prose = %q, want %q", spec.Prose, "Santa floors")
	}

	in, err := client.FetchInput(ctx, sess, 2015, 1)
	if err != nil {
		t.Fatalf("FetchInput failed: %v", err)
	}
	if !bytes.Equal(in, []byte("(())")) {
		t.Fatalf("FetchInput = %q, want %q", in, "(())")
	}
	in[0] = 'Y'
	in2, _ := client.FetchInput(ctx, sess, 2015, 1)
	if !bytes.Equal(in2, []byte("(())")) {
		t.Fatalf("FetchInput second read mutated to %q", in2)
	}

	cal, err := client.FetchStars(ctx, sess, 2015)
	if err != nil {
		t.Fatalf("FetchStars failed: %v", err)
	}
	if cal.Stars[1] != 2 || cal.Stars[2] != 1 {
		t.Fatalf("Stars = %v, want {1:2, 2:1}", cal.Stars)
	}
	cal.Stars[1] = 99
	cal2, _ := client.FetchStars(ctx, sess, 2015)
	if cal2.Stars[1] != 2 {
		t.Fatalf("internal Stars map mutated to %v", cal2.Stars)
	}

	// Clearing events via SetEvents(nil) restores ErrNotFound.
	f.SetEvents(nil)
	if _, err := client.FetchEvents(ctx, sess); !errors.Is(err, ErrNotFound) {
		t.Fatalf("FetchEvents after nil = %v, want ErrNotFound", err)
	}

	// Verify per-method call counters.
	if got := f.EventsCalls(); got != 4 {
		t.Fatalf("EventsCalls() = %d, want 4", got)
	}
	if got := f.SpecCalls(); got != 2 {
		t.Fatalf("SpecCalls() = %d, want 2", got)
	}
	if got := f.InputCalls(); got != 3 {
		t.Fatalf("InputCalls() = %d, want 3", got)
	}
	if got := f.StarsCalls(); got != 3 {
		t.Fatalf("StarsCalls() = %d, want 3", got)
	}
}

func TestFakeClientSessionValidation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := NewFakeClient()
	f.SetEvents(&EventSummary{YearStars: map[int32]int32{2015: 2}})
	f.SetSpec(2015, 1, 1, &Spec{Year: 2015, Day: 1, Part: 1, Prose: "ok"})
	f.SetInput(2015, 1, []byte("input"))
	f.SetStars(2015, &StarCalendar{Year: 2015, Stars: map[int32]int32{1: 1}})
	f.SetSubmitResult(2015, 1, 1, &SubmitResult{Outcome: OutcomeCorrect})

	// Before configuring valid session, any session is accepted.
	if _, err := f.FetchEvents(ctx, ""); err != nil {
		t.Fatalf("FetchEvents without configured session = %v, want nil", err)
	}

	f.SetValidSession("valid-session")

	// Empty and mismatched sessions return ErrAuthExpired across all methods.
	for _, bad := range []string{"", "wrong-session"} {
		if _, err := f.FetchEvents(ctx, bad); !errors.Is(err, ErrAuthExpired) {
			t.Fatalf("FetchEvents(%q) = %v, want ErrAuthExpired", bad, err)
		}
		if _, err := f.FetchSpec(ctx, bad, 2015, 1, 1); !errors.Is(err, ErrAuthExpired) {
			t.Fatalf("FetchSpec(%q) = %v, want ErrAuthExpired", bad, err)
		}
		if _, err := f.FetchInput(ctx, bad, 2015, 1); !errors.Is(err, ErrAuthExpired) {
			t.Fatalf("FetchInput(%q) = %v, want ErrAuthExpired", bad, err)
		}
		if _, err := f.FetchStars(ctx, bad, 2015); !errors.Is(err, ErrAuthExpired) {
			t.Fatalf("FetchStars(%q) = %v, want ErrAuthExpired", bad, err)
		}
		if _, err := f.SubmitAnswer(ctx, bad, 2015, 1, 1, "42"); !errors.Is(err, ErrAuthExpired) {
			t.Fatalf("SubmitAnswer(%q) = %v, want ErrAuthExpired", bad, err)
		}
	}

	// Matching session succeeds across all methods.
	if _, err := f.FetchEvents(ctx, "valid-session"); err != nil {
		t.Fatalf("FetchEvents valid = %v", err)
	}
	if _, err := f.FetchSpec(ctx, "valid-session", 2015, 1, 1); err != nil {
		t.Fatalf("FetchSpec valid = %v", err)
	}
	if _, err := f.FetchInput(ctx, "valid-session", 2015, 1); err != nil {
		t.Fatalf("FetchInput valid = %v", err)
	}
	if _, err := f.FetchStars(ctx, "valid-session", 2015); err != nil {
		t.Fatalf("FetchStars valid = %v", err)
	}
	if _, err := f.SubmitAnswer(ctx, "valid-session", 2015, 1, 1, "42"); err != nil {
		t.Fatalf("SubmitAnswer valid = %v", err)
	}

	// Clearing valid session disables session checks again.
	f.SetValidSession("")
	if _, err := f.FetchEvents(ctx, "any-session"); err != nil {
		t.Fatalf("FetchEvents after clearing valid session = %v", err)
	}
}

func TestFakeClientSubmitAndHooks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const sess = "valid-session"
	f := NewFakeClient()

	f.SetSubmitResult(2015, 1, 1, &SubmitResult{
		Outcome:      OutcomeTooLow,
		WaitDuration: time.Minute,
		RawMessage:   "That's not the right answer; your answer is too low.",
	})

	res, err := f.SubmitAnswer(ctx, sess, 2015, 1, 1, "10")
	if err != nil {
		t.Fatalf("SubmitAnswer failed: %v", err)
	}
	if res.Outcome != OutcomeTooLow || res.WaitDuration != time.Minute {
		t.Fatalf("unexpected SubmitResult: %+v", res)
	}

	f.SetSubmitFunc(func(_ context.Context, year, day, part int32, answer string) (*SubmitResult, error) {
		if answer == "42" {
			return &SubmitResult{Outcome: OutcomeCorrect}, nil
		}
		return &SubmitResult{Outcome: OutcomeWrong}, nil
	})

	res2, err := f.SubmitAnswer(ctx, sess, 2015, 2, 1, "42")
	if err != nil {
		t.Fatalf("SubmitAnswer hook failed: %v", err)
	}
	if res2.Outcome != OutcomeCorrect {
		t.Fatalf("Outcome = %q, want %q", res2.Outcome, OutcomeCorrect)
	}

	subs := f.Submissions()
	if len(subs) != 2 || subs[0].Answer != "10" || subs[1].Answer != "42" {
		t.Fatalf("Submissions = %+v, want [10, 42]", subs)
	}
}

func TestFakeClientErrorInjectionAndContext(t *testing.T) {
	t.Parallel()
	f := NewFakeClient()

	ctxCanceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.FetchSpec(ctxCanceled, "valid-session", 2015, 1, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("FetchSpec canceled = %v, want context.Canceled", err)
	}
	if _, err := f.FetchEvents(ctxCanceled, "valid-session"); !errors.Is(err, context.Canceled) {
		t.Fatalf("FetchEvents canceled = %v, want context.Canceled", err)
	}

	injected := errors.New("aoc rate limited")
	f.SetError(injected)
	if _, err := f.FetchInput(context.Background(), "valid-session", 2015, 1); !errors.Is(err, injected) {
		t.Fatalf("FetchInput err = %v, want %v", err, injected)
	}
	if _, err := f.FetchEvents(context.Background(), "valid-session"); !errors.Is(err, injected) {
		t.Fatalf("FetchEvents err = %v, want %v", err, injected)
	}
}

func TestStubHTTPClientReturnsNotImplemented(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const sess = "valid-session"
	var client AoCClient = NewHTTPClient(HTTPConfig{
		BaseURL:   "https://adventofcode.com",
		UserAgent: "test-agent",
	})

	if _, err := client.FetchEvents(ctx, sess); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("FetchEvents = %v, want ErrNotImplemented", err)
	}
	if _, err := client.FetchSpec(ctx, sess, 2015, 1, 1); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("FetchSpec = %v, want ErrNotImplemented", err)
	}
	if _, err := client.FetchInput(ctx, sess, 2015, 1); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("FetchInput = %v, want ErrNotImplemented", err)
	}
	if _, err := client.FetchStars(ctx, sess, 2015); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("FetchStars = %v, want ErrNotImplemented", err)
	}
	if _, err := client.SubmitAnswer(ctx, sess, 2015, 1, 1, "123"); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("SubmitAnswer = %v, want ErrNotImplemented", err)
	}

	ctxCanceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.FetchEvents(ctxCanceled, sess); !errors.Is(err, context.Canceled) {
		t.Fatalf("FetchEvents canceled = %v, want context.Canceled", err)
	}
}

func TestFakeClientConcurrency(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const sess = "valid-session"
	f := NewFakeClient()
	f.SetValidSession(sess)
	f.SetEvents(&EventSummary{YearStars: map[int32]int32{2015: 2}})
	f.SetSpec(2015, 1, 1, &Spec{Year: 2015, Day: 1, Part: 1, Prose: "spec"})
	f.SetInput(2015, 1, []byte("abc"))
	f.SetStars(2015, &StarCalendar{Year: 2015, Stars: map[int32]int32{1: 1}})
	f.SetSubmitResult(2015, 1, 1, &SubmitResult{Outcome: OutcomeCorrect})

	const goroutines = 12
	const iters = 20
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				_, _ = f.FetchEvents(ctx, sess)
				_, _ = f.FetchSpec(ctx, sess, 2015, 1, 1)
				_, _ = f.FetchInput(ctx, sess, 2015, 1)
				_, _ = f.FetchStars(ctx, sess, 2015)
				_, _ = f.SubmitAnswer(ctx, sess, 2015, 1, 1, "123")
				_ = f.Submissions()
			}
		}()
	}
	wg.Wait()

	want := goroutines * iters
	if got := f.EventsCalls(); got != want {
		t.Fatalf("EventsCalls() = %d, want %d", got, want)
	}
	if got := f.SpecCalls(); got != want {
		t.Fatalf("SpecCalls() = %d, want %d", got, want)
	}
	if got := f.InputCalls(); got != want {
		t.Fatalf("InputCalls() = %d, want %d", got, want)
	}
	if got := f.StarsCalls(); got != want {
		t.Fatalf("StarsCalls() = %d, want %d", got, want)
	}
}
