package webcomponents

// The directions a table's column is sorted in, as a screen reader is told them.
const (
	SortAscending  = "ascending"
	SortDescending = "descending"
)

// TableColumn is one column of a table: its header, and how its cells are set.
type TableColumn struct {
	// Label is the header's words.
	Label string
	// Numeric says the column holds numbers: they are set to the end, in tabular numerals, and the header with
	// them.
	Numeric bool
	// Actions says the column holds a row's actions: its header is said to a screen reader and not shown.
	Actions bool
	// SortHref is the address that sorts the table by this column, where it can be sorted by it.
	SortHref string
	// Sort is the direction the table is sorted in by this column, where it is.
	Sort string
}

// TableCell is one cell: words, a link, or a component.
type TableCell struct {
	// Text is the cell's words.
	Text string
	// Href makes the words a link.
	Href string
	// Mono sets the words in the monospace face.
	Mono bool
	// Muted steps the words back: a date, a kind.
	Muted bool
	// Part is a component in the words' place: a badge, a switch, a row's actions.
	Part *Part
}

// TableRow is one row, a cell for each column. Its first cell names the row. A row of a table in a drag
// order carries the id of the thing it shows.
type TableRow struct {
	ID    string
	Cells []TableCell
}

// TableOrder makes a table's rows a drag order: each row has a handle, and a new order is sent to Action.
type TableOrder struct {
	// ID is the id of the form a new order is sent with.
	ID string
	// Action is where the order is sent, by POST, as the rows' ids in their order.
	Action string
	// CSRF is the request's forgery token, which the order sends back.
	CSRF string
}

// Table shows records that are compared down their columns, in Settings and the admin area: the library's
// items are an item list's, never a table's. With no row it says so, in the words of its empty state.
type Table struct {
	// Caption names the table to a screen reader, and the box it scrolls in at phone width.
	Caption string
	// Columns are the columns, in their order.
	Columns []TableColumn
	// Rows are the records.
	Rows []TableRow
	// Empty is what the table says with no row.
	Empty *EmptyState
	// Order makes the rows a drag order, where they are one.
	Order *TableOrder
}

// NewTable returns an empty table under its name.
func NewTable(caption string) *Table {
	return &Table{Caption: caption}
}

// AddColumn adds a column of words.
func (c *Table) AddColumn(label string) *Table {
	c.Columns = append(c.Columns, TableColumn{Label: label})
	return c
}

// AddNumeric adds a column of numbers.
func (c *Table) AddNumeric(label string) *Table {
	c.Columns = append(c.Columns, TableColumn{Label: label, Numeric: true})
	return c
}

// AddActions adds the column of a row's actions, whose header is not shown.
func (c *Table) AddActions(label string) *Table {
	c.Columns = append(c.Columns, TableColumn{Label: label, Actions: true})
	return c
}

// WithSort makes the column added last one the table can be sorted by, at the address; direction is the one
// it is sorted in now, or empty.
func (c *Table) WithSort(href, direction string) *Table {
	if last := len(c.Columns) - 1; last >= 0 {
		c.Columns[last].SortHref = href
		c.Columns[last].Sort = direction
	}
	return c
}

// AddRow adds a record, a cell for each column.
func (c *Table) AddRow(cells ...TableCell) *Table {
	c.Rows = append(c.Rows, TableRow{Cells: cells})
	return c
}

// WithOrder makes the rows a drag order, sent to the action by the form of that id.
func (c *Table) WithOrder(id, action, csrf string) *Table {
	c.Order = &TableOrder{ID: id, Action: action, CSRF: csrf}
	return c
}

// AddSortableRow adds a record of a drag order: the id of the thing it shows, then a cell for each column.
func (c *Table) AddSortableRow(id string, cells ...TableCell) *Table {
	c.Rows = append(c.Rows, TableRow{ID: id, Cells: cells})
	return c
}

// Span returns how many columns the table prints, the handle's among them.
func (c *Table) Span() int {
	if c.Order != nil {
		return len(c.Columns) + 1
	}
	return len(c.Columns)
}

// WithEmpty sets what the table says with no row.
func (c *Table) WithEmpty(empty *EmptyState) *Table {
	c.Empty = empty
	return c
}

// TextCell returns a cell of words.
func TextCell(text string) TableCell {
	return TableCell{Text: text}
}

// MonoCell returns a cell of words in the monospace face: a pattern, a key.
func MonoCell(text string) TableCell {
	return TableCell{Text: text, Mono: true}
}

// MutedCell returns a cell of words stepped back: a date, a kind.
func MutedCell(text string) TableCell {
	return TableCell{Text: text, Muted: true}
}

// LinkCell returns a cell whose words lead somewhere.
func LinkCell(label, href string) TableCell {
	return TableCell{Text: label, Href: href}
}

// PartCell returns a cell that holds a component.
func PartCell(kind string, component any) TableCell {
	return TableCell{Part: &Part{Kind: kind, Component: component}}
}
