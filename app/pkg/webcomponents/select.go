package webcomponents

// Option is one choice of a select.
type Option struct {
	// Value is what the choice sends.
	Value string
	// Label is what the choice reads.
	Label string
	// Color is the optional object colour for the menu icon.
	Color string
}

// Select is a field with one choice of a short list: six to fifteen, all known when the page is printed. It is
// made from a field, whose value is the choice that is made.
type Select struct {
	*Field
	// Options are the choices, in the order they are shown.
	Options []Option
}

// NewSelect returns a select of the options around the field.
func NewSelect(field *Field, options ...Option) *Select {
	return &Select{Field: field, Options: options}
}
