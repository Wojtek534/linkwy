package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// RecoveryCode is one recovery code of an account's second factor, good for a single sign-in.
type RecoveryCode struct {
	ent.Schema
}

// Fields of the RecoveryCode.
func (RecoveryCode) Fields() []ent.Field {
	return []ent.Field{
		field.Int("user_id").
			Immutable(),
		field.String("code_hash").
			Comment("The hash of the code; the code itself is shown once and never stored.").
			Sensitive().
			NotEmpty().
			MaxLen(255),
		field.Time("used_at").
			Comment("The day the code was spent; empty while it is still good.").
			Optional().
			Nillable(),
		field.Time("created_at").
			Immutable().
			Default(utcNow),
	}
}

// Edges of the RecoveryCode.
func (RecoveryCode) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("recovery_codes").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
	}
}

// Indexes of the RecoveryCode.
func (RecoveryCode) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "used_at"),
	}
}
