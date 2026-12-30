package auth

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"corgimoney.com/ent"
	entapitoken "corgimoney.com/ent/apitoken"
	"corgimoney.com/ent/householdcurrency"
	"corgimoney.com/ent/userhousehold"
	"corgimoney.com/internal/apitoken"
	"corgimoney.com/internal/contextkeys"
	"corgimoney.com/internal/ledger"
	"github.com/alexedwards/scs/v2"
)

// Middleware authenticates a request and resolves its household scope.
//
// Two credential kinds, never mixed: if an Authorization header is
// present the request must carry a valid personal access token
// (Bearer corgi_pat_…) and the session cookie is ignored; otherwise
// the server-side session cookie (scs LoadAndSave must run first) is
// required. Either way a ledger.Principal lands in ctx alongside the
// legacy user/household keys.
//
// A PAT is pinned to the household it was minted for: X-Household-ID
// may repeat that household or be absent, anything else is a 403. A
// session picks its household via X-Household-ID as before.
func Middleware(sm *scs.SessionManager, client *ent.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "" {
				servePAT(w, r, next, client)
				return
			}
			serveSession(w, r, next, sm, client)
		})
	}
}

// PATMiddleware authenticates only personal access tokens (the MCP
// endpoint). Cookie sessions are not accepted there: MCP clients hold
// a token, and accepting the browser cookie would make /mcp a CSRF
// surface for no benefit.
func PATMiddleware(client *ent.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") == "" {
				writeJSONError(w, http.StatusUnauthorized, "unauthorized: personal access token required")
				return
			}
			servePAT(w, r, next, client)
		})
	}
}

