package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// CatalogToTag sets a tag on a catalog.
type CatalogToTag struct {
	ent.Schema
}

// Mixin of the CatalogToTag.
func (CatalogToTag) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the CatalogToTag.
func (CatalogToTag) Fields() []ent.Field {
	return []ent.Field{
		field.Int("catalog_id").
			Immutable(),
		field.Int("tag_id").
			Immutable(),
		field.Int("order").
			Default(0),
	}
}

// Edges of the CatalogToTag.
func (CatalogToTag) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("catalog", Catalog.Type).
			Ref("tag_links").
			Field("catalog_id").
			Unique().
			Immutable().
			Required(),
		edge.From("tag", Tag.Type).
			Ref("catalog_links").
			Field("tag_id").
			Unique().
			Immutable().
			Required(),
	}
}

// Indexes of the CatalogToTag.
func (CatalogToTag) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("catalog_id", "tag_id").
			Unique(),
		index.Fields("tag_id", "order"),
		index.Fields("tag_id", "catalog_id"),
	}
}
