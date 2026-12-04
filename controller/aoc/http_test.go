package aoc

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/controller/store"
)

func TestHTTPClientHeadersAndFixtures(t *testing.T) {
	t.Parallel()
	const token = "secret-cookie-token-xyz"
	eventsHTML := loadTestFixture(t, "events_partial.html")
	calHTML := loadTestFixture(t, "calendar_2025_12days.html")
	dayHTML := loadTestFixture(t, "day_part1_and_part2.html")

	var gotUA, gotCookie string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotCookie = r.Header.Get("Cookie")
		switch r.URL.Path {
		case "/events":
			_, _ = w.Write(eventsHTML)
		case "/2025":
			_, _ = w.Write(calHTML)
		case "/2015/day/1":
			_, _ = w.Write(dayHTML)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewHTTPClient(HTTPConfig{
		BaseURL: srv.URL,
	})
	var _ AoCClient = client

	ctx := context.Background()
	events, err := client.FetchEvents(ctx, token)
	if err != nil {
		t.Fatalf("FetchEvents failed: %v", err)
	}
	wantUA := "github.com/brotherlogic/adventofcode-agentic by " + DefaultContact
	if gotUA != wantUA {
		t.Fatalf("User-Agent = %q, want %q", gotUA, wantUA)
	}
	if gotCookie != "session="+token {
		t.Fatalf("Cookie = %q, want %q", gotCookie, "session="+token)
	}
	if events.YearStars[2015] != 50 || events.YearStars[2025] != 7 {
		t.Fatalf("unexpected events summary: %+v", events.YearStars)
	}

	cal, err := client.FetchStars(ctx, token, 2025)
	if err != nil {
		t.Fatalf("FetchStars failed: %v", err)
	}
	if len(cal.Stars) != 12 || cal.Stars[1] != 2 || cal.Stars[2] != 1 {
		t.Fatalf("unexpected calendar: %+v", cal)
	}

	spec, err := client.FetchSpec(ctx, token, 2015, 1, 2)
	if err != nil {
		t.Fatalf("FetchSpec failed: %v", err)
	}
	if !strings.Contains(spec.Prose, "## --- Part Two ---") {
		t.Fatalf("unexpected part 2 prose: %s", spec.Prose)
	}
}

func TestHTTPClientUserAgentOverrides(t *testing.T) {
	t.Parallel()
	const token = "secret-cookie-token-ua"

	cases := []struct {
		name   string
		cfg    HTTPConfig
		wantUA string
	}{
		{
			name:   "custom contact",
			cfg:    HTTPConfig{Contact: "ops@example.com"},
			wantUA: "github.com/brotherlogic/adventofcode-agentic by ops@example.com",
		},
		{
			name:   "explicit user agent override",
			cfg:    HTTPConfig{Contact: "ops@example.com", UserAgent: "custom-ua/1.0"},
			wantUA: "custom-ua/1.0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var gotUA string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotUA = r.Header.Get("User-Agent")
				_, _ = w.Write(loadTestFixture(t, "events_fresh.html"))
			}))
			defer srv.Close()

			cfg := tc.cfg
			cfg.BaseURL = srv.URL
			c := NewHTTPClient(cfg)
			if _, err := c.FetchEvents(context.Background(), token); err != nil {
				t.Fatalf("FetchEvents: %v", err)
			}
			if gotUA != tc.wantUA {
				t.Fatalf("User-Agent = %q, want %q", gotUA, tc.wantUA)
			}
		})
	}
}