func serveSession(w http.ResponseWriter, r *http.Request, next http.Handler, sm *scs.SessionManager, client *ent.Client) {
	ctx := r.Context()

	userID := sm.GetInt(ctx, SessionUserIDKey)
	if userID == 0 {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	ctx = context.WithValue(ctx, contextkeys.UserIDKey(), userID)
	householdID := 0

	householdIDStr := r.Header.Get("X-Household-ID")
	if householdIDStr != "" {
		hid, err := strconv.Atoi(householdIDStr)
		if err != nil {
			http.Error(w, "Bad Request: Invalid Household ID", http.StatusBadRequest)
			return
		}

		householdCtx := context.WithValue(ctx, contextkeys.HouseholdIDKey(), hid)

		uh, err := client.UserHousehold.Query().
			Where(
				userhousehold.UserID(userID),
				userhousehold.HouseholdID(hid),
			).
			WithHouseholdCurrency().
			Only(householdCtx)
		if err != nil {
			if ent.IsNotFound(err) {
				ctx = ledger.WithPrincipal(ctx, ledger.SessionPrincipal(userID, 0))
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		ctx = householdCtx
		householdID = hid

		displayCurrency := resolveDisplayCurrency(r, client, ctx, uh, hid)
		if displayCurrency != nil {
			ctx = context.WithValue(ctx, contextkeys.DisplayCurrencyKey(), displayCurrency)
		}
	}

	ctx = ledger.WithPrincipal(ctx, ledger.SessionPrincipal(userID, householdID))
	next.ServeHTTP(w, r.WithContext(ctx))
}

// servePAT authenticates a Bearer personal access token. Lookup is by
// SHA-256 hash under privacy bypass (there is no user context yet);
// expiry, household pinning, and continued membership are all checked
// before the principal is stamped.
func servePAT(w http.ResponseWriter, r *http.Request, next http.Handler, client *ent.Client) {
	plaintext, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || !apitoken.LooksLikeToken(plaintext) {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized: invalid API token")
		return
	}

	ctx := r.Context()
	bypassCtx := contextkeys.NewPrivacyBypassContext(ctx)
	token, err := client.ApiToken.Query().
		Where(entapitoken.TokenHashEQ(apitoken.Hash(plaintext))).
		Only(bypassCtx)
	if err != nil {
		if ent.IsNotFound(err) {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized: invalid API token")
			return
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if token.ExpiresAt != nil && !token.ExpiresAt.After(time.Now()) {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized: API token expired")
		return
	}
	if householdIDStr := r.Header.Get("X-Household-ID"); householdIDStr != "" {
		hid, err := strconv.Atoi(householdIDStr)
		if err != nil {
			http.Error(w, "Bad Request: Invalid Household ID", http.StatusBadRequest)
			return
		}
		if hid != token.HouseholdID {
			writeJSONError(w, http.StatusForbidden, "API token is pinned to a different household")
			return
		}
	}

	// The token dies with the membership: if the user left (or was
	// removed from) the household, the token stops working even
	// though its row still exists. Household keys are stamped first:
	// the eager-loaded HouseholdCurrency is household-scoped and does
	// not honor privacy bypass.
	bypassCtx = context.WithValue(bypassCtx, contextkeys.UserIDKey(), token.UserID)
	bypassCtx = context.WithValue(bypassCtx, contextkeys.HouseholdIDKey(), token.HouseholdID)
	uh, err := client.UserHousehold.Query().
		Where(
			userhousehold.UserID(token.UserID),
			userhousehold.HouseholdID(token.HouseholdID),
		).
		WithHouseholdCurrency().
		Only(bypassCtx)
	if err != nil {
		if ent.IsNotFound(err) {
			writeJSONError(w, http.StatusForbidden, "API token owner is no longer a member of its household")
			return
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	touchLastUsed(ctx, client, token)

	ctx = context.WithValue(ctx, contextkeys.UserIDKey(), token.UserID)
	ctx = context.WithValue(ctx, contextkeys.HouseholdIDKey(), token.HouseholdID)
	if displayCurrency := resolveDisplayCurrency(r, client, ctx, uh, token.HouseholdID); displayCurrency != nil {
		ctx = context.WithValue(ctx, contextkeys.DisplayCurrencyKey(), displayCurrency)
	}

	var scopes []ledger.Scope
	if token.CanRead {
		scopes = append(scopes, ledger.ScopeRead)
	}
	if token.CanWrite {
		scopes = append(scopes, ledger.ScopeWrite)
	}
	ctx = ledger.WithPrincipal(ctx, ledger.Principal{
		UserID:      token.UserID,
		HouseholdID: token.HouseholdID,
		Scopes:      scopes,
		Source:      token.Name,
		TokenID:     token.ID,
	})
	next.ServeHTTP(w, r.WithContext(ctx))
}

// touchLastUsed stamps last_used_at at most once an hour per token, so
// the common case costs no write. Best effort: a failed stamp never
// fails the request.
func touchLastUsed(ctx context.Context, client *ent.Client, token *ent.ApiToken) {
	now := time.Now()
	if token.LastUsedAt != nil && now.Sub(*token.LastUsedAt) < time.Hour {
		return
	}
	_ = client.ApiToken.UpdateOneID(token.ID).
		SetLastUsedAt(now).
		Exec(contextkeys.NewPrivacyBypassContext(ctx))
}

func resolveDisplayCurrency(
	r *http.Request,
	client *ent.Client,
	ctx context.Context,
	uh *ent.UserHousehold,
	householdID int,
) *contextkeys.DisplayCurrency {
	headerStr := r.Header.Get("X-Display-Currency-ID")
	if headerStr != "" {
		hcID, err := strconv.Atoi(headerStr)
		if err == nil {
			hc, err := client.HouseholdCurrency.Query().
				Where(
					householdcurrency.IDEQ(hcID),
					householdcurrency.HouseholdIDEQ(householdID),
				).
				Only(ctx)
			if err == nil {
				return &contextkeys.DisplayCurrency{
					HouseholdCurrencyID: hc.ID,
					Code:                hc.Code,
				}
			}
		}
	}

	if uh.Edges.HouseholdCurrency != nil {
		dc := uh.Edges.HouseholdCurrency
		return &contextkeys.DisplayCurrency{
			HouseholdCurrencyID: dc.ID,
			Code:                dc.Code,
		}
	}

	return nil
}
