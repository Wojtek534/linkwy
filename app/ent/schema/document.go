package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Document is a link, a note, or a header inside a workpod.
type Document struct {
	ent.Schema
}

// Mixin of the Document.
func (Document) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the Document.
func (Document) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("user_id").
			Immutable(),
		field.Enum("document_type").
			GoType(domain.DocumentType("")),
		field.Enum("document_state").
			GoType(domain.DocumentState("")).
			Default(string(domain.DocumentStateActive)),
		field.Enum("document_source").
			GoType(domain.DocumentSource("")).
			Default(string(domain.DocumentSourceDefault)),
		field.String("url").
			Comment("A link's address.").
			Optional(),
		field.String("domain").
			Comment("A link's site, read from its address; the site's icon is found by it.").
			Optional().
			MaxLen(maxDomainLen),
		field.String("header").
			Comment("A link's first heading, as fetched from its page.").
			Optional().
			MaxLen(250),
		field.String("title").
			Comment("A link's title as fetched or as its user wrote it; a note's title; a header's text.").
			Optional().
			MaxLen(250),
		field.Text("description").
			Comment("A link's description as fetched or written; a header's one line.").
			Sensitive().
			Optional().
			MaxLen(2000),
		field.Text("content").
			Comment("A note's text, in Markdown.").
			Sensitive().
			Optional().
			MaxLen(50000),
		field.Int("version").
			Comment("Raised by every save; a save that started from an older one is refused.").
			Default(1).
			Positive(),
		field.Bool("is_trusted").
			Comment("Whether a link's site is on the list of trusted sites.").
			Default(false),
		field.Bool("has_document_changed").
			Comment("Set once the user has edited a link's words, which a refetch then leaves alone.").
			Default(false),
		field.Int("order").
			Optional(),
		field.Time("last_security_check_at").
			Optional().
			Nillable(),
		field.Time("last_used_at").
			Comment("The last time a link was opened.").
			Optional().
			Nillable(),
		deletedAtField(),
	}
}

// Edges of the Document.
func (Document) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("documents").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
		edge.To("catalog_links", DocumentToCatalog.Type).
			Annotations(cascade()),
		edge.To("tag_links", DocumentToTag.Type).
			Annotations(cascade()),
		edge.To("workpod_links", DocumentToWorkpod.Type).
			Annotations(cascade()),
	}
}

// Indexes of the Document.
func (Document) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "document_type", "document_state", "created_at"),
		index.Fields("user_id", "url"),
		index.Fields("user_id", "last_used_at"),
		index.Fields("user_id", "order"),
		index.Fields("document_type", "document_state", "last_security_check_at"),
		index.Fields("document_state", "deleted_at"),
	}
}
