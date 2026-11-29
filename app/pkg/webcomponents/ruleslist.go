package webcomponents

// Rule is one rule of a catalog or a tag: the pattern a link's address is matched against, how it matches,
// whether it is active, and its day.
type Rule struct {
	ID      string
	Pattern string
	// Match says how the pattern matches: "Domain", "Path".
	Match   string
	Active  bool
	Created string
	// Edit leads to where the rule is edited; Toggle is where a pause or a resume is sent, Delete where its
	// delete is.
	Edit   string
	Toggle string
	Delete string
}

// RulesList is a catalog's or a tag's Rules: a sentence on what its rules do, the form that adds one, and the
// table of its rules, each with its state as a badge and its menu.
type RulesList struct {
	// ID is the list's id.
	ID string
	// Lead says what the rules do, naming the catalog or the tag.
	Lead string
	// Add is the form that adds a rule.
	Add *Form
	// Table holds the rules.
	Table *Table
	// csrf is the token each rule's menu sends back.
	csrf string
}

// NewRulesList returns the Rules of a catalog or a tag: the sentence, the form that adds a rule at the action,
// and a table of no rules yet, which says so.
func NewRulesList(id, caption, lead, action, csrf string) *RulesList {
	pattern := NewField(id+"-pattern", "Pattern").WithHelp("For example youtube.com, youtube.com/watch* or youtube.com/*/playlist*.")
	pattern.Name = "pattern"
	return &RulesList{
		ID: id, Lead: lead, csrf: csrf,
		Add: NewForm(action, csrf, "Add rule").Add(KindField, pattern),
		Table: NewTable(caption).AddColumn("Pattern").AddColumn("Match").AddColumn("Status").AddColumn("Created").AddActions("Actions").
			WithEmpty(NewEmptyState("No rules yet", "A rule files a link here when its address matches.").WithIcon("filter-plus")),
	}
}

// AddRule adds a rule to the table.
func (c *RulesList) AddRule(rule Rule) *RulesList {
	state := NewBadge("Active").WithVariant(BadgeSuccess).WithIcon("success")
	toggle := "Pause rule"
	if !rule.Active {
		state = NewBadge("Paused").WithVariant(BadgeWarning).WithIcon("warning")
		toggle = "Resume rule"
	}
	menu := NewMenu(c.csrf).AddLink("Edit", rule.Edit, "edit").AddAction(toggle, rule.Toggle, "toggleleft").
		AddSeparator().AddDanger("Delete rule", rule.Delete, "trash")
	c.Table.AddRow(
		MonoCell(rule.Pattern),
		MutedCell(rule.Match),
		PartCell(KindBadge, state),
		MutedCell(rule.Created),
		PartCell(KindDropdown, NewDropdown(NewButton("Actions of "+rule.Pattern).AsSquare("ellipsis-horizontal"), menu).WithAlignEnd()),
	)
	return c
}
