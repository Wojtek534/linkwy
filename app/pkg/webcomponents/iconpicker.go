package webcomponents

import "strings"

// The icons an object may not carry as its own: the program's marks, and the drawings that stand for an
// action rather than a thing.
var iconsLeftOut = map[string]bool{"logo": true, "logo-reverse": true}

// builtInPack names the pack every drawing comes from that no other pack gives.
const builtInPack = "Linkwy"

// IconOption is one icon a picker offers, with the words a screen reader and the filter read and the pack
// the drawing comes from.
type IconOption struct {
	ID      string
	Value   string
	Label   string
	Pack    string
	Checked bool
}

// IconPicker picks an object's icon from the pack in use: a filter over a grid of the pack's icons, None first,
// the chosen one ringed, every one drawn in the object's colour, and a preview of the object as the sidebar
// shows it. It is a set of radio buttons, sent with its form; the page's script shows the filter, narrows the
// grid, and makes the icons and the preview follow the colour picker of the same form.
type IconPicker struct {
	// ID is the picker's id, from which each option's is made.
	ID string
	// Name is the name the icon is sent under; None sends an empty value.
	Name string
	// Label names the picker: "Icon".
	Label string
	// Color is the object's colour, which the icons are drawn in.
	Color string
	// Preview is the object's name, shown as the sidebar shows it; empty leaves the preview out.
	Preview string
	// Fallback is the icon the object shows with none of its own: a catalog's, a tag's.
	Fallback string
	// Pack names the pack the icons come from, under the grid.
	Pack string
	// None is the option that leaves the object with its kind's icon.
	None IconOption
	// Options are the pack's icons, in the alphabet's order.
	Options []IconOption
	// Emoji is the emoji the object carries in a drawing's place; with one, no drawing is chosen.
	Emoji string
	// Folded shows the chosen icon alone, with the picker behind Change icon.
	Folded bool
}

// NewIconPicker returns a picker over the pack's icons with the current one chosen; an icon the pack does not
// have, or none, chooses None.
func NewIconPicker(id, name, label string, icons []string, current string) *IconPicker {
	picker := &IconPicker{ID: id, Name: name, Label: label, Pack: builtInPack, None: IconOption{ID: id + "-none", Label: "None"}}
	for _, icon := range icons {
		if iconsLeftOut[icon] {
			continue
		}
		picker.Options = append(picker.Options, IconOption{ID: id + "-icon-" + icon, Value: icon, Label: iconWords(icon), Pack: builtInPack, Checked: icon == current})
	}
	picker.None.Checked = picker.Chosen() == ""
	if picker.None.Checked && !isDrawingName(current) {
		picker.Emoji = current
	}
	return picker
}

// WithPacks names the pack of each drawing that is not Linkwy's own, by the drawing's name.
func (c *IconPicker) WithPacks(sources map[string]string) *IconPicker {
	packs := map[string]bool{builtInPack: true}
	for i, option := range c.Options {
		if pack, ok := sources[option.Value]; ok {
			c.Options[i].Pack = pack
		}
		packs[c.Options[i].Pack] = true
	}
	if len(packs) > 1 {
		c.Pack = ""
	}
	return c
}

// AsFolded shows the chosen icon alone, by its name and pack, with the picker behind Change icon.
func (c *IconPicker) AsFolded() *IconPicker {
	c.Folded = true
	return c
}

// EmojiName returns the name the emoji is sent under.
func (c *IconPicker) EmojiName() string {
	return c.Name + "_emoji"
}

// EmojiID returns the id of the emoji's field.
func (c *IconPicker) EmojiID() string {
	return c.ID + "-emoji"
}

// Packs returns how many packs the icons come from.
func (c *IconPicker) Packs() int {
	packs := map[string]bool{}
	for _, option := range c.Options {
		packs[option.Pack] = true
	}
	return len(packs)
}

// NowName returns the words for the icon the object carries: the drawing's, "Emoji", or "None".
func (c *IconPicker) NowName() string {
	for _, option := range c.Options {
		if option.Checked {
			return option.Label
		}
	}
	if c.Emoji != "" {
		return "Emoji"
	}
	return c.None.Label
}

// NowFrom returns where the icon the object carries comes from, as the fold says it.
func (c *IconPicker) NowFrom() string {
	for _, option := range c.Options {
		if option.Checked {
			return "From the " + option.Pack + " pack"
		}
	}
	if c.Emoji != "" {
		return "In a drawing's place"
	}
	if c.Fallback != "" {
		return "The " + c.Fallback + " icon"
	}
	return "No icon"
}

// isDrawingName reports whether an icon is a drawing's name and no emoji: ASCII throughout.
func isDrawingName(icon string) bool {
	for i := range len(icon) {
		if icon[i] >= 0x80 {
			return false
		}
	}
	return true
}

// WithColor draws the icons in the object's colour.
func (c *IconPicker) WithColor(color string) *IconPicker {
	c.Color = color
	return c
}

// WithPreview shows the object, by its name, as the sidebar shows it, with the fallback icon where it has none.
func (c *IconPicker) WithPreview(name, fallback string) *IconPicker {
	c.Preview = name
	c.Fallback = fallback
	return c
}

// WithPack names the pack the icons come from.
func (c *IconPicker) WithPack(pack string) *IconPicker {
	c.Pack = pack
	return c
}

// Chosen returns the icon chosen, or empty for None.
func (c *IconPicker) Chosen() string {
	for _, option := range c.Options {
		if option.Checked {
			return option.Value
		}
	}
	return ""
}

// PreviewIcon returns the icon the preview shows: the chosen one, the emoji, or the fallback.
func (c *IconPicker) PreviewIcon() string {
	if chosen := c.Chosen(); chosen != "" {
		return chosen
	}
	if c.Emoji != "" {
		return c.Emoji
	}
	return c.Fallback
}

// FilterID returns the id of the filter.
func (c *IconPicker) FilterID() string {
	return c.ID + "-find"
}

// GridID returns the id of the grid of icons.
func (c *IconPicker) GridID() string {
	return c.ID + "-icons"
}

// iconWords returns an icon's name as words: "book-open" is "Book open".
func iconWords(name string) string {
	words := strings.ReplaceAll(name, "-", " ")
	if words == "" {
		return words
	}
	return strings.ToUpper(words[:1]) + words[1:]
}
