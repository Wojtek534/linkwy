package webcomponents

import "strconv"

// CreatorStep is one step of the first run, as the steps' bar shows it.
type CreatorStep struct {
	Label   string
	Done    bool
	Current bool
}

// CreatorTemplate is one catalog or tag the program ships, with how many rules come with it.
type CreatorTemplate struct {
	// Box is the template's box: its id, its value and its label.
	Box *Checkbox
	// Color and Icon are the template's colour and icon.
	Color string
	Icon  string
	// Rules is how many rules come with it.
	Rules int
}

// CreatorGroup is one group of templates, with its box that ticks them all.
type CreatorGroup struct {
	ID          string
	Name        string
	Description string
	Templates   []CreatorTemplate
}

// Chosen returns how many of the group's templates are ticked.
func (c CreatorGroup) Chosen() int {
	chosen := 0
	for _, template := range c.Templates {
		if template.Box.Checked {
			chosen++
		}
	}
	return chosen
}

// Rules returns how many rules come with all the group's templates.
func (c CreatorGroup) Rules() int {
	rules := 0
	for _, template := range c.Templates {
		rules += template.Rules
	}
	return rules
}

// RulesText returns the group's rules in words, as a folded group's row says them: "25 rules".
func (c CreatorGroup) RulesText() string {
	return countOf(c.Rules(), "rule")
}

// Open reports whether a folded group stands open: where some of its templates, not all, are chosen, so what
// its box would change is in view.
func (c CreatorGroup) Open() bool {
	return c.State() == "some"
}

// State returns what the group's box shows: all, some or none.
func (c CreatorGroup) State() string {
	switch chosen := c.Chosen(); {
	case chosen == 0:
		return "none"
	case chosen == len(c.Templates):
		return "all"
	default:
		return "some"
	}
}

// Creator is the first run: one step a page — Welcome, then the catalogs, then the tags — on a page of its own.
// The welcome says what Linkwy is; each later step offers the templates the program ships in their groups, a
// box for each and one for each group, how many are chosen, and Back, Skip and Next. It is a form, sent at
// each step.
type Creator struct {
	// Steps are the steps, the current one marked.
	Steps []CreatorStep
	// Title and Lead say what the step asks.
	Title string
	Lead  string
	// Action is where the step's form is sent; CSRF its forgery token.
	Action string
	CSRF   string
	// Groups are the templates in their groups; the welcome has none.
	Groups []CreatorGroup
	// Folded sets each group as one row — its box, its name, its count and its rules — its templates behind its
	// fold (direction 39 of the Screen Proposals Reference).
	Folded bool
	// Noun names what the step chooses, as the count says it: "catalog", "tag".
	Noun string
	// Back leads to the step before; Skip moves on and keeps nothing of this step; Next sends what is ticked.
	Back *Link
	Skip *Button
	Next *Button
}

// NewCreator returns a step of the first run under the steps' labels, the current one by its index.
func NewCreator(current int, labels ...string) *Creator {
	steps := make([]CreatorStep, len(labels))
	for i, label := range labels {
		steps[i] = CreatorStep{Label: strconv.Itoa(i+1) + " · " + label, Done: i < current, Current: i == current}
	}
	return &Creator{Steps: steps}
}

// WithText sets what the step asks.
func (c *Creator) WithText(title, lead string) *Creator {
	c.Title = title
	c.Lead = lead
	return c
}

// WithForm sets where the step is sent.
func (c *Creator) WithForm(action, csrf string) *Creator {
	c.Action = action
	c.CSRF = csrf
	return c
}

// AsFolded sets each group as one row with its templates behind its fold, so a whole group is one press.
func (c *Creator) AsFolded() *Creator {
	c.Folded = true
	return c
}

// AddGroup adds a group of templates; noun names what they are, for the count.
func (c *Creator) AddGroup(group CreatorGroup, noun string) *Creator {
	c.Groups = append(c.Groups, group)
	c.Noun = noun
	return c
}

// WithActions sets Back, Skip and Next; a nil leaves the action out.
func (c *Creator) WithActions(back *Link, skip, next *Button) *Creator {
	c.Back, c.Skip, c.Next = back, skip, next
	return c
}

// Total returns how many templates and rules are chosen, in words: "9 catalogs and 42 rules chosen".
func (c *Creator) Total() string {
	templates, rules := 0, 0
	for _, group := range c.Groups {
		for _, template := range group.Templates {
			if template.Box.Checked {
				templates++
				rules += template.Rules
			}
		}
	}
	return countOf(templates, c.Noun) + " and " + countOf(rules, "rule") + " chosen"
}

// Welcome reports whether the step is the welcome, which offers no templates.
func (c *Creator) Welcome() bool {
	return len(c.Groups) == 0
}

// NewCreatorTemplate returns a template's box under the name, ticked as given.
func NewCreatorTemplate(name, value, label, color, icon string, rules int, checked bool) CreatorTemplate {
	box := NewCheckbox(name, label).WithValue(value)
	box.Checked = checked
	return CreatorTemplate{Box: box, Color: color, Icon: icon, Rules: rules}
}

// countOf writes a count with its noun, the noun in the plural where the count is not one.
func countOf(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(count) + " " + noun + "s"
}
