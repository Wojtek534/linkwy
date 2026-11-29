package webcomponents

// WorkpodLine is one link or note of a workpod, on one line: its drawing or icon, its name, its site, its menu.
type WorkpodLine struct {
	ID   string
	Type string
	Name string
	Href string
	Site string
	// Icon is the address of the site's icon; a line with none shows its kind's drawing.
	Icon    string
	Actions *Dropdown
}

// Drawing returns the name of the drawing that stands for the item when it has no icon of its own.
func (c WorkpodLine) Drawing() string {
	if c.Type == ItemNote {
		return "note"
	}
	return "link"
}

// WorkpodGroup is the lines of a workpod under one of its headers; the lines before the first header have no
// label.
type WorkpodGroup struct {
	Label string
	Icon  string
	Lines []WorkpodLine
}

// WorkpodCard is a workpod in its two forms. On a workspace's board it is a card: its colour's rule, its name,
// its count, Add and its menu, then its lines under their headers. In All workpods it is one row: its box, its
// name and counts, its day and its menu.
type WorkpodCard struct {
	// ID is the card's id, from which its title's id is made.
	ID string
	// Name and Href are the workpod's name and page.
	Name string
	Href string
	// Color is the workpod's colour, one of the categorical palette's names.
	Color string
	// Count says how many documents the card holds: "10 documents".
	Count string
	// Meta says the row's counts: "19 documents | 1 tag | in 1 workspace"; Date its day.
	Meta string
	Date string
	// Pinned says the workpod is pinned: a mark says so beside its menu.
	Pinned bool
	// Full spans the card across the board, its lines in two columns.
	Full bool
	// Groups are the lines under their headers, in order.
	Groups []WorkpodGroup
	// Empty is what a card with no line says.
	Empty string
	// Add adds a link or a note to the workpod; Actions is its menu.
	Add     *Dropdown
	Actions *Dropdown
	// Row prints the card as a row of All workpods; Handle gives it the handle of a drag order. The board that
	// holds the card sets both.
	Row    bool
	Handle bool
}

// NewWorkpodCard returns the card of a workpod with no lines yet.
func NewWorkpodCard(id, name, href string) *WorkpodCard {
	return &WorkpodCard{ID: id, Name: name, Href: href, Empty: "Nothing here yet."}
}

// WithColor sets the workpod's colour.
func (c *WorkpodCard) WithColor(color string) *WorkpodCard {
	c.Color = color
	return c
}

// WithCount says how many documents the card holds.
func (c *WorkpodCard) WithCount(count string) *WorkpodCard {
	c.Count = count
	return c
}

// WithMeta sets the row's counts and its day.
func (c *WorkpodCard) WithMeta(meta, date string) *WorkpodCard {
	c.Meta = meta
	c.Date = date
	return c
}

// AsPinned marks the workpod as pinned.
func (c *WorkpodCard) AsPinned() *WorkpodCard {
	c.Pinned = true
	return c
}

// AsFull spans the card across the board.
func (c *WorkpodCard) AsFull() *WorkpodCard {
	c.Full = true
	return c
}

// AddGroup starts the lines under a header.
func (c *WorkpodCard) AddGroup(label, icon string) *WorkpodCard {
	c.Groups = append(c.Groups, WorkpodGroup{Label: label, Icon: icon})
	return c
}

// AddLine adds a line under the last header, or under none where no header was started.
func (c *WorkpodCard) AddLine(line WorkpodLine) *WorkpodCard {
	if len(c.Groups) == 0 {
		c.Groups = append(c.Groups, WorkpodGroup{})
	}
	last := &c.Groups[len(c.Groups)-1]
	last.Lines = append(last.Lines, line)
	return c
}

// WithEmpty sets what a card with no line says.
func (c *WorkpodCard) WithEmpty(empty string) *WorkpodCard {
	c.Empty = empty
	return c
}

// WithAdd sets what adds a link or a note to the workpod.
func (c *WorkpodCard) WithAdd(add *Dropdown) *WorkpodCard {
	c.Add = add
	return c
}

// WithActions sets the workpod's menu.
func (c *WorkpodCard) WithActions(actions *Dropdown) *WorkpodCard {
	c.Actions = actions
	return c
}

// TitleID returns the id of the title, which names the card to a screen reader.
func (c *WorkpodCard) TitleID() string {
	return c.ID + "-title"
}

// Lines reports whether the card holds a line under any header.
func (c *WorkpodCard) Lines() bool {
	for _, group := range c.Groups {
		if len(group.Lines) > 0 {
			return true
		}
	}
	return false
}
