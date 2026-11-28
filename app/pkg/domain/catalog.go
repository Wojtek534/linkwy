package domain

import "slices"

// CatalogMaxLevel is the deepest level a catalog can stand at: a root is level 0, so a tree has five levels.
const CatalogMaxLevel = 4

// CatalogState is where a catalog stands; a deleted one waits in the Trash.
type CatalogState string

// The states a catalog can take.
const (
	CatalogStateActive  CatalogState = "active"
	CatalogStateDeleted CatalogState = "deleted"
)

// CatalogStates lists every CatalogState.
var CatalogStates = []CatalogState{
	CatalogStateActive,
	CatalogStateDeleted,
}

// IsValid reports whether s is one of the CatalogStates.
func (s CatalogState) IsValid() bool {
	return slices.Contains(CatalogStates, s)
}

// Values returns every CatalogState as a plain string, which is how a schema's column lists them.
func (CatalogState) Values() []string {
	return Values(CatalogStates)
}

// CatalogSource is how a catalog came into the library.
type CatalogSource string

// The ways a catalog comes into the library.
const (
	CatalogSourceDefault  CatalogSource = "default"
	CatalogSourceImport   CatalogSource = "import"
	CatalogSourceTemplate CatalogSource = "template"
)

// CatalogSources lists every CatalogSource.
var CatalogSources = []CatalogSource{
	CatalogSourceDefault,
	CatalogSourceImport,
	CatalogSourceTemplate,
}

// IsValid reports whether s is one of the CatalogSources.
func (s CatalogSource) IsValid() bool {
	return slices.Contains(CatalogSources, s)
}

// Values returns every CatalogSource as a plain string, which is how a schema's column lists them.
func (CatalogSource) Values() []string {
	return Values(CatalogSources)
}
