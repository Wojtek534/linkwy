package webcomponents

// FileUpload is a field that takes a file from the user's computer. Its form is sent in parts, which the form
// builder sets when it is given one.
type FileUpload struct {
	*Field
	// Accept names the kinds of file the system's picker offers, as ".zip,.json".
	Accept string
	// Multiple lets several files be picked at once.
	Multiple bool
}

// NewFileUpload returns a file upload around the field, for one file of the kinds named.
func NewFileUpload(field *Field, accept string) *FileUpload {
	return &FileUpload{Field: field, Accept: accept}
}

// WithMultiple lets several files be picked at once.
func (c *FileUpload) WithMultiple() *FileUpload {
	c.Multiple = true
	return c
}
