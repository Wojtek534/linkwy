package webcomponents

const textAreaRows = 4 // the lines a text area shows before its user makes it taller

// TextArea is a field for an answer of several lines. It is made from a field, which carries its label, its
// help, its value and its error.
type TextArea struct {
	*Field
	// Rows is the number of lines the area shows at rest.
	Rows int
}

// NewTextArea returns a text area of four lines around the field.
func NewTextArea(field *Field) *TextArea {
	return &TextArea{Field: field, Rows: textAreaRows}
}

// WithRows sets the number of lines the area shows at rest.
func (c *TextArea) WithRows(rows int) *TextArea {
	c.Rows = rows
	return c
}
