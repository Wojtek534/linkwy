package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// DocumentToTag sets a tag on a document.
type DocumentToTag struct {
	ent.Schema
}

// Mixin of the DocumentToTag.
func (DocumentToTag) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the DocumentToTag.
func (DocumentToTag) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("document_id").
			Immutable(),
		field.Int("tag_id").
			Immutable(),
		field.Int("order").
			Default(0),
	}
}

// Edges of the DocumentToTag.
func (DocumentToTag) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("document", Document.Type).
			Ref("tag_links").
			Field("document_id").
			Unique().
			Immutable().
			Required(),
		edge.From("tag", Tag.Type).
			Ref("document_links").
			Field("tag_id").
			Unique().
			Immutable().
			Required(),
	}
}

// Indexes of the DocumentToTag.
func (DocumentToTag) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("document_id", "tag_id").
			Unique(),
		index.Fields("tag_id", "order"),
		index.Fields("tag_id", "document_id"),
	}
}
