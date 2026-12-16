package vault

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	"github.com/brotherlogic/adventofcode-agentic/controller/github"
	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"google.golang.org/protobuf/proto"
)

var (
	// ErrNotYetEligible is returned when a puzzle is within the 24-hour America/New_York release buffer.
	ErrNotYetEligible = errors.New("vault: puzzle is within 24-hour release buffer")
	// ErrSessionUnconfigured is returned on cache misses when no AoC session cookie has been configured.
	ErrSessionUnconfigured = errors.New("vault: AoC session cookie is not configured")
	// ErrSessionExpired is returned when the AoC session cookie circuit breaker is open/expired.
	ErrSessionExpired = errors.New("vault: AoC session cookie is expired or invalid")
	// ErrPart2Locked is returned when Part 2 prose is requested before Part 1 is solved on AoC.
	ErrPart2Locked = errors.New("vault: part 2 is not yet unlocked")
	// ErrInvalidCookieArg is returned when SetCookie is called with an empty or blank cookie.
	ErrInvalidCookieArg = errors.New("vault: session cookie must not be empty")
	// ErrInvalidPuzzleKey is returned when puzzle coordinates fail validation.
	ErrInvalidPuzzleKey = errors.New("vault: invalid puzzle coordinates")
	// ErrNotFound is returned when AoC reports a requested resource does not exist.
	ErrNotFound = errors.New("vault: requested puzzle resource not found")
	// ErrStorageUnavailable is returned when pstore cannot be read or written.
	ErrStorageUnavailable = errors.New("vault: persistent storage unavailable")
	// ErrNotStuck is returned when UnstickPuzzle is called for a puzzle that is not parked.
	ErrNotStuck = errors.New("vault: puzzle is not parked as stuck")
	// ErrAlreadySolved is returned when UnstickPuzzle is called for a puzzle already marked solved.
	ErrAlreadySolved = errors.New("vault: puzzle is already solved")
)

const alertIssueBody = `The Advent of Code session cookie is expired or invalid. Outbound Advent of Code requests have been paused (circuit breaker tripped).

To recover:
1. Obtain a valid Advent of Code session cookie for the automation account.
2. Push the refreshed cookie via:
   pbpaste | aocctl cookie -
3. Once validated, the controller will resume Advent of Code operations and close this issue automatically.`

// MetricsSnapshot is an atomic, lock-safe snapshot of AoC vault state for Prometheus scraping.
type MetricsSnapshot struct {
	SessionValid  bool
	YearStars     map[int32]int32
	StuckByReason map[string]int32
}

// YearCalendarSnapshot is a read-only, deep-cloned copy of a synced year's star calendar.
type YearCalendarSnapshot struct {
	Year           int32
	DayStars       map[int32]int32
	TotalStars     int32
	LastSyncedUnix int64
}

// DashboardSnapshot is an atomic, lock-safe, credential-free snapshot of AoC vault state
// for read-only dashboard handlers.
type DashboardSnapshot struct {
	Session        *pb.SessionStatus
	Calendars      map[int32]YearCalendarSnapshot
	LastSyncedUnix int64
	StuckEntries   []*pb.StuckEntry
}

// SetCookieOutcome describes the result of SetCookie validation, alert cleanup, and star sync.
type SetCookieOutcome struct {
	Session            *pb.SessionStatus
	Stars              *pb.StarSummary
	ClosedAlertIssueID int64
	Warning            string
}

// VaultStatus bundles the controller's AoC session, star summary, and next eligible puzzle.
type VaultStatus struct {
	Session    *pb.SessionStatus
	Stars      *pb.StarSummary
	NextPuzzle *pb.NextPuzzleStatus
}

type cachedPayload struct {
	data      []byte
	fromCache bool
}

// Manager coordinates write-once pstore caching, lazy star calendar sync,
// startup hydration, lock-safe metrics snapshots, and the AoC session circuit breaker.
type Manager struct {
	store  store.Store
	aoc    aoc.AoCClient
	gh     github.GitHubClient
	now    func() time.Time
	flight *flightGroup

	// Lock ordering: always acquire breakerMu before mu; never acquire breakerMu while holding mu.
	breakerMu   sync.Mutex
	mu          sync.RWMutex
	hydrated    bool
	cookieState *pb.StoredCookieState
	calendars   map[int32]*pb.StoredStarCalendar
	stuck       *pb.StoredStuckMap
}

// NewManager constructs a Manager using the provided storage, AoC, and GitHub clients.
func NewManager(st store.Store, aocClient aoc.AoCClient, gh github.GitHubClient, now func() time.Time) *Manager {
	if now == nil {
		now = time.Now
	}
	return &Manager{
		store:  st,
		aoc:    aocClient,
		gh:     gh,
		now:    now,
		flight: &flightGroup{},
		cookieState: &pb.StoredCookieState{
			State: pb.SessionState_SESSION_STATE_UNCONFIGURED,
		},
		calendars: make(map[int32]*pb.StoredStarCalendar),
		stuck: &pb.StoredStuckMap{
			Entries: make(map[string]*pb.StuckEntry),
		},
	}
}

