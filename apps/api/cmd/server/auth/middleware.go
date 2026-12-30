package auth

import (
	"context"
	"net/http"
	"strconv"

	"corgimoney.com/ent"
	"corgimoney.com/ent/householdcurrency"
	"corgimoney.com/ent/userhousehold"
	"corgimoney.com/internal/contextkeys"
	"github.com/alexedwards/scs/v2"
)

// Middleware authenticates from the server-side session (scs LoadAndSave
// must run first) and resolves the household scope. There is no bearer
// token path: a request without a live session cookie is a 401.
func Middleware(sm *scs.SessionManager, client *ent.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			userID := sm.GetInt(ctx, SessionUserIDKey)
			if userID == 0 {
				writeJSONError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			ctx = context.WithValue(ctx, contextkeys.UserIDKey(), userID)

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
						next.ServeHTTP(w, r.WithContext(ctx))
						return
					}
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
					return
				}

				ctx = householdCtx

				displayCurrency := resolveDisplayCurrency(r, client, ctx, uh, hid)
				if displayCurrency != nil {
					ctx = context.WithValue(ctx, contextkeys.DisplayCurrencyKey(), displayCurrency)
				}
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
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
