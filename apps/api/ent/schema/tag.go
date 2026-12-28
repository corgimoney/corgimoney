package schema

import (
	householdmixin "corgimoney.com/ent/schema/mixin"
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"
	"fmt"
	"unicode/utf8"
)

// Tag is a household-scoped label (e.g. a project or trip) that can be
// attached to many transactions of any type, across categories, merchants,
// accounts, and time. Like Merchant, it is only ever written through the
// custom tagNames write path (get-or-create by normalized name), never by
// client-supplied IDs.
type Tag struct{ ent.Schema }

func (Tag) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().SchemaType(map[string]string{dialect.Postgres: "varchar(50)"}).Validate(func(v string) error {
			if utf8.RuneCountInString(v) > 50 {
				return fmt.Errorf("tag name exceeds 50 characters")
			}
			return nil
		}),
		// Case-folded name can expand (e.g. ß -> ss) but by at most ~3x, so
		// 256 comfortably bounds a 50-rune name; merchant's 512 is sized for
		// its 120-rune names.
		field.String("name_key").NotEmpty().MaxLen(256).Annotations(entgql.Skip()),
	}
}
func (Tag) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("household", Household.Type).Ref("tags").Field("household_id").Unique().Required().Immutable(),
		// Join rows cascade from both sides: deleting a tag or a transaction
		// removes only the attachment, never the other entity.
		edge.To("transactions", Transaction.Type).Annotations(entgql.RelayConnection(), entsql.OnDelete(entsql.Cascade)),
	}
}
func (Tag) Indexes() []ent.Index {
	// The tag_transactions primary key (tag_id, transaction_id) serves
	// aggregation and the tag ledger. Ent cannot declare an index on an
	// M2M join table, so the reverse index (transaction_id, tag_id) for
	// display and replace/clear lives in the tags migration, alongside
	// the cross-household guard trigger (same hand-maintained pattern as
	// the merchants migration). Future Atlas diffs may propose dropping
	// it; keep it.
	return []ent.Index{index.Fields("household_id", "name_key").Unique()}
}
func (Tag) Mixin() []ent.Mixin {
	return []ent.Mixin{mixin.Time{}, householdmixin.HouseholdMixin{}}
}
func (Tag) Annotations() []schema.Annotation {
	return []schema.Annotation{entgql.QueryField(), entgql.RelayConnection()}
}
