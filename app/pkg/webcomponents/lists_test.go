package webcomponents

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRow_DrawsItsKindWhenItHasNoIcon(t *testing.T) {
	link := NewRow("1", ItemLink, "Go 1.27 release notes", "/link/1").WithPane("/link/1/pane").
		WithDescription("What changed.").WithSite("go.dev", "23 November 2026").AsPinned().AsCurrent()
	assert.Equal(t, "link", link.Drawing())
	assert.Equal(t, [3]string{"/link/1/pane", "go.dev", "23 November 2026"}, [3]string{link.PaneURL, link.Site, link.Date})
	assert.True(t, link.Pinned)
	assert.True(t, link.Current)

	note := NewRow("3", ItemNote, "Questions", "/note/3").WithDate("27 October 2026")
	assert.Equal(t, "note", note.Drawing())
	assert.Empty(t, note.Site)
	assert.Equal(t, "link", NewRow("4", ItemLink, "With its icon", "/link/4").WithIcon("/icon/4").Drawing(), "a site's icon changes the kind's drawing")
}

func TestLibrary_KeepsAModeItHas(t *testing.T) {
	library := NewLibrary("all", "All items")
	assert.Equal(t, ModeHeadlines, library.Mode, "a new list starts in another mode than Headlines")
	assert.Empty(t, library.Source, "a list keeps a mode in the browser only where it names its source")
	assert.Equal(t, "catalog-7", library.WithSource("catalog-7").Source)

	assert.Equal(t, ModeCards, library.WithMode(ModeCards).Mode)
	assert.Equal(t, ModeCards, library.WithMode("table").Mode, "a mode the list does not have replaced the one it had")
	assert.Equal(t, ModeList, library.WithMode(ModeList).Mode)

	row := NewRow("1", ItemLink, "One", "/link/1")
	library.Add(row).WithPane("#pane").WithPagination(NewPagination(1, 50, 120))
	assert.Equal(t, []*Row{row}, library.Rows)
	assert.Equal(t, "#pane", library.PaneTarget)
}

func TestLibraryBar_OffersTheThreeModesAndChecksTheLists(t *testing.T) {
	bar := NewLibraryBar("bar", "list")
	assert.Equal(t, []LibraryMode{
		{ID: "bar-headlines", Value: ModeHeadlines, Label: "Headlines", Icon: "menu", Checked: true},
		{ID: "bar-list", Value: ModeList, Label: "List", Icon: "view-list"},
		{ID: "bar-cards", Value: ModeCards, Label: "Cards", Icon: "grid"},
	}, bar.Modes())
	assert.Empty(t, bar.Pane, "a bar has Details only where it is given a pane")

	bar.WithMode(ModeCards).WithMode("table").WithPane("pane")
	assert.Equal(t, "pane", bar.Pane)
	modes := bar.Modes()
	assert.False(t, modes[0].Checked)
	assert.True(t, modes[2].Checked, "a mode the list does not have replaced the one it had")
}

func TestPane_PinsOrUnpinsAndSetsTheDeleteApart(t *testing.T) {
	pane := NewPane("pane", "Link", "Go 1.27 release notes", "/link/1", "token").WithSite("go.dev", "https://go.dev/").
		AddRelation("Catalogs", []PaneChip{{Label: "Go", Href: "/catalog/2", Color: "teal"}}, nil).
		AddRelation("Workpods", nil, nil).AddFact("Created", "23 November 2026").
		WithPin("/link/1/pin", false).WithEdit("/link/1/edit").WithDelete("Delete link", "/link/1/delete")

	assert.Equal(t, "link", pane.Drawing)
	assert.Equal(t, "Open page", pane.Page.Label)
	assert.Equal(t, "pane-title", pane.TitleID())
	assert.Len(t, pane.Relations, 2)
	assert.Equal(t, []PaneFact{{Key: "Created", Value: "23 November 2026"}}, pane.Facts)
	assert.True(t, pane.Page.Button && pane.Edit.Button)
	assert.Equal(t, "external", pane.Page.Icon)
	assert.Equal(t, "Pin", pane.Overflow().Menu.Items[0].Label)
	menu := pane.WithPin("/link/1/unpin", true).Overflow().Menu
	require.Len(t, menu.Items, 3)
	assert.Equal(t, "Unpin", menu.Items[0].Label)
	assert.Equal(t, "/link/1/unpin", menu.Items[0].Action)
	assert.True(t, menu.Items[1].Separator)
	assert.True(t, menu.Items[2].Danger)
	assert.Equal(t, "/link/1/delete", menu.Items[2].Action)
	assert.Equal(t, "note", NewPane("pane", "Note", "Questions", "/note/3", "token").Drawing)
}

