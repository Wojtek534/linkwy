package webcomponents

const comboboxEmpty = "Nothing matches." // what the list says when no choice holds what was typed

// Combobox is a field with one choice of a long list — more than fifteen — that searches as the user types.
// It is printed as a select, which works with no script; the page's script puts the search over it.
type Combobox struct {
	*Field
	// Options are the choices, in the order they are shown.
	Options []Option
	// Empty is what the list says when nothing matches.
	Empty string
}

// NewCombobox returns a combobox of the options around the field, whose value is the choice that is made.
func NewCombobox(field *Field, options ...Option) *Combobox {
	return &Combobox{Field: field, Options: options, Empty: comboboxEmpty}
}

// ListID returns the id of the list of choices, which the search names as what it controls.
func (c *Combobox) ListID() string {
	return c.ID + "-list"
}