// Hydrate loads persisted cookie state, star calendars, and stuck entries from pstore
// and updates in-memory state atomically.
func (m *Manager) Hydrate(ctx context.Context) error {
	if m.store == nil {
		return ErrStorageUnavailable
	}

	cookieState := &pb.StoredCookieState{
		State: pb.SessionState_SESSION_STATE_UNCONFIGURED,
	}
	rawCookie, err := m.store.Read(ctx, KeyAuthCookie)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: read cookie state: %v", ErrStorageUnavailable, err)
		}
	} else if len(rawCookie) > 0 {
		var parsed pb.StoredCookieState
		if err := proto.Unmarshal(rawCookie, &parsed); err != nil {
			return fmt.Errorf("%w: unmarshal cookie state: %v", ErrStorageUnavailable, err)
		}
		if parsed.GetState() == pb.SessionState_SESSION_STATE_UNSPECIFIED {
			parsed.State = pb.SessionState_SESSION_STATE_UNCONFIGURED
		}
		cookieState = &parsed
	}

	calKeys, err := m.store.GetKeys(ctx, KeyCalendarPrefix)
	if err != nil {
		return fmt.Errorf("%w: list calendars: %v", ErrStorageUnavailable, err)
	}
	calendars := make(map[int32]*pb.StoredStarCalendar, len(calKeys))
	for _, key := range calKeys {
		rawCal, err := m.store.Read(ctx, key)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return fmt.Errorf("%w: read calendar %s: %v", ErrStorageUnavailable, key, err)
		}
		var cal pb.StoredStarCalendar
		if err := proto.Unmarshal(rawCal, &cal); err != nil {
			return fmt.Errorf("%w: unmarshal calendar %s: %v", ErrStorageUnavailable, key, err)
		}
		if cal.GetYear() > 0 {
			calendars[cal.GetYear()] = &cal
		}
	}

	stuck := &pb.StoredStuckMap{
		Entries: make(map[string]*pb.StuckEntry),
	}
	rawStuck, err := m.store.Read(ctx, KeyStuck)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w: read stuck map: %v", ErrStorageUnavailable, err)
		}
	} else if len(rawStuck) > 0 {
		var parsed pb.StoredStuckMap
		if err := proto.Unmarshal(rawStuck, &parsed); err != nil {
			return fmt.Errorf("%w: unmarshal stuck map: %v", ErrStorageUnavailable, err)
		}
		if parsed.Entries == nil {
			parsed.Entries = make(map[string]*pb.StuckEntry)
		}
		stuck = &parsed
	}

	m.mu.Lock()
	m.cookieState = cookieState
	m.calendars = calendars
	m.stuck = stuck
	m.hydrated = true
	m.mu.Unlock()
	return nil
}

func (m *Manager) ensureHydrated(ctx context.Context) error {
	m.mu.RLock()
	ok := m.hydrated
	m.mu.RUnlock()
	if ok {
		return nil
	}

	_, err := m.flight.Do(ctx, "__hydrate__", func(fctx context.Context) (any, error) {
		m.mu.RLock()
		already := m.hydrated
		m.mu.RUnlock()
		if already {
			return nil, nil
		}
		return nil, m.Hydrate(fctx)
	})
	return err
}

// Snapshot returns an atomic copy of session validity, synced year star counts,
// and parked stuck counts by reason under RLock with zero network or pstore I/O.
func (m *Manager) Snapshot() MetricsSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()

	yearStars := make(map[int32]int32, len(m.calendars))
	for y, cal := range m.calendars {
		yearStars[y] = cal.GetTotalStars()
	}
	stuckByReason := make(map[string]int32)
	for _, entry := range m.stuck.GetEntries() {
		stuckByReason[normalizeStuckReason(entry.GetReason())]++
	}
	return MetricsSnapshot{
		SessionValid:  m.cookieState.GetState() == pb.SessionState_SESSION_STATE_VALID,
		YearStars:     yearStars,
		StuckByReason: stuckByReason,
	}
}

// DashboardSnapshot returns an atomic, credential-free snapshot of session status,
// per-year day star calendars, maximum last-synced timestamp, and deterministically
// sorted stuck entries under RLock with zero network or pstore I/O.
func (m *Manager) DashboardSnapshot() DashboardSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()

	calendars := make(map[int32]YearCalendarSnapshot, len(m.calendars))
	var latestSynced int64
	for y, cal := range m.calendars {
		if cal == nil {
			continue
		}
		dayStars := maps.Clone(cal.GetDayStars())
		if dayStars == nil {
			dayStars = make(map[int32]int32)
		}
		synced := cal.GetLastSyncedUnix()
		if synced > latestSynced {
			latestSynced = synced
		}
		year := cal.GetYear()
		if year == 0 {
			year = y
		}
		calendars[y] = YearCalendarSnapshot{
			Year:           year,
			DayStars:       dayStars,
			TotalStars:     cal.GetTotalStars(),
			LastSyncedUnix: synced,
		}
	}

	return DashboardSnapshot{
		Session:        m.sessionStatusLocked(),
		Calendars:      calendars,
		LastSyncedUnix: latestSynced,
		StuckEntries:   m.stuckEntriesLocked(),
	}
}

