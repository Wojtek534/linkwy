package webcomponents

// Dropdown is a button and the menu that hangs from it when it is pressed: the sidebar's Add, a sort order, a
// row's more-actions, the user's menu. It opens and closes with no script; the page's script closes it on a
// press elsewhere and on Escape.
type Dropdown struct {
	// Trigger is the button that opens the dropdown; its label, icon, kind and squareness are used.
	Trigger *Button
	// Menu is the list that hangs from the trigger.
	Menu *Menu
	// AlignEnd hangs the menu from the trigger's end, for a dropdown at the end of a row.
	AlignEnd bool
}

// NewDropdown returns a dropdown whose trigger opens the menu.
func NewDropdown(trigger *Button, menu *Menu) *Dropdown {
	return &Dropdown{Trigger: trigger, Menu: menu}
}

// WithAlignEnd hangs the menu from the trigger's end.
func (c *Dropdown) WithAlignEnd() *Dropdown {
	c.AlignEnd = true
	return c
}
