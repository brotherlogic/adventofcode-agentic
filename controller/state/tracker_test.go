package state

import (
	"sync"
	"testing"
	"time"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(initial time.Time) *fakeClock {
	return &fakeClock{now: initial}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func (c *fakeClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

func assertCapabilitiesEqual(t *testing.T, got, want []*pb.PuzzleKey) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("capabilities length = %d, want %d (got=%v, want=%v)", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i].GetYear() != want[i].GetYear() ||
			got[i].GetDay() != want[i].GetDay() ||
			got[i].GetPart() != want[i].GetPart() {
			t.Fatalf("capabilities[%d] = (%d,%d,%d), want (%d,%d,%d)",
				i,
				got[i].GetYear(), got[i].GetDay(), got[i].GetPart(),
				want[i].GetYear(), want[i].GetDay(), want[i].GetPart(),
			)
		}
	}
}

func TestTracker_ColdStartUnregistered(t *testing.T) {
	clk := newFakeClock(time.Unix(1700000000, 0).UTC())
	tracker := NewTracker(0, clk.Now)

	snap := tracker.Status()
	if snap.Registered {
		t.Fatalf("expected Registered=false on cold start, got true")
	}
	if snap.Healthy {
		t.Fatalf("expected Healthy=false on cold start, got true")
	}
	if snap.BuildVersion != "" {
		t.Fatalf("expected empty BuildVersion on cold start, got %q", snap.BuildVersion)
	}
	if len(snap.Capabilities) != 0 {
		t.Fatalf("expected empty Capabilities on cold start, got %v", snap.Capabilities)
	}
	if !snap.LastSeen.IsZero() {
		t.Fatalf("expected zero LastSeen on cold start, got %v", snap.LastSeen)
	}
	if snap.HeartbeatAge != 0 {
		t.Fatalf("expected HeartbeatAge=0 on cold start, got %v", snap.HeartbeatAge)
	}
}

func TestTracker_RegisterNormalizationAndAtomicReplacement(t *testing.T) {
	t0 := time.Unix(1700000000, 0).UTC()
	clk := newFakeClock(t0)
	tracker := NewTracker(DefaultStalenessThreshold, clk.Now)

	inputCaps := []*pb.PuzzleKey{
		{Year: 2025, Day: 1, Part: 2},
		{Year: 0, Day: 0, Part: 1},
		{Year: 2025, Day: 1, Part: 2},
		{Year: 2025, Day: 1, Part: 1},
	}

	ts := tracker.Register("v0.1.0", inputCaps)
	if !ts.Equal(t0) {
		t.Fatalf("Register returned %v, want %v", ts, t0)
	}

	// Mutate caller's slice and elements after Register to verify defensive copy.
	inputCaps[0].Year = 9999
	inputCaps[1] = &pb.PuzzleKey{Year: 2024, Day: 25, Part: 2}

	snap := tracker.Status()
	if !snap.Registered || !snap.Healthy {
		t.Fatalf("expected Registered=true and Healthy=true, got registered=%v healthy=%v", snap.Registered, snap.Healthy)
	}
	if snap.BuildVersion != "v0.1.0" {
		t.Fatalf("BuildVersion = %q, want %q", snap.BuildVersion, "v0.1.0")
	}
	if !snap.LastSeen.Equal(t0) {
		t.Fatalf("LastSeen = %v, want %v", snap.LastSeen, t0)
	}
	if snap.HeartbeatAge != 0 {
		t.Fatalf("HeartbeatAge = %v, want 0", snap.HeartbeatAge)
	}
	assertCapabilitiesEqual(t, snap.Capabilities, []*pb.PuzzleKey{
		{Year: 0, Day: 0, Part: 1},
		{Year: 2025, Day: 1, Part: 1},
		{Year: 2025, Day: 1, Part: 2},
	})

	// Mutate returned snapshot capabilities to verify defensive copy on read.
	snap.Capabilities[0].Year = 8888
	snap.Capabilities = append(snap.Capabilities, &pb.PuzzleKey{Year: 2025, Day: 2, Part: 1})

	snapAfterReadMutation := tracker.Status()
	assertCapabilitiesEqual(t, snapAfterReadMutation.Capabilities, []*pb.PuzzleKey{
		{Year: 0, Day: 0, Part: 1},
		{Year: 2025, Day: 1, Part: 1},
		{Year: 2025, Day: 1, Part: 2},
	})

	// Atomic replacement on upgrade.
	t1 := t0.Add(25 * time.Second)
	clk.Set(t1)
	ts2 := tracker.Register("v0.2.0", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})
	if !ts2.Equal(t1) {
		t.Fatalf("second Register returned %v, want %v", ts2, t1)
	}

	snap2 := tracker.Status()
	if snap2.BuildVersion != "v0.2.0" {
		t.Fatalf("BuildVersion = %q, want %q", snap2.BuildVersion, "v0.2.0")
	}
	if !snap2.LastSeen.Equal(t1) {
		t.Fatalf("LastSeen = %v, want %v", snap2.LastSeen, t1)
	}
	if snap2.HeartbeatAge != 0 {
		t.Fatalf("HeartbeatAge = %v, want 0", snap2.HeartbeatAge)
	}
	assertCapabilitiesEqual(t, snap2.Capabilities, []*pb.PuzzleKey{
		{Year: 0, Day: 0, Part: 1},
	})
}

