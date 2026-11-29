package webcomponents

// The colours of catalogs, tags, workspaces and workpods, in the order a picker shows them: the names of the
// categorical palette, which styles/tokens/objects.css maps to each mode.
var objectColors = []struct{ Value, Label string }{
	{"gray", "Gray"}, {"lightgray", "Light gray"}, {"darkgray", "Dark gray"}, {"black", "Black"},
	{"red", "Red"}, {"green", "Green"}, {"teal", "Teal"}, {"blue", "Blue"}, {"yellow", "Yellow"},
	{"orange", "Orange"}, {"purple", "Purple"}, {"pink", "Pink"}, {"brown", "Brown"},
}

// ColorOption is one colour a picker offers.
type ColorOption struct {
	ID      string
	Value   string
	Label   string
	Checked bool
}

// ColorPicker picks an object's colour from the thirteen of the palette: a swatch each, named for a screen
// reader, the chosen one ringed and ticked so that its colour is not its only sign. It is a set of radio
// buttons, sent with its form.
type ColorPicker struct {
	// ID is the picker's id, from which each swatch's is made.
	ID string
	// Name is the name the colour is sent under.
	Name string
	// Label names the picker: "Colour".
	Label string
	// Options are the colours, in their order.
	Options []ColorOption
}

// NewColorPicker returns a picker with the current colour chosen; a colour the palette does not have chooses
// gray.
func NewColorPicker(id, name, label, current string) *ColorPicker {
	known := false
	for _, color := range objectColors {
		known = known || color.Value == current
	}
	if !known {
		current = "gray"
	}
	options := make([]ColorOption, len(objectColors))
	for i, color := range objectColors {
		options[i] = ColorOption{ID: id + "-" + color.Value, Value: color.Value, Label: color.Label, Checked: color.Value == current}
	}
	return &ColorPicker{ID: id, Name: name, Label: label, Options: options}
}
