package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// DocumentToCatalog puts a document in a catalog, at its place in the catalog's order.
type DocumentToCatalog struct {
	ent.Schema
}

// Mixin of the DocumentToCatalog.
func (DocumentToCatalog) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the DocumentToCatalog.
func (DocumentToCatalog) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("document_id").
			Immutable(),
		field.Int("catalog_id").
			Immutable(),
		field.Int("order").
			Default(0),
	}
}

// Edges of the DocumentToCatalog.
func (DocumentToCatalog) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("document", Document.Type).
			Ref("catalog_links").
			Field("document_id").
			Unique().
			Immutable().
			Required(),
		edge.From("catalog", Catalog.Type).
			Ref("document_links").
			Field("catalog_id").
			Unique().
			Immutable().
			Required(),
	}
}

// Indexes of the DocumentToCatalog.
func (DocumentToCatalog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("document_id", "catalog_id").
			Unique(),
		index.Fields("catalog_id", "order"),
	}
}