// GetPuzzleSpec returns clean puzzle prose for (year, day, part), serving from
// write-once pstore cache on hits and coalescing upstream AoC fetches on misses.
func (m *Manager) GetPuzzleSpec(ctx context.Context, year, day, part int32) (string, bool, error) {
	if err := puzzle.ValidateAoCKey(year, day, part); err != nil {
		return "", false, fmt.Errorf("%w: %v", ErrInvalidPuzzleKey, err)
	}
	if !puzzle.IsEligibleAt(year, day, m.now()) {
		return "", false, ErrNotYetEligible
	}

	payload, fromCache, err := m.fetchAndCacheOnce(ctx, KeySpec(year, day, part), func(fctx context.Context, session string) ([]byte, error) {
		spec, err := m.aoc.FetchSpec(fctx, session, year, day, part)
		if err != nil {
			return nil, err
		}
		if spec == nil || strings.TrimSpace(spec.Prose) == "" {
			return nil, fmt.Errorf("%w: empty puzzle spec prose", aoc.ErrParseFailed)
		}
		return []byte(spec.Prose), nil
	})
	if err != nil {
		return "", false, err
	}
	return string(payload), fromCache, nil
}

// GetPuzzleInput returns verbatim raw puzzle input bytes for (year, day).
// This is an internal-only controller method and is never exposed via gRPC or CLI.
func (m *Manager) GetPuzzleInput(ctx context.Context, year, day int32) ([]byte, error) {
	if err := puzzle.ValidateAoCKey(year, day, 1); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPuzzleKey, err)
	}
	if !puzzle.IsEligibleAt(year, day, m.now()) {
		return nil, ErrNotYetEligible
	}

	payload, _, err := m.fetchAndCacheOnce(ctx, KeyInput(year, day), func(fctx context.Context, session string) ([]byte, error) {
		raw, err := m.aoc.FetchInput(fctx, session, year, day)
		if err != nil {
			return nil, err
		}
		if len(raw) == 0 {
			return nil, fmt.Errorf("%w: empty puzzle input", aoc.ErrParseFailed)
		}
		return raw, nil
	})
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), payload...), nil
}

func (m *Manager) fetchAndCacheOnce(ctx context.Context, key string, fetchFn func(context.Context, string) ([]byte, error)) ([]byte, bool, error) {
	if m.store == nil {
		return nil, false, ErrStorageUnavailable
	}

	// Cache hits bypass hydration, session state, and AoC calls completely.
	cached, err := m.store.Read(ctx, key)
	if err == nil {
		return cached, true, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return nil, false, fmt.Errorf("%w: read %s: %v", ErrStorageUnavailable, key, err)
	}

	if err := m.ensureHydrated(ctx); err != nil {
		return nil, false, err
	}
	if _, err := m.activeSession(); err != nil {
		return nil, false, err
	}

	resAny, err := m.flight.Do(ctx, key, func(fctx context.Context) (any, error) {
		// Double-check pstore inside the coalesced flight.
		cachedAgain, err := m.store.Read(fctx, key)
		if err == nil {
			return cachedPayload{data: cachedAgain, fromCache: true}, nil
		}
		if !errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("%w: read %s: %v", ErrStorageUnavailable, key, err)
		}

		session, err := m.activeSession()
		if err != nil {
			return nil, err
		}

		raw, err := fetchFn(fctx, session)
		if err != nil {
			switch {
			case errors.Is(err, aoc.ErrAuthExpired):
				m.tripCircuitBreaker(fctx)
				return nil, ErrSessionExpired
			case errors.Is(err, aoc.ErrPart2Locked):
				return nil, ErrPart2Locked
			case errors.Is(err, aoc.ErrNotFound):
				return nil, fmt.Errorf("%w: %v", ErrNotFound, err)
			default:
				return nil, err
			}
		}

		if err := m.store.Write(fctx, key, raw); err != nil {
			return nil, fmt.Errorf("%w: write %s: %v", ErrStorageUnavailable, key, err)
		}
		return cachedPayload{data: raw, fromCache: false}, nil
	})
	if err != nil {
		return nil, false, err
	}

	res := resAny.(cachedPayload)
	return res.data, res.fromCache, nil
}

func (m *Manager) activeSession() (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	switch m.cookieState.GetState() {
	case pb.SessionState_SESSION_STATE_VALID:
		if m.cookieState.GetSession() == "" {
			return "", ErrSessionUnconfigured
		}
		return m.cookieState.GetSession(), nil
	case pb.SessionState_SESSION_STATE_EXPIRED:
		return "", ErrSessionExpired
	default:
		return "", ErrSessionUnconfigured
	}
}

