package domain

import "slices"

// TagSource is how a tag came into the library.
type TagSource string

// The ways a tag comes into the library.
const (
	TagSourceDefault  TagSource = "default"
	TagSourceTemplate TagSource = "template"
)

// TagSources lists every TagSource.
var TagSources = []TagSource{
	TagSourceDefault,
	TagSourceTemplate,
}

// IsValid reports whether s is one of the TagSources.
func (s TagSource) IsValid() bool {
	return slices.Contains(TagSources, s)
}

// Values returns every TagSource as a plain string, which is how a schema's column lists them.
func (TagSource) Values() []string {
	return Values(TagSources)
}
