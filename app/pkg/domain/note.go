package domain

import "errors"

// ErrNoteStale refuses a save whose starting version has already moved.
var ErrNoteStale = errors.New("the note was saved in another tab")

// NoteParams is the title and Markdown source of a note.
type NoteParams struct {
	Filing  Filing
	Title   string `validate:"max=250"`
	Content string `validate:"max=50000"`
}

// Filing names optional destinations for a newly created document.
type Filing struct {
	Catalog string
	Tag     string
}
