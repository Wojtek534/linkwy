package webcomponents

import "strconv"

// Tab is one view of a page, at an address of its own.
type Tab struct {
	// Label names the view, in one or two words.
	Label string
	// Icon optionally illustrates the view beside its label.
	Icon string
	// Href is the view's address.
	Href string
	// Count is how many the view holds, written out; a view that is not a list has none.
	Count string
	// Current marks the view that is open.
	Current bool
}

// Tabs switch between two to six views of one thing: a catalog's Items and Rules, the pages of Settings. Each
// tab is a link to its view's address, so the open view is kept in the address, opens with no script, and
// comes back with the browser's Back.
type Tabs struct {
	// Label names the set to a screen reader: "Movies views".
	Label string
	// Items are the tabs, in their order.
	Items []Tab
	// Segmented draws the set as the segmented toggle, for a short choice of views that stands on its page's
	// heading row rather than in a row of its own.
	Segmented bool
}

// NewTabs returns an empty set of tabs under its name.
func NewTabs(label string) *Tabs {
	return &Tabs{Label: label}
}

// Add adds a view.
func (c *Tabs) Add(label, href string) *Tabs {
	return c.AddIcon(label, href, "")
}

// AddIcon adds a view with an icon before its label.
func (c *Tabs) AddIcon(label, href, icon string) *Tabs {
	c.Items = append(c.Items, Tab{Label: label, Href: href, Icon: icon})
	return c
}

// AddCounted adds a view that is a list, with how many it holds.
func (c *Tabs) AddCounted(label, href string, count int) *Tabs {
	c.Items = append(c.Items, Tab{Label: label, Href: href, Count: strconv.Itoa(count)})
	return c
}

// AsSegmented draws the set as the segmented toggle on its page's heading row.
func (c *Tabs) AsSegmented() *Tabs {
	c.Segmented = true
	return c
}

// WithCurrent marks the view at the address as the open one.
func (c *Tabs) WithCurrent(href string) *Tabs {
	for i := range c.Items {
		c.Items[i].Current = c.Items[i].Href == href
	}
	return c
}
