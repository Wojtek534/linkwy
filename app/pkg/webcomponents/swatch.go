package webcomponents

// Swatch shows a theme by three of its colours: Aa in its text's colour on its surface, and a dot in its
// accent. The colours come from the stylesheet of swatches the page links, by the theme's name; a theme it
// has no colour for is shown in the page's own.
type Swatch struct {
	// Theme is the theme's name, as its folder carries it.
	Theme string
}

// NewSwatch returns the swatch of the theme of that name.
func NewSwatch(theme string) *Swatch {
	return &Swatch{Theme: theme}
}
