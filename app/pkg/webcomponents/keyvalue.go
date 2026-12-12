package webcomponents

// KeyValueRow is one fact or one setting: its name, a note on it, and its value or the control that sets it.
type KeyValueRow struct {
	// Key names the fact.
	Key string
	// Note says more about it, in a sentence under the name.
	Note string
	// Value is the fact, as words.
	Value string
	// Mono sets the value in the monospace face: an address, a key, a version.
	Mono bool
	// Control stands in the value's place, or after it: a button that runs the row's task, a switch, a badge.
	Control *Part
}

// KeyValue is a list of facts or settings, each on a row: its name at the start, its value at the end.
type KeyValue struct {
	// Rows are the facts, in their order.
	Rows []KeyValueRow
	// Measure keeps the list as wide as a text is read, so a value stands near its name on a wide page.
	Measure bool
	// AlignStart keeps long text aligned under the first value.
	AlignStart bool
}

// NewKeyValue returns an empty list.
func NewKeyValue() *KeyValue {
	return &KeyValue{}
}

// Add adds a fact and its value.
func (c *KeyValue) Add(key, value string) *KeyValue {
	c.Rows = append(c.Rows, KeyValueRow{Key: key, Value: value})
	return c
}

// AddMono adds a fact whose value is an address, a key or a version.
func (c *KeyValue) AddMono(key, value string) *KeyValue {
	c.Rows = append(c.Rows, KeyValueRow{Key: key, Value: value, Mono: true})
	return c
}

// AddControl adds a setting or a task: its name, a note on it, and the component that sets or runs it.
func (c *KeyValue) AddControl(key, note, kind string, component any) *KeyValue {
	c.Rows = append(c.Rows, KeyValueRow{Key: key, Note: note, Control: &Part{Kind: kind, Component: component}})
	return c
}

// WithNote adds a sentence under the name of the row added last.
func (c *KeyValue) WithNote(note string) *KeyValue {
	if last := len(c.Rows) - 1; last >= 0 {
		c.Rows[last].Note = note
	}
	return c
}

// AtMeasure keeps the list as wide as a text is read: for facts that stand alone in a page, where the page's
// whole width would set each value far from its name.
func (c *KeyValue) AtMeasure() *KeyValue {
	c.Measure = true
	return c
}
