package webcomponents

// PickerOption is one thing to pick: a catalog, a tag or a workpod, in its colour, at its depth in a tree.
type PickerOption struct {
	// Box is the option's box: its id, its value and its label.
	Box *Checkbox
	// Color is the thing's colour, one of the categorical palette's names.
	Color string
	// Depth is how deep the thing stands in its tree; a tag or a workpod stands at 0.
	Depth int
}

// Picker is the one Add to… picker: a short list of catalogs, tags or workpods to tick, a filter over it, and
// the action that saves what is ticked. It is a form, so it works with no script; the page's script shows the
// filter and hides what does not match.
type Picker struct {
	// Batch adds one or more items at once. Membership editors also allow clearing every box.
	Batch bool
	Close *Button
	// ID is the picker's id, from which each option's is made.
	ID string
	// Title says what the picker does: "Add to catalog".
	Title string
	// Action is where the ticked values are sent, by POST, each under Name.
	Action string
	Name   string
	// CSRF is the request's forgery token, which the picker sends back.
	CSRF string
	// Filter is the filter's label: "Find a catalog".
	Filter string
	// NoMatch is what the list says when the filter matches nothing.
	NoMatch string
	// Options are the things to pick, in their order.
	Options []PickerOption
	// Submit saves what is ticked.
	Submit *Button
}

// NewPicker returns an empty picker that sends each ticked value under the name to the action.
func NewPicker(id, title, action, name, csrf string) *Picker {
	return &Picker{
		ID: id, Title: title, Action: action, Name: name, CSRF: csrf,
		Filter: "Filter", NoMatch: "Nothing matches.",
		Submit: NewButton("Save").WithVariant(ButtonAccent).AsSubmit("", ""),
	}
}

// WithFilter sets the filter's label and what the list says when it matches nothing.
func (c *Picker) WithFilter(label, noMatch string) *Picker {
	c.Filter = label
	c.NoMatch = noMatch
	return c
}

// Add adds a thing to pick, ticked where the item belongs to it already.
func (c *Picker) Add(value, label, color string, depth int, checked bool) *Picker {
	box := NewCheckbox(c.Name, label).WithValue(value)
	box.ID = c.ID + "-" + value
	box.Checked = checked
	c.Options = append(c.Options, PickerOption{Box: box, Color: color, Depth: min(max(depth, 0), maxDepth)})
	return c
}

// FilterID returns the id of the filter.
func (c *Picker) FilterID() string {
	return c.ID + "-filter"
}

// maxDepth is the deepest level a picker indents; a catalog deeper than that stands at it.
const maxDepth = 4
