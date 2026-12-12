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
	// Square shows just the icon and keeps the label as the accessible name and tooltip.
	Square bool
	// Primary highlights the main action in a heading.
	Primary bool
	// Used is the address the page's script tells that the link was followed, with UsedToken as the request's
	// forgery token; a link nobody counts has neither.
	Used      string
	UsedToken string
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

// AsSquare shows an icon-only navigation action.
func (c *Link) AsSquare(icon string) *Link {
	c.Square = true
	return c.WithIcon(icon).AsButton()
}

// AsButton shows the link as a neutral button: the action of a block that leads to another page.
func (c *Link) AsButton() *Link {
	c.Button = true
	return c
}

// AsPrimaryButton highlights a link that starts the page's main task.
func (c *Link) AsPrimaryButton() *Link {
	c.Primary = true
	return c.AsButton()
}

// AsExternal marks the link as one that leaves Linkwy.
func (c *Link) AsExternal() *Link {
	c.External = true
	return c
}

// WithUsed makes the page's script tell an address, by POST with the request's token, each time the link is followed.
func (c *Link) WithUsed(address, csrf string) *Link {
	c.Used, c.UsedToken = address, csrf
	return c
}
