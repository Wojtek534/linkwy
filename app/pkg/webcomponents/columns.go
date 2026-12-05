package webcomponents

// Columns is a pair of columns: two parts of a page side by side where the window is 1024 px wide or
// more, and the second under the first where it is narrower. It places what it holds and paints nothing: no
// surface, no line. What stands in a column stands in its order, one part under the other.
type Columns struct {
	// ID is the element's id.
	ID string
	// Start is what the first column holds, in order: the one that leads where the two fold into one.
	Start []Part
	// End is what the second column holds, in order.
	End []Part
	// WideEnd makes the two columns two parts to three, where the second holds the wider thing — a table
	// beside what it is about — and not two halves.
	WideEnd bool
}

// NewColumns returns an empty pair of columns, each half the width.
func NewColumns(id string) *Columns {
	return &Columns{ID: id}
}

// AddStart puts a component at the end of the first column.
func (c *Columns) AddStart(kind string, component any) *Columns {
	c.Start = append(c.Start, Part{Kind: kind, Component: component})
	return c
}

// AddEnd puts a component at the end of the second column.
func (c *Columns) AddEnd(kind string, component any) *Columns {
	c.End = append(c.End, Part{Kind: kind, Component: component})
	return c
}

// AsWideEnd makes the columns two parts to three.
func (c *Columns) AsWideEnd() *Columns {
	c.WideEnd = true
	return c
}
