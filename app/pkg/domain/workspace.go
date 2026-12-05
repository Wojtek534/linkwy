package domain

import "slices"

// WorkspaceState is where a workspace stands; a deleted one waits in the Trash.
type WorkspaceState string

// The states a workspace can take.
const (
	WorkspaceStateActive  WorkspaceState = "active"
	WorkspaceStateDeleted WorkspaceState = "deleted"
)

// WorkspaceStates lists every WorkspaceState.
var WorkspaceStates = []WorkspaceState{
	WorkspaceStateActive,
	WorkspaceStateDeleted,
}

// IsValid reports whether s is one of the WorkspaceStates.
func (s WorkspaceState) IsValid() bool {
	return slices.Contains(WorkspaceStates, s)
}

// Values returns every WorkspaceState as a plain string, which is how a schema's column lists them.
func (WorkspaceState) Values() []string {
	return Values(WorkspaceStates)
}

// WorkspaceSource is how a workspace came into the library.
type WorkspaceSource string

// The ways a workspace comes into the library.
const (
	WorkspaceSourceDefault   WorkspaceSource = "default"
	WorkspaceSourceExtension WorkspaceSource = "extension"
)

// WorkspaceSources lists every WorkspaceSource.
var WorkspaceSources = []WorkspaceSource{
	WorkspaceSourceDefault,
	WorkspaceSourceExtension,
}

// IsValid reports whether s is one of the WorkspaceSources.
func (s WorkspaceSource) IsValid() bool {
	return slices.Contains(WorkspaceSources, s)
}

// Values returns every WorkspaceSource as a plain string, which is how a schema's column lists them.
func (WorkspaceSource) Values() []string {
	return Values(WorkspaceSources)
}

// WorkspaceParams names a board and its categorical colour.
type WorkspaceParams struct {
	Name  string `validate:"required,max=150"`
	Color Color  `validate:"required"`
}

// CardParams controls one workpod's appearance on one board.
type CardParams struct {
	Size  WorkpodSize          `validate:"required"`
	Limit WorkpodDocumentLimit `validate:"required"`
	Color Color                `validate:"required"`
}
