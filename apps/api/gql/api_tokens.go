package gql

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"corgimoney.com/ent"
	"corgimoney.com/ent/apitoken"
	"corgimoney.com/ent/userhousehold"
	"corgimoney.com/gql/model"
	apitokenmint "corgimoney.com/internal/apitoken"
	"corgimoney.com/internal/contextkeys"
	"corgimoney.com/internal/ledger"
	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/ast"
)

// API token management is session-only: a PAT must never mint, list, or
// revoke tokens (a leaked read-only token could otherwise escalate
// itself). Every entry point below checks the principal first.
var errTokenManagementRequiresSession = fmt.Errorf("API tokens can only be managed from a signed-in browser session")

func (r *Resolver) sessionPrincipal(ctx context.Context) (ledger.Principal, error) {
	p := r.principalFromCtx(ctx)
	if p.IsToken() {
		return p, errTokenManagementRequiresSession
	}
	if p.UserID <= 0 {
		return p, fmt.Errorf("unauthorized")
	}
	return p, nil
}

// createAPIToken mints a token for a household the caller belongs to.
// The plaintext is returned once; only its SHA-256 hash is stored.
func (r *Resolver) createAPIToken(ctx context.Context, name string, householdID int, scopes []model.APITokenScope, expiresAt *time.Time) (*model.CreateAPITokenPayload, error) {
	p, err := r.sessionPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		return nil, fmt.Errorf("token name must contain 1–80 characters")
	}
	if len(scopes) == 0 {
		return nil, fmt.Errorf("choose at least one scope")
	}
	var canRead, canWrite bool
	for _, scope := range scopes {
		switch scope {
		case model.APITokenScopeRead:
			canRead = true
		case model.APITokenScopeWrite:
			canWrite = true
		default:
			return nil, fmt.Errorf("unknown scope %q", scope)
		}
	}
	if expiresAt != nil && !expiresAt.After(time.Now()) {
		return nil, fmt.Errorf("expiry must be in the future")
	}

	client := ent.FromContext(ctx)
	if client == nil {
		client = r.entClient
	}
	// Membership check on committed state, like validateMutationOwner:
	// the token's household need not be the request's active household.
	bypassCtx := contextkeys.NewPrivacyBypassContext(ctx)
	member, err := r.entClient.UserHousehold.Query().
		Where(
			userhousehold.UserIDEQ(p.UserID),
			userhousehold.HouseholdIDEQ(householdID),
		).
		Exist(bypassCtx)
	if err != nil {
		return nil, err
	}
	if !member {
		return nil, fmt.Errorf("you are not a member of that household")
	}

	plaintext, hash, err := apitokenmint.Generate()
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}
	// Privacy: ApiToken create is AlwaysAllow (UserKey precedent); the
	// owner is set from the session principal here, never from input.
	// The privacy ctx still carries the caller for the filter rules on
	// the returned row's later reads.
	tokenCtx := context.WithValue(ctx, contextkeys.UserIDKey(), p.UserID)
	created, err := client.ApiToken.Create().
		SetName(name).
		SetTokenHash(hash).
		SetCanRead(canRead).
		SetCanWrite(canWrite).
		SetNillableExpiresAt(expiresAt).
		SetUserID(p.UserID).
		SetHouseholdID(householdID).
		Save(tokenCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to create API token: %w", err)
	}
	return &model.CreateAPITokenPayload{Token: plaintext, APIToken: created}, nil
}

// revokeAPIToken deletes one of the caller's tokens. Revocation is
// deletion: the hash is gone, so the bearer credential stops working
// immediately. Returns false when the token does not exist or belongs
// to someone else (privacy filtering makes the two indistinguishable).
func (r *Resolver) revokeAPIToken(ctx context.Context, id int) (bool, error) {
	p, err := r.sessionPrincipal(ctx)
	if err != nil {
		return false, err
	}
	client := ent.FromContext(ctx)
	if client == nil {
		client = r.entClient
	}
	tokenCtx := context.WithValue(ctx, contextkeys.UserIDKey(), p.UserID)
	deleted, err := client.ApiToken.Delete().
		Where(apitoken.IDEQ(id)).
		Exec(tokenCtx)
	if err != nil {
		return false, err
	}
	return deleted > 0, nil
}

// listAPITokens returns the caller's tokens in the active household.
func (r *Resolver) listAPITokens(ctx context.Context) ([]*ent.ApiToken, error) {
	p, err := r.sessionPrincipal(ctx)
	if err != nil {
		return nil, err
	}
	if p.HouseholdID <= 0 {
		return nil, fmt.Errorf("household context required")
	}
	tokenCtx := context.WithValue(ctx, contextkeys.UserIDKey(), p.UserID)
	return r.entClient.ApiToken.Query().
		Where(apitoken.HouseholdIDEQ(p.HouseholdID)).
		Order(ent.Asc(apitoken.FieldCreateTime), ent.Asc(apitoken.FieldID)).
		All(tokenCtx)
}

// apiTokenScopes derives the GraphQL scope list from the stored
// booleans, exactly as minted (WRITE implying read is an authorization
// rule, not a storage rewrite).
func apiTokenScopes(token *ent.ApiToken) []model.APITokenScope {
	scopes := []model.APITokenScope{}
	if token.CanRead {
		scopes = append(scopes, model.APITokenScopeRead)
	}
	if token.CanWrite {
		scopes = append(scopes, model.APITokenScopeWrite)
	}
	return scopes
}

// ReadOnlyTokenGuard blocks every GraphQL mutation from a read-only
// API token before it reaches a resolver or opens a transaction. The
// ledger service independently checks write scope on its own paths;
// this guard covers the mutations that do not go through the ledger
// (accounts, categories, snapshots, ...). Queries pass through.
func ReadOnlyTokenGuard(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
	if p, ok := ledger.PrincipalFromContext(ctx); ok && p.IsToken() && !p.CanWrite() {
		if graphql.HasOperationContext(ctx) {
			if op := graphql.GetOperationContext(ctx).Operation; op != nil && op.Operation == ast.Mutation {
				return func(ctx context.Context) *graphql.Response {
					return graphql.ErrorResponse(ctx, "%s", ledger.ErrReadOnly.Error())
				}
			}
		}
	}
	return next(ctx)
}
