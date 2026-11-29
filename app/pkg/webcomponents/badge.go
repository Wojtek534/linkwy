package webcomponents

// BadgeVariant is what a badge says about its object.
type BadgeVariant string

// The kinds of a badge.
const (
	BadgeNeutral BadgeVariant = "neutral" // a fact: a kind, a role
	BadgeInfo    BadgeVariant = "info"    // a state under way
	BadgeSuccess BadgeVariant = "success" // a state that is as it should be
	BadgeWarning BadgeVariant = "warning" // a state that wants a look
	BadgeDanger  BadgeVariant = "danger"  // a state that failed
)

// Badge is a word or two on an object's state or kind, set in a pill beside it. Its words say the state; the
// colour only repeats them.
type Badge struct {
	// Label is the state or the kind, in a word or two.
	Label string
	// Icon is the name of the icon before the label, where it has one.
	Icon string
	// Variant is what the badge says about its object.
	Variant BadgeVariant
}

// NewBadge returns a badge that states a fact.
func NewBadge(label string) *Badge {
	return &Badge{Label: label, Variant: BadgeNeutral}
}

// WithVariant sets what the badge says about its object.
func (c *Badge) WithVariant(variant BadgeVariant) *Badge {
	c.Variant = variant
	return c
}

// WithIcon puts an icon before the label.
func (c *Badge) WithIcon(name string) *Badge {
	c.Icon = name
	return c
}