// SetCookie validates a session cookie with AoC, activates or trips the circuit breaker,
// auto-closes any open alert issue on recovery, and performs a lazy star calendar sync.
func (m *Manager) SetCookie(ctx context.Context, rawSession string) (*SetCookieOutcome, error) {
	session := strings.TrimSpace(rawSession)
	if session == "" {
		return nil, ErrInvalidCookieArg
	}
	if m.store == nil {
		return nil, ErrStorageUnavailable
	}
	if err := m.ensureHydrated(ctx); err != nil {
		return nil, err
	}

	events, err := m.aoc.FetchEvents(ctx, session)
	if err != nil {
		if errors.Is(err, aoc.ErrAuthExpired) {
			m.tripCircuitBreaker(ctx)
			return nil, ErrSessionExpired
		}
		return nil, err
	}

	closedAlertID, warning, err := m.activateSessionAndCloseAlerts(ctx, session)
	if err != nil {
		return nil, err
	}

	if err := m.syncCalendarsFromEvents(ctx, session, events); err != nil {
		return nil, err
	}

	m.mu.RLock()
	sessionStatus := m.sessionStatusLocked()
	starSummary := m.starSummaryLocked()
	m.mu.RUnlock()

	return &SetCookieOutcome{
		Session:            sessionStatus,
		Stars:              starSummary,
		ClosedAlertIssueID: closedAlertID,
		Warning:            warning,
	}, nil
}

func (m *Manager) activateSessionAndCloseAlerts(ctx context.Context, session string) (int64, string, error) {
	m.breakerMu.Lock()
	defer m.breakerMu.Unlock()

	m.mu.RLock()
	prevAlertID := m.cookieState.GetAlertIssueId()
	m.mu.RUnlock()

	nowUnix := m.now().Unix()
	validState := &pb.StoredCookieState{
		Session:       session,
		State:         pb.SessionState_SESSION_STATE_VALID,
		AlertIssueId:  prevAlertID,
		UpdatedAtUnix: nowUnix,
	}
	if err := m.writeCookieState(ctx, validState); err != nil {
		return 0, "", err
	}

	m.mu.Lock()
	m.cookieState = cloneCookieState(validState)
	m.mu.Unlock()

	if m.gh == nil {
		return 0, "", nil
	}

	var closedID int64
	var warnings []string
	clearTracked := false

	if prevAlertID > 0 {
		iss, err := m.gh.GetIssue(ctx, prevAlertID)
		switch {
		case err == nil:
			if iss.State == github.IssueStateOpen {
				if cerr := m.gh.CloseIssue(ctx, prevAlertID); cerr != nil {
					warnings = append(warnings, fmt.Sprintf("failed to close alert issue #%d: %v", prevAlertID, cerr))
				} else {
					closedID = prevAlertID
					clearTracked = true
				}
			} else {
				clearTracked = true
			}
		case errors.Is(err, github.ErrIssueNotFound):
			clearTracked = true
		default:
			warnings = append(warnings, fmt.Sprintf("failed to inspect alert issue #%d: %v", prevAlertID, err))
		}
	}

	openIssues, err := m.gh.ListOpenIssues(ctx)
	if err != nil {
		warnings = append(warnings, fmt.Sprintf("failed to list open alert issues: %v", err))
	} else {
		for _, iss := range openIssues {
			if iss.Title != AlertIssueTitle {
				continue
			}
			if cerr := m.gh.CloseIssue(ctx, iss.Number); cerr != nil {
				warnings = append(warnings, fmt.Sprintf("failed to close alert issue #%d: %v", iss.Number, cerr))
			} else if closedID == 0 {
				closedID = iss.Number
			}
			if iss.Number == prevAlertID && cerrOK(warnings, iss.Number) {
				clearTracked = true
			}
		}
	}

	if clearTracked && prevAlertID > 0 {
		cleared := cloneCookieState(validState)
		cleared.AlertIssueId = 0
		if err := m.writeCookieState(ctx, cleared); err != nil {
			warnings = append(warnings, fmt.Sprintf("failed to clear alert_issue_id in pstore: %v", err))
		} else {
			m.mu.Lock()
			if m.cookieState.GetState() == pb.SessionState_SESSION_STATE_VALID &&
				m.cookieState.GetAlertIssueId() == prevAlertID {
				m.cookieState.AlertIssueId = 0
			}
			m.mu.Unlock()
		}
	}

	return closedID, strings.Join(warnings, "; "), nil
}

func cerrOK(warnings []string, issueNum int64) bool {
	prefix := fmt.Sprintf("failed to close alert issue #%d:", issueNum)
	for _, w := range warnings {
		if strings.Contains(w, prefix) {
			return false
		}
	}
	return true
}

