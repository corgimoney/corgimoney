package ledger

import (
	"context"
	"fmt"

	"corgimoney.com/ent"
	"corgimoney.com/ent/household"
	"corgimoney.com/ent/userhousehold"
	"corgimoney.com/internal/contextkeys"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

// Service is the ledger core. It is safe for concurrent use; all state
// lives in the database.
type Service struct {
	client *ent.Client
	tracer trace.Tracer
}

// New builds a Service over client. A nil tracer becomes a no-op.
func New(client *ent.Client, tracer trace.Tracer) *Service {
	if tracer == nil {
		tracer = noop.NewTracerProvider().Tracer("ledger")
	}
	return &Service{client: client, tracer: tracer}
}

// clientFor returns the Ent client bound to ctx (the GraphQL
// transaction client when entgql.Transactioner opened one), falling
// back to the service client for MCP and direct calls.
func (s *Service) clientFor(ctx context.Context) *ent.Client {
	if c := ent.FromContext(ctx); c != nil {
		return c
	}
	return s.client
}

// inTx runs fn inside a database transaction. When the caller already
// opened one (GraphQL mutations via entgql.Transactioner, which puts
// the Tx in ctx), fn joins it and commit/rollback stay with the caller.
// Otherwise the service opens its own so MCP writes are atomic too.
func (s *Service) inTx(ctx context.Context, fn func(ctx context.Context, c *ent.Client) error) error {
	if ent.TxFromContext(ctx) != nil {
		return fn(ctx, s.clientFor(ctx))
	}
	tx, err := s.clientFor(ctx).Tx(ctx)
	if err != nil {
		// Already inside a transaction whose Tx is not in ctx (e.g. a
		// test passing tx.Client()): join it rather than fail.
		if err == ent.ErrTxStarted {
			return fn(ctx, s.clientFor(ctx))
		}
		return fmt.Errorf("ledger: begin transaction: %w", err)
	}
	ctx = ent.NewTxContext(ctx, tx)
	ctx = ent.NewContext(ctx, tx.Client())
	if err := fn(ctx, tx.Client()); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("ledger: commit transaction: %w", err)
	}
	return nil
}

// lockHousehold serializes writers per household by taking a row lock
// on the household (Postgres only; SQLite test fixtures have no row
// locks and are single-connection anyway). Merchant/tag get-or-create
// and idempotent transaction creation rely on it to make their
// check-then-insert sequences atomic. Re-entrant within one
// transaction.
func lockHousehold(ctx context.Context, c *ent.Client, householdID int) error {
	_, err := c.Household.Query().
		Where(household.IDEQ(householdID)).
		Modify(func(s *sql.Selector) {
			if s.Dialect() == dialect.Postgres {
				s.ForUpdate()
			}
		}).
		Only(ctx)
	return err
}

// ValidateMutationOwner enforces the two ownership invariants for any
// write that accepts an explicit owner user ID: (1) the authenticated
// caller must be a real user (synthetic joint users have no auth path
// and must never reach a mutation), and (2) the chosen owner must
// belong to the principal's household. Real members and synthetic joint
// users are both valid owner values.
func ValidateMutationOwner(ctx context.Context, c *ent.Client, p Principal, ownerUserID int) error {
	bypassCtx := contextkeys.NewPrivacyBypassContext(ctx)

	caller, err := c.User.Get(bypassCtx, p.UserID)
	if err != nil {
		return err
	}
	if caller.IsSynthetic {
		return fmt.Errorf("SYNTHETIC_USER_AS_CALLER")
	}

	exists, err := c.UserHousehold.Query().
		Where(
			userhousehold.UserIDEQ(ownerUserID),
			userhousehold.HouseholdIDEQ(p.HouseholdID),
		).
		Exist(bypassCtx)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("OWNER_NOT_HOUSEHOLD_MEMBER")
	}
	return nil
}
