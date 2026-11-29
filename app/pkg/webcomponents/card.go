package webcomponents

// Card is a group of settings or facts on the one raised surface, under a title and a sentence on what
// the group is: a card of Settings or of the admin area. A card never holds a card or a panel.
type Card struct {
	// ID is the element's id, from which its title's id is made.
	ID string
	// Title names what it holds.
	Title string
	// Text says in a sentence what the group is.
	Text string
	// Body is what it holds, in order.
	Body []Part
}

// NewCard returns an empty card under its title.
func NewCard(id, title string) *Card {
	return &Card{ID: id, Title: title}
}

// WithText adds the sentence on what the group is.
func (c *Card) WithText(text string) *Card {
	c.Text = text
	return c
}

// Add puts a component at the body's end.
func (c *Card) Add(kind string, component any) *Card {
	c.Body = append(c.Body, Part{Kind: kind, Component: component})
	return c
}

// TitleID returns the id of the title, which names the element to a screen reader.
func (c *Card) TitleID() string {
	return c.ID + "-title"
}
