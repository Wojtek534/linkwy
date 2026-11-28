package domain

import "slices"

// Color is one of the thirteen colours a catalog, a tag, a workspace or a workpod can carry.
type Color string

// The colours an object can carry.
const (
	ColorGray      Color = "gray"
	ColorLightGray Color = "lightgray"
	ColorDarkGray  Color = "darkgray"
	ColorBlack     Color = "black"
	ColorRed       Color = "red"
	ColorGreen     Color = "green"
	ColorTeal      Color = "teal"
	ColorBlue      Color = "blue"
	ColorYellow    Color = "yellow"
	ColorOrange    Color = "orange"
	ColorPurple    Color = "purple"
	ColorPink      Color = "pink"
	ColorBrown     Color = "brown"
)

// Colors lists every Color, in display order.
var Colors = []Color{
	ColorGray,
	ColorLightGray,
	ColorDarkGray,
	ColorBlack,
	ColorRed,
	ColorGreen,
	ColorTeal,
	ColorBlue,
	ColorYellow,
	ColorOrange,
	ColorPurple,
	ColorPink,
	ColorBrown,
}

// IsValid reports whether c is one of the Colors.
func (c Color) IsValid() bool {
	return slices.Contains(Colors, c)
}

// Values returns every Color as a plain string, which is how a schema's column lists them.
func (Color) Values() []string {
	return Values(Colors)
}
