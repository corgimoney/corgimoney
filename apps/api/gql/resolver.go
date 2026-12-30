package gql

import (
	"context"
	"log/slog"

	"corgimoney.com/ent"
	"corgimoney.com/internal/contextkeys"
	"corgimoney.com/internal/frankfurter"
	"corgimoney.com/internal/ledger"
	"corgimoney.com/internal/market/crypto"
	"corgimoney.com/internal/market/stock"
	"github.com/99designs/gqlgen/graphql"
	"github.com/getsentry/sentry-go"
	"go.opentelemetry.io/otel/trace"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	logger            *slog.Logger
	entClient         *ent.Client
	frankfurterClient *frankfurter.ClientWithResponses
	stockClient       *stock.Client
	cryptoClient      *crypto.Client
	meter             sentry.Meter
	tracer            trace.Tracer
	ledger            *ledger.Service
}

// ledgerService returns the ledger core, building it lazily so tests
// that construct Resolver directly keep working.
func (r *Resolver) ledgerService() *ledger.Service {
	if r.ledger != nil {
		return r.ledger
	}
	return ledger.New(r.entClient, r.tracer)
}

// principalFromCtx returns the authenticated principal the auth
// middleware stored in ctx. Requests that bypass the middleware (unit
// tests calling resolvers directly) get a full-access session principal
// derived from the legacy user/household context keys, matching the
// behavior those callers always had.
func (r *Resolver) principalFromCtx(ctx context.Context) ledger.Principal {
	if p, ok := ledger.PrincipalFromContext(ctx); ok {
		return p
	}
	userID, _ := ctx.Value(contextkeys.UserIDKey()).(int)
	householdID, _ := ctx.Value(contextkeys.HouseholdIDKey()).(int)
	return ledger.SessionPrincipal(userID, householdID)
}

// NewSchema creates a graphql executable schema.
func NewSchema(
	logger *slog.Logger,
	entClient *ent.Client,
	frankfurterClient *frankfurter.ClientWithResponses,
	stockClient *stock.Client,
	cryptoClient *crypto.Client,
	meter sentry.Meter,
	tracer trace.Tracer,
) graphql.ExecutableSchema {
	return NewExecutableSchema(Config{
		Resolvers: &Resolver{
			logger:            logger,
			entClient:         entClient,
			frankfurterClient: frankfurterClient,
			stockClient:       stockClient,
			cryptoClient:      cryptoClient,
			meter:             meter,
			tracer:            tracer,
			ledger:            ledger.New(entClient, tracer),
		},
	})
}
