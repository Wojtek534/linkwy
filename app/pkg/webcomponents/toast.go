package webcomponents

// ToastEvent is the name of the event a response sends to show a toast; the page's script listens for it.
const ToastEvent = "toast"

// ToastVariant is what a toast is about. It has no kind for a failure: what went wrong is said in its place,
// by a message or beside its field, and never only in words that leave by themselves.
type ToastVariant string

// The kinds of a toast.
const (
	ToastSuccess ToastVariant = "success" // a result
	ToastInfo    ToastVariant = "info"    // an action that ran, with the way to undo it
)

// Toast is a short word on what just happened and has no place on the page, shown over it for a few seconds: a
// result, or an action that ran with the way to undo it. It is printed with a page, or sent with an answer as
// the toast event.
type Toast struct {
	// Variant is what the toast is about.
	Variant ToastVariant `json:"variant"`
	// Text is what happened, in one sentence.
	Text string `json:"text"`
	// ActionLabel and ActionURL are the toast's one action, sent by POST: Undo, where what happened can be
	// taken back.
	ActionLabel string `json:"actionLabel,omitempty"`
	ActionURL   string `json:"actionUrl,omitempty"`
}

// NewToast returns a toast that reports a result.
func NewToast(text string) *Toast {
	return &Toast{Variant: ToastSuccess, Text: text}
}

// WithVariant sets what the toast is about.
func (c *Toast) WithVariant(variant ToastVariant) *Toast {
	c.Variant = variant
	return c
}

// WithAction adds the toast's one action.
func (c *Toast) WithAction(label, url string) *Toast {
	c.ActionLabel = label
	c.ActionURL = url
	return c
}
