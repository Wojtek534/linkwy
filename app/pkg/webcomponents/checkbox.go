package webcomponents

const checkboxValue = "true" // what a ticked box sends where it is given no value of its own: a form reads it as yes

// Checkbox is one of several things to pick, or one thing to agree to. It waits for its form's action.
type Checkbox struct {
	// ID is the box's id, which its notes are tied to.
	ID string
	// Name is the name the value is sent under, and Value what a ticked box sends.
	Name  string
	Value string
	// Label says what is picked.
	Label string
	// Help says more, under the label.
	Help string
	// Checked says the box is ticked.
	Checked bool
	// Error says what is wrong; with it the box is marked invalid.
	Error string
	// Disabled says the box cannot be changed here.
	Disabled bool
}

// NewCheckbox returns an empty box.
func NewCheckbox(name, label string) *Checkbox {
	return &Checkbox{ID: fieldIDPrefix + name, Name: name, Value: checkboxValue, Label: label}
}

// WithValue sets what a ticked box sends, and with it the box's id, so that several boxes can share a name.
func (c *Checkbox) WithValue(value string) *Checkbox {
	c.Value = value
	c.ID = fieldIDPrefix + c.Name + "-" + value
	return c
}

// WithHelp sets the line under the label.
func (c *Checkbox) WithHelp(help string) *Checkbox {
	c.Help = help
	return c
}

// WithChecked ticks the box.
func (c *Checkbox) WithChecked() *Checkbox {
	c.Checked = true
	return c
}

// WithError marks the box invalid and says what is wrong.
func (c *Checkbox) WithError(message string) *Checkbox {
	c.Error = message
	return c
}

// WithDisabled marks the box as one that cannot be changed here.
func (c *Checkbox) WithDisabled() *Checkbox {
	c.Disabled = true
	return c
}

// HelpID returns the id of the help line.
func (c *Checkbox) HelpID() string {
	return c.ID + "-help"
}

// ErrorID returns the id of the error line.
func (c *Checkbox) ErrorID() string {
	return c.ID + "-error"
}
