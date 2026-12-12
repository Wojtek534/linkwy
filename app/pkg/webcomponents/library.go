package webcomponents

// The display modes of the library, set on its list as data-mode.
const (
	ModeHeadlines = "headlines" // one line a row: the name, the description after an em dash, the site
	ModeList      = "list"      // the name, two lines of description, the site and the day
	ModeCards     = "cards"     // a grid: the icon, the name, three lines of description
)

// Library is the list of links and notes from one source — All items, a catalog, a tag — in one of the three
// display modes, with the head of its columns, its empty state and the pagination under it. At phone width
// every mode is set as one compact list.
type Library struct {
	// Mixed shows the type column. CatalogsOnly omits document selection controls.
	Mixed, CatalogsOnly bool
	Order               *TableOrder
	// ID is the list's id.
	ID string
	// Label names the source to a screen reader: "All items".
	Label string
	// Source names the source to the browser, which keeps the display mode its user chose for each: "all",
	// "catalog-" and the catalog's UUID. A list with none keeps no mode.
	Source string
	// Mode is the display mode.
	Mode string
	// Total counts the matching items across pages.
	Total int
	// Rows are the items, in the source's order.
	Rows []*Row
	// PaneTarget is the selector of the region the detail pane is shown in; a list with none opens each item's
	// own page.
	PaneTarget string
	// Empty is what the list says with no item.
	Empty *EmptyState
	// Pagination stands under a list longer than a page.
	Pagination *Pagination
}

// NewLibrary returns an empty list in Headlines, the mode a new user sees first.
func NewLibrary(id, label string) *Library {
	return &Library{ID: id, Label: label, Mode: ModeHeadlines}
}

// WithMode sets the display mode; a mode the list does not have leaves Headlines.
func (c *Library) WithMode(mode string) *Library {
	switch mode {
	case ModeHeadlines, ModeList, ModeCards:
		c.Mode = mode
	}
	return c
}

// WithSource names the source the browser keeps the list's display mode for.
func (c *Library) WithSource(source string) *Library {
	c.Source = source
	return c
}

// Add puts a row at the list's end.
func (c *Library) Add(row *Row) *Library {
	c.Rows = append(c.Rows, row)
	return c
}

// WithPane sets the region the detail pane is shown in.
func (c *Library) WithPane(target string) *Library {
	c.PaneTarget = target
	return c
}

// WithEmpty sets what the list says with no item.
func (c *Library) WithEmpty(empty *EmptyState) *Library {
	c.Empty = empty
	return c
}

// WithPagination sets the pagination under the list.
func (c *Library) WithPagination(pagination *Pagination) *Library {
	c.Pagination = pagination
	return c
}
