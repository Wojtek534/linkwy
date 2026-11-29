package webcomponents

// NoteChip is one thing a note belongs to — a tag, a catalog, a workpod — as a link to it, in its colour; a
// workpod shows its icon.
type NoteChip struct {
	Label string
	Href  string
	Color string
	Icon  string
}

// NoteHeading is one heading of a note's text, as On this page lists it.
type NoteHeading struct {
	ID    string
	Label string
}

// The two views of a note.
const (
	NoteReading = "reading"
	NoteEditing = "editing"
)

// Note is a note's page in its two views. Reading: the trail, the title, Edit with its shortcut, the dates and
// the reading time, the chips of what it belongs to, then the text at the measure with On this page beside it.
// Editing: the title as a field, the save's state beside it, Done, and the editor in the text's place. Ctrl+E
// — ⌘E on a Mac — swaps the two.
type Note struct {
	// ID is the note's id, from which its parts' ids are made.
	ID string
	// View is the view shown: reading or editing.
	View string
	// Title is the note's title.
	Title string
	// Trail is the way down to the note.
	Trail *Trail
	// Meta is the line of its dates and reading time: "Created 27 October 2026 · 2 min read".
	Meta string
	// Chips are what it belongs to.
	Chips []NoteChip
	// Headings are its text's headings, for On this page.
	Headings []NoteHeading
	// Text is the reading view's text.
	Text *Markdown
	// Editor is the editing view's frame.
	Editor *Editor
	// Toggle leads to the other view: Edit from reading, Done from editing.
	Toggle string
	// Actions is the note's menu.
	Actions *Dropdown
}

// NewNote returns a note's page in the reading view.
func NewNote(id, title string) *Note {
	return &Note{ID: id, Title: title, View: NoteReading}
}

// WithTrail sets the way down to the note.
func (c *Note) WithTrail(trail *Trail) *Note {
	c.Trail = trail
	return c
}

// WithMeta sets the line of its dates and reading time.
func (c *Note) WithMeta(meta string) *Note {
	c.Meta = meta
	return c
}

// AddChip adds a thing the note belongs to.
func (c *Note) AddChip(chip NoteChip) *Note {
	c.Chips = append(c.Chips, chip)
	return c
}

// WithText sets the reading view's text and its headings.
func (c *Note) WithText(text *Markdown, headings ...NoteHeading) *Note {
	c.Text = text
	c.Headings = headings
	return c
}

// AsEditing shows the editing view, with the editor's frame.
func (c *Note) AsEditing(editor *Editor) *Note {
	c.View = NoteEditing
	c.Editor = editor
	return c
}

// WithToggle sets where Edit, or Done, leads.
func (c *Note) WithToggle(href string) *Note {
	c.Toggle = href
	return c
}

// WithActions sets the note's menu.
func (c *Note) WithActions(actions *Dropdown) *Note {
	c.Actions = actions
	return c
}

// Editing reports whether the editing view is shown.
func (c *Note) Editing() bool {
	return c.View == NoteEditing
}

// TitleID returns the id of the title, or of its field in the editing view.
func (c *Note) TitleID() string {
	return c.ID + "-title"
}
