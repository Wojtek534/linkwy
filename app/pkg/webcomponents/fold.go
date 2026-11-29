package webcomponents

// Fold is a part of a page that its title opens and closes: what few users need, folded away behind one
// labelled control. It opens with no script.
type Fold struct {
	// ID is the element's id, from which its title's id is made.
	ID string
	// Title names what it holds.
	Title string
	// Count is how many the fold holds, written out, shown while it is closed too.
	Count string
	// Open says the fold is printed open.
	Open bool
	// Body is what it holds, in order.
	Body []Part
}

// NewFold returns a closed fold under its title.
func NewFold(id, title string) *Fold {
	return &Fold{ID: id, Title: title}
}

// WithCount says how many the fold holds.
func (c *Fold) WithCount(count string) *Fold {
	c.Count = count
	return c
}

// AsOpen prints the fold open.
func (c *Fold) AsOpen() *Fold {
	c.Open = true
	return c
}

// Add puts a component at the body's end.
func (c *Fold) Add(kind string, component any) *Fold {
	c.Body = append(c.Body, Part{Kind: kind, Component: component})
	return c
}

// TitleID returns the id of the title, which names the element to a screen reader.
func (c *Fold) TitleID() string {
	return c.ID + "-title"
}
