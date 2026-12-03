package webcomponents

// LibraryMode is one display mode as the library bar offers it.
type LibraryMode struct {
	ID      string
	Value   string
	Label   string
	Checked bool
}

// LibraryBar is the row of controls over a library's list: the display mode — Headlines, List or Cards — and
// Details, which shows or hides the detail pane. The mode is the list's own, set on it in the browser and kept
// there for each source; the bar is printed with the mode the list is printed in.
type LibraryBar struct {
	// ID is the bar's id, from which the id of each mode is made.
	ID string
	// List is the id of the list whose mode the bar sets.
	List string
	// Mode is the mode the list is printed in.
	Mode string
	// Pane is the id of the detail pane's column, or its region, that Details opens rows in; a bar with none has
	// no Details.
	Pane string
}

// NewLibraryBar returns the bar of the list of that id, in Headlines, the mode a new user sees first.
func NewLibraryBar(id, list string) *LibraryBar {
	return &LibraryBar{ID: id, List: list, Mode: ModeHeadlines}
}

// WithMode sets the mode the list is printed in; a mode the list does not have leaves Headlines.
func (c *LibraryBar) WithMode(mode string) *LibraryBar {
	switch mode {
	case ModeHeadlines, ModeList, ModeCards:
		c.Mode = mode
	}
	return c
}

// WithPane adds Details, which says whether a row opens its item in the pane of that id.
func (c *LibraryBar) WithPane(pane string) *LibraryBar {
	c.Pane = pane
	return c
}

// Modes returns the three display modes in their order, the list's own checked.
func (c *LibraryBar) Modes() []LibraryMode {
	modes := []LibraryMode{
		{Value: ModeHeadlines, Label: "Headlines"},
		{Value: ModeList, Label: "List"},
		{Value: ModeCards, Label: "Cards"},
	}
	for i := range modes {
		modes[i].ID = c.ID + "-" + modes[i].Value
		modes[i].Checked = modes[i].Value == c.Mode
	}
	return modes
}
