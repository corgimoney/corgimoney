package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"

	"corgimoney.com/cmd/server/auth"
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

// Rate limits.
//
// The old global limiter keyed on RemoteAddr at 100/min. In prod every
// browser arrives through the Caddy reverse proxy over Railway's private
// network, so RemoteAddr is Caddy's private IP for every user: one shared
// 100 req/min bucket for the whole user base. A single account refresh
// (mutation + Relay's household-wide refetch storm, ~25 network-only
// queries) could exhaust it for everyone.
//
// Now: authenticated requests are keyed by user ID, so users cannot starve
// each other and shared/NAT IPs do not collide. Unauthenticated requests
// (login, session probe, playground) are keyed by client IP at a stricter
// limit. /health is exempt (no limiter is mounted on it).
const (
	// 600/min = 10 req/s sustained per user. Normal use bursts well below
	// this (a mutation plus its refetch storm is ~25 requests); it only
	// stops a runaway client or script holding a session.
	authedRequestsPerMinute = 600
	// Login/session endpoints need a handful of requests per minute per
	// person; 60/min per IP leaves room for a household behind one NAT
	// while slowing credential/OAuth abuse.
	unauthedRequestsPerMinute = 60
)

// trustedProxyPrefixes are the hops allowed to tell us the client IP via
// X-Forwarded-For: loopback, RFC1918, IPv6 ULA/link-local, and 100.0.0.0/8
// (Railway's edge range, matching trusted_proxies in apps/web/Caddyfile).
// A request whose RemoteAddr is outside these ranges is treated as direct:
// X-Forwarded-For is ignored and RemoteAddr is the client IP, so a
// self-hosted instance exposed directly cannot have its limits evaded by
// spoofing the header.
var trustedProxyPrefixes = []string{
	"127.0.0.0/8",
	"10.0.0.0/8",
	"172.16.0.0/12",
	"192.168.0.0/16",
	"100.0.0.0/8",
	"::1/128",
	"fc00::/7",
	"fe80::/10",
}

// clientIPMiddleware resolves the client IP into the request context,
// honoring X-Forwarded-For only from trusted proxy hops. Caddy overwrites
// X-Forwarded-For with its own resolved client IP (see Caddyfile), so the
// chain we see is a single address.
func clientIPMiddleware(next http.Handler) http.Handler {
	return middleware.ClientIPFromXFF(trustedProxyPrefixes...)(next)
}

// clientIPKey is the rate-limit key for unauthenticated requests. It falls
// back to RemoteAddr when no client IP was resolved, so a resolution
// failure degrades to per-peer buckets instead of one global bucket.
func clientIPKey(r *http.Request) (string, error) {
	ip := middleware.GetClientIP(r.Context())
	if ip == "" {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		ip = host
	}
	return "ip:" + httprate.CanonicalizeIP(ip), nil
}

// rateLimitedJSON writes the 429 body. httprate has already set
// Retry-After and X-RateLimit-* headers before calling this handler; the
// JSON shape matches the API's other error responses ({"error": ...}) so
// the frontend surfaces "rate limited" instead of a bare status text.
func rateLimitedJSON(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusTooManyRequests)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "rate limited"})
}

func newIPRateLimiter() func(http.Handler) http.Handler {
	return newIPRateLimiterWithLimit(unauthedRequestsPerMinute)
}

func newIPRateLimiterWithLimit(limit int) func(http.Handler) http.Handler {
	return httprate.LimitBy(
		limit,
		time.Minute,
		clientIPKey,
		httprate.WithLimitHandler(rateLimitedJSON),
	)
}

// queryRateLimiter limits GraphQL traffic. It must run after the session
// LoadAndSave middleware: requests carrying a live session are keyed by
// user ID at the authenticated limit; requests without one (which the auth
// middleware will 401) fall into the stricter per-IP bucket so probing
// /query unauthenticated is also slowed.
func queryRateLimiter(sm *scs.SessionManager) func(http.Handler) http.Handler {
	return queryRateLimiterWithLimits(sm, authedRequestsPerMinute, unauthedRequestsPerMinute)
}

func queryRateLimiterWithLimits(sm *scs.SessionManager, authedLimit, unauthedLimit int) func(http.Handler) http.Handler {
	authed := httprate.LimitBy(
		authedLimit,
		time.Minute,
		func(r *http.Request) (string, error) {
			return fmt.Sprintf("user:%d", sm.GetInt(r.Context(), auth.SessionUserIDKey)), nil
		},
		httprate.WithLimitHandler(rateLimitedJSON),
	)
	unauthed := newIPRateLimiterWithLimit(unauthedLimit)

	return func(next http.Handler) http.Handler {
		authedHandler := authed(next)
		unauthedHandler := unauthed(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if sm.GetInt(r.Context(), auth.SessionUserIDKey) != 0 {
				authedHandler.ServeHTTP(w, r)
				return
			}
			unauthedHandler.ServeHTTP(w, r)
		})
	}
}
