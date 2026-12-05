package webcomponents

// ThemeOption is one theme a theme select offers.
type ThemeOption struct {
	// Name is the theme's name, which is sent when it is chosen and which its swatch is found by.
	Name string
	// Current says the theme is the one in use.
	Current bool
	// New marks a recently added theme in the dropdown.
	New bool
}

// ThemeSelect chooses the account's theme from the installed ones: a button that shows the theme in use
// with its swatch, and under it a list of them all, each with its swatch, the one in use checked. Each
// entry is a form of its own, so a press chooses and saves, with no script.
type ThemeSelect struct {
	// ID is the element's id, from which its label's is made.
	ID string
	// Label is the visible label above the button: "Theme".
	Label string
	// Action is the address a choice is sent to, by POST, as the field Name.
	Action string
	// Name is the name the chosen theme is sent under.
	Name string
	// CSRF is the request's forgery token, which every entry sends back.
	CSRF string
	// Help says more under the button, where there is more to say.
	Help string
	// Options are the themes, in the order they are listed.
	Options []ThemeOption
	// Manage leads from the select to where the themes are managed: a neutral button beside it, on its row.
	Manage *Link
}

// NewThemeSelect returns an empty select under its label, which sends a choice to the action as name.
func NewThemeSelect(id, label, action, name, csrf string) *ThemeSelect {
	return &ThemeSelect{ID: id, Label: label, Action: action, Name: name, CSRF: csrf}
}

// Add puts a theme at the list's end.
func (c *ThemeSelect) Add(name string, current bool) *ThemeSelect {
	c.Options = append(c.Options, ThemeOption{Name: name, Current: current})
	return c
}

// WithHelp adds a sentence under the button.
func (c *ThemeSelect) WithHelp(help string) *ThemeSelect {
	c.Help = help
	return c
}

// WithManage puts the way to the themes' own page beside the button, as a neutral button on the same row.
func (c *ThemeSelect) WithManage(label, href string) *ThemeSelect {
	c.Manage = NewLink(label, href).AsButton()
	return c
}

// Current returns the name of the theme in use, or of the first where none is marked; empty with no theme.
func (c *ThemeSelect) Current() string {
	for _, option := range c.Options {
		if option.Current {
			return option.Name
		}
	}
	if len(c.Options) > 0 {
		return c.Options[0].Name
	}
	return ""
}

// LabelID returns the id of the label, which names the button to a screen reader.
func (c *ThemeSelect) LabelID() string {
	return c.ID + "-label"
}
