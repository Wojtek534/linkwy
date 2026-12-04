package webcomponents

// The modes the interface can be shown in.
const (
	ModeSystem = "system"
	ModeLight  = "light"
	ModeDark   = "dark"
)

// ModeOption is one mode the control offers.
type ModeOption struct {
	ID      string
	Value   string
	Label   string
	Icon    string
	Checked bool
	// Note says what the mode is, under its name, where the control shows its thumbnails.
	Note string
}

// ModeControl sets the mode the interface is shown in: System, which follows the device, Light or Dark. The
// page's script applies the choice at once, keeps it in the browser and, where the control names an address,
// sends it there for the account.
type ModeControl struct {
	// ID is the control's id, from which each option's is made.
	ID string
	// Compact shows the three icons alone, as in the sidebar's foot; their names stay for a screen reader and
	// a tooltip.
	Compact bool
	// Thumbnails shows each mode as a small drawing of the app in it, with its name and a note, as the
	// Appearance page does; the control is then a form of its own, which saves with no script too.
	Thumbnails bool
	// Options are the three modes, in their order.
	Options []ModeOption
	// Save is the address the page's script sends a choice to, so the account keeps it; empty keeps the
	// choice in the browser alone.
	Save string
	// CSRF is the request's forgery token, which the script sends back with a choice.
	CSRF string
}

// NewModeControl returns the control with the current mode chosen; a mode it does not have chooses System.
func NewModeControl(id, current string) *ModeControl {
	if current != ModeLight && current != ModeDark {
		current = ModeSystem
	}
	options := []ModeOption{
		{Value: ModeSystem, Label: "System", Icon: "development", Note: "Follows this computer"},
		{Value: ModeLight, Label: "Light", Icon: "lighttheme", Note: "Linkwy Light"},
		{Value: ModeDark, Label: "Dark", Icon: "darktheme", Note: "Linkwy Dark"},
	}
	for i := range options {
		options[i].ID = id + "-" + options[i].Value
		options[i].Checked = options[i].Value == current
	}
	return &ModeControl{ID: id, Options: options}
}

// WithSave names where a choice is kept for the account, and the token sent with it.
func (c *ModeControl) WithSave(action, csrf string) *ModeControl {
	c.Save = action
	c.CSRF = csrf
	return c
}

// AsThumbnails shows each mode as a drawing of the app in it. It needs WithSave: the control is a form.
func (c *ModeControl) AsThumbnails() *ModeControl {
	c.Thumbnails = true
	c.Compact = false
	return c
}

// AsCompact shows the icons alone.
func (c *ModeControl) AsCompact() *ModeControl {
	c.Compact = true
	return c
}
