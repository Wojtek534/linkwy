package webcomponents

// WorkspaceBoard holds workpod cards. As a workspace's board it sets them in two columns, a full card across
// both, and one column at phone width; arranged, its cards are a drag order. As the list of All workpods it
// sets them as rows. With no card it says so.
type WorkspaceBoard struct {
	// ID is the board's id.
	ID string
	// Label names the board to a screen reader: "Work's workpods".
	Label string
	// List sets the cards as the rows of All workpods.
	List bool
	// Cards are the workpods, in their order.
	Cards []*WorkpodCard
	// Order makes the cards a drag order, where the board is arranged.
	Order *TableOrder
	// Empty is what the board says with no card.
	Empty *EmptyState
}

// NewWorkspaceBoard returns an empty board.
func NewWorkspaceBoard(id, label string) *WorkspaceBoard {
	return &WorkspaceBoard{ID: id, Label: label}
}

// NewWorkpodList returns the empty list of All workpods.
func NewWorkpodList(id, label string) *WorkspaceBoard {
	return &WorkspaceBoard{ID: id, Label: label, List: true}
}

// Add puts a card at the board's end, in the board's form.
func (c *WorkspaceBoard) Add(card *WorkpodCard) *WorkspaceBoard {
	card.Row = c.List
	card.Handle = c.Order != nil
	c.Cards = append(c.Cards, card)
	return c
}

// WithOrder arranges the board: its cards become a drag order, sent to the action by the form of the id.
func (c *WorkspaceBoard) WithOrder(id, action, csrf string) *WorkspaceBoard {
	c.Order = &TableOrder{ID: id, Action: action, CSRF: csrf}
	for _, card := range c.Cards {
		card.Handle = true
	}
	return c
}

// WithEmpty sets what the board says with no card.
func (c *WorkspaceBoard) WithEmpty(empty *EmptyState) *WorkspaceBoard {
	c.Empty = empty
	return c
}
