package webcomponents

// Section is a part of a page under a title of its own, set apart from its neighbours by space alone: it
// has no surface and no line.
type Section struct {
	// ID is the element's id, from which its title's id is made.
	ID string
	// Title names what it holds.
	Title string
	// Text says in a sentence what the section is for, where the title leaves that open.
	Text string
	// Body is what it holds, in order.
	Body []Part
}

// NewSection returns an empty section under its title.
func NewSection(id, title string) *Section {
	return &Section{ID: id, Title: title}
}

// WithText adds the sentence on what the section is for.
func (c *Section) WithText(text string) *Section {
	c.Text = text
	return c
}

// Add puts a component at the body's end.
func (c *Section) Add(kind string, component any) *Section {
	c.Body = append(c.Body, Part{Kind: kind, Component: component})
	return c
}

// TitleID returns the id of the title, which names the element to a screen reader.
func (c *Section) TitleID() string {
	return c.ID + "-title"
}
