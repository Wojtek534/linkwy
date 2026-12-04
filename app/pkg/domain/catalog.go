package domain

import (
	"slices"

	"github.com/google/uuid"
)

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

// CatalogLevels is how many levels a tree of catalogs has — five, the root at level zero among them — where
// CatalogMaxLevel is the deepest level counted from zero.
const CatalogLevels = CatalogMaxLevel + 1

// CatalogParams is the name, colour, icon and optional parent of a catalog.
type CatalogParams struct {
	Icon   string
	Name   string `validate:"required,max=100"`
	Color  Color  `validate:"required"`
	Parent uuid.UUID
}

// CatalogMoveFits reports whether a subtree of height fits at the proposed zero-based level.
func CatalogMoveFits(level, height int) bool {
	return level >= 0 && height >= 0 && level+height < CatalogLevels
}
