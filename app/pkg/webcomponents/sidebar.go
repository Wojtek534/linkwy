package webcomponents

import "strconv"

// SidebarItem is one place of the sidebar: a link with its icon in its colour, its count, and the places
// under it where it is the head of a tree.
type SidebarItem struct {
	// SeparatorAfter ends a group of related places.
	SeparatorAfter bool
	OrderID        string
	// ID is the place's id, unique on the page: the id of its list of children is made from it.
	ID string
	// Label, Href, Icon and Color are the place's name, address, icon and colour; a place with no icon keeps
	// the icon's room.
	Label string
	Href  string
	Icon  string
	Color string
	// Count is how many the place holds, written out.
	Count string
	// Current marks the open page's place.
	Current bool
	// Children are the places under it: a catalog's sub-catalogs, a workspace's workpods.
	Children []SidebarItem
}

// Open says whether the place's children are shown when the page opens: they are when the open page is one
// of them, or under one of them.
func (c SidebarItem) Open() bool {
	for _, child := range c.Children {
		if child.Current || child.Open() {
			return true
		}
	}
	return false
}

// SidebarSection is one titled group of the sidebar: Pinned, Catalogs, Workspaces, Tags, Filters.
type SidebarSection struct {
	Order *TableOrder
	// ID is the group's id, by which a link elsewhere on the page leads to it; a group with none has no id.
	ID string
	// Title names the group.
	Title string
	// Add makes a new thing of the group's kind, from the + beside its title.
	Add *Link
	// Items are the places, in their order.
	Items []SidebarItem
	// Shown is how many places show before Show n more; 0 shows them all.
	Shown int
	// Tree says the places may have children, so each keeps the room of the control that opens them.
	Tree bool
}

// Visible returns the places shown at first.
func (c SidebarSection) Visible() []SidebarItem {
	if c.Shown <= 0 || c.Shown >= len(c.Items) {
		return c.Items
	}
	return c.Items[:c.Shown]
}

// Extra returns the places behind Show n more.
func (c SidebarSection) Extra() []SidebarItem {
	if c.Shown <= 0 || c.Shown >= len(c.Items) {
		return nil
	}
	return c.Items[c.Shown:]
}

// MoreLabel returns the words of the control that shows the extra places: "Show 4 more".
func (c SidebarSection) MoreLabel() string {
	return "Show " + strconv.Itoa(len(c.Extra())) + " more"
}

// Sidebar is the app's column of places, 256 px wide and folded to its icons on demand: the mark and Add,
// the search, the places, the groups, and at its foot the settings, the mode and the user's menu. The admin
// area's sidebar is the same column in its admin variant: Back to the app first, its groups, no Add.
type Sidebar struct {
	// ID is the sidebar's id.
	ID string
	// Admin sets the admin variant.
	Admin bool
	// Home is the mark's link: linkwy.com from the app, Back to the app from the admin area.
	Home *Link
	// Add is the screen's one accent button, a menu of the things to make.
	Add *Dropdown
	// Search opens the search palette of that id; empty leaves the search out.
	Search string
	// Tabs is the id of the tab bar whose tabs the title bar lists at phone width, where the bar is not shown;
	// empty leaves the list out.
	Tabs string
	// Places stand at the top, untitled: Dashboard, All items, Unsorted.
	Places []SidebarItem
	// Sections are the titled groups, in their order.
	Sections []SidebarSection
	// Settings leads to the settings.
	Settings *Link
	// AdminLink opens the admin area for administrators.
	AdminLink *Link
	// Mode is the mode control.
	Mode *ModeControl
	// User is the user's menu.
	User *Dropdown
}

// NewSidebar returns the app's sidebar: the mark leads to linkwy.com, and the search opens the palette.
func NewSidebar(id, palette string) *Sidebar {
	return &Sidebar{ID: id, Search: palette, Home: NewLink("Linkwy", "https://linkwy.com/").AsExternal()}
}

// NewAdminSidebar returns the admin area's sidebar, whose first place leads back to the app.
func NewAdminSidebar(id, app string) *Sidebar {
	return &Sidebar{ID: id, Admin: true, Places: []SidebarItem{{ID: id + "-back", Label: "Back to the app", Href: app, Icon: "arrowleft"}}}
}

// WithTabs lists at phone width the tabs of the tab bar of that id.
func (c *Sidebar) WithTabs(bar string) *Sidebar {
	c.Tabs = bar
	return c
}

// WithAdd sets the menu of the things to make.
func (c *Sidebar) WithAdd(add *Dropdown) *Sidebar {
	c.Add = add
	return c
}

// AddPlace adds an untitled place at the top.
func (c *Sidebar) AddPlace(item SidebarItem) *Sidebar {
	c.Places = append(c.Places, item)
	return c
}

// AddSection adds a titled group.
func (c *Sidebar) AddSection(section SidebarSection) *Sidebar {
	c.Sections = append(c.Sections, section)
	return c
}

// WithFoot sets what stands at the foot: the settings, the mode control and the user's menu.
func (c *Sidebar) WithFoot(settings, admin *Link, mode *ModeControl, user *Dropdown) *Sidebar {
	c.Settings, c.AdminLink, c.Mode, c.User = settings, admin, mode, user
	return c
}
