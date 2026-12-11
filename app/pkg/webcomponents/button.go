package webcomponents

// ButtonVariant is the kind of a button: the neutral one of every action, the accent of a screen's one main
// action, the danger of an action that deletes, or the ghost of a quiet action in a bar.
type ButtonVariant string

// The kinds of a button.
const (
	ButtonNeutral ButtonVariant = "neutral"
	ButtonAccent  ButtonVariant = "accent"
	ButtonDanger  ButtonVariant = "danger"
	ButtonGhost   ButtonVariant = "ghost"
)

// ButtonSize is a button's height other than the control's own: the small one of a pager or a toast, the large
// one of a page's main action (Monastic, Table 4.1).
type ButtonSize string

// The sizes of a button beside the default.
const (
	ButtonSmall ButtonSize = "small"
	ButtonLarge ButtonSize = "large"
)

// The types of a button element: one that acts on its own, and one that sends its form.
const (
	buttonTypeButton = "button"
	buttonTypeSubmit = "submit"
)

// Button is an action. Its label says what it does, as a verb and its object.
type Button struct {
	// IconMark is a component direction mark beside the leading icon.
	IconMark string
	// Label is the button's words; a square button keeps them as its accessible name and its tooltip.
	Label string
	// Icon is the name of the icon before the label, or the only thing a square button shows.
	Icon string
	// IconAfter is the name of the icon after the label: the arrow of a button that opens a menu, the next of
	// one that moves on. A button may have both, as the sidebar's Add has its plus and its arrow.
	IconAfter string
	// Variant is the button's kind.
	Variant ButtonVariant
	// Type is the element's type: button, or submit.
	Type string
	// Square makes a button of an icon alone, for the few icons everyone knows: search, close, menu.
	Square bool
	// Size is the button's height, where it is not the control's: small or large.
	Size ButtonSize
	// Toggle makes the button one that stays on or off, and Pressed says it is on.
	Toggle  bool
	Pressed bool
	// Name and Value are what the button sends with its form.
	Name  string
	Value string
	// Busy says the button's action is under way: it shows a spinner and takes no second press.
	Busy bool
	// Disabled says the action cannot apply; the page says why beside the button.
	Disabled bool
	// Opens is the id of the dialog the button opens, where it opens one.
	Opens string
	// Closes makes the button close the dialog it stands in, sending nothing.
	Closes bool
	// Autofocus puts the focus on the button when its dialog opens: on the way out of a confirm.
	Autofocus bool
	// Hook names the page's script that carries the button's action, as data-hook; the button stays hidden
	// until that script shows it, so a page with no script offers no button that does nothing.
	Hook string
	// HookMessage is what the script says, as a toast, where the action cannot be done in full: the server's
	// words, so the script writes none of its own.
	HookMessage string
}

// NewButton returns a neutral button that acts on its own.
func NewButton(label string) *Button {
	return &Button{Label: label, Variant: ButtonNeutral, Type: buttonTypeButton}
}

// WithVariant sets the button's kind.
func (c *Button) WithVariant(variant ButtonVariant) *Button {
	c.Variant = variant
	return c
}

// WithIcon puts an icon before the label.
func (c *Button) WithIcon(name string) *Button {
	c.Icon = name
	return c
}

// WithIconAfter puts an icon after the label, beside any icon before it.
func (c *Button) WithIconAfter(name string) *Button {
	c.IconAfter = name
	return c
}

// AsSubmit makes the button send its form, with a name and a value where the form has several.
func (c *Button) AsSubmit(name, value string) *Button {
	c.Type = buttonTypeSubmit
	c.Name = name
	c.Value = value
	return c
}

// AsSquare makes a button of the icon alone; its label stays as its name for a screen reader and its tooltip.
func (c *Button) AsSquare(icon string) *Button {
	c.Icon = icon
	c.Square = true
	return c
}

// WithSize sets the button's height: small in a pager or a toast, large for a page's main action.
func (c *Button) WithSize(size ButtonSize) *Button {
	c.Size = size
	return c
}

// AsToggle makes the button one that stays on or off, on where pressed is true.
func (c *Button) AsToggle(pressed bool) *Button {
	c.Toggle = true
	c.Pressed = pressed
	return c
}

// WithBusy marks the action as under way.
func (c *Button) WithBusy() *Button {
	c.Busy = true
	return c
}

// WithDisabled marks the action as one that cannot apply.
func (c *Button) WithDisabled() *Button {
	c.Disabled = true
	return c
}

// OpensDialog makes the button open the dialog of that id.
func (c *Button) OpensDialog(id string) *Button {
	c.Opens = id
	return c
}

// ClosesDialog makes the button close the dialog it stands in.
func (c *Button) ClosesDialog() *Button {
	c.Closes = true
	return c
}

// WithAutofocus puts the focus on the button when its dialog opens.
func (c *Button) WithAutofocus() *Button {
	c.Autofocus = true
	return c
}

// WithHook hands the button's action to the page's script of that name, with the words it shows where the action
// cannot be done in full. The button is hidden until the script shows it.
func (c *Button) WithHook(hook, message string) *Button {
	c.Hook = hook
	c.HookMessage = message
	return c
}
