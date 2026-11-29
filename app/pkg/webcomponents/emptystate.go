package webcomponents

// EmptyState stands in a block that has nothing to show. Empty, it says what belongs here and offers the
// action that fills it. Failed, it says what happened in plain words, whether the user's work is safe, and
// what to do next.
type EmptyState struct {
	// Title says it in a few words: "No links yet", "The list could not be loaded".
	Title string
	// Text says what belongs here, or what to do next.
	Text string
	// Icon is the name of the icon over the title.
	Icon string
	// Failed says the block could not be shown, rather than that it is empty.
	Failed bool
	// Action fills the block, or tries again.
	Action *Part
}

// NewEmptyState returns what a block says when nothing belongs to it yet.
func NewEmptyState(title, text string) *EmptyState {
	return &EmptyState{Title: title, Text: text, Icon: "nodata"}
}

// NewFailedState returns what a block says when it could not be shown.
func NewFailedState(title, text string) *EmptyState {
	return &EmptyState{Title: title, Text: text, Icon: "danger", Failed: true}
}

// WithIcon sets the icon over the title.
func (c *EmptyState) WithIcon(name string) *EmptyState {
	c.Icon = name
	return c
}

// WithAction adds the action that fills the block, or tries again.
func (c *EmptyState) WithAction(kind string, component any) *EmptyState {
	c.Action = &Part{Kind: kind, Component: component}
	return c
}
