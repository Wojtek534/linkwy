package webcomponents

const dialogCancel = "Cancel" // the words of the way out that sends nothing

// Dialog is a window over the page for one short task the user finishes before going on: a form of a field or
// two, with its action and the way out. What the user only reads has its place in the page, never in a dialog;
// the question before an action that cannot be taken back is the Confirm. A page opens a dialog with a button
// that names its id.
type Dialog struct {
	// ID is the dialog's id, which the button that opens it names.
	ID string
	// Title names the task: "Rename the catalog Reading".
	Title string
	// Text says what the task changes, where the title leaves that open.
	Text string
	// Form is the task: its fields, its one action, and the button that closes the dialog.
	Form *Form
	// Tabs switch between two independent tasks without losing either draft.
	Tabs   *Tabs
	Picker *Picker
	// SidePanel docks the whole task, keeping all tabs at the same position.
	SidePanel bool
	// Additional holds a separate view such as catalog placement.
	Additional []Part
}

// NewDialog returns a dialog for the task the form asks. The form's way out becomes the button that closes
// the dialog and sends nothing.
func NewDialog(id, title string, form *Form) *Dialog {
	form.Cancel = nil
	form.Close = NewButton(dialogCancel).ClosesDialog()
	return &Dialog{ID: id, Title: title, Form: form}
}

// NewTaskPane uses the same resizable column as item details. A picker can stand alone or beside a form in tabs.
func NewTaskPane(title string, form *Form, picker *Picker) *Dialog {
	task := &Dialog{ID: "work-task", Title: title, SidePanel: true, Form: form, Picker: picker}
	if form != nil {
		form.Cancel = nil
		form.Close = NewButton(dialogCancel).ClosesDialog()
	}
	if picker != nil {
		picker.Close = NewButton(dialogCancel).ClosesDialog()
	}
	return task
}

// WithText adds what the task changes.
func (c *Dialog) WithText(text string) *Dialog {
	c.Text = text
	return c
}

// TitleID returns the id of the title, which names the dialog to a screen reader.
func (c *Dialog) TitleID() string {
	return c.ID + "-title"
}

// TextID returns the id of the text, which describes the dialog to a screen reader.
func (c *Dialog) TextID() string {
	return c.ID + "-text"
}
