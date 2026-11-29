package webcomponents

// BottomItem is one place of the bottom bar: its name, its address, its icon.
type BottomItem struct {
	Label   string
	Href    string
	Icon    string
	Current bool
}

// BottomBar is the bar at the foot of a phone's screen: two places, Add in the middle, two places. The page's
// layout shows it below 768 px and holds it to the foot.
type BottomBar struct {
	// Label names the bar to a screen reader.
	Label string
	// Start and End are the places before and after Add.
	Start []BottomItem
	End   []BottomItem
	// Add is the menu of the things to make.
	Add *Dropdown
}

// NewBottomBar returns the bar around its Add menu.
func NewBottomBar(label string, add *Dropdown) *BottomBar {
	return &BottomBar{Label: label, Add: add}
}

// AddStart adds a place before Add.
func (c *BottomBar) AddStart(item BottomItem) *BottomBar {
	c.Start = append(c.Start, item)
	return c
}

// AddEnd adds a place after Add.
func (c *BottomBar) AddEnd(item BottomItem) *BottomBar {
	c.End = append(c.End, item)
	return c
}
