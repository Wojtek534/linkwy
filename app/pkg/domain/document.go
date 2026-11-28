package domain

import "slices"

// DocumentType is what a document is: a link, a note, or a header inside a workpod.
type DocumentType string

// The types a document can be.
const (
	DocumentTypeLink   DocumentType = "link"
	DocumentTypeNote   DocumentType = "note"
	DocumentTypeHeader DocumentType = "header"
)

// DocumentTypes lists every DocumentType.
var DocumentTypes = []DocumentType{
	DocumentTypeLink,
	DocumentTypeNote,
	DocumentTypeHeader,
}

// IsValid reports whether t is one of the DocumentTypes.
func (t DocumentType) IsValid() bool {
	return slices.Contains(DocumentTypes, t)
}

// Values returns every DocumentType as a plain string, which is how a schema's column lists them.
func (DocumentType) Values() []string {
	return Values(DocumentTypes)
}

// DocumentState is where a document stands; a deleted one waits in the Trash.
type DocumentState string

// The states a document can take.
const (
	DocumentStateActive     DocumentState = "active"
	DocumentStateProcessing DocumentState = "processing"
	DocumentStateDeleted    DocumentState = "deleted"
)

// DocumentStates lists every DocumentState.
var DocumentStates = []DocumentState{
	DocumentStateActive,
	DocumentStateProcessing,
	DocumentStateDeleted,
}

// IsValid reports whether s is one of the DocumentStates.
func (s DocumentState) IsValid() bool {
	return slices.Contains(DocumentStates, s)
}

// Values returns every DocumentState as a plain string, which is how a schema's column lists them.
func (DocumentState) Values() []string {
	return Values(DocumentStates)
}

// DocumentSource is how a document came into the library.
type DocumentSource string

// The ways a document comes into the library.
const (
	DocumentSourceDefault   DocumentSource = "default"
	DocumentSourceImport    DocumentSource = "import"
	DocumentSourceExtension DocumentSource = "extension"
	DocumentSourceAPI       DocumentSource = "api"
)

// DocumentSources lists every DocumentSource.
var DocumentSources = []DocumentSource{
	DocumentSourceDefault,
	DocumentSourceImport,
	DocumentSourceExtension,
	DocumentSourceAPI,
}

// IsValid reports whether s is one of the DocumentSources.
func (s DocumentSource) IsValid() bool {
	return slices.Contains(DocumentSources, s)
}

// Values returns every DocumentSource as a plain string, which is how a schema's column lists them.
func (DocumentSource) Values() []string {
	return Values(DocumentSources)
}
