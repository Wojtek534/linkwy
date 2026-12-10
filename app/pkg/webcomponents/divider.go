package webcomponents

// Divider is a focusable boundary that sizes the region named by Controls.
// Across changes a width; down changes a height.
type Divider struct {
	ID        string
	Label     string
	Direction string
	Controls  string
	Property  string
	Key       string
	Min       int
	Max       int
	Start     int
	Reverse   bool
}

// NewDivider returns a separator, with a default size inside its limits.
func NewDivider(id, label, direction, controls, property, key string, low, high, start int) *Divider {
	return &Divider{ID: id, Label: label, Direction: direction, Controls: controls, Property: property, Key: key, Min: low, Max: high, Start: start}
}

// Orientation is the separator's ARIA direction, perpendicular to its movement.
func (c *Divider) Orientation() string {
	if c.Direction == "down" {
		return "horizontal"
	}
	return "vertical"
}
