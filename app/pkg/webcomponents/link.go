package webcomponents

// Link is a way to another place. Its label names where it leads.
type Link struct {
	// Label is the link's words.
	Label string
	// Href is the address it leads to.
	Href string
	// Icon is the name of the icon before the label, where it has one.
	Icon string
	// Inline says the link stands in a sentence, where it is underlined at rest: colour alone does not mark it.
	Inline bool
	// Current says the link leads to the page that is open: the current item of a navigation.
	Current bool
	// External says the link leaves Linkwy, so it opens in the browser's own new tab.
	External bool
	// Button says the link is the action of a block, as an empty state's, so it stands as a neutral button.
	Button bool
}

// NewLink returns a link that stands on its own, as in a menu or a list.
func NewLink(label, href string) *Link {
	return &Link{Label: label, Href: href}
}

// WithIcon puts an icon before the label.
func (c *Link) WithIcon(name string) *Link {
	c.Icon = name
	return c
}

// AsInline marks the link as part of a sentence.
func (c *Link) AsInline() *Link {
	c.Inline = true
	return c
}

// AsCurrent marks the link as the open page's.
func (c *Link) AsCurrent() *Link {
	c.Current = true
	return c
}

// AsButton shows the link as a neutral button: the action of a block that leads to another page.
func (c *Link) AsButton() *Link {
	c.Button = true
	return c
}

// AsExternal marks the link as one that leaves Linkwy.
func (c *Link) AsExternal() *Link {
	c.External = true
	return c
}
