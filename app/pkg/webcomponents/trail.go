package webcomponents

// Trail is the way from the top of the app down to the open page: each place above it as a link, the page
// itself last, as words. A page with no parent but the home shows none.
type Trail struct {
	// Items are the places, from the top down; the last is the open page.
	Items []*Link
}

// NewTrail returns an empty trail.
func NewTrail() *Trail {
	return &Trail{}
}

// Add adds a place below the ones already there. The last one added is the open page.
func (c *Trail) Add(label, href string) *Trail {
	if last := len(c.Items) - 1; last >= 0 {
		c.Items[last].Current = false
	}
	c.Items = append(c.Items, NewLink(label, href).AsCurrent())
	return c
}
