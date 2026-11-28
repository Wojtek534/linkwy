package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Tag is a label set on links, notes, catalogs and workpods.
type Tag struct {
	ent.Schema
}

// Mixin of the Tag.
func (Tag) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the Tag.
func (Tag) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("user_id").
			Immutable(),
		field.Enum("tag_source").
			GoType(domain.TagSource("")).
			Default(string(domain.TagSourceDefault)),
		field.String("name").
			NotEmpty().
			MaxLen(25),
		field.String("description").
			Optional().
			MaxLen(150),
		field.Enum("color").
			GoType(domain.Color("")).
			Default(string(domain.ColorGray)),
		iconField(),
		field.Int("order").
			Default(0),
	}
}

// Edges of the Tag.
func (Tag) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("tags").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
		edge.To("document_links", DocumentToTag.Type).
			Annotations(cascade()),
		edge.To("catalog_links", CatalogToTag.Type).
			Annotations(cascade()),
		edge.To("workpod_links", WorkpodToTag.Type).
			Annotations(cascade()),
	}
}

// Indexes of the Tag.
func (Tag) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "order"),
		index.Fields("user_id", "name"),
	}
}