func (m *Manager) syncCalendarsFromEvents(ctx context.Context, session string, events *aoc.EventSummary) error {
	if events == nil || len(events.YearStars) == 0 {
		return nil
	}

	years := make([]int32, 0, len(events.YearStars))
	for y := range events.YearStars {
		if puzzle.DaysInYear(y) > 0 {
			years = append(years, y)
		}
	}
	slices.Sort(years)

	nowUnix := m.now().Unix()
	for _, y := range years {
		eventStars := events.YearStars[y]

		m.mu.RLock()
		cached := m.calendars[y]
		m.mu.RUnlock()

		var nextCal *pb.StoredStarCalendar
		switch {
		case eventStars == 0:
			nextCal = buildStoredCalendar(y, nil, nowUnix)
		case cached == nil || cached.GetTotalStars() != eventStars:
			fetched, err := m.aoc.FetchStars(ctx, session, y)
			if err != nil {
				if errors.Is(err, aoc.ErrAuthExpired) {
					m.tripCircuitBreaker(ctx)
					return ErrSessionExpired
				}
				return err
			}
			var dayMap map[int32]int32
			if fetched != nil {
				dayMap = fetched.Stars
			}
			nextCal = buildStoredCalendar(y, dayMap, nowUnix)
		default:
			nextCal = proto.Clone(cached).(*pb.StoredStarCalendar)
			nextCal.LastSyncedUnix = nowUnix
		}

		if err := m.writeCalendar(ctx, y, nextCal); err != nil {
			return err
		}

		m.mu.Lock()
		m.calendars[y] = nextCal
		m.mu.Unlock()
	}
	return nil
}

func (m *Manager) writeCalendar(ctx context.Context, year int32, cal *pb.StoredStarCalendar) error {
	encoded, err := proto.Marshal(cal)
	if err != nil {
		return fmt.Errorf("%w: marshal calendar %d: %v", ErrStorageUnavailable, year, err)
	}
	if err := m.store.Write(ctx, KeyCalendar(year), encoded); err != nil {
		return fmt.Errorf("%w: write calendar %d: %v", ErrStorageUnavailable, year, err)
	}
	return nil
}

func buildStoredCalendar(year int32, rawStars map[int32]int32, nowUnix int64) *pb.StoredStarCalendar {
	days := puzzle.DaysInYear(year)
	dayStars := make(map[int32]int32, days)
	var total int32
	for d := int32(1); d <= days; d++ {
		s := rawStars[d]
		dayStars[d] = s
		total += s
	}
	return &pb.StoredStarCalendar{
		Year:           year,
		DayStars:       dayStars,
		TotalStars:     total,
		LastSyncedUnix: nowUnix,
	}
}