func TestHTTPClientThrottleAndBlankSession(t *testing.T) {
	t.Parallel()
	const token = "secret-cookie-throttle"

	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = w.Write(loadTestFixture(t, "events_fresh.html"))
	}))
	defer srv.Close()

	mem := store.NewMemoryStore()
	th := NewThrottle(mem, 10*time.Millisecond, nil)
	client := NewHTTPClient(HTTPConfig{
		BaseURL:  srv.URL,
		Throttle: th,
	})

	// Blank session must be rejected before touching throttle or server.
	for _, blank := range []string{"", "   \t\n"} {
		if _, err := client.FetchEvents(context.Background(), blank); !errors.Is(err, ErrAuthExpired) {
			t.Fatalf("FetchEvents(%q) = %v, want ErrAuthExpired", blank, err)
		}
	}
	if hits != 0 {
		t.Fatalf("server hits after blank session = %d, want 0", hits)
	}
	if _, err := mem.Read(context.Background(), ThrottleKey); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("throttle store read after blank session = %v, want ErrNotFound", err)
	}

	// Valid session invokes throttle and persists ThrottleKey before GET.
	if _, err := client.FetchEvents(context.Background(), token); err != nil {
		t.Fatalf("FetchEvents failed: %v", err)
	}
	if hits != 1 {
		t.Fatalf("server hits = %d, want 1", hits)
	}
	if _, err := mem.Read(context.Background(), ThrottleKey); err != nil {
		t.Fatalf("expected ThrottleKey persisted in store: %v", err)
	}

	// Failing throttle aborts without outbound HTTP call.
	failErr := errors.New("pstore down")
	badThrottle := NewThrottle(&faultStore{inner: store.NewMemoryStore(), readErr: failErr}, time.Millisecond, nil)
	clientFail := NewHTTPClient(HTTPConfig{
		BaseURL:  srv.URL,
		Throttle: badThrottle,
	})
	if _, err := clientFail.FetchEvents(context.Background(), token); !errors.Is(err, failErr) {
		t.Fatalf("FetchEvents with failing throttle = %v, want %v", err, failErr)
	}
	if hits != 1 {
		t.Fatalf("server hits after throttle failure = %d, want 1", hits)
	}
}

func TestHTTPClientStatusAndAuthClassification(t *testing.T) {
	t.Parallel()
	const secretToken = "super-secret-session-cookie-value"

	t.Run("3xx redirects to auth classify as ErrAuthExpired without following", func(t *testing.T) {
		t.Parallel()
		for _, code := range []int{
			http.StatusMovedPermanently,
			http.StatusFound,
			http.StatusSeeOther,
			http.StatusTemporaryRedirect,
			http.StatusPermanentRedirect,
		} {
			followed := false
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasPrefix(r.URL.Path, "/auth") {
					followed = true
					w.WriteHeader(http.StatusOK)
					return
				}
				w.Header().Set("Location", "/2025/auth/login")
				w.WriteHeader(code)
			}))

			client := NewHTTPClient(HTTPConfig{BaseURL: srv.URL})
			_, err := client.FetchEvents(context.Background(), secretToken)
			srv.Close()

			if !errors.Is(err, ErrAuthExpired) {
				t.Fatalf("status %d err = %v, want ErrAuthExpired", code, err)
			}
			if followed {
				t.Fatalf("status %d followed redirect to /auth/login", code)
			}
			if strings.Contains(err.Error(), secretToken) {
				t.Fatalf("error leaked session cookie: %v", err)
			}
		}
	})

	t.Run("404 returns ErrNotFound", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.NotFoundHandler())
		defer srv.Close()

		client := NewHTTPClient(HTTPConfig{BaseURL: srv.URL})
		_, err := client.FetchSpec(context.Background(), secretToken, 2015, 1, 1)
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("404 err = %v, want ErrNotFound", err)
		}
		if strings.Contains(err.Error(), secretToken) {
			t.Fatalf("404 error leaked session cookie: %v", err)
		}
	})

	t.Run("429 returns ErrRateLimited and NOT ErrAuthExpired", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte("Please slow down"))
		}))
		defer srv.Close()

		client := NewHTTPClient(HTTPConfig{BaseURL: srv.URL})
		_, err := client.FetchEvents(context.Background(), secretToken)
		if !errors.Is(err, ErrRateLimited) {
			t.Fatalf("429 err = %v, want ErrRateLimited", err)
		}
		if errors.Is(err, ErrAuthExpired) {
			t.Fatalf("429 erroneously returned ErrAuthExpired: %v", err)
		}
		if strings.Contains(err.Error(), secretToken) {
			t.Fatalf("429 error leaked session cookie: %v", err)
		}
	})

	t.Run("5xx returns transient error and NOT ErrAuthExpired", func(t *testing.T) {
		t.Parallel()
		for _, code := range []int{http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable} {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(code)
				_, _ = w.Write([]byte("upstream error"))
			}))

			client := NewHTTPClient(HTTPConfig{BaseURL: srv.URL})
			_, err := client.FetchInput(context.Background(), secretToken, 2015, 1)
			srv.Close()

			if err == nil {
				t.Fatalf("status %d returned nil error", code)
			}
			if errors.Is(err, ErrAuthExpired) || errors.Is(err, ErrRateLimited) || errors.Is(err, ErrNotFound) {
				t.Fatalf("status %d misclassified as %v", code, err)
			}
			if strings.Contains(err.Error(), secretToken) {
				t.Fatalf("status %d leaked session cookie: %v", code, err)
			}
		}
	})

	t.Run("network error returns transient error and NOT ErrAuthExpired", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		srv.Close() // Force immediate connection refused.

		client := NewHTTPClient(HTTPConfig{BaseURL: srv.URL})
		_, err := client.FetchEvents(context.Background(), secretToken)
		if err == nil {
			t.Fatal("expected network error on closed server")
		}
		if errors.Is(err, ErrAuthExpired) {
			t.Fatalf("network error misclassified as ErrAuthExpired: %v", err)
		}
		if strings.Contains(err.Error(), secretToken) {
			t.Fatalf("network error leaked session cookie: %v", err)
		}
	})
}

