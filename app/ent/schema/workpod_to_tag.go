package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// WorkpodToTag sets a tag on a workpod.
type WorkpodToTag struct {
	ent.Schema
}

// Mixin of the WorkpodToTag.
func (WorkpodToTag) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the WorkpodToTag.
func (WorkpodToTag) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("workpod_id").
			Immutable(),
		field.Int("tag_id").
			Immutable(),
		field.Int("order").
			Default(0),
	}
}

// Edges of the WorkpodToTag.
func (WorkpodToTag) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workpod", Workpod.Type).
			Ref("tag_links").
			Field("workpod_id").
			Unique().
			Immutable().
			Required(),
		edge.From("tag", Tag.Type).
			Ref("workpod_links").
			Field("tag_id").
			Unique().
			Immutable().
			Required(),
	}
}

// Indexes of the WorkpodToTag.
func (WorkpodToTag) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workpod_id", "tag_id").
			Unique(),
		index.Fields("tag_id", "order"),
		index.Fields("tag_id", "workpod_id"),
	}
}
