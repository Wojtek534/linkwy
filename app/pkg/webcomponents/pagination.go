package webcomponents

// Pagination stands under a list too long for one page: which of its records are shown, out of how many, and
// the links to the page before and the page after.
type Pagination struct {
	// From and To are the first and the last record shown, counted from one.
	From int
	To   int
	// Total is how many records there are.
	Total int
	// Previous and Next are the addresses of the page before and the page after; the first page has no
	// Previous, the last no Next.
	Previous string
	Next     string
}

// NewPagination returns the pagination of a list of total records, of which from to to are shown.
func NewPagination(from, to, total int) *Pagination {
	return &Pagination{From: from, To: to, Total: total}
}

// WithPrevious sets the address of the page before.
func (c *Pagination) WithPrevious(href string) *Pagination {
	c.Previous = href
	return c
}

// WithNext sets the address of the page after.
func (c *Pagination) WithNext(href string) *Pagination {
	c.Next = href
	return c
}
