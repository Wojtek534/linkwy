package webcomponents

import "html/template"

// Markdown is a note's text as a post reads it: the HTML the note's renderer made from its Markdown — goldmark,
// with raw HTML off, then an allow-list sanitiser, as the backlog's §3.12 sets it — set at the measure. The
// component prints that HTML as given, so it is given nothing but the renderer's output.
type Markdown struct {
	// HTML is the rendered, sanitised text.
	HTML template.HTML
}

// NewMarkdown returns the view of rendered, sanitised HTML.
func NewMarkdown(html template.HTML) *Markdown {
	return &Markdown{HTML: html}
}
