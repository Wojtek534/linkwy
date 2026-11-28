package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// AttachmentBinary holds a stored file's bytes, apart from its description, so that a list of files reads none.
type AttachmentBinary struct {
	ent.Schema
}

// Fields of the AttachmentBinary.
func (AttachmentBinary) Fields() []ent.Field {
	return []ent.Field{
		field.Bytes("binary_content").
			NotEmpty(),
	}
}

// Edges of the AttachmentBinary.
func (AttachmentBinary) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("attachments", Attachment.Type).
			Annotations(cascade()),
	}
}
