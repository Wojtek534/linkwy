package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Pin keeps a link, a note, a catalog, a workspace or a workpod at hand, on the Dashboard and in the sidebar.
type Pin struct {
	ent.Schema
}

// Mixin of the Pin.
func (Pin) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the Pin.
func (Pin) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("sidebar_order").Default(0),
		field.Int("user_id").
			Immutable(),
		field.Enum("pin_type").
			GoType(domain.PinType("")).
			Immutable(),
		field.Enum("pin_target").
			GoType(domain.PinTarget("")).
			Default(string(domain.PinTargetDashboard)).
			Immutable(),
		field.Int("object_id").
			Comment("The pinned object, of the kind pin_type says.").
			Immutable(),
	}
}

// Edges of the Pin.
func (Pin) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("pins").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
	}
}

// Indexes of the Pin.
func (Pin) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "pin_type", "pin_target", "object_id").
			Unique(),
		index.Fields("user_id", "pin_type", "pin_target", "created_at"),
	}
}
