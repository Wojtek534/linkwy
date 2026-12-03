package webcomponents

// OpenTab is one place or note open in the tab bar.
type OpenTab struct {
	// Title names the tab, in the words of the page's heading.
	Title string
	// Icon is the name of the icon the page's heading carries; a page with none has none.
	Icon string
	// Color is the icon's colour, one of the categorical palette's names; empty leaves it in the text's.
	Color string
	// Href is the page's address.
	Href string
	// Current marks the tab of the page that is open.
	Current bool
}

// TabBar is the row of the places and notes open in the window, over the main area of the workbench
// (Monastic, 4.11 and 5.4): each tab a link to its page, with Close, then New tab. The app's bar is drawn by
// static/js/tabbar.js from what the browser keeps; the page names itself — its title, icon and colour — so the
// script can open it in a tab. With no script the bar is not shown. A bar given tabs of its own, as a sample,
// is printed as given.
type TabBar struct {
	// ID is the bar's id, by which the title bar's list of tabs at phone width names it.
	ID string
	// Label names the bar to a screen reader.
	Label string
	// New opens a new tab, on the page it leads to.
	New *Link
	// Current is the page that is open, as its tab shows it; the script reads its address from the window.
	Current OpenTab
	// Icons are the names of the icons a tab may carry: the bar holds one drawing of each for the script to copy.
	Icons []string
	// Items are tabs printed by the server; the app's bar has none.
	Items []OpenTab
}

// NewTabBar returns the bar of the open tabs, which names the page that is open and the icons a tab may carry.
func NewTabBar(id string, current OpenTab, icons []string) *TabBar {
	return &TabBar{ID: id, Label: "Open tabs", Current: current, Icons: icons}
}

// WithNew sets the page a new tab opens on.
func (c *TabBar) WithNew(link *Link) *TabBar {
	c.New = link
	return c
}

// Add adds a tab printed by the server.
func (c *TabBar) Add(tab OpenTab) *TabBar {
	c.Items = append(c.Items, tab)
	return c
}
