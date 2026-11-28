package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

// Workspace is a board of workpods.
type Workspace struct {
	ent.Schema
}

// Mixin of the Workspace.
func (Workspace) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

// Fields of the Workspace.
func (Workspace) Fields() []ent.Field {
	return []ent.Field{
		uuidField(),
		field.Int("user_id").
			Immutable(),
		field.Enum("workspace_state").
			GoType(domain.WorkspaceState("")).
			Default(string(domain.WorkspaceStateActive)),
		field.Enum("workspace_source").
			GoType(domain.WorkspaceSource("")).
			Default(string(domain.WorkspaceSourceDefault)),
		field.String("name").
			Optional().
			MaxLen(maxNameLen),
		colorField(),
		iconField(),
		field.Int("order").
			Optional(),
		deletedAtField(),
	}
}

// Edges of the Workspace.
func (Workspace) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("workspaces").
			Field("user_id").
			Unique().
			Immutable().
			Required(),
		edge.To("workpod_links", WorkpodToWorkspace.Type).
			Annotations(cascade()),
	}
}

// Indexes of the Workspace.
func (Workspace) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "workspace_state"),
		index.Fields("user_id", "order"),
		index.Fields("workspace_state", "deleted_at"),
	}
}
