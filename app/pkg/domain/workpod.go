package domain

import "slices"

// WorkpodState is where a workpod stands; a deleted one waits in the Trash.
type WorkpodState string

// The states a workpod can take.
const (
	WorkpodStateActive  WorkpodState = "active"
	WorkpodStateDeleted WorkpodState = "deleted"
)

// WorkpodStates lists every WorkpodState.
var WorkpodStates = []WorkpodState{
	WorkpodStateActive,
	WorkpodStateDeleted,
}

// IsValid reports whether s is one of the WorkpodStates.
func (s WorkpodState) IsValid() bool {
	return slices.Contains(WorkpodStates, s)
}

// Values returns every WorkpodState as a plain string, which is how a schema's column lists them.
func (WorkpodState) Values() []string {
	return Values(WorkpodStates)
}

// WorkpodSource is how a workpod came into the library.
type WorkpodSource string

// The ways a workpod comes into the library.
const (
	WorkpodSourceDefault   WorkpodSource = "default"
	WorkpodSourceExtension WorkpodSource = "extension"
)

// WorkpodSources lists every WorkpodSource.
var WorkpodSources = []WorkpodSource{
	WorkpodSourceDefault,
	WorkpodSourceExtension,
}

// IsValid reports whether s is one of the WorkpodSources.
func (s WorkpodSource) IsValid() bool {
	return slices.Contains(WorkpodSources, s)
}

// Values returns every WorkpodSource as a plain string, which is how a schema's column lists them.
func (WorkpodSource) Values() []string {
	return Values(WorkpodSources)
}

// WorkpodSize is the share of a workspace's width a workpod's card takes.
type WorkpodSize string

// The widths a workpod's card can take on a workspace.
const (
	WorkpodSizeQuarter       WorkpodSize = "1_4"
	WorkpodSizeThird         WorkpodSize = "1_3"
	WorkpodSizeHalf          WorkpodSize = "1_2"
	WorkpodSizeTwoThirds     WorkpodSize = "2_3"
	WorkpodSizeThreeQuarters WorkpodSize = "3_4"
	WorkpodSizeFull          WorkpodSize = "full"
)

// WorkpodSizes lists every WorkpodSize, narrowest first.
var WorkpodSizes = []WorkpodSize{
	WorkpodSizeQuarter,
	WorkpodSizeThird,
	WorkpodSizeHalf,
	WorkpodSizeTwoThirds,
	WorkpodSizeThreeQuarters,
	WorkpodSizeFull,
}

// IsValid reports whether s is one of the WorkpodSizes.
func (s WorkpodSize) IsValid() bool {
	return slices.Contains(WorkpodSizes, s)
}

// Values returns every WorkpodSize as a plain string, which is how a schema's column lists them.
func (WorkpodSize) Values() []string {
	return Values(WorkpodSizes)
}

// WorkpodDocumentLimit is how many documents a workpod's card shows on a workspace.
type WorkpodDocumentLimit string

// The numbers of documents a workpod's card can show.
const (
	WorkpodDocumentLimit1         WorkpodDocumentLimit = "1"
	WorkpodDocumentLimit2         WorkpodDocumentLimit = "2"
	WorkpodDocumentLimit3         WorkpodDocumentLimit = "3"
	WorkpodDocumentLimit4         WorkpodDocumentLimit = "4"
	WorkpodDocumentLimit5         WorkpodDocumentLimit = "5"
	WorkpodDocumentLimit6         WorkpodDocumentLimit = "6"
	WorkpodDocumentLimit7         WorkpodDocumentLimit = "7"
	WorkpodDocumentLimit8         WorkpodDocumentLimit = "8"
	WorkpodDocumentLimit9         WorkpodDocumentLimit = "9"
	WorkpodDocumentLimit10        WorkpodDocumentLimit = "10"
	WorkpodDocumentLimit15        WorkpodDocumentLimit = "15"
	WorkpodDocumentLimit20        WorkpodDocumentLimit = "20"
	WorkpodDocumentLimit25        WorkpodDocumentLimit = "25"
	WorkpodDocumentLimitUnlimited WorkpodDocumentLimit = "unlimited"
)

// WorkpodDocumentLimits lists every WorkpodDocumentLimit, smallest first.
var WorkpodDocumentLimits = []WorkpodDocumentLimit{
	WorkpodDocumentLimit1,
	WorkpodDocumentLimit2,
	WorkpodDocumentLimit3,
	WorkpodDocumentLimit4,
	WorkpodDocumentLimit5,
	WorkpodDocumentLimit6,
	WorkpodDocumentLimit7,
	WorkpodDocumentLimit8,
	WorkpodDocumentLimit9,
	WorkpodDocumentLimit10,
	WorkpodDocumentLimit15,
	WorkpodDocumentLimit20,
	WorkpodDocumentLimit25,
	WorkpodDocumentLimitUnlimited,
}

// IsValid reports whether l is one of the WorkpodDocumentLimits.
func (l WorkpodDocumentLimit) IsValid() bool {
	return slices.Contains(WorkpodDocumentLimits, l)
}

// Values returns every WorkpodDocumentLimit as a plain string, which is how a schema's column lists them.
func (WorkpodDocumentLimit) Values() []string {
	return Values(WorkpodDocumentLimits)
}

// WorkpodParams is the workpod's name and categorical colour.
type WorkpodParams struct {
	Name  string `validate:"required,max=150"`
	Color Color  `validate:"required"`
}

// HeaderParams is a header's title and single line of description.
type HeaderParams struct {
	Title       string `validate:"required,max=250"`
	Description string `validate:"max=2000"`
}
