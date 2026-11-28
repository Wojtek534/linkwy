package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// WorkpodToWorkspace is a workpod's card on a workspace: its place, its width, how many documents it shows and
// its colour there.
type WorkpodToWorkspace struct {
	ent.Schema
}

// Mixin of the WorkpodToWorkspace.
func (WorkpodToWorkspace) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the WorkpodToWorkspace.
func (WorkpodToWorkspace) Fields() []ent.Field {
	return []ent.Field{
		field.Int("workpod_id").
			Immutable(),
		field.Int("workspace_id").
			Immutable(),
		field.Enum("workpod_size").
			GoType(domain.WorkpodSize("")).
			Default(string(domain.WorkpodSizeFull)),
		field.Enum("document_limit").
			GoType(domain.WorkpodDocumentLimit("")).
			Default(string(domain.WorkpodDocumentLimitUnlimited)),
		colorField(),
		field.Int("order").
			Default(0),
	}
}

// Edges of the WorkpodToWorkspace.
func (WorkpodToWorkspace) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workpod", Workpod.Type).
			Ref("workspace_links").
			Field("workpod_id").
			Unique().
			Immutable().
			Required(),
		edge.From("workspace", Workspace.Type).
			Ref("workpod_links").
			Field("workspace_id").
			Unique().
			Immutable().
			Required(),
	}
}

// Indexes of the WorkpodToWorkspace.
func (WorkpodToWorkspace) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workpod_id", "workspace_id").
			Unique(),
		index.Fields("workspace_id", "order"),
		index.Fields("workpod_id", "order"),
	}
}
