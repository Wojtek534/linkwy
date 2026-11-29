package webcomponents

// PaletteResult is one thing the search found: its name, where it leads, its icon in its colour, and a word
// on what it is.
type PaletteResult struct {
	ID    string
	Label string
	Href  string
	Icon  string
	Color string
	Meta  string
}

// PaletteGroup is the results of one kind: Links, Notes, Catalogs.
type PaletteGroup struct {
	ID    string
	Title string
	Items []PaletteResult
}

// PaletteResults is what the search answers for what was typed: its groups, or the sentence that says it
// found nothing.
type PaletteResults struct {
	Groups []PaletteGroup
	// Empty is what the palette says with no result.
	Empty string
}

// Palette is the search palette: a window over the page, opened with ⌘K or Ctrl+K from anywhere in the app or
// from the sidebar's search, whose field asks the source as the user types and whose results the arrow keys
// walk.
type Palette struct {
	// ID is the palette's id, which the sidebar's search names.
	ID string
	// Label says what the search looks through, over its field.
	Label string
	// Source is the address the typed words are sent to, as q.
	Source string
	// Hint is what the results say before anything is typed.
	Hint string
}

// NewPalette returns the palette that asks the source.
func NewPalette(id, source string) *Palette {
	return &Palette{ID: id, Source: source, Label: "Search links, notes and catalogs", Hint: "Type a word of a name, a description or an address."}
}

// FieldID returns the id of the palette's field.
func (c *Palette) FieldID() string {
	return c.ID + "-field"
}

// ResultsID returns the id of the region its results stand in.
func (c *Palette) ResultsID() string {
	return c.ID + "-results"
}