func TestPicker_GivesEachOptionItsOwnID(t *testing.T) {
	picker := NewPicker("pane-catalogs", "Add to catalog", "/link/1/catalogs", "catalog", "token").
		WithFilter("Find a catalog", "No catalog matches.").
		Add("movies", "Movies", "red", 0, true).Add("documentaries", "Documentaries", "red", 1, false).
		Add("deep", "Deep", "", 9, false).Add("shallow", "Shallow", "", -2, false)

	require.Len(t, picker.Options, 4)
	assert.Equal(t, "pane-catalogs-movies", picker.Options[0].Box.ID)
	assert.Equal(t, "catalog", picker.Options[0].Box.Name, "an option is sent under another name than the picker's")
	assert.Equal(t, "movies", picker.Options[0].Box.Value)
	assert.True(t, picker.Options[0].Box.Checked)
	assert.Equal(t, []int{0, 1, maxDepth, 0}, []int{picker.Options[0].Depth, picker.Options[1].Depth, picker.Options[2].Depth, picker.Options[3].Depth})
	assert.Equal(t, "pane-catalogs-filter", picker.FilterID())
	assert.Equal(t, ButtonAccent, picker.Submit.Variant)

	dropdown := NewPickerDropdown(NewButton("Add to catalog"), picker)
	assert.Same(t, picker, dropdown.Picker)
	assert.Nil(t, dropdown.Menu)
}

func TestSortable_TheEndsCannotMovePastThemselves(t *testing.T) {
	list := NewSortable("pinned", "Pinned", "/settings/pinned/order", "token").
		Add(SortableItem{ID: "a", Label: "Reading"}).Add(SortableItem{ID: "b", Label: "Movies"}).Add(SortableItem{ID: "c", Label: "Work"})
	assert.Equal(t, "pinned-order", list.OrderID())

	labels := func(entry SortableEntry) []string {
		var out []string
		for _, item := range entry.Actions.Menu.Items {
			out = append(out, item.Label+" "+item.Action)
		}
		return out
	}
	entries := list.Entries()
	require.Len(t, entries, 3)
	assert.Equal(t, []string{"Move down /settings/pinned/order?move=down&id=a"}, labels(entries[0]))
	assert.Equal(t, []string{"Move up /settings/pinned/order?move=up&id=b", "Move down /settings/pinned/order?move=down&id=b"}, labels(entries[1]))
	assert.Equal(t, []string{"Move up /settings/pinned/order?move=up&id=c"}, labels(entries[2]))
	assert.Equal(t, "Move Movies", entries[1].Actions.Trigger.Label, "the menu's button does not name its item")

	// An address that already asks something takes the move after it, and an id is escaped.
	menu := MoveMenu("/order?kind=tag", "a b", "token", true, false)
	require.Len(t, menu.Items, 1)
	assert.Equal(t, "/order?kind=tag&move=up&id=a+b", menu.Items[0].Action)
}

func TestTagTable_IsADragOrderWithEachTagsMenu(t *testing.T) {
	tags := []TagRow{{ID: "t1", Name: "Linkwy", Color: "black", Rules: 3}, {ID: "t2", Name: "Reading", Color: "blue"}}
	table := NewTagTable("tags-order", "Tags", tags, "/settings/tags/order", "token",
		func(tag TagRow) string { return "/tag/" + tag.ID + "/edit" }, func(tag TagRow) string { return "/tag/" + tag.ID + "/delete" })

	require.NotNil(t, table.Order)
	assert.Equal(t, TableOrder{ID: "tags-order", Action: "/settings/tags/order", CSRF: "token"}, *table.Order)
	assert.Equal(t, 6, table.Span(), "the handle's column is not counted")
	require.Len(t, table.Rows, 2)
	assert.Equal(t, "t1", table.Rows[0].ID)
	assert.Equal(t, KindTagRow, table.Rows[0].Cells[0].Part.Kind)
	assert.Equal(t, "3", table.Rows[0].Cells[2].Text)

	menu := table.Rows[0].Cells[4].Part.Component.(*Dropdown).Menu
	var words []string
	for _, item := range menu.Items {
		words = append(words, item.Label)
	}
	assert.Equal(t, []string{"Edit", "Move down", "", "Delete tag"}, words, "the first tag's menu")
	assert.Equal(t, 5, NewTable("Plain").AddColumn("A").AddColumn("B").AddColumn("C").AddColumn("D").AddColumn("E").Span())
}

