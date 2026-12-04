package domain

import (
	"errors"
	"slices"
)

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

// TagParams is the name, description, colour and icon of a tag.
type TagParams struct {
	Icon        string
	Name        string `validate:"required,max=25"`
	Description string `validate:"max=150"`
	Color       Color  `validate:"required"`
}

// ErrTagExists says that this user already has a tag of that name.
var ErrTagExists = errors.New("a tag of that name already exists")

// TagCounts counts active things carrying a tag and the rules targeting it.
type TagCounts struct{ Links, Notes, Catalogs, Workpods, Rules int }

// Total returns the number of active things carrying the tag.
func (c TagCounts) Total() int { return c.Links + c.Notes + c.Catalogs + c.Workpods }