// Status returns the current AoC session status, ascending star summary, and
// next eligible puzzle. When forceSync is false and pstore is unavailable while
// unhydrated, it degrades gracefully instead of failing M1 status queries.
func (m *Manager) Status(ctx context.Context, forceSync bool) (*VaultStatus, error) {
	if err := m.ensureHydrated(ctx); err != nil {
		if !forceSync {
			return &VaultStatus{
				Session: &pb.SessionStatus{
					State: pb.SessionState_SESSION_STATE_UNCONFIGURED,
				},
				Stars: &pb.StarSummary{},
				NextPuzzle: &pb.NextPuzzleStatus{
					HasNext: false,
					Reason:  "storage_unavailable",
				},
			}, nil
		}
		return nil, err
	}

	if syncErr := m.syncCalendarsIfNeeded(ctx, forceSync); syncErr != nil && forceSync {
		return nil, syncErr
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	sessionStatus := m.sessionStatusLocked()
	starSummary := m.starSummaryLocked()
	nextPuzzle := m.nextPuzzleStatusLocked()

	return &VaultStatus{
		Session:    sessionStatus,
		Stars:      starSummary,
		NextPuzzle: nextPuzzle,
	}, nil
}

func (m *Manager) syncCalendarsIfNeeded(ctx context.Context, forceSync bool) error {
	m.mu.RLock()
	isValid := m.cookieState.GetState() == pb.SessionState_SESSION_STATE_VALID
	hasSynced := false
	for _, cal := range m.calendars {
		if cal.GetLastSyncedUnix() > 0 {
			hasSynced = true
			break
		}
	}
	m.mu.RUnlock()

	if !isValid || (!forceSync && hasSynced) {
		return nil
	}

	_, syncErr := m.flight.Do(ctx, "calendar-sync", func(fctx context.Context) (any, error) {
		session, err := m.activeSession()
		if err != nil {
			return nil, nil
		}
		events, err := m.aoc.FetchEvents(fctx, session)
		if err != nil {
			if errors.Is(err, aoc.ErrAuthExpired) {
				m.tripCircuitBreaker(fctx)
				return nil, ErrSessionExpired
			}
			return nil, err
		}
		return nil, m.syncCalendarsFromEvents(fctx, session, events)
	})
	return syncErr
}

// NextEligiblePuzzle ensures hydration (and performs an initial coalesced star sync
// when the session is VALID and no calendar has synced yet), returning the next
// eligible puzzle (if any), current SessionState, and reason string.
func (m *Manager) NextEligiblePuzzle(ctx context.Context) (*pb.PuzzleKey, pb.SessionState, string, error) {
	if err := m.ensureHydrated(ctx); err != nil {
		return nil, pb.SessionState_SESSION_STATE_UNCONFIGURED, "", err
	}

	if syncErr := m.syncCalendarsIfNeeded(ctx, false); syncErr != nil && !errors.Is(syncErr, ErrSessionExpired) {
		m.mu.RLock()
		state := m.sessionStatusLocked().GetState()
		m.mu.RUnlock()
		return nil, state, "", syncErr
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	state := m.sessionStatusLocked().GetState()
	next := m.nextPuzzleStatusLocked()
	return next.GetPuzzle(), state, next.GetReason(), nil
}

// SelectAutoRetryCandidate ensures hydration and snapshots cloned calendars and
// stuck entries under RLock before invoking SelectNextAutoRetryPuzzle without holding m.mu.
func (m *Manager) SelectAutoRetryCandidate(
	ctx context.Context,
	cycleOf func(*pb.PuzzleKey) (int32, error),
	maxAutoCycles int32,
	cooldown time.Duration,
) (*pb.StuckEntry, bool, error) {
	if err := m.ensureHydrated(ctx); err != nil {
		return nil, false, err
	}

	m.mu.RLock()
	calendarsSnap := make(map[int32]*pb.StoredStarCalendar, len(m.calendars))
	for y, cal := range m.calendars {
		if cal != nil {
			calendarsSnap[y] = proto.Clone(cal).(*pb.StoredStarCalendar)
		}
	}
	stuckSnap := cloneStuckMap(m.stuck)
	m.mu.RUnlock()

	return SelectNextAutoRetryPuzzle(m.now(), calendarsSnap, stuckSnap, cycleOf, maxAutoCycles, cooldown)
}

// IsPuzzleSolved reports whether the cached star calendar records (year, day, part) as solved.
func (m *Manager) IsPuzzleSolved(year, day, part int32) bool {
	if err := puzzle.ValidateAoCKey(year, day, part); err != nil {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.calendars[year].GetDayStars()[day] >= part
}

// HasHydratedCalendars reports whether pstore hydration completed and at least
// one year's star calendar is loaded in memory (zero network or pstore I/O).
func (m *Manager) HasHydratedCalendars() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.hydrated && len(m.calendars) > 0
}

// ParkPuzzle validates and persists a stuck entry to KeyStuck before updating
// in-memory state.
func (m *Manager) ParkPuzzle(ctx context.Context, entry *pb.StuckEntry) error {
	if entry == nil || entry.GetPuzzle() == nil {
		return fmt.Errorf("%w: stuck entry puzzle is required", ErrInvalidPuzzleKey)
	}
	p := entry.GetPuzzle()
	y, d, part := p.GetYear(), p.GetDay(), p.GetPart()
	if err := puzzle.ValidateAoCKey(y, d, part); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidPuzzleKey, err)
	}
	if m.store == nil {
		return ErrStorageUnavailable
	}
	if err := m.ensureHydrated(ctx); err != nil {
		return err
	}

	cloned := proto.Clone(entry).(*pb.StuckEntry)
	if cloned.GetParkedAtUnix() <= 0 {
		cloned.ParkedAtUnix = m.now().Unix()
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	updated := cloneStuckMap(m.stuck)
	updated.Entries[puzzle.KeyString(y, d, part)] = cloned
	if err := m.writeStuckMap(ctx, updated); err != nil {
		return err
	}
	m.stuck = updated
	return nil
}

// UnstickPuzzle removes a parked puzzle from KeyStuck before updating in-memory
// state, returning a defensive clone of the removed entry and remaining stuck count.
func (m *Manager) UnstickPuzzle(ctx context.Context, year, day, part int32) (*pb.StuckEntry, int32, error) {
	if err := puzzle.ValidateAoCKey(year, day, part); err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrInvalidPuzzleKey, err)
	}
	if m.store == nil {
		return nil, 0, ErrStorageUnavailable
	}
	if err := m.ensureHydrated(ctx); err != nil {
		return nil, 0, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.calendars[year].GetDayStars()[day] >= part {
		return nil, 0, ErrAlreadySolved
	}

	key := puzzle.KeyString(year, day, part)
	existing, ok := m.stuck.GetEntries()[key]
	if !ok {
		return nil, 0, ErrNotStuck
	}

	var removed *pb.StuckEntry
	if existing != nil {
		removed = proto.Clone(existing).(*pb.StuckEntry)
	}

	updated := cloneStuckMap(m.stuck)
	delete(updated.Entries, key)
	if err := m.writeStuckMap(ctx, updated); err != nil {
		return nil, 0, err
	}
	m.stuck = updated
	return removed, int32(len(updated.Entries)), nil
}

// StuckEntries returns defensive clones of all parked stuck entries sorted
// deterministically oldest-first by puzzle coordinate.
func (m *Manager) StuckEntries() []*pb.StuckEntry {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stuckEntriesLocked()
}

func (m *Manager) stuckEntriesLocked() []*pb.StuckEntry {
	entries := m.stuck.GetEntries()
	out := make([]*pb.StuckEntry, 0, len(entries))
	for _, entry := range entries {
		if entry == nil {
			continue
		}
		out = append(out, proto.Clone(entry).(*pb.StuckEntry))
	}
	slices.SortFunc(out, func(a, b *pb.StuckEntry) int {
		return puzzle.CompareKeys(a.GetPuzzle(), b.GetPuzzle())
	})
	return out
}

