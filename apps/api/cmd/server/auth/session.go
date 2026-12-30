package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/alexedwards/scs/postgresstore"
	"github.com/alexedwards/scs/v2"
)

// SessionUserIDKey is the only value stored in a browser session.
const SessionUserIDKey = "user_id"

// CSRFHeader must be present on state-changing cookie-authenticated
// requests. A cross-site form cannot set custom headers, and a cross-site
// fetch that sets one triggers a CORS preflight this API does not approve
// for other origins. Combined with SameSite=Lax this is the CSRF defense;
// there is no separate CSRF token to keep in sync.
const CSRFHeader = "X-Requested-With"
const csrfHeaderValue = "XMLHttpRequest"

// NewSessionManager builds the server-side browser session manager.
//
// Sessions live in Postgres (table `sessions`, owned by the scs
// postgresstore schema: token/data/expiry) and the browser only holds an
// opaque, hashed-at-rest token in an httpOnly cookie. Revoking a session is
// deleting its row; there is no browser JWT to expire or leak.
//
// Lifetime is a 30-day absolute cap from login; IdleTimeout ends a session
// after 14 days without a request. A finance app people open weekly stays
// signed in, a forgotten device does not stay signed in forever.
func NewSessionManager(db *sql.DB, secure bool) *scs.SessionManager {
	return newSessionManager(postgresstore.New(db), secure)
}

func newSessionManager(store scs.Store, secure bool) *scs.SessionManager {
	sm := scs.New()
	sm.Store = store
	sm.HashTokenInStore = true
	sm.Lifetime = 30 * 24 * time.Hour
	sm.IdleTimeout = 14 * 24 * time.Hour
	sm.Cookie.Name = "corgimoney_session"
	// Path=/ because the same cookie must reach /query and /auth/* both
	// directly (dev, API origin) and through the /api proxy (prod, web
	// origin, where Caddy strips the prefix before the API sees it).
	sm.Cookie.Path = "/"
	sm.Cookie.HttpOnly = true
	sm.Cookie.Secure = secure
	sm.Cookie.SameSite = http.SameSiteLaxMode
	// No Domain attribute: host-only on the app origin.
	return sm
}

// RequireCSRFHeader rejects state-changing requests that do not carry the
// custom header our frontend always sends. Safe methods pass through.
// Bearer-token requests pass through too: CSRF rides the ambient cookie,
// and Middleware ignores the cookie entirely when an Authorization
// header is present (an invalid token is a 401 there, never a fallback
// to the session).
func RequireCSRFHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			next.ServeHTTP(w, r)
			return
		}
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if r.Header.Get(CSRFHeader) != csrfHeaderValue {
				writeJSONError(w, http.StatusForbidden, "missing CSRF header")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Login establishes an authenticated session for userID, regenerating the
// session token first so a pre-login (fixated) token can never become an
// authenticated one. Must run inside scs LoadAndSave.
func Login(sm *scs.SessionManager, r *http.Request, userID int) error {
	if err := sm.RenewToken(r.Context()); err != nil {
		return err
	}
	sm.Put(r.Context(), SessionUserIDKey, userID)
	return nil
}

// SessionHandler serves the cookie-session endpoints the frontend calls
// same-origin (through the /api proxy in prod): report session state and
// log out. Login itself is the OAuth callback, which lands on the app
// origin and sets the cookie directly — no exchange code, no credential
// in any URL.
type SessionHandler struct {
	Sessions *scs.SessionManager
}

// Session reports whether the request carries a live session. The frontend
// uses it to route / to the app or the login page without guessing from
// localStorage.
func (h *SessionHandler) Session(w http.ResponseWriter, r *http.Request) {
	userID := h.Sessions.GetInt(r.Context(), SessionUserIDKey)
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": userID != 0})
}

// Logout destroys the session server-side; the cookie the browser still
// holds points at nothing afterwards.
func (h *SessionHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.Sessions.Destroy(r.Context()); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "could not destroy session")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": false})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
