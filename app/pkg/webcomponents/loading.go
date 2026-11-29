package webcomponents

// Loading stands in a block whose data is on its way: a skeleton of as many rows as the block will hold, so
// that nothing jumps when the data arrives.
type Loading struct {
	// Label says what is loading, to a screen reader: "Loading links".
	Label string
	// Rows is how many rows the skeleton has.
	Rows int
}

// NewLoading returns a skeleton of that many rows.
func NewLoading(label string, rows int) *Loading {
	return &Loading{Label: label, Rows: max(rows, 1)}
}

// Lines returns one entry for each row of the skeleton, for the template to range over.
func (c *Loading) Lines() []struct{} {
	return make([]struct{}, c.Rows)
}
