package webcomponents

// FieldWidth hints at the length of a field's answer.
type FieldWidth string

// The widths of a field: a few characters, a line's part, or the whole column when none is set.
const (
	FieldShort  FieldWidth = "short"
	FieldMedium FieldWidth = "medium"
)

// The types of a field's input, each of which gives a phone its keyboard and a browser its help.
const (
	FieldText     = "text"
	FieldEmail    = "email"
	FieldPassword = "password"
	FieldNumber   = "number"
	FieldURL      = "url"
	FieldSearch   = "search"
	FieldDate     = "date"
)

const fieldIDPrefix = "field-"

// Field is one question of a form: a label above, its help, the input, and the error beside it. A text area
// and a select are fields too, and carry the same frame.
type Field struct {
	// ID is the input's id, which the label and the notes point at.
	ID string
	// Name is the name the value is sent under.
	Name string
	// Label is the question, always visible above the input.
	Label string
	// Help says what the answer is for, or its form, under the label.
	Help string
	// Type is the input's type.
	Type string
	// Value is what the input holds: what the user typed is kept when the form comes back with an error.
	Value string
	// Placeholder is an example of the answer's form, never the question itself.
	Placeholder string
	// Autocomplete tells the browser what it may fill in, as "email" or "new-password".
	Autocomplete string
	// Width hints at the answer's length.
	Width FieldWidth
	// Optional marks a field the task does not need; every other field is required.
	Optional bool
	// Error says what is wrong and how to put it right; with it the field is marked invalid.
	Error string
	// Disabled says the field cannot be changed here.
	Disabled bool
	// Autofocus puts the focus on the field when the page opens: on the first field in error of a form that
	// came back.
	Autofocus bool
}

// NewField returns a required text field.
func NewField(name, label string) *Field {
	return &Field{ID: fieldIDPrefix + name, Name: name, Label: label, Type: FieldText}
}

// WithType sets the input's type.
func (c *Field) WithType(inputType string) *Field {
	c.Type = inputType
	return c
}

// WithValue sets what the input holds.
func (c *Field) WithValue(value string) *Field {
	c.Value = value
	return c
}

// WithHelp sets the line under the label.
func (c *Field) WithHelp(help string) *Field {
	c.Help = help
	return c
}

// WithPlaceholder sets an example of the answer's form.
func (c *Field) WithPlaceholder(example string) *Field {
	c.Placeholder = example
	return c
}

// WithAutocomplete tells the browser what it may fill in.
func (c *Field) WithAutocomplete(token string) *Field {
	c.Autocomplete = token
	return c
}

// WithWidth hints at the answer's length.
func (c *Field) WithWidth(width FieldWidth) *Field {
	c.Width = width
	return c
}

// AsOptional marks the field as one the task does not need.
func (c *Field) AsOptional() *Field {
	c.Optional = true
	return c
}

// WithError marks the field invalid and says what is wrong.
func (c *Field) WithError(message string) *Field {
	c.Error = message
	return c
}

// WithDisabled marks the field as one that cannot be changed here.
func (c *Field) WithDisabled() *Field {
	c.Disabled = true
	return c
}

// HelpID returns the id of the help line, which the input names as its description.
func (c *Field) HelpID() string {
	return c.ID + "-help"
}

// ErrorID returns the id of the error line, which the input names as its description.
func (c *Field) ErrorID() string {
	return c.ID + "-error"
}

// DescribedBy returns the ids of the notes that describe the input: the help, then the error, where each stands.
func (c *Field) DescribedBy() string {
	described := ""
	if c.Help != "" {
		described = c.HelpID()
	}
	if c.Error != "" {
		if described != "" {
			described += " "
		}
		described += c.ErrorID()
	}
	return described
}
