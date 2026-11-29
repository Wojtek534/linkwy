package webcomponents

const confirmCancel = "Cancel" // the words of the way out that sends nothing

// Confirm asks once before an action that cannot be taken back. Its title names the object and how many, and
// its buttons say the action — never Yes and No. An action that can be undone runs at once and offers Undo in
// a toast, and has no confirm.
type Confirm struct {
	// ID is the dialog's id, which the button that opens it names.
	ID string
	// Title asks the question, naming the object: "Delete the catalog Reading?".
	Title string
	// Text says what follows from the action: what goes with the object, and what stays.
	Text string
	// Action is the address the confirmed action is sent to, by POST.
	Action string
	// CSRF is the request's forgery token, which the action sends back.
	CSRF string
	// Submit is the button that confirms, labelled with the action.
	Submit *Button
	// Cancel is the button that closes the dialog and sends nothing.
	Cancel *Button
}

// NewConfirm returns the question before an action that deletes: its confirming button is the danger one, and
// the focus opens on the way out, so that a key pressed too soon deletes nothing.
func NewConfirm(id, title, text, action, csrf, submit string) *Confirm {
	return &Confirm{
		ID: id, Title: title, Text: text, Action: action, CSRF: csrf,
		Submit: NewButton(submit).WithVariant(ButtonDanger).AsSubmit("", ""),
		Cancel: NewButton(confirmCancel).AsSubmit("", "").WithAutofocus(),
	}
}

// TitleID returns the id of the title, which names the dialog to a screen reader.
func (c *Confirm) TitleID() string {
	return c.ID + "-title"
}

// TextID returns the id of the text, which describes the dialog to a screen reader.
func (c *Confirm) TextID() string {
	return c.ID + "-text"
}
