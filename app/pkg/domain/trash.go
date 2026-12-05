package domain

import "slices"

// TrashKind is the kind of object the Trash keeps: what a delete marks, a restore brings back and the daily
// emptying removes. Its values are the kinds' own names, as an address and the Undo's marker carry them.
type TrashKind string

// The kinds of object the Trash keeps.
const (
	TrashKindLink      TrashKind = "link"
	TrashKindNote      TrashKind = "note"
	TrashKindCatalog   TrashKind = "catalog"
	TrashKindWorkpod   TrashKind = "workpod"
	TrashKindWorkspace TrashKind = "workspace"
)

// TrashKinds lists every TrashKind.
var TrashKinds = []TrashKind{
	TrashKindLink,
	TrashKindNote,
	TrashKindCatalog,
	TrashKindWorkpod,
	TrashKindWorkspace,
}

// IsValid reports whether k is one of the TrashKinds.
func (k TrashKind) IsValid() bool {
	return slices.Contains(TrashKinds, k)
}

// Pin returns the kind of pin that keeps an object of this kind at hand: a deleted object's pins go with it.
func (k TrashKind) Pin() PinType {
	return PinType(k)
}
