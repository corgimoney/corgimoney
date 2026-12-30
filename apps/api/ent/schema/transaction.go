package schema

import (
	corgimoney_mixin "corgimoney.com/ent/schema/mixin"
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"
	"github.com/shopspring/decimal"
)

// Transaction holds the schema definition for the Transaction entity.
type Transaction struct {
	ent.Schema
}

// Fields of the Transaction.
func (Transaction) Fields() []ent.Field {
	return []ent.Field{
		field.Int("merchant_id").Optional().Nillable().Annotations(entgql.Skip(entgql.SkipMutationCreateInput)),
		field.String("description").Optional(),
		field.Time("datetime").
			Annotations(
				entgql.OrderField("DATETIME"),
			),

		field.Int("user_id").Positive(),
		field.Int("category_id").Positive(),
		field.Bool("exclude_from_reports").Default(false),
		field.Bool("pending").Default(false),

		// Client-supplied idempotency key for transaction creation
		// (GraphQL clientMutationID / MCP idempotency_key). Unique per
		// household when present; NULL (the common case, and every
		// legacy row) never collides. Set only by the ledger service,
		// never through the generated create/update inputs.
		field.String("client_mutation_id").
			Optional().
			Nillable().
			MaxLen(128).
			Annotations(entgql.Skip(
				entgql.SkipMutationCreateInput,
				entgql.SkipMutationUpdateInput,
			)),
		// Who created the transaction: "web" for a browser session, the
		// API token's name for PAT/MCP writes, NULL for rows that
		// predate source stamping. Display/audit only, never authz.
		field.String("source").
			Optional().
			Nillable().
			MaxLen(80).
			Annotations(entgql.Skip(
				entgql.SkipMutationCreateInput,
				entgql.SkipMutationUpdateInput,
			)),
	}
}

// Edges of the Transaction.
func (Transaction) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("merchant", Merchant.Type).Ref("transactions").Field("merchant_id").Unique().Annotations(entgql.Skip(entgql.SkipMutationCreateInput)),
		// Tags are written only via the custom tagNames arguments
		// (get-or-create by name in the active household); tag IDs are
		// never accepted from the client.
		edge.From("tags", Tag.Type).Ref("transactions").Annotations(
			entgql.RelayConnection(),
			entgql.Skip(entgql.SkipMutationCreateInput, entgql.SkipMutationUpdateInput),
		),
		edge.From("user", User.Type).
			Field("user_id").
			Ref("transactions").
			Unique().
			Required().
			Annotations(
				entgql.Skip(
					entgql.SkipMutationUpdateInput,
				),
			),
		edge.From("household", Household.Type).
			Field("household_id").
			Ref("transactions").
			Unique().
			Immutable().
			Required().
			Annotations(
				entgql.Skip(
					entgql.SkipMutationCreateInput,
					entgql.SkipMutationUpdateInput,
				),
			),
		edge.From("category", TransactionCategory.Type).
			Field("category_id").
			Ref("transactions").
			Unique().
			Required(),

		edge.To("transaction_entries", TransactionEntry.Type).
			Annotations(
				entgql.Skip(
					entgql.SkipMutationCreateInput,
					entgql.SkipMutationUpdateInput,
				),
				entsql.OnDelete(entsql.Cascade),
			),
		edge.To("investment_lots", InvestmentLot.Type).
			Annotations(
				entgql.Skip(
					entgql.SkipMutationCreateInput,
					entgql.SkipMutationUpdateInput,
				),
				entsql.OnDelete(entsql.Cascade),
			),
	}
}

func (Transaction) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("household_id", "merchant_id", "datetime"),
		index.Fields("datetime"),
		index.Fields("category_id", "datetime"),
		index.Fields("household_id", "user_id", "datetime"),
		// Idempotency: one transaction per (household, client mutation
		// ID). Both Postgres and SQLite treat NULLs as distinct in a
		// unique index, so keyless creates never collide; the migration
		// uses a partial index to say the same thing explicitly.
		index.Fields("household_id", "client_mutation_id").Unique(),
	}
}

