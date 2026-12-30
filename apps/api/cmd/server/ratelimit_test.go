package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"corgimoney.com/cmd/server/auth"
	"github.com/alexedwards/scs/v2"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func request(remoteAddr, xff string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/query", nil)
	r.RemoteAddr = remoteAddr
	if xff != "" {
		r.Header.Set("X-Forwarded-For", xff)
	}
	return r
}

// The prod bug: every user arrived via Caddy (private RemoteAddr) and
// shared one bucket. XFF from that trusted hop must be honored so
// different clients get different keys.
func TestClientIPKeyHonorsXFFFromPrivateProxy(t *testing.T) {
	var key string
	h := clientIPMiddleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		key, _ = clientIPKey(r)
	}))

	h.ServeHTTP(httptest.NewRecorder(), request("10.0.0.5:1234", "203.0.113.7"))
	if key != "ip:203.0.113.7" {
		t.Fatalf("expected client IP from XFF, got %q", key)
	}

	// A second client behind the same proxy gets a different key.
	h.ServeHTTP(httptest.NewRecorder(), request("10.0.0.5:1234", "203.0.113.8"))
	if key != "ip:203.0.113.8" {
		t.Fatalf("expected distinct client IP from XFF, got %q", key)
	}
}

// Direct/self-host exposure: a public RemoteAddr must not be able to spoof
// XFF to evade its bucket.
func TestClientIPKeyIgnoresSpoofedXFFFromPublicPeer(t *testing.T) {
	var key string
	h := clientIPMiddleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		key, _ = clientIPKey(r)
	}))

	h.ServeHTTP(httptest.NewRecorder(), request("198.51.100.9:1234", "203.0.113.7"))
	if key != "ip:198.51.100.9" {
		t.Fatalf("expected RemoteAddr to win over spoofed XFF, got %q", key)
	}
}

// loginCookie establishes a session for userID and returns the cookie.
func loginCookie(t *testing.T, sm *scs.SessionManager, userID int) *http.Cookie {
	t.Helper()
	h := sm.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sm.Put(r.Context(), auth.SessionUserIDKey, userID)
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	for _, c := range rec.Result().Cookies() {
		if c.Name == sm.Cookie.Name {
			return c
		}
	}
	t.Fatal("no session cookie set")
	return nil
}

func TestQueryRateLimiterPerUserBuckets(t *testing.T) {
	sm := scs.New()
	h := clientIPMiddleware(sm.LoadAndSave(queryRateLimiterWithLimits(sm, 2, 100)(okHandler())))

	cookieA := loginCookie(t, sm, 1)
	cookieB := loginCookie(t, sm, 2)

	do := func(cookie *http.Cookie) *httptest.ResponseRecorder {
		// Same client IP for both users (shared NAT / household): buckets
		// must still be independent because they are keyed by user.
		r := request("10.0.0.5:1234", "203.0.113.7")
		r.AddCookie(cookie)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}

	if rec := do(cookieA); rec.Code != http.StatusOK {
		t.Fatalf("user A request 1: got %d", rec.Code)
	}
	if rec := do(cookieA); rec.Code != http.StatusOK {
		t.Fatalf("user A request 2: got %d", rec.Code)
	}
	rec := do(cookieA)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("user A request 3: expected 429, got %d", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("429 response missing Retry-After header")
	}
	var body map[string]string
	if err := json.NewDecoder(strings.NewReader(rec.Body.String())).Decode(&body); err != nil || body["error"] != "rate limited" {
		t.Fatalf("429 body not JSON rate limited error: %q", rec.Body.String())
	}

	// User B is unaffected by user A exhausting their bucket.
	if rec := do(cookieB); rec.Code != http.StatusOK {
		t.Fatalf("user B after A limited: got %d", rec.Code)
	}
}

func TestQueryRateLimiterUnauthedFallsToIPBucket(t *testing.T) {
	sm := scs.New()
	h := clientIPMiddleware(sm.LoadAndSave(queryRateLimiterWithLimits(sm, 100, 2)(okHandler())))

	do := func(xff string) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, request("10.0.0.5:1234", xff))
		return rec.Code
	}

	if code := do("203.0.113.7"); code != http.StatusOK {
		t.Fatalf("unauthed request 1: got %d", code)
	}
	if code := do("203.0.113.7"); code != http.StatusOK {
		t.Fatalf("unauthed request 2: got %d", code)
	}
	if code := do("203.0.113.7"); code != http.StatusTooManyRequests {
		t.Fatalf("unauthed request 3: expected 429, got %d", code)
	}
	// A different client IP has its own bucket.
	if code := do("203.0.113.8"); code != http.StatusOK {
		t.Fatalf("unauthed other IP: got %d", code)
	}
}

func TestIPRateLimiterPerIPBuckets(t *testing.T) {
	h := clientIPMiddleware(newIPRateLimiterWithLimit(1)(okHandler()))

	do := func(remoteAddr, xff string) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, request(remoteAddr, xff))
		return rec.Code
	}

	if code := do("10.0.0.5:1234", "203.0.113.7"); code != http.StatusOK {
		t.Fatalf("request 1: got %d", code)
	}
	if code := do("10.0.0.5:1234", "203.0.113.7"); code != http.StatusTooManyRequests {
		t.Fatalf("request 2 same IP: expected 429, got %d", code)
	}
	if code := do("10.0.0.5:1234", "203.0.113.8"); code != http.StatusOK {
		t.Fatalf("request other IP behind same proxy: got %d", code)
	}
	// Spoofed XFF from a public peer does not mint a fresh bucket.
	if code := do("198.51.100.9:1234", "203.0.113.99"); code != http.StatusOK {
		t.Fatalf("direct request 1: got %d", code)
	}
	if code := do("198.51.100.9:1234", "203.0.113.100"); code != http.StatusTooManyRequests {
		t.Fatalf("direct request 2 with spoofed XFF: expected 429, got %d", code)
	}
}