// SubmitAnswer validates coordinates, ensures hydration and an active session,
// submits the answer to AoC, and trips the circuit breaker on expired auth.
func (m *Manager) SubmitAnswer(ctx context.Context, year, day, part int32, answer string) (*aoc.SubmitResult, error) {
	if err := puzzle.ValidateAoCKey(year, day, part); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPuzzleKey, err)
	}
	if err := m.ensureHydrated(ctx); err != nil {
		return nil, err
	}
	session, err := m.activeSession()
	if err != nil {
		return nil, err
	}

	res, err := m.aoc.SubmitAnswer(ctx, session, year, day, part, answer)
	if err != nil {
		if errors.Is(err, aoc.ErrAuthExpired) {
			m.tripCircuitBreaker(ctx)
			return nil, ErrSessionExpired
		}
		return nil, err
	}
	if res != nil && res.Outcome == aoc.OutcomeAuthExpired {
		m.tripCircuitBreaker(ctx)
		return nil, ErrSessionExpired
	}
	return res, nil
}

// RecordSolvedStar records a newly earned star for (year, day, part), persists the
// updated calendar to pstore, and updates the in-memory calendar immediately.
func (m *Manager) RecordSolvedStar(ctx context.Context, year, day, part int32) error {
	if err := puzzle.ValidateAoCKey(year, day, part); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidPuzzleKey, err)
	}
	if m.store == nil {
		return ErrStorageUnavailable
	}
	if err := m.ensureHydrated(ctx); err != nil {
		return err
	}

	m.mu.RLock()
	dayStars := maps.Clone(m.calendars[year].GetDayStars())
	m.mu.RUnlock()
	if dayStars == nil {
		dayStars = make(map[int32]int32)
	}
	if part > dayStars[day] {
		dayStars[day] = part
	}

	nextCal := buildStoredCalendar(year, dayStars, m.now().Unix())
	if err := m.writeCalendar(ctx, year, nextCal); err != nil {
		return err
	}

	m.mu.Lock()
	m.calendars[year] = nextCal
	m.mu.Unlock()
	return nil
}

// ResyncYear fetches the star calendar for year from AoC, persists it to pstore,
// and updates the in-memory calendar.
func (m *Manager) ResyncYear(ctx context.Context, year int32) error {
	if puzzle.DaysInYear(year) <= 0 {
		return fmt.Errorf("%w: unsupported year %d", ErrInvalidPuzzleKey, year)
	}
	if m.store == nil {
		return ErrStorageUnavailable
	}
	if err := m.ensureHydrated(ctx); err != nil {
		return err
	}
	session, err := m.activeSession()
	if err != nil {
		return err
	}

	fetched, err := m.aoc.FetchStars(ctx, session, year)
	if err != nil {
		if errors.Is(err, aoc.ErrAuthExpired) {
			m.tripCircuitBreaker(ctx)
			return ErrSessionExpired
		}
		return err
	}

	var dayMap map[int32]int32
	if fetched != nil {
		dayMap = fetched.Stars
	}
	nextCal := buildStoredCalendar(year, dayMap, m.now().Unix())
	if err := m.writeCalendar(ctx, year, nextCal); err != nil {
		return err
	}

	m.mu.Lock()
	m.calendars[year] = nextCal
	m.mu.Unlock()
	return nil
}

func (m *Manager) tripCircuitBreaker(ctx context.Context) {
	nowUnix := m.now().Unix()

	// Immediately drop valid state and token in memory so outbound AoC calls halt at once.
	m.mu.Lock()
	m.cookieState = &pb.StoredCookieState{
		Session:       "",
		State:         pb.SessionState_SESSION_STATE_EXPIRED,
		AlertIssueId:  m.cookieState.GetAlertIssueId(),
		UpdatedAtUnix: nowUnix,
	}
	m.mu.Unlock()

	m.breakerMu.Lock()
	defer m.breakerMu.Unlock()

	m.mu.RLock()
	if m.cookieState.GetState() != pb.SessionState_SESSION_STATE_EXPIRED {
		m.mu.RUnlock()
		return
	}
	existingID := m.cookieState.GetAlertIssueId()
	toPersist := cloneCookieState(m.cookieState)
	m.mu.RUnlock()

	if m.store != nil {
		_ = m.writeCookieState(ctx, toPersist)
	}

	if m.gh == nil {
		return
	}

	if existingID > 0 {
		iss, err := m.gh.GetIssue(ctx, existingID)
		if err == nil && iss.State == github.IssueStateOpen {
			return
		}
		if err != nil && !errors.Is(err, github.ErrIssueNotFound) {
			return
		}
	}

	openIssues, err := m.gh.ListOpenIssues(ctx)
	if err != nil {
		return
	}
	for _, iss := range openIssues {
		if iss.Title == AlertIssueTitle {
			m.persistAlertIDIfExpired(ctx, iss.Number)
			return
		}
	}

	newID, err := m.gh.CreateIssue(ctx, github.CreateIssueRequest{
		Title:  AlertIssueTitle,
		Body:   alertIssueBody,
		Labels: nil,
	})
	if err != nil {
		return
	}
	m.persistAlertIDIfExpired(ctx, newID)
}

