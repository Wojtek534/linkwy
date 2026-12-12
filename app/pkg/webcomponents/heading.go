package webcomponents

// Heading is the head of a page: the one title that names it, with what stands around a title — the trail
// above it, the object's icon before it, how much the page holds, and the page's actions at the row's end.
type Heading struct {
	// Title names the page, in the words of the control that led to it.
	Title string
	// Icon is the name of the icon before the title, where the page is an object with one.
	Icon string
	// Color is the object's colour, one of the categorical palette's names, which the icon takes.
	Color string
	// Count says how much the page holds: "75 items | 4 rules".
	Count string
	// Trail is the way down to the page, shown above the title, where the page has a parent.
	Trail *Trail
	// Actions are the page's actions, in reading order.
	Actions []Part
	// Views anchors the page switch beside the actions below the title.
	Views *Tabs
}

// NewHeading returns the head of the page of that title.
func NewHeading(title string) *Heading {
	return &Heading{Title: title}
}

// WithIcon puts the object's icon before the title, in its colour; an empty colour leaves the icon in the
// text's.
func (c *Heading) WithIcon(name, color string) *Heading {
	c.Icon = name
	c.Color = color
	return c
}

// WithCount says how much the page holds.
func (c *Heading) WithCount(count string) *Heading {
	c.Count = count
	return c
}

// WithTrail shows the way down to the page.
func (c *Heading) WithTrail(trail *Trail) *Heading {
	c.Trail = trail
	return c
}

// AddOverflow finishes a heading with its secondary actions aligned to the end of the row.
func (c *Heading) AddOverflow(label string, menu *Menu) *Heading {
	return c.AddAction(KindDropdown, NewDropdown(NewButton(label).AsSquare("ellipsis-horizontal"), menu).WithAlignEnd())
}

// AddAction adds one of the page's actions: a button, a link or a dropdown.
func (c *Heading) AddAction(kind string, component any) *Heading {
	c.Actions = append(c.Actions, Part{Kind: kind, Component: component})
	return c
}
