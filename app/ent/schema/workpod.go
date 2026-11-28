package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Workpod is an ordered list of links, notes and headers for one piece of work.
type Workpod struct {
	ent.Schema
}

// Mixin of the Workpod.
func (Workpod) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the Workpod.
func (Workpod) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("user_id").
			Immutable(),
		field.Enum("workpod_state").
			GoType(domain.WorkpodState("")).
			Default(string(domain.WorkpodStateActive)),
		field.Enum("workpod_source").
			GoType(domain.WorkpodSource("")).
			Default(string(domain.WorkpodSourceDefault)),
		field.String("name").
			Optional().
			MaxLen(maxNameLen),
		colorField(),
		iconField(),
		field.Time("last_document_change_at").
			Comment("The last time a document was added to the workpod, moved in it or taken out.").
			Optional().
			Nillable(),
		deletedAtField(),
	}
}

// Edges of the Workpod.
func (Workpod) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("workpods").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
		edge.To("document_links", DocumentToWorkpod.Type).
			Annotations(cascade()),
		edge.To("tag_links", WorkpodToTag.Type).
			Annotations(cascade()),
		edge.To("workspace_links", WorkpodToWorkspace.Type).
			Annotations(cascade()),
	}
}

// Indexes of the Workpod.
func (Workpod) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "name"),
		index.Fields("user_id", "workpod_state"),
		index.Fields("workpod_state", "deleted_at"),
	}
}
