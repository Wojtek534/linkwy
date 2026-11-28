package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Catalog is a folder for links and notes, nested up to five levels.
type Catalog struct {
	ent.Schema
}

// Mixin of the Catalog.
func (Catalog) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the Catalog.
func (Catalog) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("user_id").
			Immutable(),
		field.Int("parent_catalog_id").
			Optional().
			Nillable(),
		field.Int("level").
			Comment("How deep the catalog stands: 0 for a root, up to 4.").
			Default(0).
			Range(0, domain.CatalogMaxLevel),
		field.Enum("catalog_state").
			GoType(domain.CatalogState("")).
			Default(string(domain.CatalogStateActive)),
		field.Enum("catalog_source").
			GoType(domain.CatalogSource("")).
			Default(string(domain.CatalogSourceDefault)),
		field.String("name").
			NotEmpty().
			MaxLen(100),
		colorField(),
		iconField(),
		field.Int("order").
			Default(0),
		deletedAtField(),
	}
}

// Edges of the Catalog.
func (Catalog) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("catalogs").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
		edge.To("children", Catalog.Type).
			From("parent").
			Field("parent_catalog_id").
			Unique(),
		edge.To("document_links", DocumentToCatalog.Type).
			Annotations(cascade()),
		edge.To("tag_links", CatalogToTag.Type).
			Annotations(cascade()),
	}
}

// Indexes of the Catalog.
func (Catalog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "parent_catalog_id"),
		index.Fields("user_id", "level"),
		index.Fields("user_id", "order"),
		index.Fields("user_id", "name"),
		index.Fields("catalog_state", "deleted_at"),
	}
}