func TestRulesList_SaysEachRulesState(t *testing.T) {
	rules := NewRulesList("rules", "Rules of Movies", "A link whose address matches is filed into Movies.", "/catalog/3/rules", "token")
	require.NotNil(t, rules.Table.Empty, "a list of no rules says nothing")
	require.Len(t, rules.Add.Parts, 1)
	field, ok := rules.Add.Parts[0].Component.(*Field)
	require.True(t, ok)
	assert.Equal(t, "pattern", field.Name)
	assert.Equal(t, "Add rule", rules.Add.Submit.Label)

	rules.AddRule(Rule{ID: "r1", Pattern: "imdb.com", Match: "Domain", Active: true}).AddRule(Rule{ID: "r2", Pattern: "arte.tv", Match: "Domain"})
	require.Len(t, rules.Table.Rows, 2)
	state := func(row int) *Badge { return rules.Table.Rows[row].Cells[2].Part.Component.(*Badge) }
	assert.Equal(t, [2]string{"Active", "Paused"}, [2]string{state(0).Label, state(1).Label})
	assert.Equal(t, [2]BadgeVariant{BadgeSuccess, BadgeWarning}, [2]BadgeVariant{state(0).Variant, state(1).Variant})
	toggle := func(row int) string {
		return rules.Table.Rows[row].Cells[4].Part.Component.(*Dropdown).Menu.Items[1].Label
	}
	assert.Equal(t, [2]string{"Pause rule", "Resume rule"}, [2]string{toggle(0), toggle(1)})
}

// A row names its first three tags and counts the rest, so a row of many tags keeps its one line.
func TestRow_ShowsThreeTagsAndCountsTheRest(t *testing.T) {
	cases := []struct {
		name      string
		tags      []string
		wantShown []string
		wantMore  []string
	}{
		{name: "none"},
		{name: "three", tags: []string{"a", "b", "c"}, wantShown: []string{"a", "b", "c"}},
		{name: "five", tags: []string{"a", "b", "c", "d", "e"}, wantShown: []string{"a", "b", "c"}, wantMore: []string{"d", "e"}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			row := NewRow("1", ItemLink, "Name", "/link/1")
			for _, tag := range tt.tags {
				row.AddTag(tag, "/library/tag/"+tag, "blue")
			}
			var shown []string
			for _, tag := range row.ShownTags() {
				shown = append(shown, tag.Label)
			}
			assert.Equal(t, tt.wantShown, shown)
			assert.Equal(t, tt.wantMore, row.MoreTags())
		})
	}
}

func TestRow_AHeaderIsAWorkpodsTitleAndItsLine(t *testing.T) {
	header := NewHeaderRow("h1", "Read first", "What the release needs settled this week")
	assert.True(t, header.Header())
	assert.Equal(t, [4]string{"header", "Read first", "What the release needs settled this week", ""}, [4]string{header.Type, header.Name, header.Description, header.Href})
	assert.False(t, NewRow("1", ItemLink, "Go 1.27 release notes", "/link/1").Header(), "a link is taken for a header")
	assert.False(t, NewRow("2", ItemNote, "Questions", "/note/2").Header(), "a note is taken for a header")
}

func TestRow_CarriesALinksAddressAlone(t *testing.T) {
	link := NewRow("1", ItemLink, "Go 1.27 release notes", "/link/1").WithAddress("https://go.dev/doc/go1.27")
	note := NewRow("2", ItemNote, "Questions", "/note/2").WithAddress("https://example.com/")
	header := NewHeaderRow("h1", "Read first", "").WithAddress("https://example.com/")
	assert.Equal(t, [3]string{"https://go.dev/doc/go1.27", "", ""}, [3]string{link.Address, note.Address, header.Address})
	assert.Equal(t, "/link/1", link.Href, "the row's name leads elsewhere than its page")
}

func TestButton_HookedToAPagesScript(t *testing.T) {
	button := NewButton("Open all links").WithHook("open-all", "Your browser stopped some of the tabs.")
	assert.Equal(t, [2]string{"open-all", "Your browser stopped some of the tabs."}, [2]string{button.Hook, button.HookMessage})
	assert.Equal(t, buttonTypeButton, button.Type, "a hooked button sends a form")
	assert.Empty(t, NewButton("Save").Hook)
}
