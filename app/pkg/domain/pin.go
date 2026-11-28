package domain

import "slices"

// PinType is the kind of object a pin keeps at hand.
type PinType string

// The kinds of object that can be pinned.
const (
	PinTypeLink      PinType = "link"
	PinTypeNote      PinType = "note"
	PinTypeCatalog   PinType = "catalog"
	PinTypeWorkspace PinType = "workspace"
	PinTypeWorkpod   PinType = "workpod"
)

// PinTypes lists every PinType, in the Dashboard's default order.
var PinTypes = []PinType{
	PinTypeLink,
	PinTypeNote,
	PinTypeCatalog,
	PinTypeWorkspace,
	PinTypeWorkpod,
}

// IsValid reports whether t is one of the PinTypes.
func (t PinType) IsValid() bool {
	return slices.Contains(PinTypes, t)
}

// Values returns every PinType as a plain string, which is how a schema's column lists them.
func (PinType) Values() []string {
	return Values(PinTypes)
}

// PinTarget is the place a pin shows in.
type PinTarget string

// The places a pin can show in.
const (
	PinTargetDashboard PinTarget = "dashboard"
)

// PinTargets lists every PinTarget.
var PinTargets = []PinTarget{
	PinTargetDashboard,
}

// IsValid reports whether t is one of the PinTargets.
func (t PinTarget) IsValid() bool {
	return slices.Contains(PinTargets, t)
}

// Values returns every PinTarget as a plain string, which is how a schema's column lists them.
func (PinTarget) Values() []string {
	return Values(PinTargets)
}
