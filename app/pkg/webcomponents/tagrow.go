package webcomponents

import "strconv"

// TagRow is one tag in the list of Settings › Tags: its colour, its name and description, what uses it, its
// rules and its day, with its menu. Its row is one of a table whose order is dragged.
type TagRow struct {
	// ID is the tag's id.
	ID string
	// Name and Description are the tag's words; Href leads to the tag's items.
	Name        string
	Description string
	Href        string
	// Color is the tag's colour, one of the categorical palette's names.
	Color string
	// UsedBy says how many items carry the tag: "48 links".
	UsedBy string
	// Rules is how many rules the tag has.
	Rules int
	// Created is the day the tag was made, written out.
	Created string
}

// NewTagTable returns the table of the tags in their order, each row with its handle and its menu: Edit,
// Move up, Move down and Delete. The order and the moves are sent to orderAction, by the form of the id;
// edit gives a tag's edit address, deleteAction where its delete is sent.
func NewTagTable(id, caption string, tags []TagRow, orderAction, csrf string, edit, deleteAction func(TagRow) string) *Table {
	table := NewTable(caption).WithOrder(id, orderAction, csrf).
		AddColumn("Name and description").AddColumn("Used by").AddNumeric("Rules").AddColumn("Created").AddActions("Actions")
	for i, tag := range tags {
		menu := MoveMenu(orderAction, tag.ID, csrf, i > 0, i < len(tags)-1)
		menu.Items = append([]MenuItem{{Label: "Edit", Href: edit(tag), Icon: "edit"}}, menu.Items...)
		menu.AddSeparator().AddDanger("Delete tag", deleteAction(tag), "trash")
		table.AddSortableRow(tag.ID,
			PartCell(KindTagRow, &tag),
			MutedCell(tag.UsedBy),
			TextCell(strconv.Itoa(tag.Rules)),
			MutedCell(tag.Created),
			PartCell(KindDropdown, NewDropdown(NewButton("Actions of "+tag.Name).AsSquare("ellipsis-horizontal"), menu).WithAlignEnd()),
		)
	}
	return table
}
