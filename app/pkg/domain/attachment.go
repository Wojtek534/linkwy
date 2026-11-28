package domain

import "slices"

// AttachmentType is what a stored file is.
type AttachmentType string

// The kinds of file Linkwy stores.
const (
	AttachmentTypeFavicon AttachmentType = "favicon"
)

// AttachmentTypes lists every AttachmentType.
var AttachmentTypes = []AttachmentType{
	AttachmentTypeFavicon,
}

// IsValid reports whether t is one of the AttachmentTypes.
func (t AttachmentType) IsValid() bool {
	return slices.Contains(AttachmentTypes, t)
}

// Values returns every AttachmentType as a plain string, which is how a schema's column lists them.
func (AttachmentType) Values() []string {
	return Values(AttachmentTypes)
}
