// Package ledger is the transport-independent core for household money
// movement: creating transactions (expense, income, transfer, investment
// buy/sell/move), merchant/tag get-or-create, and the read queries MCP
// tools need (search, lists, balances, tag summary, name resolution).
//
// GraphQL resolvers and MCP tools are thin mappings over this package.
// Every method takes an explicit Principal — who is acting, in which
// household, with what scopes — instead of fishing identity out of
// context keys, so authorization is visible at each call site. The
// service still stamps the legacy user/household context keys from the
// principal before touching Ent, because privacy rules read them.
package ledger

import (
	"context"
	"errors"

	"corgimoney.com/internal/contextkeys"
)

// Scope is a capability granted to a principal. The string values match
// the GraphQL ApiTokenScope enum.
type Scope string

const (
	ScopeRead  Scope = "READ"
	ScopeWrite Scope = "WRITE"
)

// Principal is the authenticated actor for a ledger operation.
//
// A cookie session is a full-access principal with TokenID 0 and Source
// "web". A personal access token is pinned to one household, carries the
// scopes chosen at minting, and stamps Source with the token's name so
// created transactions say where they came from.
type Principal struct {
	UserID      int
	HouseholdID int
	Scopes      []Scope
	Source      string
	// TokenID is the ApiToken row ID, or 0 for a cookie session.
	TokenID int
}

// IsToken reports whether the principal authenticated with an API token
// rather than a browser session. Token management requires a session.
func (p Principal) IsToken() bool { return p.TokenID != 0 }

func (p Principal) hasScope(s Scope) bool {
	for _, scope := range p.Scopes {
		if scope == s {
			return true
		}
	}
	return false
}

// CanWrite reports whether the principal may mutate the ledger.
func (p Principal) CanWrite() bool { return p.hasScope(ScopeWrite) }

// CanRead reports whether the principal may read the ledger. Write
// implies read: a token minted with only WRITE can still read.
func (p Principal) CanRead() bool { return p.hasScope(ScopeRead) || p.CanWrite() }

var (
	// ErrReadOnly is returned when a read-only principal attempts a write.
	ErrReadOnly = errors.New("this API token is read-only and cannot make changes")
	// ErrNoReadScope is returned when a principal has neither scope.
	ErrNoReadScope = errors.New("this API token has no read access")
)

type principalCtxKey struct{}

// WithPrincipal stores p in ctx for transports (auth middleware) that
// authenticate once and hand off to handlers (GraphQL, MCP).
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalCtxKey{}, p)
}

// PrincipalFromContext returns the principal stored by WithPrincipal.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalCtxKey{}).(Principal)
	return p, ok
}

// SessionPrincipal is the full-access principal for a cookie session.
func SessionPrincipal(userID, householdID int) Principal {
	return Principal{
		UserID:      userID,
		HouseholdID: householdID,
		Scopes:      []Scope{ScopeRead, ScopeWrite},
		Source:      "web",
	}
}

// context returns ctx stamped with the principal and the legacy
// user/household keys Ent privacy rules read. The principal is
// authoritative: keys already in ctx are overwritten, so a principal
// can never act outside its pinned household through stale context.
func (p Principal) context(ctx context.Context) context.Context {
	ctx = WithPrincipal(ctx, p)
	ctx = context.WithValue(ctx, contextkeys.UserIDKey(), p.UserID)
	ctx = context.WithValue(ctx, contextkeys.HouseholdIDKey(), p.HouseholdID)
	return ctx
}

func (p Principal) requireWrite() error {
	if p.UserID <= 0 || p.HouseholdID <= 0 {
		return errors.New("ledger: principal has no user or household")
	}
	if !p.CanWrite() {
		return ErrReadOnly
	}
	return nil
}

func (p Principal) requireRead() error {
	if p.UserID <= 0 || p.HouseholdID <= 0 {
		return errors.New("ledger: principal has no user or household")
	}
	if !p.CanRead() {
		return ErrNoReadScope
	}
	return nil
}
