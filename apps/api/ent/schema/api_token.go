package schema

import (
	"corgimoney.com/ent/privacy"
	"corgimoney.com/ent/rules"
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"
)

// ApiToken is a personal access token (PAT): a bearer credential a user
// mints for one household so scripts and MCP clients can act as that user
// in that household without a browser session. Only the SHA-256 hash of
// the token is stored; the plaintext (corgi_pat_…) is shown once at
// creation and never again.
//
// Scopes are two booleans rather than a list/enum column: there are
// exactly two capabilities (read, write), booleans are queryable and
// constraint-friendly, and the GraphQL [ApiTokenScope!]! list is derived
// from them. Write implies read at authorization time, so a write-only
// row (can_write without can_read) still reads; the stored booleans are
// exactly what the user picked.
//
// Token management is per-user, not household-scoped, so there is no
// HouseholdMixin: privacy is owner-only (FilterOwner), and the custom
// GraphQL resolvers additionally require a cookie session — a PAT can
// never mint, list, or revoke tokens. The ent type itself is skipped
// from the generated GraphQL schema; the hand-written ApiToken type in
// gql/query.graphql is the only exposure, and token_hash is never in it.
type ApiToken struct {
	ent.Schema
}

func (ApiToken) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			SchemaType(map[string]string{dialect.Postgres: "varchar(80)"}).
			MaxLen(80),
		// SHA-256 hex of the plaintext token. Unique so bearer lookup is
		// a single indexed probe.
		field.String("token_hash").
			NotEmpty().
			Unique().
			Immutable().
			SchemaType(map[string]string{dialect.Postgres: "varchar(64)"}).
			MaxLen(64).
			Annotations(entgql.Skip()),
		field.Bool("can_read").Default(false).Immutable(),
		field.Bool("can_write").Default(false).Immutable(),
		field.Time("expires_at").Optional().Nillable().Immutable(),
		field.Time("last_used_at").Optional().Nillable(),
		field.Int("user_id").Positive().Immutable(),
		field.Int("household_id").Positive().Immutable(),
	}
}

func (ApiToken) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("api_tokens").
			Field("user_id").
			Unique().
			Required().
			Immutable().
			Annotations(entgql.Skip(), entsql.OnDelete(entsql.Cascade)),
		edge.From("household", Household.Type).
			Ref("api_tokens").
			Field("household_id").
			Unique().
			Required().
			Immutable().
			Annotations(entgql.Skip(), entsql.OnDelete(entsql.Cascade)),
	}
}

func (ApiToken) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "household_id"),
	}
}

func (ApiToken) Annotations() []schema.Annotation {
	// No generated GraphQL type, query field, or mutations: tokens are
	// managed only through the custom session-only resolvers.
	return []schema.Annotation{entgql.Skip()}
}

func (ApiToken) Policy() ent.Policy {
	return privacy.Policy{
		Query: privacy.QueryPolicy{
			rules.AllowPrivacyBypass(),
			rules.FilterOwner(),
		},
		Mutation: privacy.MutationPolicy{
			rules.AllowPrivacyBypass(),
			// Create follows the UserKey precedent: there is no row to
			// filter yet, so the resolver is authoritative for setting
			// user_id from the authenticated session. Updates and
			// deletes are owner-filtered.
			privacy.OnMutationOperation(
				privacy.AlwaysAllowRule(),
				ent.OpCreate,
			),
			rules.FilterOwner(),
		},
	}
}

func (ApiToken) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.Time{},
	}
}
