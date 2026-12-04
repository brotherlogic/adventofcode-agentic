package aoc

import (
	"context"
	"maps"
	"sync"
)

type specKey struct {
	year, day, part int32
}

type inputKey struct {
	year, day int32
}

// SubmissionRecord records an invocation of FakeClient.SubmitAnswer.
type SubmissionRecord struct {
	Year   int32
	Day    int32
	Part   int32
	Answer string
}

// FakeClient is a thread-safe programmable AoCClient fake for unit tests.
type FakeClient struct {
	mu          sync.RWMutex
	specs       map[specKey]*Spec
	inputs      map[inputKey][]byte
	stars       map[int32]*StarCalendar
	submitRes   map[specKey]*SubmitResult
	submitFn    func(ctx context.Context, year, day, part int32, answer string) (*SubmitResult, error)
	err         error
	submissions []SubmissionRecord
}

// NewFakeClient constructs an empty programmable AoCClient fake.
func NewFakeClient() *FakeClient {
	return &FakeClient{
		specs:     make(map[specKey]*Spec),
		inputs:    make(map[inputKey][]byte),
		stars:     make(map[int32]*StarCalendar),
		submitRes: make(map[specKey]*SubmitResult),
	}
}

// SetSpec configures the Spec returned for (year, day, part).
func (f *FakeClient) SetSpec(year, day, part int32, spec *Spec) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if spec == nil {
		delete(f.specs, specKey{year, day, part})
		return
	}
	cp := *spec
	f.specs[specKey{year, day, part}] = &cp
}

// SetInput configures a defensive copy of the puzzle input for (year, day).
func (f *FakeClient) SetInput(year, day int32, data []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inputs[inputKey{year, day}] = append([]byte(nil), data...)
}

// SetStars configures a defensive copy of the StarCalendar for year.
func (f *FakeClient) SetStars(year int32, cal *StarCalendar) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if cal == nil {
		delete(f.stars, year)
		return
	}
	f.stars[year] = &StarCalendar{
		Year:  cal.Year,
		Stars: maps.Clone(cal.Stars),
	}
}

// SetSubmitResult configures a canned SubmitResult for (year, day, part).
func (f *FakeClient) SetSubmitResult(year, day, part int32, res *SubmitResult) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if res == nil {
		delete(f.submitRes, specKey{year, day, part})
		return
	}
	cp := *res
	f.submitRes[specKey{year, day, part}] = &cp
}

// SetSubmitFunc installs a dynamic callback for SubmitAnswer.
func (f *FakeClient) SetSubmitFunc(fn func(ctx context.Context, year, day, part int32, answer string) (*SubmitResult, error)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.submitFn = fn
}

// SetError injects a global error returned by all AoCClient methods when non-nil.
func (f *FakeClient) SetError(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// Submissions returns a copy of all recorded SubmitAnswer calls.
func (f *FakeClient) Submissions() []SubmissionRecord {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return append([]SubmissionRecord(nil), f.submissions...)
}

func (f *FakeClient) FetchSpec(ctx context.Context, year, day, part int32) (*Spec, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	if f.err != nil {
		return nil, f.err
	}
	spec, ok := f.specs[specKey{year, day, part}]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *spec
	return &cp, nil
}

func (f *FakeClient) FetchInput(ctx context.Context, year, day int32) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	if f.err != nil {
		return nil, f.err
	}
	data, ok := f.inputs[inputKey{year, day}]
	if !ok {
		return nil, ErrNotFound
	}
	return append([]byte(nil), data...), nil
}

func (f *FakeClient) FetchStars(ctx context.Context, year int32) (*StarCalendar, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	if f.err != nil {
		return nil, f.err
	}
	cal, ok := f.stars[year]
	if !ok {
		return nil, ErrNotFound
	}
	return &StarCalendar{
		Year:  cal.Year,
		Stars: maps.Clone(cal.Stars),
	}, nil
}

func (f *FakeClient) SubmitAnswer(ctx context.Context, year, day, part int32, answer string) (*SubmitResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.Lock()
	f.submissions = append(f.submissions, SubmissionRecord{
		Year:   year,
		Day:    day,
		Part:   part,
		Answer: answer,
	})
	injectedErr := f.err
	fn := f.submitFn
	res := f.submitRes[specKey{year, day, part}]
	f.mu.Unlock()

	if injectedErr != nil {
		return nil, injectedErr
	}
	if fn != nil {
		return fn(ctx, year, day, part, answer)
	}
	if res == nil {
		return nil, ErrNotFound
	}
	cp := *res
	return &cp, nil
}
