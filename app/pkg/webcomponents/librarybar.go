package webcomponents

// LibraryMode is one display mode as the library bar offers it.
type LibraryMode struct {
	ID      string
	Value   string
	Label   string
	Icon    string
	Checked bool
}

// LibraryBar sets the display mode of one list and the shared Pane or Page destination.
type LibraryBar struct {
	// CatalogIndex offers just Headlines and Cards.
	CatalogIndex bool
	// ID is the bar's id, from which the id of each mode is made.
	ID string
	// List is the id of the list whose mode the bar sets.
	List string
	// Mode is the mode the list is printed in.
	Mode string
	// Pane identifies the column or region. An empty value omits the destination selector.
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

// WithPane offers the named pane alongside full-page navigation.
func (c *LibraryBar) WithPane(pane string) *LibraryBar {
	c.Pane = pane
	return c
}

// Modes returns the available display modes with the current one checked.
func (c *LibraryBar) Modes() []LibraryMode {
	modes := []LibraryMode{
		{Value: ModeHeadlines, Label: "Headlines", Icon: "menu"},
		{Value: ModeList, Label: "List", Icon: "view-list"},
		{Value: ModeCards, Label: "Cards", Icon: "grid"},
	}
	if c.CatalogIndex {
		modes = []LibraryMode{modes[0], modes[2]}
	}
	for i := range modes {
		modes[i].ID = c.ID + "-" + modes[i].Value
		modes[i].Checked = modes[i].Value == c.Mode
	}
	return modes
}