func TestTracker_StalenessBoundaryAndRecovery(t *testing.T) {
	t0 := time.Unix(1700000000, 0).UTC()
	clk := newFakeClock(t0)
	tracker := NewTracker(0, clk.Now) // <= 0 falls back to DefaultStalenessThreshold (90s)

	tracker.Register("v0.1.0", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})

	for _, elapsed := range []time.Duration{0, 30 * time.Second, 90 * time.Second} {
		clk.Set(t0.Add(elapsed))
		snap := tracker.Status()
		if !snap.Registered || !snap.Healthy {
			t.Fatalf("at elapsed=%v expected registered=true healthy=true, got registered=%v healthy=%v",
				elapsed, snap.Registered, snap.Healthy)
		}
		if snap.HeartbeatAge != elapsed {
			t.Fatalf("at elapsed=%v HeartbeatAge = %v, want %v", elapsed, snap.HeartbeatAge, elapsed)
		}
	}

	// Cross 90s threshold by 1ns -> stale.
	staleAge := 90*time.Second + time.Nanosecond
	clk.Set(t0.Add(staleAge))
	staleSnap := tracker.Status()
	if !staleSnap.Registered {
		t.Fatalf("expected Registered=true when stale")
	}
	if staleSnap.Healthy {
		t.Fatalf("expected Healthy=false at age %v (> 90s)", staleAge)
	}
	if staleSnap.HeartbeatAge != staleAge {
		t.Fatalf("HeartbeatAge = %v, want %v", staleSnap.HeartbeatAge, staleAge)
	}

	// Re-registering restores health and resets age to 0.
	tRecover := clk.Now()
	tracker.Register("v0.1.1", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})
	recoveredSnap := tracker.Status()
	if !recoveredSnap.Registered || !recoveredSnap.Healthy {
		t.Fatalf("expected Registered=true and Healthy=true after re-registering")
	}
	if !recoveredSnap.LastSeen.Equal(tRecover) {
		t.Fatalf("LastSeen = %v, want %v", recoveredSnap.LastSeen, tRecover)
	}
	if recoveredSnap.HeartbeatAge != 0 {
		t.Fatalf("HeartbeatAge = %v, want 0", recoveredSnap.HeartbeatAge)
	}
}

func TestTracker_CustomThresholdNilClockAndBackwardClockSkew(t *testing.T) {
	t0 := time.Unix(1700000000, 0).UTC()
	clk := newFakeClock(t0)
	tracker := NewTracker(10*time.Second, clk.Now)

	tracker.Register("v0.1.0", nil)
	clk.Set(t0.Add(10 * time.Second))
	if snap := tracker.Status(); !snap.Healthy {
		t.Fatalf("expected Healthy=true at exact custom threshold 10s")
	}

	clk.Set(t0.Add(10*time.Second + time.Millisecond))
	if snap := tracker.Status(); snap.Healthy {
		t.Fatalf("expected Healthy=false past custom threshold 10s")
	}

	// Backward clock skew clamps HeartbeatAge to 0 and keeps Healthy=true.
	clk.Set(t0.Add(-5 * time.Second))
	skewSnap := tracker.Status()
	if skewSnap.HeartbeatAge != 0 {
		t.Fatalf("expected HeartbeatAge clamped to 0 on backward clock skew, got %v", skewSnap.HeartbeatAge)
	}
	if !skewSnap.Healthy {
		t.Fatalf("expected Healthy=true on backward clock skew")
	}

	// Nil clock falls back to time.Now.
	realTracker := NewTracker(DefaultStalenessThreshold, nil)
	ts := realTracker.Register("v0.1.0", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})
	if ts.IsZero() {
		t.Fatalf("expected non-zero timestamp when using default time.Now clock")
	}
	if snap := realTracker.Status(); !snap.Registered || !snap.Healthy {
		t.Fatalf("expected Registered=true and Healthy=true with default clock")
	}
}

func TestTracker_ConcurrentAccess(t *testing.T) {
	clk := newFakeClock(time.Unix(1700000000, 0).UTC())
	tracker := NewTracker(DefaultStalenessThreshold, clk.Now)

	const goroutines = 16
	const iterations = 100

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				if (id+i)%2 == 0 {
					tracker.Register("v0.1.0", []*pb.PuzzleKey{
						{Year: 2025, Day: 1, Part: 2},
						{Year: 0, Day: 0, Part: 1},
					})
					clk.Advance(time.Millisecond)
				} else {
					snap := tracker.Status()
					if len(snap.Capabilities) > 0 {
						snap.Capabilities[0].Year = 1234
					}
				}
			}
		}(g)
	}
	wg.Wait()
}
