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
}

// ModeControl sets the mode the interface is shown in: System, which follows the device, Light or Dark. The
// page's script applies the choice at once and keeps it in the browser.
type ModeControl struct {
	// ID is the control's id, from which each option's is made.
	ID string
	// Compact shows the three icons alone, as in the sidebar's foot; their names stay for a screen reader and
	// a tooltip.
	Compact bool
	// Options are the three modes, in their order.
	Options []ModeOption
}

// NewModeControl returns the control with the current mode chosen; a mode it does not have chooses System.
func NewModeControl(id, current string) *ModeControl {
	if current != ModeLight && current != ModeDark {
		current = ModeSystem
	}
	options := []ModeOption{
		{Value: ModeSystem, Label: "System", Icon: "development"},
		{Value: ModeLight, Label: "Light", Icon: "lighttheme"},
		{Value: ModeDark, Label: "Dark", Icon: "darktheme"},
	}
	for i := range options {
		options[i].ID = id + "-" + options[i].Value
		options[i].Checked = options[i].Value == current
	}
	return &ModeControl{ID: id, Options: options}
}

// AsCompact shows the icons alone.
func (c *ModeControl) AsCompact() *ModeControl {
	c.Compact = true
	return c
}
