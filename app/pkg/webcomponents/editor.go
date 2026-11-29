package webcomponents

// Editor is the frame a note's Markdown is edited in: a text area that works with no script, which the note's
// editor — CodeMirror, as package 6 brings it — takes over, styling the source as it is typed. It carries the
// version the text was read at, so a save from a stale tab can be refused.
type Editor struct {
	// ID is the editor's id.
	ID string
	// Name is the name the source is sent under.
	Name string
	// Label names the editor to a screen reader: "The note's Markdown".
	Label string
	// Source is the Markdown.
	Source string
	// Version is the version of the note the source was read at.
	Version string
}

// NewEditor returns the frame of the source, read at the version.
func NewEditor(id, name, label, source, version string) *Editor {
	return &Editor{ID: id, Name: name, Label: label, Source: source, Version: version}
}
