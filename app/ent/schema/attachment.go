package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Attachment describes a stored file. A site's icon is one, fetched once and shared by every link of that site.
type Attachment struct {
	ent.Schema
}

// Mixin of the Attachment.
func (Attachment) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the Attachment.
func (Attachment) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("user_id").
			Comment("The file's owner; empty for a site's icon, which every user's links share.").
			Optional().
			Nillable().
			Immutable(),
		field.Int("attachment_binary_id").
			Immutable(),
		field.Enum("attachment_type").
			GoType(domain.AttachmentType("")).
			Immutable(),
		field.String("domain").
			Comment("The site an icon belongs to.").
			Optional().
			MaxLen(maxDomainLen),
		field.String("name").
			Comment("The file's name, without its extension.").
			NotEmpty().
			MaxLen(100),
		field.String("extension").
			NotEmpty().
			MaxLen(10),
		field.String("content_type").
			Comment("The file's true media type, which it is served with.").
			NotEmpty().
			MaxLen(100),
		field.Int("size").
			Comment("The file's size in bytes.").
			Positive(),
	}
}

// Edges of the Attachment.
func (Attachment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("attachments").
			Field("user_id").
			Unique().
			Immutable(),
		edge.From("binary", AttachmentBinary.Type).
			Ref("attachments").
			Field("attachment_binary_id").
			Unique().
			Immutable().
			Required(),
	}
}

// Indexes of the Attachment.
func (Attachment) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("attachment_type", "domain"),
		index.Fields("user_id"),
	}
}
