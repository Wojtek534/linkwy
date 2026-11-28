package domain

import "slices"

// AppearanceMode is whether the interface shows light, dark or as the system does.
type AppearanceMode string

// The modes the interface can show in.
const (
	AppearanceModeSystem AppearanceMode = "system"
	AppearanceModeLight  AppearanceMode = "light"
	AppearanceModeDark   AppearanceMode = "dark"
)

// AppearanceModes lists every AppearanceMode, in display order.
var AppearanceModes = []AppearanceMode{
	AppearanceModeSystem,
	AppearanceModeLight,
	AppearanceModeDark,
}

// IsValid reports whether m is one of the AppearanceModes.
func (m AppearanceMode) IsValid() bool {
	return slices.Contains(AppearanceModes, m)
}

// Values returns every AppearanceMode as a plain string, which is how a schema's column lists them.
func (AppearanceMode) Values() []string {
	return Values(AppearanceModes)
}

// The theme and the icon pack built into the program, which a new user starts on.
const (
	DefaultTheme    = "Linkwy"
	DefaultIconPack = "linkwy"
)