func (m *Manager) persistAlertIDIfExpired(ctx context.Context, alertID int64) {
	m.mu.Lock()
	if m.cookieState.GetState() != pb.SessionState_SESSION_STATE_EXPIRED {
		m.mu.Unlock()
		return
	}
	m.cookieState.AlertIssueId = alertID
	snapshot := cloneCookieState(m.cookieState)
	m.mu.Unlock()

	if m.store != nil {
		_ = m.writeCookieState(ctx, snapshot)
	}
}

func (m *Manager) writeCookieState(ctx context.Context, st *pb.StoredCookieState) error {
	encoded, err := proto.Marshal(st)
	if err != nil {
		return fmt.Errorf("%w: marshal cookie state: %v", ErrStorageUnavailable, err)
	}
	if err := m.store.Write(ctx, KeyAuthCookie, encoded); err != nil {
		return fmt.Errorf("%w: write cookie state: %v", ErrStorageUnavailable, err)
	}
	return nil
}

func cloneCookieState(st *pb.StoredCookieState) *pb.StoredCookieState {
	if st == nil {
		return &pb.StoredCookieState{State: pb.SessionState_SESSION_STATE_UNCONFIGURED}
	}
	return proto.Clone(st).(*pb.StoredCookieState)
}

func cloneStuckMap(sm *pb.StoredStuckMap) *pb.StoredStuckMap {
	if sm == nil {
		return &pb.StoredStuckMap{
			Entries: make(map[string]*pb.StuckEntry),
		}
	}
	cloned := proto.Clone(sm).(*pb.StoredStuckMap)
	if cloned.Entries == nil {
		cloned.Entries = make(map[string]*pb.StuckEntry)
	}
	return cloned
}

func (m *Manager) writeStuckMap(ctx context.Context, sm *pb.StoredStuckMap) error {
	encoded, err := proto.Marshal(sm)
	if err != nil {
		return fmt.Errorf("%w: marshal stuck map: %v", ErrStorageUnavailable, err)
	}
	if err := m.store.Write(ctx, KeyStuck, encoded); err != nil {
		return fmt.Errorf("%w: write stuck map: %v", ErrStorageUnavailable, err)
	}
	return nil
}

func normalizeStuckReason(reason string) string {
	trimmed := strings.ToLower(strings.TrimSpace(reason))
	if trimmed == "" {
		return "unknown"
	}
	return trimmed
}

func (m *Manager) sessionStatusLocked() *pb.SessionStatus {
	state := m.cookieState.GetState()
	if state == pb.SessionState_SESSION_STATE_UNSPECIFIED {
		state = pb.SessionState_SESSION_STATE_UNCONFIGURED
	}
	return &pb.SessionStatus{
		State:         state,
		AlertIssueId:  m.cookieState.GetAlertIssueId(),
		UpdatedAtUnix: m.cookieState.GetUpdatedAtUnix(),
	}
}

func (m *Manager) starSummaryLocked() *pb.StarSummary {
	years := slices.Collect(maps.Keys(m.calendars))
	slices.Sort(years)

	outYears := make([]*pb.YearStars, 0, len(years))
	var total int32
	var latestSynced int64
	for _, y := range years {
		cal := m.calendars[y]
		stars := cal.GetTotalStars()
		total += stars
		if cal.GetLastSyncedUnix() > latestSynced {
			latestSynced = cal.GetLastSyncedUnix()
		}
		outYears = append(outYears, &pb.YearStars{
			Year:     y,
			Stars:    stars,
			MaxStars: puzzle.MaxStarsInYear(y),
		})
	}
	return &pb.StarSummary{
		TotalStars:     total,
		Years:          outYears,
		LastSyncedUnix: latestSynced,
	}
}

func (m *Manager) nextPuzzleStatusLocked() *pb.NextPuzzleStatus {
	switch m.cookieState.GetState() {
	case pb.SessionState_SESSION_STATE_EXPIRED:
		return &pb.NextPuzzleStatus{
			HasNext: false,
			Reason:  "session_expired",
		}
	case pb.SessionState_SESSION_STATE_VALID:
		nextKey, ok := SelectNextPuzzle(m.now(), m.calendars, m.stuck)
		if !ok {
			return &pb.NextPuzzleStatus{
				HasNext: false,
				Reason:  "all_solved_or_parked",
			}
		}
		return &pb.NextPuzzleStatus{
			HasNext: true,
			Puzzle:  nextKey,
			Reason:  "eligible",
		}
	default:
		return &pb.NextPuzzleStatus{
			HasNext: false,
			Reason:  "session_unconfigured",
		}
	}
}
