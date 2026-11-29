package webcomponents

// Autocomplete is a text field that offers what the program already knows as the user types: a tag's name, a
// site. The answer is free: a suggestion is taken or passed over.
type Autocomplete struct {
	*Field
	// Source is the address the suggestions are fetched from; it is sent the field's name and what was typed,
	// and answers with the options alone.
	Source string
}

// NewAutocomplete returns an autocomplete around the field, fed from the source.
func NewAutocomplete(field *Field, source string) *Autocomplete {
	return &Autocomplete{Field: field, Source: source}
}

// ListID returns the id of the list of suggestions, which the field names as what it controls.
func (c *Autocomplete) ListID() string {
	return c.ID + "-list"
}
