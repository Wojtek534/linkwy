package webcomponents

// Panel is a block of a page on the one raised surface, under a head of its own: a list of the Dashboard,
// with its icon, how many it holds and the way to all of them. A panel never holds a panel or a card.
type Panel struct {
	// ID is the element's id, from which its title's id is made.
	ID string
	// Title names what it holds.
	Title string
	// Icon is the name of the icon before the title, where it has one.
	Icon string
	// Count is how many the panel's source holds, written out.
	Count string
	// More leads to the whole of what the panel shows a part of.
	More *Link
	// Body is what it holds, in order.
	Body []Part
}

// NewPanel returns an empty panel under its title.
func NewPanel(id, title string) *Panel {
	return &Panel{ID: id, Title: title}
}

// WithIcon puts an icon before the title.
func (c *Panel) WithIcon(name string) *Panel {
	c.Icon = name
	return c
}

// WithCount says how many the panel's source holds.
func (c *Panel) WithCount(count string) *Panel {
	c.Count = count
	return c
}

// WithMore adds the way to the whole of what the panel shows a part of.
func (c *Panel) WithMore(label, href string) *Panel {
	c.More = NewLink(label, href).AsInline()
	return c
}

// Add puts a component at the body's end.
func (c *Panel) Add(kind string, component any) *Panel {
	c.Body = append(c.Body, Part{Kind: kind, Component: component})
	return c
}

// TitleID returns the id of the title, which names the element to a screen reader.
func (c *Panel) TitleID() string {
	return c.ID + "-title"
}
