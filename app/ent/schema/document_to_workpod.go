package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// DocumentToWorkpod puts a document in a workpod, at its place in the workpod's order; a document can stand in
// one workpod more than once.
type DocumentToWorkpod struct {
	ent.Schema
}

// Mixin of the DocumentToWorkpod.
func (DocumentToWorkpod) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the DocumentToWorkpod.
func (DocumentToWorkpod) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("document_id").
			Immutable(),
		field.Int("workpod_id").
			Immutable(),
		field.Int("order").
			Default(0),
	}
}

// Edges of the DocumentToWorkpod.
func (DocumentToWorkpod) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("document", Document.Type).
			Ref("workpod_links").
			Field("document_id").
			Unique().
			Immutable().
			Required(),
		edge.From("workpod", Workpod.Type).
			Ref("document_links").
			Field("workpod_id").
			Unique().
			Immutable().
			Required(),
	}
}

// Indexes of the DocumentToWorkpod.
func (DocumentToWorkpod) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("document_id", "workpod_id"),
		index.Fields("workpod_id", "order"),
	}
}
