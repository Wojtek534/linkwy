package webcomponents

// Switch is one setting with two states that takes effect at once, with no save.
type Switch struct {
	// ID is the switch's id, which its help is tied to.
	ID string
	// Name is the name the state is sent under.
	Name string
	// Label says what is switched.
	Label string
	// Help says what the setting does, under the label.
	Help string
	// On says the setting is switched on.
	On bool
	// Disabled says the setting cannot be changed here.
	Disabled bool
}

// NewSwitch returns a switch that is off.
func NewSwitch(name, label string) *Switch {
	return &Switch{ID: fieldIDPrefix + name, Name: name, Label: label}
}

// WithHelp sets the line under the label.
func (c *Switch) WithHelp(help string) *Switch {
	c.Help = help
	return c
}

// WithOn switches the setting on.
func (c *Switch) WithOn() *Switch {
	c.On = true
	return c
}

// WithDisabled marks the setting as one that cannot be changed here.
func (c *Switch) WithDisabled() *Switch {
	c.Disabled = true
	return c
}

// HelpID returns the id of the help line.
func (c *Switch) HelpID() string {
	return c.ID + "-help"
}
