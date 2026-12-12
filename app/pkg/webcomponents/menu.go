package webcomponents

// MenuItem is one entry of a menu: a link to a place, an action that is sent, or the rule between two groups.
type MenuItem struct {
	// Button runs a client action without navigating or posting a form.
	Button *Button
	// IconMark is a component direction mark beside the leading icon.
	IconMark string
	// Label is the entry's words.
	Label string
	// Icon is the name of the icon before the label, where it has one.
	Icon string
	// Href is where a link leads; an action has none.
	Href string
	// Action is the address an action is sent to, by POST; a link has none.
	Action string
	// Danger marks an action that deletes.
	Danger bool
	// Bulk marks an action on the rows ticked in the page's list, which the page's script sends with it.
	Bulk bool
	// Current marks the choice that is in force, as the sort order in use.
	Current bool
	// Separator makes the entry a rule between two groups, with no words.
	Separator bool
}

// Menu is a short list of places and actions, each on a row of its own: what a dropdown opens. Its entries are
// reached with no script; the page's script adds the arrow keys.
type Menu struct {
	// EditorModes offers the note editor's remembered Markdown and Live choices.
	EditorModes bool
	// Items are the entries, in the order they are shown.
	Items []MenuItem
	// CSRF is the request's forgery token, which every action of the menu sends back.
	CSRF string
}

// NewMenu returns an empty menu, whose actions send the token back.
func NewMenu(csrf string) *Menu {
	return &Menu{CSRF: csrf}
}

// AddLink adds a link to a place.
func (c *Menu) AddLink(label, href, icon string) *Menu {
	c.Items = append(c.Items, MenuItem{Label: label, Href: href, Icon: icon})
	return c
}

// AddDangerLink leads to a destructive action's confirmation page.
func (c *Menu) AddDangerLink(label, href, icon string) *Menu {
	c.Items = append(c.Items, MenuItem{Label: label, Href: href, Icon: icon, Danger: true})
	return c
}

// AddCurrent adds a link that is the choice in force.
func (c *Menu) AddCurrent(label, href, icon string) *Menu {
	c.Items = append(c.Items, MenuItem{Label: label, Href: href, Icon: icon, Current: true})
	return c
}

// AddAction adds an action, sent to the address by POST.
func (c *Menu) AddAction(label, action, icon string) *Menu {
	c.Items = append(c.Items, MenuItem{Label: label, Action: action, Icon: icon})
	return c
}

// AddDanger adds an action that deletes, set apart by its colour.
func (c *Menu) AddDanger(label, action, icon string) *Menu {
	c.Items = append(c.Items, MenuItem{Label: label, Action: action, Icon: icon, Danger: true})
	return c
}

// AddSeparator adds a rule between two groups of entries.
func (c *Menu) AddSeparator() *Menu {
	c.Items = append(c.Items, MenuItem{Separator: true})
	return c
}

// AddBulk adds an action on the rows ticked in the page's list: the page's script sends their ids with it, and
// with none ticked sends nothing. A danger one deletes.
func (c *Menu) AddBulk(label, action, icon string, danger bool) *Menu {
	c.Items = append(c.Items, MenuItem{Label: label, Action: action, Icon: icon, Danger: danger, Bulk: true})
	return c
}
