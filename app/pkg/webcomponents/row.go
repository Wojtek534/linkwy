package webcomponents

// The kinds of an item the library lists, set on its row as data-type.
const (
	ItemLink = "link"
	ItemNote = "note"
)

// Row is one link or note in the library: one model printed in each of the three display modes, Headlines,
// List and Cards, which the list it stands in chooses. Its name leads to the item's own page; with the page's
// script, at desktop width, a press opens the item in the detail pane instead.
type Row struct {
	// ID is the item's id, which the row's box sends and a drag carries.
	ID string
	// Type is the kind of item: a link or a note. A row carries it as data-type, for a theme to style.
	Type string
	// Name is what the item is called.
	Name string
	// Href is the item's own page.
	Href string
	// PaneURL is the address of the item's detail pane, which the page's script asks for.
	PaneURL string
	// Description says what the item is, cut to its mode's lines.
	Description string
	// Site is the host of a link's address; a note has none.
	Site string
	// Date is the day the item was saved, written out: "23 November 2026".
	Date string
	// Icon is the address of the site's icon, kept by Linkwy; an item with none shows its kind's drawing.
	Icon string
	// Pinned says the item is pinned: a mark says so beside its actions.
	Pinned bool
	// Current says the item is the one open in the detail pane.
	Current bool
	// Actions is the row's more-actions menu.
	Actions *Dropdown
}

// NewRow returns the row of an item of that kind.
func NewRow(id, kind, name, href string) *Row {
	return &Row{ID: id, Type: kind, Name: name, Href: href}
}

// WithPane sets the address of the item's detail pane.
func (c *Row) WithPane(url string) *Row {
	c.PaneURL = url
	return c
}

// WithDescription sets what the item is.
func (c *Row) WithDescription(description string) *Row {
	c.Description = description
	return c
}

// WithSite sets the host of a link's address and the day it was saved.
func (c *Row) WithSite(site, date string) *Row {
	c.Site = site
	c.Date = date
	return c
}

// WithDate sets the day the item was saved, for an item with no site.
func (c *Row) WithDate(date string) *Row {
	c.Date = date
	return c
}

// WithIcon sets the address of the site's icon.
func (c *Row) WithIcon(url string) *Row {
	c.Icon = url
	return c
}

// AsPinned marks the item as pinned.
func (c *Row) AsPinned() *Row {
	c.Pinned = true
	return c
}

// AsCurrent marks the item as the one open in the detail pane.
func (c *Row) AsCurrent() *Row {
	c.Current = true
	return c
}

// WithActions sets the row's more-actions menu.
func (c *Row) WithActions(actions *Dropdown) *Row {
	c.Actions = actions
	return c
}

// Drawing returns the name of the drawing that stands for the item when it has no icon of its own.
func (c *Row) Drawing() string {
	if c.Type == ItemNote {
		return "note"
	}
	return "link"
}
