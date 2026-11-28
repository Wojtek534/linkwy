package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// UserDashboard is how a user laid out the Dashboard: the order of its five pinned groups, and which of them show.
type UserDashboard struct {
	ent.Schema
}

// Fields of the UserDashboard.
func (UserDashboard) Fields() []ent.Field {
	return []ent.Field{
		field.Int("user_id").
			Immutable(),
		field.Int("pin_link_order").
			Default(1),
		field.Int("pin_note_order").
			Default(2),
		field.Int("pin_catalog_order").
			Default(3),
		field.Int("pin_workspace_order").
			Default(4),
		field.Int("pin_workpod_order").
			Default(5),
		field.Bool("pin_link_visible").
			Default(true),
		field.Bool("pin_note_visible").
			Default(true),
		field.Bool("pin_catalog_visible").
			Default(true),
		field.Bool("pin_workspace_visible").
			Default(true),
		field.Bool("pin_workpod_visible").
			Default(true),
	}
}

// Edges of the UserDashboard.
func (UserDashboard) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("dashboard").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
	}
}
