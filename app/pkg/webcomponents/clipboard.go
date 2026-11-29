package webcomponents

// Clipboard copies a value — an address, a key — with one press, and says that it did. Where the value is
// shown, it stands in the monospace face beside the button.
type Clipboard struct {
	// Label says what is copied: "Copy the key".
	Label string
	// Value is what is copied.
	Value string
	// Shown prints the value beside the button.
	Shown bool
}

// NewClipboard returns the button that copies the value.
func NewClipboard(label, value string) *Clipboard {
	return &Clipboard{Label: label, Value: value}
}

// WithValueShown prints the value beside the button.
func (c *Clipboard) WithValueShown() *Clipboard {
	c.Shown = true
	return c
}
