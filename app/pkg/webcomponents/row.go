package webcomponents

// The kinds of an item the library lists, set on its row as data-type. A header is a workpod's own: a title and
// its one line, standing between the workpod's links and notes.
const (
	ItemCatalog = "catalog"
	ItemLink    = "link"
	ItemNote    = "note"
	ItemHeader  = "header"
)

// rowTagsShown is how many of an item's tags a row shows by name; the rest are counted.
const rowTagsShown = 3

// RowTag is one tag an item carries, as a row shows it: its name, in its colour, leading to the tag's items.
type RowTag struct {
	Label string
	Href  string
	Color string
}

// Row is one link or note in the library: one model printed in each of the three display modes, Headlines,
// List and Cards, which the list it stands in chooses. Its name leads to the item's own page; with the page's
// script, at desktop width, a press opens the item in the detail pane instead.
type Row struct {
	// CatalogIcon and Color preserve the drawing and colour from the sidebar.
	CatalogIcon string
	// ShowType adds the type and details columns to mixed catalog tables.
	ShowType bool
	Color    string
	// OrderID identifies the workpod line independently of the document.
	OrderID string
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
	// Address is a link's own address on the web, as data-address, for a script that opens the links a page
	// lists; the row's name still leads to the item's page.
	Address string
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
	// Tags are the tags the item carries, in their order: the first three show by name, the rest as a count.
	Tags []RowTag
}

// NewRow returns the row of an item of that kind.
func NewRow(id, kind, name, href string) *Row {
	return &Row{ID: id, Type: kind, Name: name, Href: href}
}

// NewHeaderRow returns the row of a workpod's header: its title and its one line, between the workpod's items in
// every display mode, with no box, no icon and no site.
func NewHeaderRow(id, title, description string) *Row {
	return &Row{ID: id, Type: ItemHeader, Name: title, Description: description}
}

// Header reports whether the row is a workpod's header rather than a link or a note.
func (c *Row) Header() bool {
	return c.Type == ItemHeader
}

// WithAddress sets a link's own address on the web, which a script that opens the page's links reads; a note
// or a header has none.
func (c *Row) WithAddress(url string) *Row {
	if c.Type == ItemLink {
		c.Address = url
	}
	return c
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
	if c.Type == ItemCatalog {
		return c.CatalogIcon
	}
	if c.Type == ItemNote {
		return "note"
	}
	return "link"
}

// AddTag adds a tag the item carries: its name, the address of the tag's items and its colour.
func (c *Row) AddTag(label, href, color string) *Row {
	c.Tags = append(c.Tags, RowTag{Label: label, Href: href, Color: color})
	return c
}

// ShownTags returns the tags the row shows by name: the first three.
func (c *Row) ShownTags() []RowTag {
	return c.Tags[:min(len(c.Tags), rowTagsShown)]
}

// MoreTags returns the names of the tags the row only counts, in their order; none where three or fewer.
func (c *Row) MoreTags() []string {
	if len(c.Tags) <= rowTagsShown {
		return nil
	}
	names := make([]string, 0, len(c.Tags)-rowTagsShown)
	for _, tag := range c.Tags[rowTagsShown:] {
		names = append(names, tag.Label)
	}
	return names
}
