package webcomponents

// MessageVariant is what a message or a toast is about: a note, a result, a caution or a failure.
type MessageVariant string

// The kinds of a message.
const (
	MessageInfo    MessageVariant = "info"
	MessageSuccess MessageVariant = "success"
	MessageWarning MessageVariant = "warning"
	MessageDanger  MessageVariant = "danger"
)

// Message is a notice that stands in the page where it applies, until what it says is no longer so.
type Message struct {
	// Variant is what the message is about; its icon says the same without the colour.
	Variant MessageVariant
	// Title is the message in a few words.
	Title string
	// Text says more, where there is more to say.
	Text string
	// Link leads to where the matter is put right, where there is such a place.
	Link *Link
}

// NewMessage returns a note.
func NewMessage(title, text string) *Message {
	return &Message{Variant: MessageInfo, Title: title, Text: text}
}

// WithVariant sets what the message is about.
func (c *Message) WithVariant(variant MessageVariant) *Message {
	c.Variant = variant
	return c
}

// WithLink adds the way to where the matter is put right.
func (c *Message) WithLink(label, href string) *Message {
	c.Link = NewLink(label, href).AsInline()
	return c
}

// Urgent reports whether the message must interrupt a screen reader: a failure does, the rest wait their turn.
func (c *Message) Urgent() bool {
	return c.Variant == MessageDanger
}
