package webcomponents

import (
	"net/url"
	"strings"
)

// SortableItem is one thing of a sortable list: its id, its words, its icon in its colour.
type SortableItem struct {
	ID    string
	Label string
	Icon  string
	Color string
	// Note says more, after the words: a count, a kind.
	Note string
}

// SortableEntry is an item as the list prints it: with its menu, which moves it up or down.
type SortableEntry struct {
	SortableItem
	Actions *Dropdown
}

// Sortable is one drag order: a list whose items a pointer drags by their handle, and a keyboard or a phone
// moves with Move up and Move down in each item's menu. A new order is sent at once, as the items' ids in
// their order; a move is sent with the item's id and its direction.
type Sortable struct {
	// ID is the list's id, from which its order form's is made.
	ID string
	// Label names the list to a screen reader: "Pinned, in their order".
	Label string
	// Action is where a new order and a move are sent, by POST.
	Action string
	// CSRF is the request's forgery token, which every order and move sends back.
	CSRF string
	// Items are the things in their order.
	Items []SortableItem
}

// NewSortable returns an empty list whose orders and moves are sent to the action.
func NewSortable(id, label, action, csrf string) *Sortable {
	return &Sortable{ID: id, Label: label, Action: action, CSRF: csrf}
}

// Add puts a thing at the list's end.
func (c *Sortable) Add(item SortableItem) *Sortable {
	c.Items = append(c.Items, item)
	return c
}

// OrderID returns the id of the form a new order is sent with.
func (c *Sortable) OrderID() string {
	return c.ID + "-order"
}

// Entries returns the items with their menus: the first cannot move up, the last cannot move down.
func (c *Sortable) Entries() []SortableEntry {
	entries := make([]SortableEntry, len(c.Items))
	for i, item := range c.Items {
		menu := MoveMenu(c.Action, item.ID, c.CSRF, i > 0, i < len(c.Items)-1)
		entries[i] = SortableEntry{
			SortableItem: item,
			Actions:      NewDropdown(NewButton("Move "+item.Label).AsSquare("ellipsis-horizontal"), menu).WithAlignEnd(),
		}
	}
	return entries
}

// MoveMenu returns the menu that moves one thing of a drag order: Move up where it is not the first, Move
// down where it is not the last. Each is sent to the action with the thing's id and the direction.
func MoveMenu(action, id, csrf string, up, down bool) *Menu {
	join := "?"
	if strings.Contains(action, "?") {
		join = "&"
	}
	menu := NewMenu(csrf)
	if up {
		menu.AddAction("Move up", action+join+"move=up&id="+url.QueryEscape(id), "arrowup")
	}
	if down {
		menu.AddAction("Move down", action+join+"move=down&id="+url.QueryEscape(id), "arrowdown")
	}
	return menu
}
