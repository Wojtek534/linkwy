package webcomponents

// PaneChip is one thing an item belongs to — a catalog, a tag, a workpod — as a link to it, in its colour.
type PaneChip struct {
	Label string
	Href  string
	Color string
}

// PaneRelation is one kind of thing an item belongs to: its name, the ones it belongs to, and the picker that
// adds more.
type PaneRelation struct {
	// Label names the kind: "Catalogs".
	Label string
	// Chips are the ones the item belongs to; with none, the pane says so.
	Chips []PaneChip
	// Add is the picker, in a dropdown, that adds the item to more of them.
	Add *Dropdown
}

// PaneFact is one fact about the item: its name and its value.
type PaneFact struct {
	Key   string
	Value string
}

// Pane is the detail pane: one item opened beside the library — its name, its site, its description, what it
// belongs to, when and where it was saved, and its actions, with the one that deletes set apart.
type Pane struct {
	// Tabs selects Details or Read; Reading keeps the reading states apart from the facts.
	Tabs       *Tabs
	Reading    bool
	Text       *Markdown
	Loading    *Loading
	Refetch    string
	Reload     string
	Standalone bool

	// ID is the pane's id, from which its title's id is made.
	ID string
	// Type names the kind of item over its name: "Link", "Note".
	Type string
	// Name is what the item is called.
	Name string
	// Icon is the address of the site's icon; an item with none shows its kind's drawing.
	Icon string
	// Drawing is the name of that drawing.
	Drawing string
	// Site is a link's host, and SiteURL its address, which opens in the browser's own new tab.
	Site    string
	SiteURL string
	// Used is the address the page's script tells that the link was opened from here.
	Used string
	// Description says what the item is, in full.
	Description string
	// Relations are the catalogs, tags and workpods the item belongs to.
	Relations []PaneRelation
	// Facts are when and where it was saved.
	Facts []PaneFact
	// CSRF is the request's forgery token, which every action of the pane sends back.
	CSRF string
	// PinAction is where the pin is sent; Pinned says the item is pinned, so the action unpins it.
	PinAction string
	Pinned    bool
	// Page leads to the item's own page.
	Page *Link
	// Edit leads to where the item is edited.
	Edit *Link
	// More is the pane's more-actions menu.
	More *Menu
	// Delete deletes the item: it is set apart from the rest.
	Delete string
	// DeleteAction is where Delete is sent.
	DeleteAction string
}

// NewPane returns the pane of an item: its id, the name of its kind, its name and its own page.
func NewPane(id, kind, name, page, csrf string) *Pane {
	drawing := "link"
	if kind == "Note" {
		drawing = "note"
	}
	return &Pane{ID: id, Type: kind, Name: name, Drawing: drawing, CSRF: csrf, Page: NewLink("Open page", page).WithIcon("external").AsButton()}
}

// WithIcon sets the address of the site's icon.
func (c *Pane) WithIcon(url string) *Pane {
	c.Icon = url
	return c
}

// WithSite sets a link's host and its address.
func (c *Pane) WithSite(site, url string) *Pane {
	c.Site = site
	c.SiteURL = url
	return c
}

// WithDescription sets what the item is.
func (c *Pane) WithDescription(description string) *Pane {
	c.Description = description
	return c
}

// AddRelation adds a kind of thing the item belongs to, with the picker that adds more.
func (c *Pane) AddRelation(label string, chips []PaneChip, picker *Picker) *Pane {
	var add *Dropdown
	if picker != nil {
		add = NewPickerDropdown(NewButton("Add").WithIcon("plus"), picker)
	}
	c.Relations = append(c.Relations, PaneRelation{Label: label, Chips: chips, Add: add})
	return c
}

// AddFact adds a fact about the item.
func (c *Pane) AddFact(key, value string) *Pane {
	c.Facts = append(c.Facts, PaneFact{Key: key, Value: value})
	return c
}

// WithPin sets where the pin is sent, and whether the item is pinned now.
func (c *Pane) WithPin(action string, pinned bool) *Pane {
	c.PinAction = action
	c.Pinned = pinned
	return c
}

// WithEdit sets where the item is edited.
func (c *Pane) WithEdit(href string) *Pane {
	c.Edit = NewLink("Edit", href).WithIcon("edit").AsButton()
	return c
}

// WithMore sets the pane's more-actions menu.
func (c *Pane) WithMore(more *Menu) *Pane {
	c.More = more
	return c
}

// WithDelete sets the action that deletes the item, under its words: "Delete link".
func (c *Pane) WithDelete(label, action string) *Pane {
	c.Delete = label
	c.DeleteAction = action
	return c
}

// Overflow keeps the same action order regardless of when the pin state was loaded.
func (c *Pane) Overflow() *Dropdown {
	menu := NewMenu(c.CSRF)
	if c.PinAction != "" {
		if c.Pinned {
			menu.AddAction("Unpin", c.PinAction, "pin-slash")
		} else {
			menu.AddAction("Pin", c.PinAction, "pin")
		}
	}
	if c.More != nil {
		menu.Items = append(menu.Items, c.More.Items...)
	}
	if c.DeleteAction != "" {
		if len(menu.Items) > 0 {
			menu.AddSeparator()
		}
		menu.AddDanger(c.Delete, c.DeleteAction, "trash")
	}
	if len(menu.Items) == 0 {
		return nil
	}
	return NewDropdown(NewButton("More actions").AsSquare("ellipsis-horizontal"), menu).WithAlignEnd()
}

// TitleID returns the id of the title, which names the pane to a screen reader.
func (c *Pane) TitleID() string {
	return c.ID + "-title"
}

// WithUsed makes the page's script tell an address, by POST, each time the item's site is opened from the pane.
func (c *Pane) WithUsed(address string) *Pane {
	c.Used = address
	return c
}

// WithTabs adds the two addresses of this item's views.
func (c *Pane) WithTabs(current, details, read string) *Pane {
	c.Reading = current == "read"
	selected := details
	if c.Reading {
		selected = read
	}
	c.Tabs = NewTabs("Item views").Add("Details", details).Add("Read", read).WithCurrent(selected)
	return c
}

// WithRead sets the sanitised Markdown shown instead of the item's facts.
func (c *Pane) WithRead(text *Markdown) *Pane { c.Text = text; return c }