func TestHTTPClientFetchInputVerbatimAndUnauthenticated(t *testing.T) {
	t.Parallel()
	const secretToken = "secret-input-cookie"

	t.Run("verbatim raw input preserves exact whitespace and newlines", func(t *testing.T) {
		t.Parallel()
		wantRaw := "  leading space\n\tindented\ntrailing space   \n\n"
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/2015/day/1/input" {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(wantRaw))
		}))
		defer srv.Close()

		client := NewHTTPClient(HTTPConfig{BaseURL: srv.URL})
		got, err := client.FetchInput(context.Background(), secretToken, 2015, 1)
		if err != nil {
			t.Fatalf("FetchInput failed: %v", err)
		}
		if string(got) != wantRaw {
			t.Fatalf("FetchInput = %q, want %q", string(got), wantRaw)
		}
	})

	t.Run("400 and 200 unauthenticated input banners return ErrAuthExpired", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			code int
			body string
		}{
			{
				name: "400 puzzle inputs differ by user",
				code: http.StatusBadRequest,
				body: "Puzzle inputs differ by user.  Please log in to get your puzzle input.",
			},
			{
				name: "200 please log in",
				code: http.StatusOK,
				body: "Please log in to get your puzzle input.",
			},
			{
				name: "200 puzzle inputs differ by user",
				code: http.StatusOK,
				body: "Puzzle inputs differ by user.",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(tc.code)
					_, _ = w.Write([]byte(tc.body))
				}))
				defer srv.Close()

				client := NewHTTPClient(HTTPConfig{BaseURL: srv.URL})
				_, err := client.FetchInput(context.Background(), secretToken, 2015, 1)
				if !errors.Is(err, ErrAuthExpired) {
					t.Fatalf("%s err = %v, want ErrAuthExpired", tc.name, err)
				}
				if strings.Contains(err.Error(), secretToken) {
					t.Fatalf("error leaked session cookie: %v", err)
				}
			})
		}
	})
}

func TestHTTPClientSubmitAnswerNotImplemented(t *testing.T) {
	t.Parallel()
	client := NewHTTPClient(HTTPConfig{})

	if _, err := client.SubmitAnswer(context.Background(), "token", 2015, 1, 1, "42"); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("SubmitAnswer = %v, want ErrNotImplemented", err)
	}

	ctxCanceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.SubmitAnswer(ctxCanceled, "token", 2015, 1, 1, "42"); !errors.Is(err, context.Canceled) {
		t.Fatalf("SubmitAnswer(canceled) = %v, want context.Canceled", err)
	}
}