func (Transaction) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.RelayConnection(),
		entgql.Mutations(entgql.MutationCreate(), entgql.MutationUpdate()),
		entgql.QueryField(),
	}
}

func (Transaction) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AnnotateFields(mixin.Time{},
			entgql.Skip(
				entgql.SkipMutationCreateInput,
				entgql.SkipMutationUpdateInput,
			),
		),
		corgimoney_mixin.HouseholdMixin{},
	}
}

// TransactionCategory holds the schema definition for the TransactionCategory entity.
type TransactionCategory struct {
	ent.Schema
}

// Fields of the TransactionCategory.
func (TransactionCategory) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.Enum("type").
			Values("expense", "income", "transfer", "investment", "setup").
			Annotations(
				entgql.Skip(
					entgql.SkipMutationUpdateInput,
				),
			),

		field.String("icon"),

		field.Bool("is_immutable").Default(false).
			Annotations(
				entgql.Skip(
					entgql.SkipMutationCreateInput,
				),
			),
	}
}

// Edges of the TransactionCategory.
func (TransactionCategory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("household", Household.Type).
			Ref("transaction_categories").
			Field("household_id").
			Unique().
			Immutable().
			Required().
			Annotations(
				entgql.Skip(
					entgql.SkipMutationCreateInput,
				),
			),
		edge.To("transactions", Transaction.Type).
			Annotations(
				entgql.Skip(
					entgql.SkipMutationCreateInput,
				),
				entsql.OnDelete(entsql.Restrict),
			),
	}
}

func (TransactionCategory) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name", "type", "household_id").Unique(),
	}
}

func (TransactionCategory) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.RelayConnection(),
		entgql.Mutations(entgql.MutationCreate(), entgql.MutationUpdate()),
		entgql.QueryField(),
	}
}

func (TransactionCategory) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AnnotateFields(mixin.Time{},
			entgql.Skip(
				entgql.SkipMutationCreateInput,
				entgql.SkipMutationUpdateInput,
			),
		),
		corgimoney_mixin.HouseholdMixin{},
	}
}

// TransactionEntry holds the schema definition for the TransactionEntry entity.
type TransactionEntry struct {
	ent.Schema
}

// Fields of the TransactionEntry.
func (TransactionEntry) Fields() []ent.Field {
	return []ent.Field{
		field.Float("amount").GoType(decimal.Decimal{}).
			SchemaType(map[string]string{
				dialect.Postgres: "numeric(36,18)",
			}).
			Annotations(entgql.Type("String")),

		field.Int("account_id").Positive(),
		field.Int("transaction_id").Positive().Immutable(),
	}
}

// Edges of the TransactionEntry.
func (TransactionEntry) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("household", Household.Type).
			Ref("transaction_entries").
			Field("household_id").
			Unique().
			Immutable().
			Required().
			Annotations(
				entgql.Skip(
					entgql.SkipMutationCreateInput,
					entgql.SkipMutationUpdateInput,
				),
			),
		edge.From("account", Account.Type).
			Field("account_id").
			Ref("transaction_entries").
			Unique().
			Required(),
		edge.From("transaction", Transaction.Type).
			Field("transaction_id").
			Ref("transaction_entries").
			Unique().
			Required().
			Immutable().
			Annotations(
				entgql.Skip(
					entgql.SkipMutationCreateInput,
					entgql.SkipMutationUpdateInput,
				),
			),
	}
}

func (TransactionEntry) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.RelayConnection(),
		entgql.Mutations(entgql.MutationCreate(), entgql.MutationUpdate()),
		entgql.QueryField(),
	}
}

func (TransactionEntry) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("account_id"),
		index.Fields("transaction_id"),
	}
}

func (TransactionEntry) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AnnotateFields(mixin.Time{},
			entgql.Skip(
				entgql.SkipMutationCreateInput,
				entgql.SkipMutationUpdateInput,
			),
		),
		corgimoney_mixin.HouseholdMixin{},
	}
}
